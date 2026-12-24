package admin

import "rustdesk-api/model"

type LoginPayload struct {
	Id         uint     `json:"id"`
	Username   string   `json:"username"`
	Email      string   `json:"email"`
	Avatar     string   `json:"avatar"`
	Token      string   `json:"token"`
	RouteNames  []string `json:"route_names"`
	Nickname    string   `json:"nickname"`
	TotpEnabled bool     `json:"totp_enabled"`
}

func (lp *LoginPayload) FromUser(user *model.User) {
	lp.Id = user.Id
	lp.Username = user.Username
	lp.Email = user.Email
	lp.Avatar = user.Avatar
	lp.Nickname = user.Nickname
	lp.TotpEnabled = user.TotpEnabled
}

type UserOauthItem struct {
	Op     string `json:"op"`
	Status int    `json:"status"`
}
