package auth

import (
	"strings"
	"testing"
	"time"
)

func TestTOTPCodeAndVerify(t *testing.T) {
	t.Parallel()
	secret, err := GenerateTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	at := time.Unix(1_700_000_000, 0)
	code, err := TOTPCode(secret, at)
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != 6 {
		t.Fatalf("code length = %d", len(code))
	}
	if !VerifyTOTP(secret, code, at) {
		t.Fatal("valid code rejected")
	}
	if VerifyTOTP(secret, "000000", at) && code != "000000" {
		t.Fatal("wrong code accepted")
	}
}

func TestTOTPProvisioningURI(t *testing.T) {
	t.Parallel()
	uri := TOTPProvisioningURI("SECRET", "admin", "Audiofonyx")
	if !strings.HasPrefix(uri, "otpauth://totp/Audiofonyx:admin?secret=SECRET") {
		t.Fatalf("uri = %q", uri)
	}
}
