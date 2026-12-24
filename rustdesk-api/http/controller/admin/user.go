package admin

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"rustdesk-api/global"
	"rustdesk-api/http/request/admin"
	"rustdesk-api/http/response"
	adResp "rustdesk-api/http/response/admin"
	"rustdesk-api/model"
	"rustdesk-api/service"
	"rustdesk-api/utils"
	"strconv"
)

type User struct {
}

// Detail administrator
// @Tags user
// @Summary Admin details
// @Description Administrator details
// @Accept  json
// @Produce  json
// @Param id path int true "ID"
// @Success 200 {object} response.Response{data=model.User}
// @Failure 500 {object} response.Response
// @Router /admin/user/detail/{id} [get]
// @Security token
func (ct *User) Detail(c *gin.Context) {
	id := c.Param("id")
	iid, _ := strconv.Atoi(id)
	u := service.AllService.UserService.InfoById(uint(iid))
	if u.Id > 0 {
		response.Success(c, u)
		return
	}
	response.Fail(c, 101, response.TranslateMsg(c, "ItemNotFound"))
}

// Create Administrator
// @Tags user
// @Summary Create administrator
// @Description Create administrator
// @Accept  json
// @Produce  json
// @Param body body admin.UserForm true "Administrator information"
// @Success 200 {object} response.Response{data=model.User}
// @Failure 500 {object} response.Response
// @Router /admin/user/create [post]
// @Security token
func (ct *User) Create(c *gin.Context) {
	f := &admin.UserForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	errList := global.Validator.ValidStruct(c, f)
	if len(errList) > 0 {
		response.Fail(c, 101, errList[0])
		return
	}
	u := f.ToUser()
	err := service.AllService.UserService.Create(u)
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed")+err.Error())
		return
	}
	response.Success(c, nil)
}

// List list
// @Tags user
// @Summary Admin List
// @Description Administrator list
// @Accept  json
// @Produce  json
// @Param page query int false "page number"
// @Param page_size query int false "page size"
// @Param username query int false "account"
// @Success 200 {object} response.Response{data=model.UserList}
// @Failure 500 {object} response.Response
// @Router /admin/user/list [get]
// @Security token
func (ct *User) List(c *gin.Context) {
	query := &admin.UserQuery{}
	if err := c.ShouldBindQuery(query); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	res := service.AllService.UserService.List(query.Page, query.PageSize, func(tx *gorm.DB) {
		if query.Username != "" {
			tx.Where("username like ?", "%"+query.Username+"%")
		}
	})
	response.Success(c, res)
}

// Update Edit
// @Tags user
// @Summary Admin edit
// @Description Admin edit
// @Accept  json
// @Produce  json
// @Param body body admin.UserForm true "User information"
// @Success 200 {object} response.Response{data=model.User}
// @Failure 500 {object} response.Response
// @Router /admin/user/update [post]
// @Security token
func (ct *User) Update(c *gin.Context) {
	f := &admin.UserForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	if f.Id == 0 {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError"))
		return
	}
	errList := global.Validator.ValidStruct(c, f)
	if len(errList) > 0 {
		response.Fail(c, 101, errList[0])
		return
	}
	u := f.ToUser()
	err := service.AllService.UserService.Update(u)
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed")+err.Error())
		return
	}
	response.Success(c, nil)
}

// Delete Delete
// @Tags user
// @Summary Admin deleted
// @Description Admin edit delete
// @Accept  json
// @Produce  json
// @Param body body admin.UserForm true "User information"
// @Success 200 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /admin/user/delete [post]
// @Security token
func (ct *User) Delete(c *gin.Context) {
	f := &admin.UserForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	id := f.Id
	errList := global.Validator.ValidVar(c, id, "required,gt=0")
	if len(errList) > 0 {
		response.Fail(c, 101, errList[0])
		return
	}
	u := service.AllService.UserService.InfoById(f.Id)
	if u.Id > 0 {
		err := service.AllService.UserService.Delete(u)
		if err == nil {
			response.Success(c, nil)
			return
		}
		response.Fail(c, 101, err.Error())
		return
	}
	response.Fail(c, 101, response.TranslateMsg(c, "ItemNotFound"))
}

