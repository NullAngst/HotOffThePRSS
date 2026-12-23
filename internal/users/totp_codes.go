package users

import (
	"crypto/hmac"
	"crypto/rand"
	"encoding/base32"
	"net/url"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/hotp"

	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
)

// Time-based one-time codes (RFC 6238): 6 digits, 30 seconds, SHA-1, which
// is what Google Authenticator, Aegis and every other app expect. The otp
// library does the maths; this file adds single use: the time step of every
// accepted code is stored per account, and a code from that step or an
// earlier one is refused, even within its 30 seconds.

// Issuer is the name authenticator apps show.
const Issuer = "Hot Off The PRSS"

const (
	stepSeconds = 30
	driftSteps  = 1 // accept the code before and after, for clock drift
)

// NewSecret is a random base32 secret, 160 bits like pyotp's.
func NewSecret() string {
	b := make([]byte, 20)
	_, _ = rand.Read(b)
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
}

// ProvisioningURI is the otpauth:// address shown as a QR code.
func ProvisioningURI(username, secret string) string {
	v := url.Values{}
	v.Set("secret", secret)
	v.Set("issuer", Issuer)
	// Encode writes a space as "+", which some apps show as it is.
	query := strings.ReplaceAll(v.Encode(), "+", "%20")
	return "otpauth://totp/" + url.PathEscape(Issuer) + ":" + url.PathEscape(username) + "?" + query
}

// Key is the otp key for the QR code image.
func Key(uri string) (*otp.Key, error) { return otp.NewKeyFromURL(uri) }

func digitsOnly(s string) string {
	var b strings.Builder
	for _, c := range s {
		if c >= '0' && c <= '9' {
			b.WriteRune(c)
		}
	}
	return b.String()
}

// matchingStep is the time step a code belongs to, or -1.
func matchingStep(secret, code string, now time.Time) int64 {
	code = digitsOnly(code)
	if len(code) != 6 {
		return -1
	}
	current := now.Unix() / stepSeconds
	found := int64(-1)
	opts := hotp.ValidateOpts{Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1}
	for step := current - driftSteps; step <= current+driftSteps; step++ {
		want, err := hotp.GenerateCodeCustom(secret, uint64(step), opts)
		// Every candidate is compared, so timing does not reveal which matched.
		if err == nil && hmac.Equal([]byte(want), []byte(code)) {
			found = step
		}
	}
	return found
}

// AcceptCode is true if the code is valid and unused, and records it as
// used. Callers hold a transaction, so two requests with one code can not
// both pass.
func AcceptCode(q storage.Querier, userID, secret, code string) (bool, error) {
	step := matchingStep(secret, code, time.Now())
	if step < 0 {
		return false, nil
	}
	if last, ok := state.LastUsedStep(q, userID); ok && step <= last {
		return false, nil
	}
	return true, state.RecordUsedStep(q, userID, step)
}
