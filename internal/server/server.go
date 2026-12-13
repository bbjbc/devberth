// Package server serves the web screen and its JSON API.
//
// Defaults are conservative because the API runs commands:
//   - it listens on 127.0.0.1 unless told otherwise;
//   - on any other address every API call needs the access token;
//   - on loopback the Host header must be a loopback name (blocks DNS rebinding);
//   - state-changing calls must be JSON POSTs from the same origin (blocks CSRF).
package server

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bbjbc/devberth/internal/config"
	"github.com/bbjbc/devberth/internal/discover"
	"github.com/bbjbc/devberth/internal/engine"
	"github.com/bbjbc/devberth/internal/paths"
	"github.com/bbjbc/devberth/internal/picker"
	"github.com/bbjbc/devberth/internal/procinfo"
	"github.com/bbjbc/devberth/internal/supervisor"
	"github.com/bbjbc/devberth/internal/update"
	"github.com/bbjbc/devberth/web"
)

// Server is the HTTP side of devberth.
type Server struct {
	eng          *engine.Engine
	token        string
	requireToken bool
	version      string
	static       http.Handler
	quit         func() // set by the process serving the screen; nil means quitting is not offered
	listen       string // address the screen listens on, so an update can start it the same way

	// The newest release, asked of GitHub at most every updateEvery (see handleUpdate).
	latest  func() (*update.Release, error)
	updMu   sync.Mutex
	updAt   time.Time
	updLast updateView
}

// New prepares a server. The token is created on first use and stored with 0600 permissions.
func New(eng *engine.Engine, version string) (*Server, error) {
	tok, err := LoadToken()
	if err != nil {
		return nil, err
	}
	gh := &update.Client{UserAgent: "devberth/" + version, HTTP: &http.Client{Timeout: 10 * time.Second}}
	return &Server{
		eng:          eng,
		token:        tok,
		requireToken: !isLoopbackHost(eng.Settings().Host),
		version:      version,
		static:       http.FileServerFS(web.FS()),
		latest:       gh.Latest,
	}, nil
}

// Token returns the access token.
func (s *Server) Token() string { return s.token }

// OnQuit sets what POST /api/shutdown does: stop the process serving the screen.
// Servers started from the screen keep running either way.
func (s *Server) OnQuit(f func()) { s.quit = f }

// SetListen records the address the screen listens on ("0.0.0.0:5190").
func (s *Server) SetListen(addr string) { s.listen = addr }

// RequiresToken reports whether API calls need the token.
func (s *Server) RequiresToken() bool { return s.requireToken }

// TokenPath is where the access token lives.
func TokenPath() string { return filepath.Join(paths.ConfigDir(), "token") }

// LoadToken reads the access token, creating it if needed.
func LoadToken() (string, error) {
	if b, err := os.ReadFile(TokenPath()); err == nil {
		if t := strings.TrimSpace(string(b)); len(t) >= 32 {
			return t, nil
		}
	}
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	t := hex.EncodeToString(buf)
	if err := os.MkdirAll(filepath.Dir(TokenPath()), 0o700); err != nil {
		return "", err
	}
	if err := os.WriteFile(TokenPath(), []byte(t+"\n"), 0o600); err != nil {
		return "", err
	}
	return t, nil
}

// Handler returns the full HTTP handler.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/state", s.handleState)
	mux.HandleFunc("POST /api/rescan", s.handleRescan)
	mux.HandleFunc("POST /api/up", s.handleUp)
	mux.HandleFunc("POST /api/up-group", s.handleUpGroup)
	mux.HandleFunc("POST /api/down", s.handleDown)
	mux.HandleFunc("GET /api/logs", s.handleLogs)
	mux.HandleFunc("POST /api/roots", s.handleRoots)
	mux.HandleFunc("POST /api/roots/pick", s.handlePickRoot)
	mux.HandleFunc("POST /api/shutdown", s.handleShutdown)
	mux.HandleFunc("GET /api/update", s.handleUpdate)
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /assets/", s.handleIndex)
	mux.HandleFunc("GET /favicon.svg", s.handleIndex)
	mux.HandleFunc("GET /brand/", s.handleIndex)
	return s.guard(mux)
}

func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := hostOnly(r.Host)
		if !s.requireToken && !isLoopbackHost(host) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			if s.requireToken && !s.validToken(r) {
				writeErr(w, http.StatusUnauthorized, errors.New("token required"))
				return
			}
			if r.Method != http.MethodGet {
				if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host && o != "https://"+r.Host {
					writeErr(w, http.StatusForbidden, errors.New("cross-origin request refused"))
					return
				}
				if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
					writeErr(w, http.StatusUnsupportedMediaType, errors.New("JSON body required"))
					return
				}
			}
		}
		if r.Method == http.MethodPost {
			log.Printf("%s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) validToken(r *http.Request) bool {
	got, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(strings.TrimSpace(got)), []byte(s.token)) == 1
}

