package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const totpStep = 30 * time.Second

var base32NoPad = base32.StdEncoding.WithPadding(base32.NoPadding)

// GenerateTOTPSecret returns a new base32-encoded secret (no padding).
func GenerateTOTPSecret() (string, error) {
	bytes := make([]byte, 20)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("generate totp secret: %w", err)
	}
	return base32NoPad.EncodeToString(bytes), nil
}

func totpCounter(at time.Time) uint64 {
	return uint64(at.Unix() / int64(totpStep/time.Second))
}

// TOTPCode computes the six-digit code for a secret at a time.
func TOTPCode(secret string, at time.Time) (string, error) {
	key, err := base32NoPad.DecodeString(strings.ToUpper(strings.TrimSpace(secret)))
	if err != nil {
		return "", fmt.Errorf("decode totp secret: %w", err)
	}
	counter := totpCounter(at)
	var message [8]byte
	binary.BigEndian.PutUint64(message[:], counter)
	mac := hmac.New(sha1.New, key)
	_, _ = mac.Write(message[:])
	digest := mac.Sum(nil)
	offset := digest[len(digest)-1] & 0x0f
	binary := (uint32(digest[offset])&0x7f)<<24 |
		(uint32(digest[offset+1])&0xff)<<16 |
		(uint32(digest[offset+2])&0xff)<<8 |
		(uint32(digest[offset+3]) & 0xff)
	code := binary % 1_000_000
	return fmt.Sprintf("%06d", code), nil
}

// VerifyTOTP accepts a code within ±1 time step.
func VerifyTOTP(secret, code string, at time.Time) bool {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return false
	}
	for _, offset := range []time.Duration{-totpStep, 0, totpStep} {
		expected, err := TOTPCode(secret, at.Add(offset))
		if err != nil {
			return false
		}
		if hmac.Equal([]byte(expected), []byte(code)) {
			return true
		}
	}
	return false
}

// TOTPProvisioningURI builds the otpauth:// URI for authenticator apps.
func TOTPProvisioningURI(secret, accountName, issuer string) string {
	account := url.PathEscape(issuer + ":" + accountName)
	return "otpauth://totp/" + account + "?secret=" + secret + "&issuer=" + url.QueryEscape(issuer)
}