// UpdatePassword Change password
// @Tags user
// @Summary Change password
// @Description Change password
// @Accept  json
// @Produce  json
// @Param body body admin.UserPasswordForm true "User information"
// @Success 200 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /admin/user/updatePassword [post]
// @Security token
func (ct *User) UpdatePassword(c *gin.Context) {
	f := &admin.UserPasswordForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	errList := global.Validator.ValidStruct(c, f)
	if len(errList) > 0 {
		response.Fail(c, 101, errList[0])
		return
	}
	u := service.AllService.UserService.InfoById(f.Id)
	if u.Id == 0 {
		response.Fail(c, 101, response.TranslateMsg(c, "ItemNotFound"))
		return
	}
	err := service.AllService.UpdatePassword(u, f.Password)
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed")+err.Error())
		return
	}
	response.Success(c, nil)
}

// Current current user
// @Tags user
// @Summary current user
// @Description current user
// @Accept  json
// @Produce  json
// @Success 200 {object} response.Response{data=adResp.LoginPayload}
// @Failure 500 {object} response.Response
// @Router /admin/user/current [get]
// @Security token
func (ct *User) Current(c *gin.Context) {
	u := service.AllService.CurUser(c)
	token, _ := c.Get("token")
	t := token.(string)
	responseLoginSuccess(c, u, t)
}

// ChangeCurPwd changes the current user password
// @Tags user
// @Summary Modify the current user password
// @Description Modify current user password
// @Accept  json
// @Produce  json
// @Param body body admin.ChangeCurPasswordForm true "User information"
// @Success 200 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /admin/user/changeCurPwd [post]
// @Security token
func (ct *User) ChangeCurPwd(c *gin.Context) {
	f := &admin.ChangeCurPasswordForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}

	errList := global.Validator.ValidStruct(c, f)
	if len(errList) > 0 {
		response.Fail(c, 101, errList[0])
		return
	}
	u := service.AllService.CurUser(c)
	// Verify the old password only when the account already has one set
	if !service.AllService.IsPasswordEmptyByUser(u) {
		ok, _, err := utils.VerifyPassword(u.Password, f.OldPassword)
		if err != nil || !ok {
			response.Fail(c, 101, response.TranslateMsg(c, "OldPasswordError"))
			return
		}
	}
	err := service.AllService.UpdatePassword(u, f.NewPassword)
	if err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed")+err.Error())
		return
	}
	response.Success(c, nil)
}

// MyOauth
// @Tags user
// @Summary My authorization
// @Description my authorization
// @Accept  json
// @Produce  json
// @Success 200 {object} response.Response{data=[]adResp.UserOauthItem}
// @Failure 500 {object} response.Response
// @Router /admin/user/myOauth [get]
// @Security token
func (ct *User) MyOauth(c *gin.Context) {
	u := service.AllService.CurUser(c)
	oal := service.AllService.OauthService.List(1, 100, nil)
	uts := service.AllService.UserThirdsByUserId(u.Id)
	var res []*adResp.UserOauthItem
	for _, oa := range oal.Oauths {
		item := &adResp.UserOauthItem{
			Op: oa.Op,
		}
		for _, ut := range uts {
			if ut.Op == oa.Op {
				item.Status = 1
				break
			}
		}
		res = append(res, item)
	}
	response.Success(c, res)
}

// groupUsers
func (ct *User) GroupUsers(c *gin.Context) {
	aG := service.AllService.GroupService.List(1, 999, nil)
	aU := service.AllService.UserService.List(1, 9999, nil)
	response.Success(c, gin.H{
		"groups": aG.Groups,
		"users":  aU.Users,
	})
}

