package model

type User struct {
	IdModel
	Username string `json:"username" gorm:"default:'';not null;uniqueIndex"`
	Email    string `json:"email" gorm:"default:'';not null;index"`
	// Email	string     	`json:"email" `
	Password string     `json:"-" gorm:"default:'';not null;"`
	Nickname string     `json:"nickname" gorm:"default:'';not null;"`
	Avatar   string     `json:"avatar" gorm:"default:'';not null;"`
	GroupId  uint       `json:"group_id" gorm:"default:0;not null;index"`
	IsAdmin     *bool      `json:"is_admin" gorm:"default:0;not null;"`
	Status      StatusCode `json:"status" gorm:"default:1;not null;"`
	Remark      string     `json:"remark" gorm:"default:'';not null;"`
	TotpSecret        string     `json:"-" gorm:"default:'';not null;"`
	TotpEnabled       bool       `json:"totp_enabled" gorm:"default:false;not null;"`
	TotpLastStep      int64      `json:"-" gorm:"default:0;not null;"`
	TotpRecoveryCodes string     `json:"-" gorm:"default:'';not null;"`
	TimeModel
}

// The BeforeSave hook is used to ensure that the email field has a reasonable default value
//func (u *User) BeforeSave(tx *gorm.DB) (err error) {
//	// If email is empty, set it to the default value
//	if u.Email == "" {
//		u.Email = fmt.Sprintf("%s@example.com", u.Username)
//	}
//	return nil
//}

type UserList struct {
	Users []*User `json:"list,omitempty"`
	Pagination
}

var UserRouteNames = []string{
	"Dashboard", "MyTagList", "MyAddressBookList", "MyInfo", "MyClientConfig", "MyAddressBookCollection", "MyPeer", "MyShareRecordList", "MyLoginLog",
}
var AdminRouteNames = []string{"*"}
