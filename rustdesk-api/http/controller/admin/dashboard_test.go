package admin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"rustdesk-api/global"
	"rustdesk-api/model"
	"rustdesk-api/service"
)

func setupDashboardTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	err = db.AutoMigrate(
		&model.User{},
		&model.Peer{},
		&model.AddressBook{},
		&model.LoginLog{},
		&model.AuditConn{},
	)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	global.DB = db
	service.DB = db
	service.Logger = logrus.New()
	service.AllService = &service.Service{}
	return db
}

func TestDashboardOverviewScoping(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupDashboardTestDB(t)

	isAdmin := true
	notAdmin := false
	adminUser := &model.User{Username: "admin", IsAdmin: &isAdmin}
	normalUser := &model.User{Username: "alice", IsAdmin: &notAdmin}
	db.Create(adminUser)
	db.Create(normalUser)

	now := time.Now().Unix()
	db.Create(&model.Peer{Id: "100001", UserId: adminUser.Id, LastOnlineTime: now})
	db.Create(&model.Peer{Id: "100002", UserId: normalUser.Id, LastOnlineTime: now})
	db.Create(&model.AddressBook{Id: "100001", UserId: normalUser.Id})
	db.Create(&model.AuditConn{Action: model.AuditActionNew, PeerId: "100002", FromPeer: "999", CloseTime: 0})
	db.Create(&model.AuditConn{Action: model.AuditActionNew, PeerId: "100001", FromPeer: "888", CloseTime: 0})

	type testOverview struct {
		IsAdmin           bool              `json:"is_admin"`
		DevicesTotal      int64             `json:"devices_total"`
		DevicesOnline     int64             `json:"devices_online"`
		UsersTotal        int64             `json:"users_total"`
		AddressBooksTotal int64             `json:"address_books_total"`
		Logins24h         int64             `json:"logins_24h"`
		Connections24h    int64             `json:"connections_24h"`
		ActiveConnections int64             `json:"active_connections"`
		Series            dashboardSeries   `json:"series"`
		ActiveList        []json.RawMessage `json:"active_list"`
		RecentList        []json.RawMessage `json:"recent_list"`
	}

	callOverview := func(u *model.User) testOverview {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/admin/dashboard", nil)
		c.Set("curUser", u)
		(&Dashboard{}).Overview(c)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
		var env struct {
			Code int          `json:"code"`
			Data testOverview `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		return env.Data
	}

	adminOut := callOverview(adminUser)
	if !adminOut.IsAdmin || adminOut.DevicesTotal != 2 || adminOut.UsersTotal != 2 || adminOut.Connections24h != 2 {
		t.Fatalf("unexpected admin overview: %+v", adminOut)
	}
	if len(adminOut.Series.Logins) != 24 || len(adminOut.Series.Connections) != 24 {
		t.Fatalf("expected 24h series buckets")
	}

	userOut := callOverview(normalUser)
	if userOut.IsAdmin || userOut.DevicesTotal != 1 || userOut.UsersTotal != 0 || userOut.Connections24h != 1 {
		t.Fatalf("unexpected user overview: %+v", userOut)
	}
}
