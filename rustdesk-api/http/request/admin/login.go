package admin

type Login struct {
	Username  string `json:"username" validate:"required" label:"username"`
	Password  string `json:"password,omitempty" validate:"required" label:"password"`
	Platform  string `json:"platform" label:"platform"`
	Captcha   string `json:"captcha,omitempty" label:"Verification Code"`
	CaptchaId string `json:"captcha_id,omitempty"`
	TotpCode  string `json:"totp_code,omitempty"`
}

type LoginLogQuery struct {
	UserId int `form:"user_id"`
	IsMy   int `form:"is_my"`
	PageQuery
}
type LoginTokenQuery struct {
	UserId int `form:"user_id"`
	PageQuery
}

type LoginLogIds struct {
	Ids []uint `json:"ids" validate:"required"`
}
