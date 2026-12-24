package service

import (
	"fmt"
	"io"
	"net"
	"os"
	"rustdesk-api/model"
	"strings"
	"sync"
	"time"
)

type ServerCmdService struct{}

// List
func (is *ServerCmdService) List(page, pageSize uint) (res *model.ServerCmdList) {
	res = &model.ServerCmdList{}
	res.Page = int64(page)
	res.PageSize = int64(pageSize)
	tx := DB.Model(&model.ServerCmd{})
	tx.Count(&res.Total)
	tx.Scopes(Paginate(page, pageSize))
	tx.Find(&res.ServerCmds)
	return
}

// Info
func (is *ServerCmdService) Info(id uint) *model.ServerCmd {
	u := &model.ServerCmd{}
	DB.Where("id = ?", id).First(u)
	return u
}

// Delete
func (is *ServerCmdService) Delete(u *model.ServerCmd) error {
	return DB.Delete(u).Error
}

// Create
func (is *ServerCmdService) Create(u *model.ServerCmd) error {
	res := DB.Create(u).Error
	return res
}

// SendCmd Send command
func (is *ServerCmdService) SendCmd(port int, cmd string, arg string) (string, error) {
	//Assembly command
	cmd = cmd + " " + arg
	res, err := is.SendSocketCmd("v6", port, cmd)
	if err == nil {
		return res, nil
	}
	//v6 connection failed, try v4
	res, err = is.SendSocketCmd("v4", port, cmd)
	if err == nil {
		return res, nil
	}
	return "", err
}

// SendSocketCmd
func (is *ServerCmdService) SendSocketCmd(ty string, port int, cmd string) (string, error) {
	addr := "[::1]"
	tcp := "tcp6"
	if ty == "v4" {
		tcp = "tcp"
		addr = "127.0.0.1"
		switch port {
		case 21115:
			if h := os.Getenv("RUSTDESK_API_HBBS_HOST"); h != "" {
				addr = h
			}
		case 21117:
			if h := os.Getenv("RUSTDESK_API_HBBR_HOST"); h != "" {
				addr = h
			}
		}
	}
	conn, err := net.Dial(tcp, fmt.Sprintf("%s:%v", addr, port))
	if err != nil {
		Logger.Debugf("%s connect to id server failed: %v", ty, err)
		return "", err
	}
	defer func() { _ = conn.Close() }()
	//Send command
	_, err = conn.Write([]byte(cmd))
	if err != nil {
		Logger.Debugf("%s send cmd failed: %v", ty, err)
		return "", err
	}
	_ = conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	var out []byte
	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)
		if n > 0 {
			out = append(out, buf[:n]...)
			// Shorten subsequent read deadline so open-kept sockets return promptly
			_ = conn.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() && len(out) > 0 {
				break
			}
			Logger.Debugf("%s read response failed: %v", ty, err)
			return "", err
		}
	}
	return string(out), nil
}

func (is *ServerCmdService) Update(f *model.ServerCmd) error {
	return DB.Model(f).Updates(f).Error
}

var (
	onlinePeerMu      sync.Mutex
	onlinePeerCache   map[string]bool
	onlinePeerCacheAt time.Time
)

// OnlinePeerSet queries hbbs on its loopback command port for currently online peer IDs,
// caching the result for 5 seconds and falling back to an empty set on error.
func (is *ServerCmdService) OnlinePeerSet() map[string]bool {
	onlinePeerMu.Lock()
	if onlinePeerCache != nil && time.Since(onlinePeerCacheAt) < 5*time.Second {
		cached := onlinePeerCache
		onlinePeerMu.Unlock()
		return cached
	}
	onlinePeerMu.Unlock()

	port := 21115
	if Config != nil && Config.Admin.IdServerPort > 1 {
		port = Config.Admin.IdServerPort - 1
	}
	res, err := is.SendCmd(port, "online-peers", "")
	set := make(map[string]bool)
	if err == nil {
		for _, line := range strings.Split(res, "\n") {
			id := strings.TrimSpace(line)
			if id != "" {
				set[id] = true
			}
		}
	}

	onlinePeerMu.Lock()
	onlinePeerCache = set
	onlinePeerCacheAt = time.Now()
	onlinePeerMu.Unlock()
	return set
}

// InvalidateOnlinePeerCache clears the cached online peer set (e.g., after kick).
func (is *ServerCmdService) InvalidateOnlinePeerCache() {
	onlinePeerMu.Lock()
	onlinePeerCache = nil
	onlinePeerCacheAt = time.Time{}
	onlinePeerMu.Unlock()
}
