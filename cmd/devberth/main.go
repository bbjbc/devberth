// Command devberth finds the dev servers in your repositories and starts them on a free port.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/bbjbc/devberth/internal/config"
	"github.com/bbjbc/devberth/internal/engine"
	"github.com/bbjbc/devberth/internal/paths"
	"github.com/bbjbc/devberth/internal/procinfo"
	"github.com/bbjbc/devberth/internal/server"
	"github.com/bbjbc/devberth/internal/supervisor"
	"github.com/bbjbc/devberth/internal/update"
)

var version = "dev"

const usage = `devberth - find dev servers in your repos and start them on a free port

Usage:
  devberth [serve] [--host H] [--port P] [--no-open] [--fg]
                                                      start the web screen in the background
                                                      (--fg: stay in this terminal)
  devberth quit [--port P]                            stop the web screen (servers keep running)
  devberth update [--check]                           install the latest release (restarts the screen)
  devberth ls [--json]                                list apps and running servers
  devberth up <app|group> [-p PORT] [--wt WORKTREE] [--toggle NAME]... [--link API:PORT] [--dry-run]
  devberth down <app[:port]|id>                       stop a server (or forget a dead one)
  devberth logs <app[:port]|id> [-f] [-n LINES]       show a server's log
  devberth ports [--json]                             every listening port and its owner
  devberth roots [add|rm DIR]                         folders to scan
  devberth version

Settings: %s
`

func main() {
	if len(os.Args) > 1 && os.Args[1] == "_run" {
		if len(os.Args) < 3 {
			os.Exit(2)
		}
		os.Exit(supervisor.RunHelper(os.Args[2]))
	}
	if exe, err := os.Executable(); err == nil {
		update.RemoveOld(exe) // left behind by an update on Windows
	}
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "devberth:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cmd := "serve"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		cmd, args = args[0], args[1:]
	}
	switch cmd {
	case "serve":
		return cmdServe(args)
	case "quit":
		return cmdQuit(args)
	case "update":
		return cmdUpdate(args)
	case "ls", "list":
		return cmdLs(args)
	case "up", "start":
		return cmdUp(args)
	case "down", "stop":
		return cmdDown(args)
	case "logs", "log":
		return cmdLogs(args)
	case "ports":
		return cmdPorts(args)
	case "roots":
		return cmdRoots(args)
	case "version", "--version":
		fmt.Println("devberth", version)
		return nil
	case "help", "-h", "--help":
		fmt.Printf(usage, config.SettingsPath())
		return nil
	}
	fmt.Fprintf(os.Stderr, usage, config.SettingsPath())
	return fmt.Errorf("unknown command %q", cmd)
}

// splitArgs takes the leading positional arguments off so flags may follow them
// ("devberth up shop-web -p 5199").
func splitArgs(args []string) (pos, rest []string) {
	for len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		pos, args = append(pos, args[0]), args[1:]
	}
	return pos, args
}

type listFlag []string

func (l *listFlag) String() string     { return strings.Join(*l, ",") }
func (l *listFlag) Set(v string) error { *l = append(*l, v); return nil }

func cmdServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	host := fs.String("host", "", "address to listen on (default 127.0.0.1)")
	port := fs.Int("port", 0, "port for the web screen (default 5190)")
	noOpen := fs.Bool("no-open", false, "do not open a browser")
	fg := fs.Bool("fg", false, "stay in the foreground instead of running in the background")
	_ = fs.Parse(args)
	if isRoot() {
		return errors.New("refusing to run as root: start devberth as your own account")
	}
	eng, err := engine.New()
	if err != nil {
		return err
	}
	st := eng.Settings()
	if *host != "" {
		st.Host = *host
	}
	if *port != 0 {
		st.Port = *port
	}
	srv, err := server.New(eng, version)
	if err != nil {
		return err
	}
	addr := server.Addr(st)
	browseHost := st.Host
	if browseHost == "0.0.0.0" || browseHost == "::" {
		browseHost = eng.PublicHost()
	}
	url := "http://" + net.JoinHostPort(browseHost, strconv.Itoa(st.Port)) + "/"
	if srv.RequiresToken() {
		url += "#t=" + srv.Token()
	}

	switch running, info := probe(addr, srv.Token()); running {
	case screenOther:
		return fmt.Errorf("another program listens on %s; start devberth on another port with --port", addr)
	case screenDevberth:
		fmt.Println("devberth is already running:", url)
		if info.Version != "" && info.Version != version {
			fmt.Printf("That is devberth %s; this is %s. To switch: devberth quit, then devberth\n", info.Version, version)
		}
		if !*noOpen {
			openBrowser(url)
		}
		return nil
	}
	if !*fg {
		return startBackground(args, addr, url, srv, len(st.Roots) == 0, !*noOpen)
	}

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	if len(st.Roots) == 0 {
		fmt.Println(noRootsHint)
	}
	res := eng.Rescan()
	fmt.Printf("devberth %s  %d apps  %s\n", version, len(res.Apps), url)
	if srv.RequiresToken() {
		fmt.Println(tokenWarning)
	}
	if !*noOpen {
		openBrowser(url)
	}
	srv.SetListen(addr)
	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	srv.OnQuit(stop) // the quit button and `devberth quit`
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = hs.Shutdown(sctx)
	}()
	if err := hs.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	fmt.Println(stoppedNote)
	return nil
}

