package admin

import (
	"github.com/gin-gonic/gin"
	"os"
	"rustdesk-api/global"
	"rustdesk-api/http/response"
	"rustdesk-api/model"
	"rustdesk-api/service"
	"rustdesk-api/utils"
	"strings"
)

type Config struct {
}

// ServerConfig RUSTDESK service configuration
// @Tags ADMIN
// @Summary RUSTDESK service configuration
// @Description Service configuration, providing api-server to webclient
// @Accept  json
// @Produce  json
// @Success 200 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /admin/config/server [get]
// @Security token
func (co *Config) ServerConfig(c *gin.Context) {
	global.Config.Rustdesk.LoadKeyFile()
	cf := &response.ServerConfigResponse{
		IdServer:    global.Config.Rustdesk.IdServer,
		Key:         global.Config.Rustdesk.Key,
		RelayServer: global.Config.Rustdesk.RelayServer,
		ApiServer:   global.Config.Rustdesk.ApiServer,
		ConfigString: utils.EncodeRustDeskConfig(
			global.Config.Rustdesk.IdServer,
			global.Config.Rustdesk.RelayServer,
			global.Config.Rustdesk.ApiServer,
			global.Config.Rustdesk.Key,
		),
	}
	response.Success(c, cf)
}

// AppConfig APP service configuration
// @Tags ADMIN
// @Summary APP service configuration
// @Description APP service configuration
// @Accept  json
// @Produce  json
// @Success 200 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /admin/config/app [get]
// @Security token
func (co *Config) AppConfig(c *gin.Context) {
	response.Success(c, &gin.H{
		"web_client": global.Config.App.WebClient,
	})
}

// AdminConfig ADMIN service configuration
// @Tags ADMIN
// @Summary ADMIN service configuration
// @Description ADMIN service configuration
// @Accept  json
// @Produce  json
// @Success 200 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /admin/config/admin [get]
// @Security token
func (co *Config) AdminConfig(c *gin.Context) {

	u := &model.User{}
	token := c.GetHeader("api-token")
	if token != "" {
		u, _ = service.AllService.InfoByAccessToken(token)
		if !service.AllService.CheckUserEnable(u) {
			u.Id = 0
		}
	}

	if u.Id == 0 {
		response.Success(c, &gin.H{
			"title": global.Config.Admin.Title,
		})
		return
	}

	hello := global.Config.Admin.Hello
	if hello == "" {
		helloFile := global.Config.Admin.HelloFile
		if helloFile != "" {
			b, err := os.ReadFile(helloFile)
			if err == nil && len(b) > 0 {
				hello = string(b)
			}
		}
	}

	//replace {{username}} to username
	hello = strings.ReplaceAll(hello, "{{username}}", u.Username)
	response.Success(c, &gin.H{
		"title": global.Config.Admin.Title,
		"hello": hello,
	})
}
