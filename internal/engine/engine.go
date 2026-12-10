// Package engine ties discovery, settings and the supervisor together.
// The CLI and the web server both go through it.
package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/bbjbc/devberth/internal/config"
	"github.com/bbjbc/devberth/internal/discover"
	"github.com/bbjbc/devberth/internal/procinfo"
	"github.com/bbjbc/devberth/internal/recipes"
	"github.com/bbjbc/devberth/internal/supervisor"
)

// Engine holds the settings, the recipes and the latest scan.
type Engine struct {
	mu       sync.Mutex
	settings *config.Settings
	recipes  *recipes.Set
	scan     *discover.Result
}

// New loads settings and recipes. It does not scan yet.
func New() (*Engine, error) {
	s, err := config.LoadSettings()
	if err != nil {
		return nil, err
	}
	set, err := recipes.Load(config.UserRecipesDir())
	if err != nil {
		return nil, err
	}
	return &Engine{settings: s, recipes: set}, nil
}

// Settings returns the loaded personal settings.
func (e *Engine) Settings() *config.Settings { return e.settings }

// Rescan walks the roots again.
func (e *Engine) Rescan() *discover.Result {
	res := discover.Scan(e.recipes, e.settings)
	e.mu.Lock()
	e.scan = res
	e.mu.Unlock()
	return res
}

// Scan returns the latest scan, scanning first if needed.
func (e *Engine) Scan() *discover.Result {
	e.mu.Lock()
	res := e.scan
	e.mu.Unlock()
	if res == nil {
		return e.Rescan()
	}
	return res
}

// UpOptions says what to start.
type UpOptions struct {
	App      string   `json:"app"`
	Worktree string   `json:"worktree,omitempty"`
	Port     int      `json:"port,omitempty"`
	Toggles  []string `json:"toggles,omitempty"`
	LinkTo   string   `json:"linkTo,omitempty"`   // API app name (informational)
	LinkPort int      `json:"linkPort,omitempty"` // API port the web app should talk to
	Host     string   `json:"-"`                  // host name browsers use, for {host}
}

// Up starts an app on the requested (or next free) port.
func (e *Engine) Up(o UpOptions) (*supervisor.Unit, error) {
	spec, err := e.Plan(o)
	if err != nil {
		return nil, err
	}
	return supervisor.Start(*spec)
}

// Plan builds the spec Up would start, without starting anything.
func (e *Engine) Plan(o UpOptions) (*supervisor.Spec, error) {
	res := e.Scan()
	app := res.Find(o.App)
	if app == nil {
		return nil, fmt.Errorf("no app named %q (try: devberth ls)", o.App)
	}
	wt, err := app.Worktree(o.Worktree)
	if err != nil {
		return nil, err
	}
	if !config.Within(wt.Dir, e.settings.Roots) {
		return nil, fmt.Errorf("%s is outside the scanned folders", wt.Dir)
	}
	listeners, _ := procinfo.Listeners()
	units, _ := supervisor.List()
	port := o.Port
	if port == 0 {
		free := FreePorts(app, listeners, units)
		if len(free) == 0 {
			if app.Ports[0] == 0 {
				return nil, fmt.Errorf("%s has no port range; pass a port", app.Name)
			}
			return nil, fmt.Errorf("no free port in %d-%d for %s", app.Ports[0], app.Ports[1], app.Name)
		}
		port = free[0]
	} else {
		for _, u := range units {
			if u.Port == port && u.Alive {
				return nil, fmt.Errorf("port %d is already used by %s", port, u.ID)
			}
		}
		if !procinfo.PortFree(port, listeners) {
			return nil, fmt.Errorf("port %d is already in use", port)
		}
	}

	host := o.Host
	if host == "" {
		host = e.PublicHost()
	}
	vars := map[string]string{
		"port":             strconv.Itoa(port),
		"bind":             e.Bind(),
		"host":             host,
		"origins:web":      strings.Join(webOrigins(res, host), ","),
		"origins:web:json": jsonList(webOrigins(res, host)),
	}
	env := map[string]string{}
	for k, v := range app.Env {
		env[k] = expand(v, vars)
	}
	for _, t := range o.Toggles {
		te, ok := app.Toggles[t]
		if !ok {
			return nil, fmt.Errorf("%s has no toggle %q", app.Name, t)
		}
		for k, v := range te {
			env[k] = expand(v, vars)
		}
	}
	if o.LinkPort > 0 {
		if app.Link == nil || app.Link.Env == "" {
			return nil, fmt.Errorf("%s has no API link", app.Name)
		}
		lv := map[string]string{"host": host, "port": strconv.Itoa(o.LinkPort), "bind": e.Bind()}
		env[app.Link.Env] = expand(app.Link.Tmpl, lv)
	}
	return &supervisor.Spec{
		App:              app.Name,
		Worktree:         wt.Name,
		Dir:              wt.Dir,
		StopAt:           wt.Root,
		Port:             port,
		Cmd:              expand(app.Cmd, vars),
		Env:              env,
		Install:          app.Install,
		InstallIfMissing: app.InstallIfMissing,
		Toggles:          o.Toggles,
		LinkTo:           o.LinkTo,
	}, nil
}

