package service

import (
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"rustdesk-api/config"
	"rustdesk-api/lib/jwt"
	"rustdesk-api/model"
)

func TestLoginSeparatesClientAndWebAdminExpiry(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.UserToken{}, &model.LoginLog{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	DB = db
	Config = &config.Config{
		App: config.App{
			TokenExpire:    0,
			WebTokenExpire: 24 * time.Hour,
		},
	}
	Jwt = jwt.NewJwt("test-secret-key", 87600*time.Hour)
	AllService = &Service{}

	u := &model.User{Username: "alice"}
	db.Create(u)

	us := &UserService{}

	// 1. Client app login: non-expiring DB token
	clientUT := us.Login(u, &model.LoginLog{
		UserId: u.Id,
		Client: model.LoginLogClientApp,
	})
	if clientUT.ExpiredAt != 0 {
		t.Fatalf("expected client token ExpiredAt == 0, got %d", clientUT.ExpiredAt)
	}
	if _, err := Jwt.ParseToken(clientUT.Token); err != nil {
		t.Fatalf("expected valid client JWT: %v", err)
	}

	// Verify DB stores sha256 hash, not the raw token
	var stored model.UserToken
	if err := db.First(&stored, clientUT.Id).Error; err != nil {
		t.Fatalf("load stored token: %v", err)
	}
	if stored.Token == clientUT.Token || stored.Token != HashToken(clientUT.Token) {
		t.Fatalf("expected DB to store sha256 hash, got %q", stored.Token)
	}
	if gotUser, _ := us.InfoByAccessToken(clientUT.Token); gotUser.Id != u.Id {
		t.Fatalf("expected hashed token lookup to succeed, got user %d", gotUser.Id)
	}

	// Legacy plaintext token in DB should still authenticate
	legacyRaw := "legacy-plaintext-token"
	db.Create(&model.UserToken{UserId: u.Id, Token: legacyRaw, ExpiredAt: 0})
	if gotUser, _ := us.InfoByAccessToken(legacyRaw); gotUser.Id != u.Id {
		t.Fatalf("expected legacy plaintext token lookup to succeed, got user %d", gotUser.Id)
	}

	// 2. Web admin login: short-lived (~24h) DB token & JWT
	webUT := us.Login(u, &model.LoginLog{
		UserId: u.Id,
		Client: model.LoginLogClientWebAdmin,
	})
	now := time.Now().Unix()
	if webUT.ExpiredAt <= now+23*3600 || webUT.ExpiredAt > now+25*3600 {
		t.Fatalf("expected web admin ExpiredAt around +24h, got %d (now=%d)", webUT.ExpiredAt, now)
	}
	if gotUser, _ := us.InfoByAccessToken(webUT.Token); gotUser.Id != u.Id {
		t.Fatalf("expected valid web admin token lookup, got user %d", gotUser.Id)
	}

	// Expired web admin token must be rejected
	db.Model(webUT).Update("expired_at", now-10)
	if gotUser, _ := us.InfoByAccessToken(webUT.Token); gotUser.Id != 0 {
		t.Fatalf("expected expired web admin token to be rejected, got user %d", gotUser.Id)
	}
}