const (
	noRootsHint  = "No folders to scan yet. Add one in the web screen or run: devberth roots add <dir>"
	tokenWarning = "Listening beyond this machine: the link above carries the access token. Share it only with people you trust."
	stoppedNote  = "devberth stopped. Servers it started keep running; it will find them again next time."
)

// startBackground runs "devberth serve --fg" detached from this terminal, waits until it
// answers, prints its address and returns. Closing the terminal or the SSH session leaves it running.
func startBackground(args []string, addr, url string, srv *server.Server, noRoots, open bool) error {
	logPath := filepath.Join(paths.StateDir(), "devberth.log")
	cmd, err := supervisor.StartDetached(append([]string{"serve", "--fg", "--no-open"}, args...), logPath)
	if err != nil {
		return fmt.Errorf("start in the background: %w", err)
	}
	exited := make(chan struct{})
	go func() { _ = cmd.Wait(); close(exited) }()

	// The first scan runs before the screen answers, so give large folders time.
	deadline := time.Now().Add(60 * time.Second)
	for {
		if running, _ := probe(addr, srv.Token()); running == screenDevberth {
			break
		}
		select {
		case <-exited:
			printTail(logPath, 20)
			return fmt.Errorf("devberth stopped right after starting (log: %s)", logPath)
		case <-time.After(200 * time.Millisecond):
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("devberth did not answer within a minute (log: %s)", logPath)
		}
	}
	if noRoots {
		fmt.Println(noRootsHint)
	}
	fmt.Printf("devberth %s  %s\n", version, url)
	if srv.RequiresToken() {
		fmt.Println(tokenWarning)
	}
	fmt.Println("Running in the background. Stop it from the screen or with: devberth quit")
	if open {
		openBrowser(url)
	}
	return nil
}

