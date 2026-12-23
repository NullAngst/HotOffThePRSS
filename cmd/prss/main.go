// Command prss runs Hot Off The PRSS: the web dashboard and the scheduler in
// one process, sharing one data folder.
//
//	prss                     start the web UI and the scheduler
//	prss check               check and prepare the data folder, then exit
//	prss reset-2fa USERNAME  turn off two-factor sign-in for one account
//	prss healthcheck         exit 0 while the web UI and scheduler both work
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/NullAngst/HotOffThePRSS/internal/container"
	"github.com/NullAngst/HotOffThePRSS/internal/migrate"
	"github.com/NullAngst/HotOffThePRSS/internal/scheduler"
	"github.com/NullAngst/HotOffThePRSS/internal/storage"
	"github.com/NullAngst/HotOffThePRSS/internal/users"
	"github.com/NullAngst/HotOffThePRSS/internal/web"
)

func main() {
	log.SetFlags(0)
	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	var err error
	switch cmd {
	case "serve":
		err = serve()
	case "check":
		if _, err = migrate.Initialize(); err == nil {
			log.Printf("%s is ready to use.", storage.DataDir)
		}
	case "reset-2fa":
		err = resetTwoFactor(os.Args[2:])
	case "healthcheck":
		err = healthcheck()
	default:
		err = fmt.Errorf("unknown command %q; use serve, check, reset-2fa USERNAME or healthcheck", cmd)
	}
	if err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func envInt(name string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(name)); err == nil && n > 0 {
		return n
	}
	return def
}

// bindAddresses is PRSS_BIND, space or comma separated. The default listens
// on port 5000 on every IPv6 and IPv4 address (IPv4 only without IPv6).
func bindAddresses() []string {
	v := strings.Fields(strings.ReplaceAll(os.Getenv("PRSS_BIND"), ",", " "))
	if len(v) == 0 {
		return []string{":5000"}
	}
	return v
}

func listen(addrs []string) ([]net.Listener, error) {
	var out []net.Listener
	dual := map[string]bool{} // ports already covered by a dual-stack listener
	for _, a := range addrs {
		host, port, err := net.SplitHostPort(a)
		if err != nil {
			return nil, fmt.Errorf("PRSS_BIND: %q is not host:port", a)
		}
		l, err := net.Listen("tcp", a)
		if err != nil {
			// "[::]:5000 0.0.0.0:5000" from the Python versions: [::] already
			// takes IPv4 too, so the second one finds the port in use.
			if dual[port] && host == "0.0.0.0" {
				continue
			}
			return nil, err
		}
		if host == "" || host == "::" {
			dual[port] = true
		}
		out = append(out, l)
	}
	return out, nil
}

func serve() error {
	if err := container.DropRoot(storage.DataDir); err != nil {
		return err
	}
	if _, err := migrate.Initialize(); err != nil {
		return err
	}
	srv, err := web.New()
	if err != nil {
		return err
	}
	listeners, err := listen(bindAddresses())
	if err != nil {
		return err
	}
	sched := scheduler.New()
	go sched.Run()

	httpSrv := &http.Server{
		Handler:           srv,
		ReadHeaderTimeout: 15 * time.Second,
		ReadTimeout:       2 * time.Minute,
		WriteTimeout:      2 * time.Minute,
		// Keep idle connections open longer than a reverse proxy's upstream
		// keepalive (nginx: 60), so a proxy never reuses a closed one.
		IdleTimeout: time.Duration(envInt("PRSS_KEEPALIVE", 75)) * time.Second,
		ErrorLog:    log.New(os.Stderr, "[web] ", 0),
	}
	errs := make(chan error, len(listeners))
	for _, l := range listeners {
		log.Printf("[web] listening on %s", l.Addr())
		go func(l net.Listener) { errs <- httpSrv.Serve(l) }(l)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	var runErr error
	select {
	case sig := <-stop:
		log.Printf("Received %s; finishing current checks.", sig)
	case err := <-errs:
		if !errors.Is(err, http.ErrServerClosed) {
			runErr = err
		}
	case <-sched.Done():
		runErr = errors.New("the scheduler stopped unexpectedly")
	}
	sched.Stop()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
	select {
	case <-sched.Done():
	case <-ctx.Done():
		log.Print("Gave up waiting for the scheduler to finish.")
	}
	storage.CloseDB()
	return runErr
}

// resetTwoFactor is for an Owner who lost both the phone and the recovery
// codes. Anyone who can run it already controls the server, so it adds no
// way in. user.json keeps its owner, so running this as root inside the
// container does not lock the app out of its own file.
func resetTwoFactor(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: prss reset-2fa USERNAME")
	}
	if _, err := migrate.Initialize(); err != nil {
		return err
	}
	list, err := users.Load(true)
	if err != nil {
		return err
	}
	var target *users.User
	for _, u := range list {
		if u.Username == args[0] {
			target = u
		}
	}
	if target == nil {
		return fmt.Errorf("no account named %q", args[0])
	}
	info, statErr := os.Stat(storage.UserFile)
	had, err := users.RemoveTwoFactor(target.ID)
	if err != nil {
		return err
	}
	if statErr == nil {
		if st, ok := info.Sys().(*syscall.Stat_t); ok {
			_ = os.Chown(storage.UserFile, int(st.Uid), int(st.Gid))
		}
	}
	state := "already off"
	if had {
		state = "on"
	}
	fmt.Printf("Two-factor sign-in removed for %s; it was %s. The account was signed out everywhere.\n", target.Username, state)
	return nil
}

// healthcheck asks the running instance's /healthz, for Docker's HEALTHCHECK.
// It asks the first address in PRSS_BIND; "every address" includes this one.
func healthcheck() error {
	host, port, err := net.SplitHostPort(bindAddresses()[0])
	if err != nil {
		host, port = "", "5000"
	}
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
	}
	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Get("http://" + net.JoinHostPort(host, port) + "/healthz")
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("unhealthy: %s", resp.Status)
	}
	return nil
}
