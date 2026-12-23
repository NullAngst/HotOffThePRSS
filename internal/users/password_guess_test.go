package users_test

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/NullAngst/HotOffThePRSS/internal/migrate"
	"github.com/NullAngst/HotOffThePRSS/internal/state"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
)

func owner(t *testing.T) *users.User {
	t.Helper()
	storage.CloseDB()
	storage.SetDataDir(t.TempDir())
	t.Cleanup(storage.CloseDB)
	if _, err := migrate.Initialize(); err != nil {
		t.Fatal(err)
	}
	if _, err := users.CreateOwner("owner", "owner-pass"); err != nil {
		t.Fatal(err)
	}
	list, _ := users.Load(true)
	return list[0]
}

// Whoever holds a stolen session must not be able to guess the password at
// full speed through any form that asks for it.
func TestEveryPasswordPromptIsThrottled(t *testing.T) {
	forms := map[string]func(id string) error{
		"turn 2FA on": func(id string) error {
			_, _, err := users.EnableTwoFactor(id, users.NewSecret(), "guess", "000000", "1.2.3.4")
			return err
		},
		"turn 2FA off": func(id string) error { _, err := users.DisableTwoFactor(id, "guess", "000000", "1.2.3.4"); return err },
		"new recovery codes": func(id string) error {
			_, err := users.RegenerateRecoveryCodes(id, "guess", "000000", "1.2.3.4")
			return err
		},
	}
	for name, try := range forms {
		me := owner(t)
		var err error
		for i := 0; i <= state.FreeAttempts; i++ {
			err = try(me.ID)
		}
		if err == nil || !strings.Contains(err.Error(), "Too many wrong passwords") {
			t.Errorf("%s: attempt %d was answered with %v", name, state.FreeAttempts+1, err)
		}
	}
}

// Attempts sent at the same moment must not all pass the throttle check
// before the first of them is counted. Each one also costs 32 MB of memory.
func TestParallelSignInsDoNotSlipPastTheThrottle(t *testing.T) {
	owner(t)
	list, _ := users.Load(true)
	var wg sync.WaitGroup
	var mu sync.Mutex
	checked := 0
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := users.SignIn(list, "owner", "guess", "1.2.3.4")
			var th *users.Throttled
			if !errors.As(err, &th) {
				mu.Lock()
				checked++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if checked > state.FreeAttempts+users.MaxParallelSignIns {
		t.Fatalf("%d of 40 guesses had their password checked", checked)
	}
}

// Valid JSON that holds no usable account is a damaged file, not a fresh
// install. Treating it as fresh opens first-time setup to anyone.
func TestUserFileWithoutAUsableAccountIsDamaged(t *testing.T) {
	owner(t)
	for _, content := range []string{`[{"username": "owner", "role": "owner"}]`, `{"users": []}`, `null`, `"x"`} {
		_ = os.WriteFile(storage.UserFile, []byte(content), 0o600)
		if list, err := users.Load(true); err == nil {
			t.Errorf("%s was read as %d accounts", content, len(list))
		}
	}
	for _, content := range []string{``, `[]`} {
		_ = os.WriteFile(storage.UserFile, []byte(content), 0o600)
		if _, err := users.Load(true); err != nil {
			t.Errorf("%q: %v", content, err)
		}
	}
}

// A plus sign in the address shows up literally in some authenticator apps:
// "Hot+Off+The+PRSS".
func TestAuthenticatorAddressEncodesSpaces(t *testing.T) {
	uri := users.ProvisioningURI("some one", users.NewSecret())
	u, err := url.Parse(uri)
	if err != nil || strings.Contains(uri, "+") || u.Query().Get("issuer") != users.Issuer {
		t.Fatal(uri, err)
	}
}

// A recovery code that could not be crossed off must not sign anyone in.
func TestRecoveryCodeNeedsToBeCrossedOff(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can write to a read-only folder")
	}
	me := owner(t)
	codes, hashes := users.NewCodes()
	if err := users.Edit(func(list *[]*users.User) error {
		(*list)[0].TOTPSecret, (*list)[0].RecoveryCodes = users.NewSecret(), hashes
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	_ = os.Chmod(storage.DataDir, 0o500)
	defer os.Chmod(storage.DataDir, 0o700)
	if kind, _, err := users.CheckSecondFactor(me.ID, codes[0], "1.2.3.4"); err == nil {
		t.Fatalf("signed in with a %s code that is still valid", kind)
	}
}

// Six digits are few enough that a burst of guesses matters.
func TestParallelCodeGuessesDoNotSlipPastTheThrottle(t *testing.T) {
	me := owner(t)
	if err := users.Edit(func(list *[]*users.User) error {
		(*list)[0].TOTPSecret = users.NewSecret()
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var checked atomic.Int32
	for i := 0; i < 60; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, _, err := users.CheckSecondFactor(me.ID, fmt.Sprintf("%06d", i), "1.2.3.4")
			if err != nil && strings.Contains(err.Error(), "wrong or was already used") {
				checked.Add(1)
			}
		}(i)
	}
	wg.Wait()
	if n := checked.Load(); n > 10 {
		t.Fatalf("%d of 60 guesses were checked", n)
	}
}