// UpGroup starts every app of a group. Web apps linked to an API in the same group
// are pointed at the port that API just got.
func (e *Engine) UpGroup(name, worktree, host string) ([]*supervisor.Unit, error) {
	res := e.Scan()
	members, ok := res.Groups[name]
	if !ok {
		return nil, fmt.Errorf("no group %q", name)
	}
	// APIs first so their ports are known.
	sorted := append([]string(nil), members...)
	sort.SliceStable(sorted, func(i, j int) bool {
		ai, aj := res.Find(sorted[i]), res.Find(sorted[j])
		return ai != nil && ai.Link == nil && aj != nil && aj.Link != nil
	})
	started := map[string]int{}
	var out []*supervisor.Unit
	var errs []error
	for _, m := range sorted {
		app := res.Find(m)
		if app == nil {
			errs = append(errs, fmt.Errorf("group %s: no app %q", name, m))
			continue
		}
		o := UpOptions{App: m, Host: host}
		if _, err := app.Worktree(worktree); err == nil {
			o.Worktree = worktree
		}
		if app.Link != nil && app.Link.To != "" {
			if p, ok := started[app.Link.To]; ok {
				o.LinkTo, o.LinkPort = app.Link.To, p
			}
		}
		u, err := e.Up(o)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", m, err))
			continue
		}
		started[m] = u.Port
		out = append(out, u)
	}
	return out, errors.Join(errs...)
}

// FreePorts lists the ports in the app's range that nothing listens on and no unit holds.
func FreePorts(app *discover.App, listeners []procinfo.Listener, units []*supervisor.Unit) []int {
	if app.Ports[0] == 0 {
		return nil
	}
	busy := map[int]bool{}
	for _, l := range listeners {
		busy[l.Port] = true
	}
	for _, u := range units {
		if u.Alive {
			busy[u.Port] = true
		}
	}
	var out []int
	for p := app.Ports[0]; p <= app.Ports[1]; p++ {
		if !busy[p] {
			out = append(out, p)
		}
	}
	return out
}

// Bind is the address dev servers listen on: loopback unless devberth itself is exposed.
func (e *Engine) Bind() string {
	if isLoopback(e.settings.Host) {
		return "127.0.0.1"
	}
	return "0.0.0.0"
}

// PublicHost is the host name to put in links when no browser request tells us better.
func (e *Engine) PublicHost() string {
	if isLoopback(e.settings.Host) {
		return "localhost"
	}
	if e.settings.Host != "0.0.0.0" && e.settings.Host != "::" {
		return e.settings.Host
	}
	if h, err := os.Hostname(); err == nil {
		return h
	}
	return "localhost"
}

func isLoopback(h string) bool {
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func webOrigins(res *discover.Result, host string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(s string) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	for _, a := range res.Apps {
		if a.Kind != "web" || a.Ports[0] == 0 {
			continue
		}
		for p := a.Ports[0]; p <= a.Ports[1]; p++ {
			for _, h := range []string{"localhost", "127.0.0.1", host} {
				add("http://" + net.JoinHostPort(h, strconv.Itoa(p)))
			}
		}
	}
	return out
}

func jsonList(v []string) string {
	if v == nil {
		v = []string{}
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func expand(s string, vars map[string]string) string {
	for k, v := range vars {
		s = strings.ReplaceAll(s, "{"+k+"}", v)
	}
	return s
}