func cmdQuit(args []string) error {
	fs := flag.NewFlagSet("quit", flag.ExitOnError)
	port := fs.Int("port", 0, "port of the web screen (default: from the settings)")
	_ = fs.Parse(args)
	eng, err := engine.New()
	if err != nil {
		return err
	}
	st := eng.Settings()
	if *port != 0 {
		st.Port = *port
	}
	addr := server.Addr(st)
	tok, err := server.LoadToken()
	if err != nil {
		return err
	}
	switch running, _ := probe(addr, tok); running {
	case screenNone:
		fmt.Println("devberth is not running.")
		return nil
	case screenOther:
		fmt.Printf("devberth is not running; another program listens on %s.\n", addr)
		return nil
	}
	req, _ := http.NewRequest(http.MethodPost, localBase(addr)+"/api/shutdown", strings.NewReader("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tok)
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&e)
		if e.Error == "" {
			e.Error = resp.Status
		}
		return fmt.Errorf("could not stop devberth: %s", e.Error)
	}
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); {
		if running, _ := probe(addr, tok); running != screenDevberth {
			fmt.Println(stoppedNote)
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return errors.New("devberth was asked to stop but is still answering")
}

// localBase is the address this machine reaches the screen at: a wildcard listener is
// reached over loopback.
func localBase(addr string) string {
	host, port, _ := net.SplitHostPort(addr)
	if host == "0.0.0.0" || host == "::" || host == "" {
		host = "127.0.0.1"
	}
	return "http://" + net.JoinHostPort(host, port)
}

// screenInfo is what a running screen says about itself.
type screenInfo struct {
	Version string `json:"version"`
	Bind    string `json:"bind"`   // 127.0.0.1 or 0.0.0.0
	Listen  string `json:"listen"` // exact host:port; empty before v0.1.4
}

// screenState is what listens where the web screen should be.
type screenState int

const (
	screenNone     screenState = iota // nothing listens there
	screenDevberth                    // a devberth screen
	screenOther                       // something else holds the port
)

// probeWait bounds how long a screen may take to answer. A screen answers /api/state only
// after its scan, and a scan at start or after a settings change can take seconds.
var probeWait = 20 * time.Second

// probe says what listens at addr and, for a devberth, what it says about itself.
// It first checks that something accepts connections, so "nothing there" is quick, then
// waits for the answer, so a screen busy scanning is not taken for a missing one.
func probe(addr, token string) (screenState, screenInfo) {
	var info screenInfo
	base := localBase(addr)
	c, err := net.DialTimeout("tcp", strings.TrimPrefix(base, "http://"), time.Second)
	if err != nil {
		return screenNone, info
	}
	c.Close()
	req, err := http.NewRequest(http.MethodGet, base+"/api/state", nil)
	if err != nil {
		return screenOther, info
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := (&http.Client{Timeout: probeWait}).Do(req)
	if err != nil {
		return screenOther, info
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		if json.NewDecoder(resp.Body).Decode(&info) != nil || info.Version == "" {
			return screenOther, screenInfo{}
		}
		return screenDevberth, info
	case http.StatusUnauthorized: // a devberth whose token this account does not have
		var e struct {
			Error string `json:"error"`
		}
		if json.NewDecoder(resp.Body).Decode(&e) == nil && e.Error == "token required" {
			return screenDevberth, info
		}
	}
	return screenOther, info
}

func cmdUpdate(args []string) error {
	fs := flag.NewFlagSet("update", flag.ExitOnError)
	check := fs.Bool("check", false, "only say whether a newer version exists")
	port := fs.Int("port", 0, "port of the web screen to restart (default: from the settings)")
	_ = fs.Parse(args)
	if !update.IsRelease(version) {
		return fmt.Errorf("this is a development build (%s); install a release by hand to use update", version)
	}
	c := &update.Client{UserAgent: "devberth/" + version}
	r, err := c.Latest()
	if err != nil {
		return err
	}
	if !update.Newer(r.Tag, version) {
		fmt.Printf("devberth %s is the latest version.\n", version)
		return nil
	}
	fmt.Printf("devberth %s is available (this is %s): %s\n", r.Tag, version, r.URL)
	if *check {
		fmt.Println("Install it with: devberth update")
		return nil
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	bin, err := c.Download(r, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return err
	}
	if err := update.Replace(exe, bin); err != nil {
		return err
	}
	fmt.Printf("Updated %s to %s.\n", exe, r.Tag)
	return restartScreen(exe, *port)
}

// restartScreen stops a running screen and starts it again with the binary at exe, listening
// where it listened before. Servers keep running throughout.
func restartScreen(exe string, port int) error {
	if isRoot() {
		// devberth refuses to serve as root, so stopping the screen here would leave it stopped.
		fmt.Println("To run the screen on the new version, as your own account: devberth quit, then devberth")
		return nil
	}
	eng, err := engine.New()
	if err != nil {
		return err
	}
	st := eng.Settings()
	if port != 0 {
		st.Port = port
	}
	addr := server.Addr(st)
	tok, err := server.LoadToken()
	if err != nil {
		return err
	}
	running, info := probe(addr, tok)
	if running != screenDevberth {
		fmt.Println("Start the screen with: devberth")
		return nil
	}
	host := info.Bind // a screen from before v0.1.4 only tells loopback or all addresses
	if h, _, err := net.SplitHostPort(info.Listen); err == nil {
		host = h
	}
	p := strconv.Itoa(st.Port)
	serve := []string{"serve", "--no-open", "--port", p}
	if host != "" {
		serve = append(serve, "--host", host)
	}
	for _, a := range [][]string{{"quit", "--port", p}, serve} {
		cmd := exec.Command(exe, a...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("restart the screen (devberth %s): %w", strings.Join(a, " "), err)
		}
	}
	return nil
}

func printTail(path string, n int) {
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	for _, l := range lines {
		fmt.Fprintln(os.Stderr, "  "+l)
	}
}

func openBrowser(url string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		c = exec.Command("open", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	_ = c.Start()
}

func cmdLs(args []string) error {
	fs := flag.NewFlagSet("ls", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "print JSON")
	_ = fs.Parse(args)
	eng, err := engine.New()
	if err != nil {
		return err
	}
	res := eng.Rescan()
	units, _ := supervisor.List()
	if ls, err := procinfo.Listeners(); err == nil {
		supervisor.CheckPorts(units, ls)
	}
	if *asJSON {
		return printJSON(map[string]any{"apps": res.Apps, "units": units, "groups": res.Groups, "errors": res.Errors})
	}
	for _, e := range res.Errors {
		fmt.Fprintln(os.Stderr, "warning:", e)
	}
	if len(res.Apps) == 0 {
		fmt.Println("No apps found in:", strings.Join(res.Roots, ", "))
		if len(res.Roots) == 0 {
			fmt.Println("Add a folder: devberth roots add <dir>")
		}
		return nil
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "APP\tKIND\tPORTS\tWORKTREES\tFOLDER")
	for _, a := range res.Apps {
		wts := make([]string, 0, len(a.Worktrees))
		for _, w := range a.Worktrees {
			wts = append(wts, w.Name)
		}
		ports := "-"
		if a.Ports[0] != 0 {
			ports = fmt.Sprintf("%d-%d", a.Ports[0], a.Ports[1])
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", a.Name, a.Label, ports, strings.Join(wts, ","), a.Worktrees[0].Dir)
	}
	tw.Flush()
	if len(res.Groups) > 0 {
		fmt.Println()
		for g, m := range res.Groups {
			fmt.Printf("group %s: %s\n", g, strings.Join(m, ", "))
		}
	}
	if len(units) > 0 {
		fmt.Println()
		printUnits(units)
	}
	return nil
}

func printUnits(units []*supervisor.Unit) {
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "SERVER\tSTATUS\tWORKTREE\tSINCE\tURL")
	for _, u := range units {
		since := ""
		if !u.State.Started.IsZero() {
			since = time.Since(u.State.Started).Round(time.Second).String()
		}
		status := u.Status
		if u.State.Error != "" && !u.Alive {
			status += " (" + u.State.Error + ")"
		}
		if u.Status == supervisor.StatusNoPort {
			status += fmt.Sprintf(" (nothing listens on %d; see the log)", u.Port)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\thttp://localhost:%d/\n", u.ID, status, u.Worktree, since, u.Port)
	}
	tw.Flush()
}

func cmdUp(args []string) error {
	pos, rest := splitArgs(args)
	fs := flag.NewFlagSet("up", flag.ExitOnError)
	port := fs.Int("p", 0, "port (default: next free port in the app's range)")
	wt := fs.String("wt", "", "worktree (branch or folder name)")
	link := fs.String("link", "", "API to talk to, as app:port")
	dry := fs.Bool("dry-run", false, "print what would run without starting it")
	asJSON := fs.Bool("json", false, "print JSON")
	var toggles listFlag
	fs.Var(&toggles, "toggle", "toggle to switch on (repeatable)")
	_ = fs.Parse(rest)
	pos = append(pos, fs.Args()...)
	if len(pos) != 1 {
		return errors.New("usage: devberth up <app|group> [-p PORT] [--wt WORKTREE] [--toggle NAME] [--link API:PORT]")
	}
	if isRoot() {
		return errors.New("refusing to run as root")
	}
	eng, err := engine.New()
	if err != nil {
		return err
	}
	res := eng.Rescan()
	name := pos[0]
	if res.Find(name) == nil {
		if _, ok := res.Groups[name]; ok {
			units, err := eng.UpGroup(name, *wt, "")
			if *asJSON {
				_ = printJSON(units)
			} else if len(units) > 0 {
				printUnits(units)
			}
			return err
		}
	}
	o := engine.UpOptions{App: name, Worktree: *wt, Port: *port, Toggles: toggles}
	if *link != "" {
		to, p, ok := strings.Cut(*link, ":")
		lp, err := strconv.Atoi(p)
		if !ok || err != nil {
			return fmt.Errorf("--link wants app:port, got %q", *link)
		}
		o.LinkTo, o.LinkPort = to, lp
	}
	if *dry {
		spec, err := eng.Plan(o)
		if err != nil {
			return err
		}
		if *asJSON {
			return printJSON(spec)
		}
		fmt.Printf("dir   %s\nport  %d\ncmd   %s\n", spec.Dir, spec.Port, spec.Cmd)
		for k, v := range spec.Env {
			fmt.Printf("env   %s=%s\n", k, v)
		}
		return nil
	}
	u, err := eng.Up(o)
	if err != nil {
		return err
	}
	if *asJSON {
		return printJSON(u)
	}
	fmt.Printf("%s %s  http://localhost:%d/  (log: devberth logs %s:%d)\n", u.ID, u.Status, u.Port, u.App, u.Port)
	return nil
}

// resolveUnit accepts "app:port", a unit id, or an app name with exactly one server.
func resolveUnit(arg string) (string, error) {
	if app, p, ok := strings.Cut(arg, ":"); ok {
		port, err := strconv.Atoi(p)
		if err != nil {
			return "", fmt.Errorf("bad port in %q", arg)
		}
		return supervisor.ID(app, port), nil
	}
	units, err := supervisor.List()
	if err != nil {
		return "", err
	}
	var matches []string
	for _, u := range units {
		if u.ID == arg {
			return arg, nil
		}
		if u.App == arg {
			matches = append(matches, u.ID)
		}
	}
	switch len(matches) {
	case 0:
		return "", fmt.Errorf("no server for %q", arg)
	case 1:
		return matches[0], nil
	}
	return "", fmt.Errorf("%s has several servers (%s); say which port", arg, strings.Join(matches, ", "))
}

func cmdDown(args []string) error {
	pos, _ := splitArgs(args)
	if len(pos) == 0 {
		return errors.New("usage: devberth down <app[:port]|id>...")
	}
	for _, a := range pos {
		id, err := resolveUnit(a)
		if err != nil {
			return err
		}
		if err := supervisor.Stop(id); err != nil {
			return err
		}
		fmt.Println("stopped", id)
	}
	return nil
}

func cmdLogs(args []string) error {
	pos, rest := splitArgs(args)
	fs := flag.NewFlagSet("logs", flag.ExitOnError)
	follow := fs.Bool("f", false, "keep printing new output")
	lines := fs.Int("n", 100, "lines to show")
	_ = fs.Parse(rest)
	pos = append(pos, fs.Args()...)
	if len(pos) != 1 {
		return errors.New("usage: devberth logs <app[:port]|id> [-f] [-n LINES]")
	}
	id, err := resolveUnit(pos[0])
	if err != nil {
		return err
	}
	path := supervisor.LogPath(id)
	text, off, err := server.ReadLog(path, -1, 256<<10)
	if err != nil {
		return err
	}
	fmt.Print(lastLines(text, *lines))
	if !*follow {
		return nil
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(500 * time.Millisecond):
		}
		var chunk string
		chunk, off, err = server.ReadLog(path, off, 0)
		if err != nil {
			return err
		}
		fmt.Print(chunk)
	}
}

func lastLines(s string, n int) string {
	if n <= 0 {
		return s
	}
	var out []string
	sc := bufio.NewScanner(strings.NewReader(s))
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	for sc.Scan() {
		out = append(out, sc.Text())
		if len(out) > n {
			out = out[1:]
		}
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(out, "\n") + "\n"
}

func cmdPorts(args []string) error {
	fs := flag.NewFlagSet("ports", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "print JSON")
	_ = fs.Parse(args)
	ls, err := procinfo.Listeners()
	if err != nil {
		return err
	}
	if *asJSON {
		return printJSON(ls)
	}
	units, _ := supervisor.List()
	byPort := map[int]string{}
	for _, u := range units {
		if u.Alive {
			byPort[u.Port] = u.ID
		}
	}
	tw := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "PORT\tADDRESS\tUSER\tPROCESS\tSERVER")
	for _, l := range ls {
		proc, unit := "", ""
		if l.Mine {
			proc = fmt.Sprintf("%s (%d)", l.Name, l.PID)
			unit = byPort[l.Port]
		}
		user := l.User
		if user == "" {
			user = "?"
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\n", l.Port, l.Addr, user, proc, unit)
	}
	return tw.Flush()
}

func cmdRoots(args []string) error {
	st, err := config.LoadSettings()
	if err != nil {
		return err
	}
	if len(args) == 0 {
		if len(st.Roots) == 0 {
			fmt.Println("No folders yet. Add one: devberth roots add <dir>")
		}
		for _, r := range st.Roots {
			fmt.Println(r)
		}
		return nil
	}
	if len(args) != 2 {
		return errors.New("usage: devberth roots [add|rm DIR]")
	}
	switch args[0] {
	case "add":
		changed, err := st.AddRoot(args[1])
		if err != nil {
			return err
		}
		if !changed {
			fmt.Println("already in the list")
			return nil
		}
	case "rm", "remove":
		if !st.RemoveRoot(args[1]) {
			return fmt.Errorf("%s is not in the list", args[1])
		}
	default:
		return errors.New("usage: devberth roots [add|rm DIR]")
	}
	if err := st.Save(); err != nil {
		return err
	}
	for _, r := range st.Roots {
		fmt.Println(r)
	}
	return nil
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
