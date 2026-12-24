package api

import (
	"github.com/gin-gonic/gin"
	"net/http"
	apiReq "rustdesk-api/http/request/api"
	"rustdesk-api/http/response"
	apiResp "rustdesk-api/http/response/api"
	"rustdesk-api/model"
	"rustdesk-api/service"
)

type Group struct {
}

// Users user list
// @Tags group
// @Summary User list
// @Description User list
// @Accept  json
// @Produce  json
// @Param page query int false "page number"
// @Param pageSize query int false "number per page"
// @Param status query int false "status"
// @Param accessible query string false "accessible"
// @Success 200 {object} response.DataResponse{data=[]apiResp.UserPayload}
// @Failure 500 {object} response.ErrorResponse
// @Router /users [get]
// @Security BearerAuth
func (g *Group) Users(c *gin.Context) {
	q := &apiReq.UserListQuery{}
	err := c.ShouldBindQuery(&q)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	u := service.AllService.CurUser(c)
	userList := &model.UserList{}
	if !service.AllService.IsAdmin(u) {
		// Regular users can only see themselves
		userList.Users = append(userList.Users, u)
		userList.Total = 1
	} else {
		userList = service.AllService.UserService.List(q.Page, q.PageSize, nil)
	}

	data := make([]*apiResp.UserPayload, 0, len(userList.Users))
	for _, user := range userList.Users {
		up := &apiResp.UserPayload{}
		up.FromUser(user)
		data = append(data, up)
	}
	c.JSON(http.StatusOK, response.DataResponse{
		Total: uint(userList.Total),
		Data:  data,
	})
}

// Peers
// @Tags group
// @Summary Machine
// @Description machine
// @Accept  json
// @Produce  json
// @Param page query int false "page number"
// @Param pageSize query int false "number per page"
// @Param status query int false "status"
// @Param accessible query string false "accessible"
// @Success 200 {object} response.DataResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /peers [get]
// @Security BearerAuth
func (g *Group) Peers(c *gin.Context) {
	u := service.AllService.CurUser(c)
	q := &apiReq.PeerListQuery{}
	err := c.ShouldBindQuery(&q)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	isAdmin := service.AllService.IsAdmin(u)
	var peerList *model.PeerList
	namesById := make(map[uint]string)
	if !isAdmin {
		namesById[u.Id] = u.Username
		peerList = service.AllService.PeerService.ListByUserIds([]uint{u.Id}, q.Page, q.PageSize)
	} else {
		peerList = service.AllService.PeerService.List(q.Page, q.PageSize, nil)
		userIds := make([]uint, 0, len(peerList.Peers))
		for _, peer := range peerList.Peers {
			if peer.UserId > 0 {
				userIds = append(userIds, peer.UserId)
			}
		}
		if len(userIds) > 0 {
			for _, user := range service.AllService.ListByIds(userIds) {
				namesById[user.Id] = user.Username
			}
		}
	}

	dGroupNameById := make(map[uint]string)
	allGroup := service.AllService.DeviceGroupList(1, 999, nil)
	for _, group := range allGroup.DeviceGroups {
		dGroupNameById[group.Id] = group.Name
	}
	data := make([]*apiResp.GroupPeerPayload, 0, len(peerList.Peers))
	for _, peer := range peerList.Peers {
		uname, ok := namesById[peer.UserId]
		if !ok {
			uname = ""
		}
		dGroupName, ok2 := dGroupNameById[peer.GroupId]
		if !ok2 {
			dGroupName = ""
		}
		pp := &apiResp.GroupPeerPayload{}
		pp.FromPeer(peer, uname, dGroupName)
		data = append(data, pp)

	}
	c.JSON(http.StatusOK, response.DataResponse{
		Total: uint(peerList.Total),
		Data:  data,
	})
}

// Device
// @Tags group
// @Summary Equipment
// @Description machine
// @Accept  json
// @Produce  json
// @Param page query int false "page number"
// @Param pageSize query int false "number per page"
// @Param status query int false "status"
// @Param accessible query string false "accessible"
// @Success 200 {object} response.DataResponse
// @Failure 500 {object} response.Response
// @Router /device-group/accessible [get]
// @Security BearerAuth
func (g *Group) Device(c *gin.Context) {
	u := service.AllService.CurUser(c)
	if !service.AllService.IsAdmin(u) {
		response.Error(c, "Permission denied")
		return
	}
	allGroup := service.AllService.DeviceGroupList(1, 999, nil)

	c.JSON(http.StatusOK, response.DataResponse{
		Total: uint(allGroup.Total),
		Data:  allGroup.DeviceGroups,
	})
}
