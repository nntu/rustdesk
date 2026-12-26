package admin

import (
	"fmt"
	"runtime"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"rustdesk-api/global"
	"rustdesk-api/http/response"
	"rustdesk-api/model"
	"rustdesk-api/service"
)

type Dashboard struct{}

type dashboardSeriesPoint struct {
	T int64 `json:"t"`
	V int64 `json:"v"`
}

type dashboardSeries struct {
	Logins      []dashboardSeriesPoint `json:"logins"`
	Connections []dashboardSeriesPoint `json:"connections"`
}

type dashboardComponentHealth struct {
	Status    string `json:"status"`
	Address   string `json:"address"`
	LatencyMs *int64 `json:"latency_ms"`
	Error     string `json:"error,omitempty"`
}

type dashboardHealth struct {
	Hbbs           dashboardComponentHealth `json:"hbbs"`
	Hbbr           dashboardComponentHealth `json:"hbbr"`
	PresenceSource string                   `json:"presence_source"`
}

type dashboardVersion struct {
	Panel string `json:"panel"`
	Go    string `json:"go"`
}

type dashboardOverview struct {
	IsAdmin           bool               `json:"is_admin"`
	DevicesTotal      int64              `json:"devices_total"`
	DevicesOnline     int64              `json:"devices_online"`
	UsersTotal        int64              `json:"users_total"`
	AddressBooksTotal int64              `json:"address_books_total"`
	Logins24h         int64              `json:"logins_24h"`
	Connections24h    int64              `json:"connections_24h"`
	ActiveConnections int64              `json:"active_connections"`
	Series            dashboardSeries    `json:"series"`
	Health            *dashboardHealth   `json:"health,omitempty"`
	ActiveList        []*model.AuditConn `json:"active_list"`
	RecentList        []*model.AuditConn `json:"recent_list"`
	Version           dashboardVersion   `json:"version"`
}

const dashboardHours = 24

func buildHourlySeries(start time.Time, counts map[int64]int64) []dashboardSeriesPoint {
	pts := make([]dashboardSeriesPoint, dashboardHours)
	for i := 0; i < dashboardHours; i++ {
		t := start.Add(time.Duration(i) * time.Hour)
		pts[i] = dashboardSeriesPoint{
			T: t.UnixMilli(),
			V: counts[t.Unix()],
		}
	}
	return pts
}

func probeServerCmd(port int, cmd string) dashboardComponentHealth {
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	start := time.Now()
	_, err := service.AllService.SendCmd(port, cmd, "")
	lat := time.Since(start).Milliseconds()
	if err != nil {
		return dashboardComponentHealth{
			Status:  "down",
			Address: addr,
			Error:   err.Error(),
		}
	}
	return dashboardComponentHealth{
		Status:    "up",
		Address:   addr,
		LatencyMs: &lat,
	}
}

