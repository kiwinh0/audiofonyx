// Package passkeys integrates the maintained WebAuthn library. It does not
// implement attestation or signature verification itself.
package passkeys

import (
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

// New prepares the library for one site: its host name and its origin.
func New(rpID, origin string) (*webauthn.WebAuthn, error) {
	duration := webauthn.TimeoutConfig{Enforce: true, Timeout: 3 * time.Minute, TimeoutUVD: 3 * time.Minute}
	return webauthn.New(&webauthn.Config{
		RPID:                  rpID,
		RPDisplayName:         "Audiofonyx",
		RPOrigins:             []string{origin},
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementRequired,
			UserVerification: protocol.VerificationRequired,
		},
		Timeouts: webauthn.TimeoutsConfig{Registration: duration, Login: duration},
	})
}
