package service

import (
	"gorm.io/gorm"
	"rustdesk-api/model"
)

type AuditService struct {
}

func (as *AuditService) AuditConnList(page, pageSize uint, where func(tx *gorm.DB)) (res *model.AuditConnList) {
	res = &model.AuditConnList{}
	res.Page = int64(page)
	res.PageSize = int64(pageSize)
	tx := DB.Model(&model.AuditConn{})
	if where != nil {
		where(tx)
	}
	tx.Count(&res.Total)
	tx.Scopes(Paginate(page, pageSize))
	tx.Find(&res.AuditConns)
	return
}

// Create
func (as *AuditService) CreateAuditConn(u *model.AuditConn) error {
	res := DB.Create(u).Error
	return res
}
func (as *AuditService) DeleteAuditConn(u *model.AuditConn) error {
	return DB.Delete(u).Error
}

// Update update
func (as *AuditService) UpdateAuditConn(u *model.AuditConn) error {
	return DB.Model(u).Updates(u).Error
}

// InfoByPeerIdAndConnId
func (as *AuditService) InfoByPeerIdAndConnId(peerId string, connId int64) (res *model.AuditConn) {
	res = &model.AuditConn{}
	DB.Where("peer_id = ? and conn_id = ?", peerId, connId).First(res)
	return
}

// EnrichAuditConns populates PeerHostname/PeerUsername and FromHostname/FromUsername
// from registered peers and their logged-in users. When FromPeer is empty, it falls back
// to matching LastOnlineIp (marked with FromInferred = true).
func (as *AuditService) EnrichAuditConns(conns []*model.AuditConn) {
	if DB == nil || len(conns) == 0 {
		return
	}
	idSet := make(map[string]struct{})
	ipSet := make(map[string]struct{})
	for _, c := range conns {
		if c == nil {
			continue
		}
		if c.PeerId != "" {
			idSet[c.PeerId] = struct{}{}
		}
		if c.FromPeer != "" {
			idSet[c.FromPeer] = struct{}{}
		} else if c.Ip != "" {
			ipSet[c.Ip] = struct{}{}
		}
	}

	peerById := make(map[string]*model.Peer)
	if len(idSet) > 0 {
		ids := make([]string, 0, len(idSet))
		for id := range idSet {
			ids = append(ids, id)
		}
		var peers []*model.Peer
		DB.Where("id IN ?", ids).Find(&peers)
		for _, p := range peers {
			peerById[p.Id] = p
		}
	}

	peerByIp := make(map[string]*model.Peer)
	if len(ipSet) > 0 {
		ips := make([]string, 0, len(ipSet))
		for ip := range ipSet {
			ips = append(ips, ip)
		}
		var ipPeers []*model.Peer
		DB.Where("last_online_ip IN ?", ips).Order("last_online_time desc").Find(&ipPeers)
		for _, p := range ipPeers {
			if _, exists := peerByIp[p.LastOnlineIp]; !exists {
				peerByIp[p.LastOnlineIp] = p
			}
		}
	}

	userIdSet := make(map[uint]struct{})
	for _, p := range peerById {
		if p.UserId > 0 {
			userIdSet[p.UserId] = struct{}{}
		}
	}
	for _, p := range peerByIp {
		if p.UserId > 0 {
			userIdSet[p.UserId] = struct{}{}
		}
	}

	userById := make(map[uint]string)
	if len(userIdSet) > 0 {
		uids := make([]uint, 0, len(userIdSet))
		for uid := range userIdSet {
			uids = append(uids, uid)
		}
		var users []*model.User
		DB.Select("id, username").Where("id IN ?", uids).Find(&users)
		for _, u := range users {
			userById[u.Id] = u.Username
		}
	}

	displayPeer := func(p *model.Peer) (host, user string) {
		if p == nil {
			return "", ""
		}
		host = p.Alias
		if host == "" {
			host = p.Hostname
		}
		if p.UserId > 0 {
			user = userById[p.UserId]
		}
		if user == "" {
			user = p.Username
		}
		return host, user
	}

	for _, c := range conns {
		if c == nil {
			continue
		}
		if p, ok := peerById[c.PeerId]; ok {
			c.PeerHostname, c.PeerUsername = displayPeer(p)
		}
		if c.FromPeer != "" {
			if p, ok := peerById[c.FromPeer]; ok {
				c.FromHostname, c.FromUsername = displayPeer(p)
			}
		} else if c.Ip != "" {
			if p, ok := peerByIp[c.Ip]; ok && p.Id != c.PeerId {
				c.FromInferred = true
				c.FromInferredPeerId = p.Id
				c.FromHostname, c.FromUsername = displayPeer(p)
			}
		}
	}
}

// ConnInfoById
func (as *AuditService) ConnInfoById(id uint) (res *model.AuditConn) {
	res = &model.AuditConn{}
	DB.Where("id = ?", id).First(res)
	return
}

// FileInfoById
func (as *AuditService) FileInfoById(id uint) (res *model.AuditFile) {
	res = &model.AuditFile{}
	DB.Where("id = ?", id).First(res)
	return
}

func (as *AuditService) AuditFileList(page, pageSize uint, where func(tx *gorm.DB)) (res *model.AuditFileList) {
	res = &model.AuditFileList{}
	res.Page = int64(page)
	res.PageSize = int64(pageSize)
	tx := DB.Model(&model.AuditFile{})
	if where != nil {
		where(tx)
	}
	tx.Count(&res.Total)
	tx.Scopes(Paginate(page, pageSize))
	tx.Find(&res.AuditFiles)
	return
}

// CreateAuditFile
func (as *AuditService) CreateAuditFile(u *model.AuditFile) error {
	res := DB.Create(u).Error
	return res
}

// CreateAuditAlarm
func (as *AuditService) CreateAuditAlarm(u *model.AuditAlarm) error {
	res := DB.Create(u).Error
	return res
}
func (as *AuditService) DeleteAuditFile(u *model.AuditFile) error {
	return DB.Delete(u).Error
}

// Update update
func (as *AuditService) UpdateAuditFile(u *model.AuditFile) error {
	return DB.Model(u).Updates(u).Error
}

func (as *AuditService) BatchDeleteAuditConn(ids []uint) error {
	return DB.Where("id in (?)", ids).Delete(&model.AuditConn{}).Error
}

func (as *AuditService) BatchDeleteAuditFile(ids []uint) error {
	return DB.Where("id in (?)", ids).Delete(&model.AuditFile{}).Error
}
