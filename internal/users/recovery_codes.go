package users

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"strings"
	"unicode"
)

// One-time recovery codes for when the phone with the authenticator is lost.
// Only SHA-256 hashes are stored; each code is 50 random bits, so a fast
// hash is enough.

const codeCount = 10

func hashCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

func normalizeCode(code string) string {
	var b strings.Builder
	for _, c := range strings.ToLower(code) {
		if unicode.IsLetter(c) || unicode.IsDigit(c) {
			b.WriteRune(c)
		}
	}
	return b.String()
}

// NewCodes returns the codes to show once and the hashes to store.
func NewCodes() ([]string, []string) {
	var codes, hashes []string
	for i := 0; i < codeCount; i++ {
		b := make([]byte, 10)
		_, _ = rand.Read(b)
		raw := strings.ToLower(base32.StdEncoding.EncodeToString(b))[:10]
		code := raw[:5] + "-" + raw[5:]
		codes = append(codes, code)
		hashes = append(hashes, hashCode(normalizeCode(code)))
	}
	return codes, hashes
}

// looksLikeRecoveryCode: ten letters and digits, not all digits.
func looksLikeRecoveryCode(code string) bool {
	n := normalizeCode(code)
	if len(n) != 10 {
		return false
	}
	for _, c := range n {
		if c < '0' || c > '9' {
			return true
		}
	}
	return false
}

// matchCode is the stored hash the code matches, or "". Every hash is
// compared, so timing does not reveal which one matched.
func matchCode(hashes []string, code string) string {
	h := hashCode(normalizeCode(code))
	found := ""
	for _, s := range hashes {
		if hmac.Equal([]byte(s), []byte(h)) {
			found = s
		}
	}
	return found
}
