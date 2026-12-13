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
	// fileHost and filePort are what config.json said at start. Host and port belong to the
	// listener that is already open, so a reload never changes them; it only tells the user.
	fileHost string
	filePort int
	stamp    string // config files as of the last load; a change triggers a reload
}

// New loads settings and recipes. It does not scan yet.
func New() (*Engine, error) {
	stamp := configStamp()
	s, err := config.LoadSettings()
	if err != nil {
		return nil, err
	}
	set, err := recipes.Load(config.UserRecipesDir())
	if err != nil {
		return nil, err
	}
	return &Engine{settings: s, recipes: set, fileHost: s.Host, filePort: s.Port, stamp: stamp}, nil
}

// Settings returns the loaded personal settings.
func (e *Engine) Settings() *config.Settings {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.settings
}

// Rescan reads the settings and user recipes again, then walks the roots.
// When a file cannot be read, the last good values stay in use and the error is reported.
func (e *Engine) Rescan() *discover.Result {
	stamp := configStamp()
	set, settings, notes := e.reload()
	res := discover.Scan(set, settings)
	res.Errors = append(notes, res.Errors...)
	e.mu.Lock()
	e.scan = res
	e.stamp = stamp
	e.mu.Unlock()
	return res
}

// reload swaps in freshly read settings and recipes, keeping the old ones on error.
func (e *Engine) reload() (*recipes.Set, *config.Settings, []string) {
	var notes []string
	fresh, err := config.LoadSettings()
	if err != nil {
		notes = append(notes, err.Error()+" (still using the last settings that loaded)")
	}
	set, rerr := recipes.Load(config.UserRecipesDir())
	if rerr != nil {
		notes = append(notes, rerr.Error()+" (still using the last recipes that loaded)")
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	if fresh != nil {
		cur := e.settings
		// Report a host or port edited since start, unless it is what is already in effect
		// (for example after serve --port, or after devberth saved the settings itself).
		if (fresh.Host != cur.Host || fresh.Port != cur.Port) && (fresh.Host != e.fileHost || fresh.Port != e.filePort) {
			notes = append(notes, fmt.Sprintf("%s: host/port changed to %s; restart devberth to apply (it still serves on %s)",
				config.SettingsPath(), net.JoinHostPort(fresh.Host, strconv.Itoa(fresh.Port)), net.JoinHostPort(cur.Host, strconv.Itoa(cur.Port))))
		}
		fresh.Host, fresh.Port = cur.Host, cur.Port
		e.settings = fresh
	}
	if rerr == nil {
		e.recipes = set
	}
	return e.recipes, e.settings, notes
}

// Scan returns the latest scan. It scans again first if there is none yet,
// or if the settings file or the user recipes changed since they were read.
func (e *Engine) Scan() *discover.Result {
	e.mu.Lock()
	res, stale := e.scan, e.stamp != configStamp()
	e.mu.Unlock()
	if res == nil || stale {
		return e.Rescan()
	}
	return res
}

// configStamp summarises the settings file and the user recipes folder (names, sizes, times),
// so a change can be noticed without reading them.
func configStamp() string {
	var b strings.Builder
	if st, err := os.Stat(config.SettingsPath()); err == nil {
		fmt.Fprintf(&b, "%d/%d;", st.Size(), st.ModTime().UnixNano())
	}
	entries, _ := os.ReadDir(config.UserRecipesDir())
	for _, en := range entries {
		if info, err := en.Info(); err == nil {
			fmt.Fprintf(&b, "%s/%d/%d;", en.Name(), info.Size(), info.ModTime().UnixNano())
		}
	}
	return b.String()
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
	if !config.Within(wt.Dir, e.Settings().Roots) {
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
// It is never nil: the screen gets [] rather than null when every port is taken (an app that
// pins one port, while it runs) or the app has no range.
func FreePorts(app *discover.App, listeners []procinfo.Listener, units []*supervisor.Unit) []int {
	out := []int{}
	if app.Ports[0] == 0 {
		return out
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
	for p := app.Ports[0]; p <= app.Ports[1]; p++ {
		if !busy[p] {
			out = append(out, p)
		}
	}
	return out
}

// Bind is the address dev servers listen on: loopback unless devberth itself is exposed.
func (e *Engine) Bind() string {
	if isLoopback(e.Settings().Host) {
		return "127.0.0.1"
	}
	return "0.0.0.0"
}

// PublicHost is the host name to put in links when no browser request tells us better:
// the public_host setting, else the address devberth listens on, else (listening on all
// addresses) this machine's LAN address. The machine name comes last, because other
// computers often cannot resolve it.
func (e *Engine) PublicHost() string {
	s := e.Settings()
	if s.PublicHost != "" {
		return s.PublicHost
	}
	if isLoopback(s.Host) {
		return "localhost"
	}
	if s.Host != "0.0.0.0" && s.Host != "::" {
		return s.Host
	}
	if ip := lanIPv4(); ip != "" {
		return ip
	}
	if h, err := os.Hostname(); err == nil {
		return h
	}
	return "localhost"
}

// lanIPv4 returns this machine's IPv4 address on the local network, or "".
// A variable so tests can replace it.
var lanIPv4 = func() string {
	// The address the default route leaves from. Connecting a UDP socket sends nothing;
	// it only asks the routing table (192.0.2.1 is a documentation address).
	if c, err := net.Dial("udp4", "192.0.2.1:9"); err == nil {
		ip := c.LocalAddr().(*net.UDPAddr).IP
		c.Close()
		if ip.To4() != nil && !ip.IsLoopback() && !ip.IsUnspecified() {
			return ip.String()
		}
	}
	// No default route: the first private address on an interface that is up,
	// skipping container and VM bridges that other computers cannot reach.
	ifaces, _ := net.Interfaces()
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 || virtualInterface(ifc.Name) {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
				return n.IP.String()
			}
		}
	}
	return ""
}

func virtualInterface(name string) bool {
	n := strings.ToLower(name)
	for _, p := range []string{"docker", "br-", "veth", "virbr", "cni", "flannel", "podman", "vethernet", "vmnet", "vboxnet"} {
		if strings.HasPrefix(n, p) {
			return true
		}
	}
	return false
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
