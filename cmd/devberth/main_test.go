package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func addrOf(srv *httptest.Server) string { return strings.TrimPrefix(srv.URL, "http://") }

func TestProbeWaitsForAScreenBusyScanning(t *testing.T) {
	// A screen answers /api/state only after its scan, which can take seconds
	// (at start, or after a settings change). That must not read as "not running".
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(1500 * time.Millisecond)
		_, _ = w.Write([]byte(`{"version":"v9.9.9","bind":"127.0.0.1","listen":"127.0.0.1:5190"}`))
	}))
	defer srv.Close()
	running, info := probe(addrOf(srv), "tok")
	if running != screenDevberth || info.Version != "v9.9.9" || info.Listen != "127.0.0.1:5190" {
		t.Fatalf("got %v %+v", running, info)
	}
}

func TestProbeNothingListening(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	start := time.Now()
	if running, _ := probe(addr, "tok"); running != screenNone {
		t.Fatalf("got %v", running)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("a closed port should be reported quickly")
	}
}

func TestProbeAnotherProgram(t *testing.T) {
	for name, h := range map[string]http.HandlerFunc{
		"404":      func(w http.ResponseWriter, _ *http.Request) { http.NotFound(w, nil) },
		"not json": func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>hello</html>")) },
		"other 401": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"login first"}`))
		},
	} {
		srv := httptest.NewServer(h)
		if running, _ := probe(addrOf(srv), "tok"); running != screenOther {
			t.Errorf("%s: got %v, want another program", name, running)
		}
		srv.Close()
	}
}

func TestProbeDevberthWithoutOurToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"token required"}`))
	}))
	defer srv.Close()
	if running, _ := probe(addrOf(srv), "wrong"); running != screenDevberth {
		t.Fatalf("got %v", running)
	}
}