// Register
func (ct *User) Register(c *gin.Context) {
	if !global.Config.App.Register {
		response.Fail(c, 101, response.TranslateMsg(c, "RegisterClosed"))
		return
	}
	f := &admin.RegisterForm{}
	if err := c.ShouldBindJSON(f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	errList := global.Validator.ValidStruct(c, f)
	if len(errList) > 0 {
		response.Fail(c, 101, errList[0])
		return
	}
	regStatus := model.StatusCode(global.Config.App.RegisterStatus)
	// Registration status may not be configured and is enabled by default
	if regStatus != model.COMMON_STATUS_DISABLED && regStatus != model.COMMON_STATUS_ENABLE {
		regStatus = model.COMMON_STATUS_ENABLE
	}

	u := service.AllService.Register(f.Username, f.Email, f.Password, regStatus)
	if u == nil || u.Id == 0 {
		response.Fail(c, 101, response.TranslateMsg(c, "OperationFailed"))
		return
	}
	if regStatus == model.COMMON_STATUS_DISABLED {
		// Requires administrator review
		response.Fail(c, 101, response.TranslateMsg(c, "RegisterSuccessWaitAdminConfirm"))
		return
	}
	// Automatically log in after successful registration
	ut := service.AllService.Login(u, &model.LoginLog{
		UserId: u.Id,
		Client: model.LoginLogClientWebAdmin,
		Uuid:   "",
		Ip:     c.ClientIP(),
		Type:   model.LoginLogTypeAccount,
	})
	responseLoginSuccess(c, u, ut.Token)
}

type totpCodeForm struct {
	Code string `json:"code" validate:"required"`
}

// TotpSetup generates a new TOTP secret for the current user without enabling it yet.
func (ct *User) TotpSetup(c *gin.Context) {
	u := service.AllService.CurUser(c)
	if u.TotpEnabled {
		response.Fail(c, 101, "2FA is already enabled")
		return
	}
	secret, err := utils.GenerateTotpSecret()
	if err != nil {
		response.Fail(c, 101, err.Error())
		return
	}
	encryptedSecret, err := utils.EncryptTotpSecret(secret, global.Config.Jwt.Key)
	if err != nil {
		response.Fail(c, 101, err.Error())
		return
	}
	if err := global.DB.Model(u).Update("totp_secret", encryptedSecret).Error; err != nil {
		response.Fail(c, 101, err.Error())
		return
	}
	uri := utils.BuildOtpAuthURI("RustDesk API", u.Username, secret)
	response.Success(c, gin.H{
		"secret":      secret,
		"otpauth_uri": uri,
	})
}

// TotpEnable verifies a TOTP code and activates 2FA for the current user.
func (ct *User) TotpEnable(c *gin.Context) {
	var f totpCodeForm
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	u := service.AllService.CurUser(c)
	if u.TotpEnabled {
		response.Fail(c, 101, "2FA is already enabled")
		return
	}
	if u.TotpSecret == "" {
		response.Fail(c, 101, "Run 2FA setup first")
		return
	}
	secret, err := utils.DecryptTotpSecret(u.TotpSecret, global.Config.Jwt.Key)
	if err != nil {
		response.Fail(c, 101, "Failed to read 2FA secret")
		return
	}
	step, ok := utils.VerifyTotpCodeStep(secret, f.Code, -1)
	if !ok {
		response.Fail(c, 101, "Invalid 2FA code")
		return
	}
	plainCodes, hashedJSON, err := utils.GenerateRecoveryCodes(8)
	if err != nil {
		response.Fail(c, 101, err.Error())
		return
	}
	if err := global.DB.Model(u).Updates(map[string]any{
		"totp_enabled":        true,
		"totp_last_step":      step,
		"totp_recovery_codes": hashedJSON,
	}).Error; err != nil {
		response.Fail(c, 101, err.Error())
		return
	}
	response.Success(c, gin.H{
		"recovery_codes": plainCodes,
	})
}

// TotpDisable verifies the current TOTP code (or a recovery code) and disables 2FA.
func (ct *User) TotpDisable(c *gin.Context) {
	var f totpCodeForm
	if err := c.ShouldBindJSON(&f); err != nil {
		response.Fail(c, 101, response.TranslateMsg(c, "ParamsError")+err.Error())
		return
	}
	u := service.AllService.CurUser(c)
	if !u.TotpEnabled {
		response.Fail(c, 101, "2FA is not enabled")
		return
	}
	secret, err := utils.DecryptTotpSecret(u.TotpSecret, global.Config.Jwt.Key)
	if err != nil {
		response.Fail(c, 101, "Failed to read 2FA secret")
		return
	}
	_, totpOK := utils.VerifyTotpCodeStep(secret, f.Code, u.TotpLastStep)
	_, recoveryOK := utils.VerifyAndConsumeRecoveryCode(u.TotpRecoveryCodes, f.Code)
	if !totpOK && !recoveryOK {
		response.Fail(c, 101, "Invalid 2FA code")
		return
	}
	if err := global.DB.Model(u).Updates(map[string]any{
		"totp_enabled":        false,
		"totp_secret":         "",
		"totp_last_step":      0,
		"totp_recovery_codes": "",
	}).Error; err != nil {
		response.Fail(c, 101, err.Error())
		return
	}
	response.Success(c, nil)
}
