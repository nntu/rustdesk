package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
)

var totpBase32 = base32.StdEncoding.WithPadding(base32.NoPadding)

const (
	totpEncPrefix       = "enc:v1:"
	recoveryCodeCharset = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
)

// GenerateTotpSecret creates a random 160-bit Base32-encoded TOTP secret.
func GenerateTotpSecret() (string, error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return totpBase32.EncodeToString(buf), nil
}

// BuildOtpAuthURI builds a standard otpauth://totp/ URI for authenticator apps.
func BuildOtpAuthURI(issuer, account, secret string) string {
	label := url.PathEscape(issuer + ":" + account)
	v := url.Values{}
	v.Set("secret", secret)
	v.Set("issuer", issuer)
	v.Set("digits", "6")
	v.Set("period", "30")
	return fmt.Sprintf("otpauth://totp/%s?%s", label, v.Encode())
}

func deriveTotpAESKey(masterKey string) [32]byte {
	return sha256.Sum256([]byte("rustdesk-totp-v1:" + masterKey))
}

// EncryptTotpSecret encrypts a Base32 TOTP secret using AES-256-GCM.
func EncryptTotpSecret(secret, masterKey string) (string, error) {
	if masterKey == "" {
		return "", errors.New("encryption key is empty")
	}
	key := deriveTotpAESKey(masterKey)
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(secret), nil)
	return totpEncPrefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// DecryptTotpSecret decrypts an AES-256-GCM encrypted TOTP secret, falling back
// to legacy plaintext Base32 secrets when the "enc:v1:" prefix is absent.
func DecryptTotpSecret(stored, masterKey string) (string, error) {
	if !strings.HasPrefix(stored, totpEncPrefix) {
		return stored, nil
	}
	if masterKey == "" {
		return "", errors.New("decryption key is empty")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, totpEncPrefix))
	if err != nil {
		return "", err
	}
	key := deriveTotpAESKey(masterKey)
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("ciphertext too short")
	}
	nonce, ciphertext := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// VerifyTotpCode validates a 6-digit RFC 6238 TOTP code against secret with ±1 step skew.
func VerifyTotpCode(secret, code string) bool {
	_, ok := VerifyTotpCodeStep(secret, code, -1)
	return ok
}

// VerifyTotpCodeStep validates a 6-digit TOTP code and rejects any step <= lastStep
// to prevent replay attacks within the ±1 step validity window.
func VerifyTotpCodeStep(secret, code string, lastStep int64) (int64, bool) {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return 0, false
	}
	normalized := strings.ToUpper(strings.TrimRight(strings.TrimSpace(secret), "="))
	key, err := totpBase32.DecodeString(normalized)
	if err != nil || len(key) == 0 {
		return 0, false
	}

	nowStep := time.Now().Unix() / 30
	for offset := int64(-1); offset <= 1; offset++ {
		candidate := nowStep + offset
		if candidate <= lastStep {
			continue
		}
		expected := computeTotp(key, candidate)
		if subtle.ConstantTimeCompare([]byte(expected), []byte(code)) == 1 {
			return candidate, true
		}
	}
	return 0, false
}

func computeTotp(key []byte, counter int64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(counter))
	mac := hmac.New(sha1.New, key)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	binCode := (uint32(sum[offset])&0x7f)<<24 |
		(uint32(sum[offset+1])&0xff)<<16 |
		(uint32(sum[offset+2])&0xff)<<8 |
		(uint32(sum[offset+3]) & 0xff)
	return fmt.Sprintf("%06d", binCode%1000000)
}

func normalizeRecoveryCode(code string) string {
	cleaned := strings.ReplaceAll(strings.TrimSpace(code), "-", "")
	return strings.ToUpper(cleaned)
}

func hashRecoveryCode(code string) string {
	sum := sha256.Sum256([]byte("rustdesk-recovery:" + normalizeRecoveryCode(code)))
	return hex.EncodeToString(sum[:])
}

// GenerateRecoveryCodes creates count single-use recovery codes (XXXX-XXXX) and
// returns both the plaintext codes (for one-time display) and a JSON array of SHA-256 hashes.
func GenerateRecoveryCodes(count int) ([]string, string, error) {
	if count <= 0 {
		count = 8
	}
	plain := make([]string, 0, count)
	hashes := make([]string, 0, count)
	buf := make([]byte, 8)
	for i := 0; i < count; i++ {
		if _, err := rand.Read(buf); err != nil {
			return nil, "", err
		}
		var chars [8]byte
		for j := 0; j < 8; j++ {
			chars[j] = recoveryCodeCharset[int(buf[j])%len(recoveryCodeCharset)]
		}
		code := string(chars[:4]) + "-" + string(chars[4:])
		plain = append(plain, code)
		hashes = append(hashes, hashRecoveryCode(code))
	}
	raw, err := json.Marshal(hashes)
	if err != nil {
		return nil, "", err
	}
	return plain, string(raw), nil
}

// VerifyAndConsumeRecoveryCode checks whether code matches a stored recovery code hash
// and returns the updated JSON hash list with the matched code removed.
func VerifyAndConsumeRecoveryCode(hashedJSON, code string) (string, bool) {
	if hashedJSON == "" || normalizeRecoveryCode(code) == "" {
		return hashedJSON, false
	}
	var hashes []string
	if err := json.Unmarshal([]byte(hashedJSON), &hashes); err != nil {
		return hashedJSON, false
	}
	target := hashRecoveryCode(code)
	matchIdx := -1
	for i, h := range hashes {
		if subtle.ConstantTimeCompare([]byte(h), []byte(target)) == 1 {
			matchIdx = i
		}
	}
	if matchIdx == -1 {
		return hashedJSON, false
	}
	remaining := append(hashes[:matchIdx], hashes[matchIdx+1:]...)
	raw, err := json.Marshal(remaining)
	if err != nil {
		return hashedJSON, false
	}
	return string(raw), true
}
