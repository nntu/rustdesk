package model

type AdminAudit struct {
	IdModel
	ActorUserId uint   `json:"actor_user_id" gorm:"default:0;not null;index"`
	ActorName   string `json:"actor_name" gorm:"default:'';not null;"`
	ActorIp     string `json:"actor_ip" gorm:"default:'';not null;"`
	Action      string `json:"action" gorm:"default:'';not null;index"`
	TargetType  string `json:"target_type" gorm:"default:'';not null;"`
	TargetId    string `json:"target_id" gorm:"default:'';not null;"`
	Details     string `json:"details" gorm:"type:text;not null;"`
	TimeModel
}

type AdminAuditList struct {
	AdminAudits []*AdminAudit `json:"list"`
	Pagination
}
