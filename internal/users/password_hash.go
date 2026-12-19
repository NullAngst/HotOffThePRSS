package users

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"hash"
	"math/big"
	"strconv"
	"strings"

	"golang.org/x/crypto/pbkdf2"
	"golang.org/x/crypto/scrypt"
)

// Password hashes in Werkzeug's format, which every Python version wrote:
//
//	scrypt:32768:8:1$<salt>$<hex>
//	pbkdf2:sha256:600000$<salt>$<hex>
//
// New hashes use scrypt with Werkzeug's current parameters, so the Python
// release can still check a password set here.

const (
	saltChars     = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	saltLength    = 16
	defaultMethod = "scrypt"
	// werkzeugPBKDF2Iterations is used for a pbkdf2 hash that names no count.
	werkzeugPBKDF2Iterations = 1_000_000
)

func newSalt() string {
	b := make([]byte, saltLength)
	n := big.NewInt(int64(len(saltChars)))
	for i := range b {
		v, _ := rand.Int(rand.Reader, n)
		b[i] = saltChars[v.Int64()]
	}
	return string(b)
}

func hashFunc(name string) func() hash.Hash {
	switch strings.ToLower(name) {
	case "sha1":
		return sha1.New
	case "sha256", "":
		return sha256.New
	case "sha512":
		return sha512.New
	}
	return nil
}

// hashInternal is Werkzeug's _hash_internal: returns the hex digest and the
// full method string, or ok=false for a method it does not know.
func hashInternal(method, salt, password string) (string, string, bool) {
	name, rest, _ := strings.Cut(method, ":")
	args := []string{}
	if rest != "" {
		args = strings.Split(rest, ":")
	}
	switch name {
	case "scrypt":
		n, r, p := 32768, 8, 1
		if len(args) == 3 {
			var e1, e2, e3 error
			n, e1 = strconv.Atoi(args[0])
			r, e2 = strconv.Atoi(args[1])
			p, e3 = strconv.Atoi(args[2])
			if e1 != nil || e2 != nil || e3 != nil {
				return "", "", false
			}
		} else if len(args) != 0 {
			return "", "", false
		}
		key, err := scrypt.Key([]byte(password), []byte(salt), n, r, p, 64)
		if err != nil {
			return "", "", false
		}
		return hex.EncodeToString(key), "scrypt:" + strconv.Itoa(n) + ":" + strconv.Itoa(r) + ":" + strconv.Itoa(p), true
	case "pbkdf2":
		hname, iter := "sha256", werkzeugPBKDF2Iterations
		switch len(args) {
		case 0:
		case 1:
			hname = args[0]
		case 2:
			hname = args[0]
			var err error
			if iter, err = strconv.Atoi(args[1]); err != nil {
				return "", "", false
			}
		default:
			return "", "", false
		}
		h := hashFunc(hname)
		if h == nil {
			return "", "", false
		}
		key := pbkdf2.Key([]byte(password), []byte(salt), iter, h().Size(), h)
		return hex.EncodeToString(key), "pbkdf2:" + hname + ":" + strconv.Itoa(iter), true
	}
	return "", "", false
}

// HashPassword makes a new hash with the current default method.
func HashPassword(password string) string {
	salt := newSalt()
	h, method, _ := hashInternal(defaultMethod, salt, password)
	return method + "$" + salt + "$" + h
}

// CheckPassword compares in constant time.
func CheckPassword(stored, password string) bool {
	parts := strings.SplitN(stored, "$", 3)
	if len(parts) != 3 {
		return false
	}
	h, _, ok := hashInternal(parts[0], parts[1], password)
	return ok && hmac.Equal([]byte(h), []byte(parts[2]))
}

// isCurrentMethod is true for a hash made with today's default method.
func isCurrentMethod(stored string) bool {
	m, _, _ := strings.Cut(stored, ":")
	return m == defaultMethod
}
