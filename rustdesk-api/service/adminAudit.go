package service

import (
	"gorm.io/gorm"
	"rustdesk-api/model"
)

type AdminAuditService struct{}

// Record persists an administrative audit entry; failures are logged rather than
// aborting the caller's operation.
func (s *AdminAuditService) Record(actor *model.User, ip, action, targetType, targetID, details string) {
	if DB == nil {
		return
	}
	entry := &model.AdminAudit{
		ActorIp:    ip,
		Action:     action,
		TargetType: targetType,
		TargetId:   targetID,
		Details:    details,
	}
	if actor != nil {
		entry.ActorUserId = actor.Id
		entry.ActorName = actor.Username
	}
	if err := DB.Create(entry).Error; err != nil && Logger != nil {
		Logger.Warnf("admin audit record failed: %v", err)
	}
}

func (s *AdminAuditService) List(page, pageSize uint, where func(tx *gorm.DB)) *model.AdminAuditList {
	res := &model.AdminAuditList{
		AdminAudits: make([]*model.AdminAudit, 0),
	}
	res.Page = int64(page)
	res.PageSize = int64(pageSize)
	tx := DB.Model(&model.AdminAudit{})
	if where != nil {
		where(tx)
	}
	tx.Count(&res.Total)
	tx.Scopes(Paginate(page, pageSize))
	tx.Find(&res.AdminAudits)
	return res
}
