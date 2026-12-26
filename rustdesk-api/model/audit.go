package model

const (
	AuditActionNew   = "new"
	AuditActionClose = "close"
)

type AuditConn struct {
	IdModel
	Action    string `json:"action" gorm:"default:'';not null;"`
	ConnId    int64  `json:"conn_id" gorm:"default:0;not null;index"`
	PeerId    string `json:"peer_id" gorm:"default:'';not null;index"`
	FromPeer  string `json:"from_peer" gorm:"default:'';not null;"`
	FromName  string `json:"from_name" gorm:"default:'';not null;"`
	Ip        string `json:"ip" gorm:"default:'';not null;"`
	SessionId string `json:"session_id" gorm:"default:'';not null;index"`
	Type      int    `json:"type" gorm:"default:0;not null;"`
	Uuid      string `json:"uuid" gorm:"default:'';not null;"`
	CloseTime int64  `json:"close_time" gorm:"default:0;not null;"`
	Guid      string `json:"guid" gorm:"default:'';not null;index"`
	Note      string `json:"note" gorm:"default:'';not null;"`
	// Enriched display fields populated by service.EnrichAuditConns (not stored in DB).
	PeerHostname       string `json:"peer_hostname,omitempty" gorm:"-"`
	PeerUsername       string `json:"peer_username,omitempty" gorm:"-"`
	FromHostname       string `json:"from_hostname,omitempty" gorm:"-"`
	FromUsername       string `json:"from_username,omitempty" gorm:"-"`
	FromInferred       bool   `json:"from_inferred,omitempty" gorm:"-"`
	FromInferredPeerId string `json:"from_inferred_peer_id,omitempty" gorm:"-"`
	TimeModel
}

type AuditConnList struct {
	AuditConns []*AuditConn `json:"list"`
	Pagination
}

type AuditFile struct {
	IdModel
	FromPeer string `json:"from_peer" gorm:"default:'';not null;index"`
	Info     string `json:"info" gorm:"default:'';not null;"`
	IsFile   bool   `json:"is_file" gorm:"default:0;not null;"`
	Path     string `json:"path" gorm:"default:'';not null;"`
	PeerId   string `json:"peer_id" gorm:"default:'';not null;index"`
	Type     int    `json:"type" gorm:"default:0;not null;"`
	Uuid     string `json:"uuid" gorm:"default:'';not null;"`
	Ip       string `json:"ip" gorm:"default:'';not null;"`
	Num      int    `json:"num" gorm:"default:0;not null;"`
	FromName string `json:"from_name" gorm:"default:'';not null;"`
	TimeModel
}

type AuditFileList struct {
	AuditFiles []*AuditFile `json:"list"`
	Pagination
}

type AuditAlarm struct {
	IdModel
	PeerId string `json:"id" gorm:"column:peer_id;default:'';not null;index"`
	Uuid   string `json:"uuid" gorm:"default:'';not null;index"`
	Type   int    `json:"typ" gorm:"column:typ;default:0;not null;"`
	Info   string `json:"info" gorm:"type:text;not null;"`
	Ip     string `json:"ip" gorm:"default:'';not null;"`
	TimeModel
}

type AuditAlarmList struct {
	AuditAlarms []*AuditAlarm `json:"list"`
	Pagination
}
