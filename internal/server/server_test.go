package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bbjbc/devberth/internal/engine"
	"github.com/bbjbc/devberth/internal/update"
)

// newTestServer builds a server over empty settings in temporary folders.
func newTestServer(t *testing.T, host string) *Server {
	t.Helper()
	cfg := t.TempDir()
	t.Setenv("DEVBERTH_CONFIG_DIR", cfg)
	t.Setenv("DEVBERTH_STATE_DIR", t.TempDir())
	if host != "" {
		if err := os.WriteFile(filepath.Join(cfg, "config.json"), []byte(`{"host": "`+host+`"}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	eng, err := engine.New()
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(eng, "test")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func shutdownRequest(origin, token string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:5190/api/shutdown", strings.NewReader("{}"))
	r.Header.Set("Content-Type", "application/json")
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	return r
}

func TestShutdownCallsQuitAfterAnswering(t *testing.T) {
	s := newTestServer(t, "")
	called := make(chan struct{})
	s.OnQuit(func() { close(called) })

	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, shutdownRequest("", ""))
	if w.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", w.Code, w.Body)
	}
	select {
	case <-called:
	case <-time.After(2 * time.Second):
		t.Fatal("quit was not called")
	}
}

func TestShutdownWithoutQuitIsRefused(t *testing.T) {
	s := newTestServer(t, "")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, shutdownRequest("", ""))
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("status %d, want 501", w.Code)
	}
}

func TestShutdownFromAnotherSiteIsRefused(t *testing.T) {
	s := newTestServer(t, "")
	s.OnQuit(func() { t.Error("quit called for a cross-origin request") })
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, shutdownRequest("http://evil.example", ""))
	if w.Code != http.StatusForbidden {
		t.Fatalf("status %d, want 403", w.Code)
	}
}

func TestShutdownBeyondLoopbackNeedsToken(t *testing.T) {
	s := newTestServer(t, "0.0.0.0")
	s.OnQuit(func() {})

	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, shutdownRequest("", ""))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("without token: status %d, want 401", w.Code)
	}
	w = httptest.NewRecorder()
	s.Handler().ServeHTTP(w, shutdownRequest("", s.Token()))
	if w.Code != http.StatusOK {
		t.Fatalf("with token: status %d, body %s", w.Code, w.Body)
	}
}

// The screen reads these lists without null checks; a null in any of them blanked the page.
// On a first run there are no folders, apps or servers yet.
func TestStateListsAreNeverNull(t *testing.T) {
	s := newTestServer(t, "")
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:5190/api/state", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	var v map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"apps", "units", "ports", "roots"} {
		if _, ok := v[k].([]any); !ok {
			t.Errorf("%s is %v, want a list", k, v[k])
		}
	}
}

func getUpdate(t *testing.T, s *Server) updateView {
	t.Helper()
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://127.0.0.1:5190/api/update", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	var v updateView
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestUpdateNoticeAsksGitHubOnceAndCompares(t *testing.T) {
	s := newTestServer(t, "")
	s.version = "v0.1.7"
	calls := 0
	s.latest = func() (*update.Release, error) {
		calls++
		return &update.Release{Tag: "v0.1.8", URL: "https://example.invalid/v0.1.8"}, nil
	}
	v := getUpdate(t, s)
	if !v.Newer || v.Latest != "v0.1.8" || v.Current != "v0.1.7" || v.URL == "" {
		t.Fatalf("got %+v", v)
	}
	getUpdate(t, s)
	if calls != 1 {
		t.Fatalf("GitHub asked %d times, want once (the answer is kept)", calls)
	}
}

func TestUpdateNoticeWhenUpToDateOrOffline(t *testing.T) {
	s := newTestServer(t, "")
	s.version = "v0.1.8"
	s.latest = func() (*update.Release, error) { return &update.Release{Tag: "v0.1.8"}, nil }
	if v := getUpdate(t, s); v.Newer {
		t.Fatalf("up to date: got %+v", v)
	}

	s = newTestServer(t, "")
	s.version = "v0.1.7"
	s.latest = func() (*update.Release, error) { return nil, errors.New("offline") }
	if v := getUpdate(t, s); v.Newer || v.Latest != "" {
		t.Fatalf("offline: got %+v", v)
	}
}

func TestUpdateNoticeDoesNotAskForDevBuildsOrWhenOff(t *testing.T) {
	asked := func() (*update.Release, error) {
		t.Error("GitHub must not be asked")
		return nil, errors.New("no")
	}
	s := newTestServer(t, "")
	s.version = "dev"
	s.latest = asked
	if v := getUpdate(t, s); v.Newer {
		t.Fatalf("dev build: %+v", v)
	}

	cfg := t.TempDir()
	t.Setenv("DEVBERTH_CONFIG_DIR", cfg)
	t.Setenv("DEVBERTH_STATE_DIR", t.TempDir())
	if err := os.WriteFile(filepath.Join(cfg, "config.json"), []byte(`{"update_check": false}`), 0o644); err != nil {
		t.Fatal(err)
	}
	eng, err := engine.New()
	if err != nil {
		t.Fatal(err)
	}
	s, err = New(eng, "v0.1.7")
	if err != nil {
		t.Fatal(err)
	}
	s.latest = asked
	if v := getUpdate(t, s); v.Newer {
		t.Fatalf("update_check off: %+v", v)
	}
}
