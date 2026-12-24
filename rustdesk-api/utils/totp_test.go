package utils

import (
	"encoding/base32"
	"strings"
	"testing"
	"time"
)

func TestTotpLifecycle(t *testing.T) {
	secret, err := GenerateTotpSecret()
	if err != nil {
		t.Fatalf("GenerateTotpSecret failed: %v", err)
	}
	if len(secret) == 0 {
		t.Fatal("expected non-empty secret")
	}

	uri := BuildOtpAuthURI("RustDesk API", "alice", secret)
	if !strings.HasPrefix(uri, "otpauth://totp/RustDesk%20API:alice?") || !strings.Contains(uri, "secret="+secret) {
		t.Fatalf("unexpected otpauth URI: %s", uri)
	}

	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		t.Fatalf("decode secret failed: %v", err)
	}
	code := computeTotp(key, time.Now().Unix()/30)
	if !VerifyTotpCode(secret, code) {
		t.Fatalf("expected valid TOTP code %s to verify", code)
	}
	if VerifyTotpCode(secret, "000000") && code != "000000" {
		t.Fatal("expected invalid TOTP code to fail")
	}
	if VerifyTotpCode("invalid!secret", code) {
		t.Fatal("expected invalid secret to fail")
	}
}
