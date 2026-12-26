package admin

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"rustdesk-api/http/request/admin"
	"rustdesk-api/http/response"
	"rustdesk-api/service"
)

type AdminAudit struct{}

func (a *AdminAudit) List(c *gin.Context) {
	query := &admin.PageQuery{}
	if err := c.ShouldBindQuery(query); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	action := c.Query("action")
	res := service.AllService.AdminAuditService.List(query.Page, query.PageSize, func(tx *gorm.DB) {
		if action != "" {
			tx.Where("action like ?", "%"+action+"%")
		}
		tx.Order("id desc")
	})
	response.Success(c, res)
}
