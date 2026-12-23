package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

// PRSS_BIND can name one address. The health check has to ask that one.
func TestHealthcheckAsksTheAddressTheUIListensOn(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.2:0")
	if err != nil {
		t.Skip("no second loopback address here")
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	srv.Listener.Close()
	srv.Listener = l
	srv.Start()
	defer srv.Close()
	t.Setenv("PRSS_BIND", l.Addr().String())
	if err := healthcheck(); err != nil {
		t.Fatal(err)
	}
	any, _ := net.Listen("tcp", ":0")
	srv2 := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	srv2.Listener.Close()
	srv2.Listener = any
	srv2.Start()
	defer srv2.Close()
	_, port, _ := net.SplitHostPort(any.Addr().String())
	for _, bind := range []string{":" + port, "0.0.0.0:" + port, "[::]:" + port} {
		t.Setenv("PRSS_BIND", bind)
		if err := healthcheck(); err != nil {
			t.Fatalf("%s: %v", bind, err)
		}
	}
}