const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'"

// notBuilt is shown when the binary was built without the React screen (no pnpm build).
const notBuilt = `<!doctype html><meta charset="utf-8"><title>devberth</title>
<body style="font:14px system-ui;max-width:560px;margin:64px auto;padding:0 16px;line-height:1.5">
<h2>The web screen was not built</h2>
<p>This devberth binary was built without its screen. The CLI works as usual
(<code>devberth ls</code>, <code>devberth up</code>).</p>
<p>To build the screen: <code>pnpm --dir web install && pnpm --dir web build</code>, then <code>go build ./cmd/devberth</code>.</p>`

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Security-Policy", csp)
	if !web.Built() {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(notBuilt))
		return
	}
	if r.URL.Path == "/" {
		w.Header().Set("Cache-Control", "no-store")
	} else if strings.HasPrefix(r.URL.Path, "/assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable") // file names carry a content hash
	}
	s.static.ServeHTTP(w, r)
}

type appView struct {
	*discover.App
	FreePorts []int `json:"freePorts"`
}

type portView struct {
	procinfo.Listener
	Unit string `json:"unit,omitempty"`
}

type stateView struct {
	Version   string              `json:"version"`
	Me        string              `json:"me"`
	Bind      string              `json:"bind"`
	Listen    string              `json:"listen,omitempty"`
	Apps      []appView           `json:"apps"`
	Units     []*supervisor.Unit  `json:"units"`
	Ports     []portView          `json:"ports"`
	Groups    map[string][]string `json:"groups,omitempty"`
	Roots     []string            `json:"roots"`
	CanPick   bool                `json:"canPick"`
	Errors    []string            `json:"errors,omitempty"`
	ScannedAt time.Time           `json:"scannedAt"`
}

func (s *Server) handleState(w http.ResponseWriter, _ *http.Request) {
	res := s.eng.Scan()
	listeners, err := procinfo.Listeners()
	units, _ := supervisor.List()
	v := stateView{
		Version: s.version, Me: procinfo.Me(), Bind: s.eng.Bind(), Listen: s.listen,
		Units: units, Groups: res.Groups, Roots: res.Roots, Errors: res.Errors, ScannedAt: res.ScannedAt,
		CanPick: s.canPick(),
	}
	if err != nil {
		v.Errors = append(v.Errors, "port list: "+err.Error())
	} else {
		supervisor.CheckPorts(units, listeners)
	}
	for _, a := range res.Apps {
		v.Apps = append(v.Apps, appView{App: a, FreePorts: engine.FreePorts(a, listeners, units)})
	}
	byPort := map[int]string{}
	for _, u := range units {
		if u.Alive {
			byPort[u.Port] = u.ID
		}
	}
	for _, l := range listeners {
		pv := portView{Listener: l}
		if l.Mine {
			pv.Unit = byPort[l.Port]
		}
		v.Ports = append(v.Ports, pv)
	}
	// The screen reads these lists directly; null instead of [] blanks the whole page.
	if v.Apps == nil {
		v.Apps = []appView{}
	}
	if v.Units == nil {
		v.Units = []*supervisor.Unit{}
	}
	if v.Ports == nil {
		v.Ports = []portView{} // the port table could not be read
	}
	if v.Roots == nil {
		v.Roots = []string{} // first run: no folders yet
	}
	writeJSON(w, v)
}

type updateView struct {
	Current string `json:"current"`
	Latest  string `json:"latest,omitempty"`
	Newer   bool   `json:"newer"`
	URL     string `json:"url,omitempty"`
}

const (
	updateEvery = 6 * time.Hour // how long a successful answer from GitHub is kept
	updateRetry = time.Hour     // how long after a failed one to ask again
)

// handleUpdate tells the screen whether a newer release exists. It asks GitHub only for a
// released build with update_check on, and at most every updateEvery; a failure (offline,
// a server without internet access) just means no notice.
func (s *Server) handleUpdate(w http.ResponseWriter, _ *http.Request) {
	v := updateView{Current: s.version}
	if !update.IsRelease(s.version) || !s.eng.Settings().CheckUpdates() {
		writeJSON(w, v)
		return
	}
	s.updMu.Lock()
	if s.updAt.IsZero() || time.Since(s.updAt) > updateEvery {
		if r, err := s.latest(); err != nil {
			log.Printf("update check: %v", err)
			s.updAt = time.Now().Add(updateRetry - updateEvery)
		} else {
			s.updLast = updateView{Latest: r.Tag, URL: r.URL}
			s.updAt = time.Now()
		}
	}
	last := s.updLast
	s.updMu.Unlock()
	v.Latest, v.URL = last.Latest, last.URL
	v.Newer = update.Newer(last.Latest, s.version)
	writeJSON(w, v)
}

