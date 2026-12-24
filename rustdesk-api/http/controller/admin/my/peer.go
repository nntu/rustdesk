package my

import (
	"encoding/json"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"rustdesk-api/http/request/admin"
	"rustdesk-api/http/response"
	"rustdesk-api/service"
	"sort"
	"strings"
	"sync"
	"time"
)

type Peer struct {
}

// List list
// @Tags my device
// @Summary Device List
// @Description Device list
// @Accept  json
// @Produce  json
// @Param page query int false "page number"
// @Param page_size query int false "page size"
// @Param time_ago query int false "time"
// @Param id query string false "ID"
// @Param hostname query string false "hostname"
// @Param uuids query string false "uuids separated by commas"
// @Success 200 {object} response.Response{data=model.PeerList}
// @Failure 500 {object} response.Response
// @Router /admin/my/peer/list [get]
// @Security token
func (ct *Peer) List(c *gin.Context) {
	query := &admin.PeerQuery{}
	if err := c.ShouldBindQuery(query); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	u := service.AllService.CurUser(c)
	res := service.AllService.PeerService.List(query.Page, query.PageSize, func(tx *gorm.DB) {
		tx.Where("user_id = ?", u.Id)
		if query.TimeAgo > 0 {
			lt := time.Now().Unix() - int64(query.TimeAgo)
			tx.Where("last_online_time < ?", lt)
		}
		if query.TimeAgo < 0 {
			lt := time.Now().Unix() + int64(query.TimeAgo)
			tx.Where("last_online_time > ?", lt)
		}
		if query.Id != "" {
			tx.Where("id like ?", "%"+query.Id+"%")
		}
		if query.Hostname != "" {
			tx.Where("hostname like ?", "%"+query.Hostname+"%")
		}
		if query.Uuids != "" {
			tx.Where("uuid in (?)", query.Uuids)
		}
	})
	service.AllService.PeerService.EnrichOnlineStatus(res.Peers)
	response.Success(c, res)
}

const maxSSEPerUser = 3

var (
	sseConnsMu sync.Mutex
	sseConns   = make(map[uint]int)
)

// Events streams real-time hbbs online peer IDs via Server-Sent Events.
func (ct *Peer) Events(c *gin.Context) {
	u := service.AllService.CurUser(c)

	sseConnsMu.Lock()
	if sseConns[u.Id] >= maxSSEPerUser {
		sseConnsMu.Unlock()
		c.AbortWithStatusJSON(429, gin.H{"code": 429, "message": "Too many SSE connections"})
		return
	}
	sseConns[u.Id]++
	sseConnsMu.Unlock()

	defer func() {
		sseConnsMu.Lock()
		sseConns[u.Id]--
		if sseConns[u.Id] <= 0 {
			delete(sseConns, u.Id)
		}
		sseConnsMu.Unlock()
	}()

	isAdmin := service.AllService.UserService.IsAdmin(u)

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("X-Accel-Buffering", "no")

	var cachedMyIDs []string
	if !isAdmin {
		cachedMyIDs = service.AllService.PeerService.IdsByUserId(u.Id)
	}

	collect := func() (string, []string) {
		onlineSet := service.AllService.ServerCmdService.OnlinePeerSet()
		var ids []string
		if isAdmin {
			ids = make([]string, 0, len(onlineSet))
			for id := range onlineSet {
				ids = append(ids, id)
			}
		} else {
			ids = make([]string, 0, len(cachedMyIDs))
			for _, id := range cachedMyIDs {
				if onlineSet[id] {
					ids = append(ids, id)
				}
			}
		}
		sort.Strings(ids)
		return strings.Join(ids, ","), ids
	}

	writePeers := func(ids []string) {
		payload, _ := json.Marshal(gin.H{"online_ids": ids})
		_, _ = c.Writer.Write([]byte("event: peers\ndata: " + string(payload) + "\n\n"))
		c.Writer.Flush()
	}

	lastKey, ids := collect()
	writePeers(ids)

	ticker := time.NewTicker(4 * time.Second)
	keepalive := time.NewTicker(20 * time.Second)
	defer ticker.Stop()
	defer keepalive.Stop()

	ctx := c.Request.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			key, current := collect()
			if key != lastKey {
				lastKey = key
				writePeers(current)
			}
		case <-keepalive.C:
			// Refresh owned peer IDs periodically instead of every 4s ticker
			if !isAdmin {
				cachedMyIDs = service.AllService.PeerService.IdsByUserId(u.Id)
			}
			_, _ = c.Writer.Write([]byte(": keepalive\n\n"))
			c.Writer.Flush()
		}
	}
}
