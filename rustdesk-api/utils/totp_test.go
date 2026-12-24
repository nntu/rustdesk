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

	enc, err := EncryptTotpSecret(secret, "test-master-key")
	if err != nil {
		t.Fatalf("EncryptTotpSecret failed: %v", err)
	}
	if !strings.HasPrefix(enc, totpEncPrefix) {
		t.Fatalf("expected encrypted prefix, got %s", enc)
	}
	dec, err := DecryptTotpSecret(enc, "test-master-key")
	if err != nil || dec != secret {
		t.Fatalf("DecryptTotpSecret mismatch: dec=%q err=%v", dec, err)
	}
	if _, err := DecryptTotpSecret(enc, "wrong-key"); err == nil {
		t.Fatal("expected decryption with wrong key to fail")
	}
	// Legacy plaintext fallback
	if legacy, err := DecryptTotpSecret(secret, "test-master-key"); err != nil || legacy != secret {
		t.Fatalf("expected legacy plaintext fallback, got %q err=%v", legacy, err)
	}

	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		t.Fatalf("decode secret failed: %v", err)
	}
	code := computeTotp(key, time.Now().Unix()/30)
	step, ok := VerifyTotpCodeStep(secret, code, -1)
	if !ok || step <= 0 {
		t.Fatalf("expected valid TOTP code %s to verify", code)
	}
	// Replay check: same step must be rejected
	if _, ok := VerifyTotpCodeStep(secret, code, step); ok {
		t.Fatal("expected replay of same TOTP step to be rejected")
	}
	if VerifyTotpCode(secret, "000000") && code != "000000" {
		t.Fatal("expected invalid TOTP code to fail")
	}
	if VerifyTotpCode("invalid!secret", code) {
		t.Fatal("expected invalid secret to fail")
	}
}

func TestRecoveryCodes(t *testing.T) {
	plain, hashedJSON, err := GenerateRecoveryCodes(8)
	if err != nil {
		t.Fatalf("GenerateRecoveryCodes failed: %v", err)
	}
	if len(plain) != 8 {
		t.Fatalf("expected 8 codes, got %d", len(plain))
	}

	updated, ok := VerifyAndConsumeRecoveryCode(hashedJSON, strings.ToLower(plain[2]))
	if !ok {
		t.Fatal("expected recovery code to verify")
	}
	// Consumed code must not work twice
	if _, ok := VerifyAndConsumeRecoveryCode(updated, plain[2]); ok {
		t.Fatal("expected consumed recovery code to be rejected")
	}
	// Another code still works
	if _, ok := VerifyAndConsumeRecoveryCode(updated, plain[0]); !ok {
		t.Fatal("expected unused recovery code to still verify")
	}
}
