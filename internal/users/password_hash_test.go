package users_test

import (
	"strings"
	"testing"

	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

// Hashes made by Werkzeug in the Python versions. Every one must keep
// working, and hashes made here are checked by Werkzeug too (the Python
// release signs in with them after a rollback).
var werkzeugHashes = map[string]string{
	"pbkdf2:sha256:600000$PTDgXXm6pKwIXEOW$38631d1316aa0cc961e450f0f6a094616b5d2e3a8110012d6cac1540a5cf88fd": "legacy-pw",
	"pbkdf2:sha1:1000$LF6cZB2LLQoOREBf$3ef56611cd5169ca99f44691c9bd8c1c57c7a0f7":                             "legacy-pw",
}

func TestWerkzeugHashesStillWork(t *testing.T) {
	for hash, pw := range werkzeugHashes {
		if !users.CheckPassword(hash, pw) {
			t.Errorf("%s: right password refused", hash[:20])
		}
		if users.CheckPassword(hash, pw+"x") {
			t.Errorf("%s: wrong password accepted", hash[:20])
		}
	}
}

func TestNewHashesUseWerkzeugScrypt(t *testing.T) {
	h := users.HashPassword("go-made-password")
	if !strings.HasPrefix(h, "scrypt:32768:8:1$") || len(strings.Split(h, "$")[1]) != 16 {
		t.Fatalf("unexpected format %s", h)
	}
	if !users.CheckPassword(h, "go-made-password") || users.CheckPassword(h, "other") {
		t.Fatal("round trip failed")
	}
	// Made by HashPassword and confirmed with Werkzeug's check_password_hash.
	const checked = "scrypt:32768:8:1$ZnXOhFZDTAtIvsj0$087d2c1c35b6590eff9bb08e3628791962075fbfad045866e638666a4d8871a59202555724e3693640d873f0bdb76ae776a79d2c17a306a50dd77732146ef474"
	if !users.CheckPassword(checked, "go-made-password") {
		t.Fatal("a hash Werkzeug accepts was refused")
	}
}

func TestMalformedHashesAreRefused(t *testing.T) {
	for _, h := range []string{"", "plain", "md5$x$y", "scrypt:1:2$salt$00", "pbkdf2:nope:5$s$00", "pbkdf2:sha256:x$s$00"} {
		if users.CheckPassword(h, "anything") {
			t.Errorf("%q accepted", h)
		}
	}
}