// Overview returns aggregated dashboard metrics, 24h series, server health, and recent connections.
func (d *Dashboard) Overview(c *gin.Context) {
	u := service.AllService.CurUser(c)
	isAdmin := service.AllService.UserService.IsAdmin(u)
	db := global.DB

	now := time.Now()
	dayAgo := now.Add(-24 * time.Hour)
	hourStart := now.Truncate(time.Hour).Add(-(dashboardHours - 1) * time.Hour)

	out := dashboardOverview{
		IsAdmin:    isAdmin,
		ActiveList: []*model.AuditConn{},
		RecentList: []*model.AuditConn{},
		Version: dashboardVersion{
			Panel: "rustdesk-api",
			Go:    runtime.Version(),
		},
	}

	// Devices total & user's peer IDs for scoping connections when non-admin
	peerTx := db.Model(&model.Peer{})
	if !isAdmin {
		peerTx = peerTx.Where("user_id = ?", u.Id)
	}
	peerTx.Count(&out.DevicesTotal)

	// Online devices: prefer live hbbs online-peers, fallback to 45s heartbeat window
	onlineSet := service.AllService.ServerCmdService.OnlinePeerSet()
	presenceSource := "heartbeat"
	if len(onlineSet) > 0 {
		presenceSource = "hbbs"
		if isAdmin {
			out.DevicesOnline = int64(len(onlineSet))
		} else {
			ids := make([]string, 0, len(onlineSet))
			for id := range onlineSet {
				ids = append(ids, id)
			}
			db.Model(&model.Peer{}).Where("user_id = ? AND id IN ?", u.Id, ids).Count(&out.DevicesOnline)
		}
	} else {
		hbCutoff := now.Add(-45 * time.Second).Unix()
		hbTx := db.Model(&model.Peer{}).Where("last_online_time >= ?", hbCutoff)
		if !isAdmin {
			hbTx = hbTx.Where("user_id = ?", u.Id)
		}
		hbTx.Count(&out.DevicesOnline)
	}

	// Users total (admin only)
	if isAdmin {
		db.Model(&model.User{}).Count(&out.UsersTotal)
	}

	// Address books total
	abTx := db.Model(&model.AddressBook{})
	if !isAdmin {
		abTx = abTx.Where("user_id = ?", u.Id)
	}
	abTx.Count(&out.AddressBooksTotal)

	// Logins in last 24h + hourly buckets
	loginCounts := make(map[int64]int64)
	var loginTimes []time.Time
	loginTx := db.Model(&model.LoginLog{}).Where("created_at >= ?", hourStart)
	if !isAdmin {
		loginTx = loginTx.Where("user_id = ?", u.Id)
	}
	if err := loginTx.Pluck("created_at", &loginTimes).Error; err == nil {
		for _, ts := range loginTimes {
			if !ts.Before(dayAgo) {
				out.Logins24h++
			}
			bucket := ts.Truncate(time.Hour).Unix()
			loginCounts[bucket]++
		}
	}

	// Connections in last 24h + active connections + hourly buckets
	connScope := func(tx *gorm.DB) *gorm.DB {
		if !isAdmin {
			sub := db.Model(&model.Peer{}).Select("id").Where("user_id = ?", u.Id)
			return tx.Where("peer_id IN (?)", sub)
		}
		return tx
	}

	connCounts := make(map[int64]int64)
	var connTimes []time.Time
	if err := connScope(db.Model(&model.AuditConn{}).Where("action = ? AND created_at >= ?", model.AuditActionNew, hourStart)).
		Pluck("created_at", &connTimes).Error; err == nil {
		for _, ts := range connTimes {
			if !ts.Before(dayAgo) {
				out.Connections24h++
			}
			bucket := ts.Truncate(time.Hour).Unix()
			connCounts[bucket]++
		}
	}

	connScope(db.Model(&model.AuditConn{}).Where("action = ? AND close_time = 0 AND created_at >= ?", model.AuditActionNew, dayAgo)).
		Count(&out.ActiveConnections)

	connScope(db.Model(&model.AuditConn{}).Where("action = ? AND close_time = 0 AND created_at >= ?", model.AuditActionNew, dayAgo)).
		Order("id desc").Limit(8).Find(&out.ActiveList)

	connScope(db.Model(&model.AuditConn{})).
		Order("id desc").Limit(6).Find(&out.RecentList)

	service.AllService.AuditService.EnrichAuditConns(out.ActiveList)
	service.AllService.AuditService.EnrichAuditConns(out.RecentList)

	out.Series = dashboardSeries{
		Logins:      buildHourlySeries(hourStart, loginCounts),
		Connections: buildHourlySeries(hourStart, connCounts),
	}

	// Server health (admin only, probed concurrently)
	if isAdmin {
		hbbsPort := global.Config.Admin.IdServerPort - 1
		hbbrPort := global.Config.Admin.RelayServerPort
		var hbbsHealth, hbbrHealth dashboardComponentHealth
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			hbbsHealth = probeServerCmd(hbbsPort, "rs")
		}()
		go func() {
			defer wg.Done()
			hbbrHealth = probeServerCmd(hbbrPort, "usage")
		}()
		wg.Wait()

		if hbbsHealth.Status == "up" {
			presenceSource = "hbbs"
		}
		out.Health = &dashboardHealth{
			Hbbs:           hbbsHealth,
			Hbbr:           hbbrHealth,
			PresenceSource: presenceSource,
		}
	}

	response.Success(c, out)
}