// handleShutdown answers first, then stops devberth, so the caller sees the request succeed.
func (s *Server) handleShutdown(w http.ResponseWriter, _ *http.Request) {
	if s.quit == nil {
		writeErr(w, http.StatusNotImplemented, errors.New("this devberth cannot be stopped from here"))
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	go s.quit()
}

func (s *Server) handleRescan(w http.ResponseWriter, _ *http.Request) {
	res := s.eng.Rescan()
	writeJSON(w, map[string]any{"apps": len(res.Apps), "errors": res.Errors})
}

func (s *Server) handleUp(w http.ResponseWriter, r *http.Request) {
	var o engine.UpOptions
	if err := readBody(r, &o); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	o.Host = hostOnly(r.Host)
	u, err := s.eng.Up(o)
	log.Printf("up %s port=%d worktree=%q toggles=%v -> %v", o.App, o.Port, o.Worktree, o.Toggles, errOr(u, err))
	if err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, u)
}

func (s *Server) handleUpGroup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Group    string `json:"group"`
		Worktree string `json:"worktree"`
	}
	if err := readBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	units, err := s.eng.UpGroup(body.Group, body.Worktree, hostOnly(r.Host))
	resp := map[string]any{"units": units}
	if err != nil {
		resp["error"] = err.Error()
	}
	writeJSON(w, resp)
}

func (s *Server) handleDown(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ID string `json:"id"`
	}
	if err := readBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if err := supervisor.Stop(body.ID); err != nil {
		writeErr(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

const maxLogChunk = 1 << 20

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	u, err := supervisor.Get(id)
	if err != nil {
		writeErr(w, http.StatusNotFound, fmt.Errorf("no server %s", id))
		return
	}
	offset, err := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
	if err != nil {
		offset = -1
	}
	text, next, err := ReadLog(u.Log, offset, 64<<10)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]any{"text": text, "offset": next, "status": u.Status})
}

// ReadLog returns new log text from offset. A negative offset means "the last tail bytes".
// If the file shrank (it rolled over), reading starts again from the top.
func ReadLog(path string, offset, tail int64) (string, int64, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", 0, nil
	}
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return "", 0, err
	}
	size := st.Size()
	if offset < 0 {
		offset = max(0, size-tail)
	}
	if offset > size {
		offset = 0
	}
	n := min(size-offset, maxLogChunk)
	buf := make([]byte, n)
	if _, err := f.ReadAt(buf, offset); err != nil && !errors.Is(err, io.EOF) {
		return "", offset, err
	}
	return string(buf), offset + n, nil
}

func (s *Server) handleRoots(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Add    string `json:"add"`
		Remove string `json:"remove"`
	}
	if err := readBody(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	st := s.eng.Settings()
	changed := false
	if body.Add != "" {
		c, err := st.AddRoot(body.Add)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err)
			return
		}
		changed = c
	}
	if body.Remove != "" {
		changed = st.RemoveRoot(body.Remove) || changed
	}
	if changed {
		if err := st.Save(); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		s.eng.Rescan()
	}
	writeJSON(w, map[string]any{"roots": st.Roots})
}

func errOr(u *supervisor.Unit, err error) string {
	if err != nil {
		return "error: " + err.Error()
	}
	return u.ID + " " + u.Status
}

// canPick: the folder dialog opens on the machine running devberth, so only offer it
// when the screen is served to that same machine.
func (s *Server) canPick() bool { return !s.requireToken && picker.Available() }

func (s *Server) handlePickRoot(w http.ResponseWriter, r *http.Request) {
	if !s.canPick() {
		writeErr(w, http.StatusForbidden, errors.New("the folder dialog is only available on this machine"))
		return
	}
	var body struct {
		Title string `json:"title"`
	}
	_ = readBody(r, &body)
	if body.Title == "" {
		body.Title = "devberth"
	}
	dir, err := picker.PickFolder(body.Title)
	switch {
	case errors.Is(err, picker.ErrCancelled):
		writeJSON(w, map[string]any{"cancelled": true, "roots": s.eng.Settings().Roots})
		return
	case errors.Is(err, picker.ErrBusy):
		writeErr(w, http.StatusConflict, err)
		return
	case err != nil:
		writeErr(w, http.StatusInternalServerError, err)
		return
	}
	st := s.eng.Settings()
	changed, err := st.AddRoot(dir)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	if changed {
		if err := st.Save(); err != nil {
			writeErr(w, http.StatusInternalServerError, err)
			return
		}
		s.eng.Rescan()
	}
	writeJSON(w, map[string]any{"added": dir, "roots": st.Roots})
}

func readBody(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("bad JSON: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func hostOnly(hostport string) string {
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		return h
	}
	return strings.Trim(hostport, "[]")
}

func isLoopbackHost(h string) bool {
	if h == "localhost" || strings.HasSuffix(h, ".localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// Addr formats the listen address.
func Addr(st *config.Settings) string {
	return net.JoinHostPort(st.Host, strconv.Itoa(st.Port))
}
