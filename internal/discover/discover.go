// Package discover scans folders for dev servers, groups the same app across git
// worktrees, and layers devberth.json and personal settings on top.
package discover

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/bbjbc/devberth/internal/config"
	"github.com/bbjbc/devberth/internal/recipes"
)

// Worktree is one checkout of an app.
type Worktree struct {
	Name string `json:"name"` // branch name, or folder name when detached
	Root string `json:"root"` // worktree top folder
	Dir  string `json:"dir"`  // app folder inside this worktree
	Main bool   `json:"main"`
}

// App is one runnable dev server, possibly present in several worktrees.
type App struct {
	Name             string                       `json:"name"`
	Recipe           string                       `json:"recipe"`
	Label            string                       `json:"label"`
	Kind             string                       `json:"kind"` // web | api | other
	Repo             string                       `json:"repo"`
	RepoRoot         string                       `json:"repoRoot"`
	RelDir           string                       `json:"relDir"`
	Worktrees        []Worktree                   `json:"worktrees"`
	Cmd              string                       `json:"cmd"`
	Env              map[string]string            `json:"env,omitempty"`
	Ports            [2]int                       `json:"ports"`
	Install          string                       `json:"install,omitempty"`
	InstallIfMissing string                       `json:"installIfMissing,omitempty"`
	Toggles          map[string]map[string]string `json:"toggles,omitempty"`
	Link             *config.Link                 `json:"link,omitempty"`
	Source           string                       `json:"source"` // auto | repo | user

	common string
}

// Result is the outcome of one scan.
type Result struct {
	Apps      []*App              `json:"apps"`
	Groups    map[string][]string `json:"groups,omitempty"`
	Errors    []string            `json:"errors,omitempty"`
	Roots     []string            `json:"roots"`
	ScannedAt time.Time           `json:"scannedAt"`
}

// Find returns the app with the given name, or nil.
func (r *Result) Find(name string) *App {
	for _, a := range r.Apps {
		if a.Name == name {
			return a
		}
	}
	return nil
}

// Worktree returns the named worktree, or the main one (or first) when name is empty.
func (a *App) Worktree(name string) (Worktree, error) {
	if len(a.Worktrees) == 0 {
		return Worktree{}, fmt.Errorf("app %s has no folder", a.Name)
	}
	if name == "" {
		for _, w := range a.Worktrees {
			if w.Main {
				return w, nil
			}
		}
		return a.Worktrees[0], nil
	}
	for _, w := range a.Worktrees {
		if w.Name == name || filepath.Base(w.Root) == name {
			return w, nil
		}
	}
	return Worktree{}, fmt.Errorf("app %s has no worktree %q", a.Name, name)
}

type scanner struct {
	set     *recipes.Set
	roots   []string
	depth   int
	visited map[string]bool
	matched map[string]bool // recipe + matched file, so app/main.py is not found twice
	cands   []candidate
}

// Scan walks the configured roots and returns every app found.
func Scan(set *recipes.Set, s *config.Settings) *Result {
	sc := &scanner{set: set, roots: s.Roots, depth: s.Depth, visited: map[string]bool{}, matched: map[string]bool{}}
	res := &Result{Roots: s.Roots, ScannedAt: time.Now()}

	for _, root := range s.Roots {
		sc.walk(root, root)
	}

	// Pull in every worktree of the repositories seen so far, as long as it is inside a root.
	repos := map[string]gitInfo{}
	for _, c := range sc.cands {
		if g, ok := findGit(c.Dir); ok {
			repos[key(g.Common)] = g
		}
	}
	for _, g := range repos {
		for _, wt := range listWorktrees(g.Common, g.MainRoot) {
			if config.Within(wt, s.Roots) && !sc.visited[key(wt)] {
				sc.walk(wt, wt)
			}
		}
	}

	res.Apps = group(sc.cands)
	res.Groups = map[string][]string{}
	res.Errors = applyRepoFiles(res, s.Roots)
	applyOverrides(res, s.Apps, "user", s.Roots)
	for k, v := range s.Groups {
		res.Groups[k] = v
	}
	uniqueNames(res.Apps)
	sort.Slice(res.Apps, func(i, j int) bool {
		if res.Apps[i].Repo != res.Apps[j].Repo {
			return res.Apps[i].Repo < res.Apps[j].Repo
		}
		return res.Apps[i].Name < res.Apps[j].Name
	})
	return res
}

func (sc *scanner) walk(root, base string) {
	baseDepth := strings.Count(filepath.Clean(base), string(filepath.Separator))
	stopAt := ""
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		if p != root && skipDir(d.Name()) {
			return fs.SkipDir
		}
		k := key(p)
		if sc.visited[k] {
			if p == root {
				return fs.SkipDir
			}
			return nil
		}
		sc.visited[k] = true
		if g, ok := findGit(p); ok {
			stopAt = g.WtRoot
		} else {
			stopAt = root
		}
		for _, c := range detect(p, stopAt, sc.set) {
			mk := c.Recipe.ID + "|" + key(c.File)
			if !sc.matched[mk] {
				sc.matched[mk] = true
				sc.cands = append(sc.cands, c)
			}
		}
		if strings.Count(filepath.Clean(p), string(filepath.Separator))-baseDepth >= sc.depth {
			return fs.SkipDir
		}
		return nil
	})
}

// group merges candidates that are the same app in different worktrees of one repository.
func group(cands []candidate) []*App {
	byKey := map[string]*App{}
	var order []string
	for _, c := range cands {
		g, isGit := findGit(c.Dir)
		var (
			k, rel, repoRoot, common string
			wt                       Worktree
		)
		if isGit {
			rel, _ = filepath.Rel(g.WtRoot, c.Dir)
			repoRoot, common = g.MainRoot, g.Common
			k = key(g.Common) + "\x00" + key(rel) + "\x00" + c.Recipe.ID
			name := g.Branch
			if name == "" {
				name = filepath.Base(g.WtRoot)
			}
			wt = Worktree{Name: name, Root: g.WtRoot, Dir: c.Dir, Main: key(g.WtRoot) == key(g.MainRoot)}
		} else {
			rel, repoRoot = ".", c.Dir
			k = key(c.Dir) + "\x00" + c.Recipe.ID
			wt = Worktree{Name: filepath.Base(c.Dir), Root: c.Dir, Dir: c.Dir, Main: true}
		}
		a, ok := byKey[k]
		if !ok {
			a = &App{
				Recipe:           c.Recipe.ID,
				Label:            c.Recipe.Label,
				Kind:             c.Recipe.Kind,
				Repo:             filepath.Base(repoRoot),
				RepoRoot:         repoRoot,
				RelDir:           filepath.ToSlash(rel),
				Cmd:              c.Cmd,
				Env:              c.Env,
				Ports:            portsOf(c),
				Install:          c.Install,
				InstallIfMissing: c.InstallIfMissing,
				Toggles:          c.Toggles,
				Link:             c.Link,
				Source:           "auto",
				common:           common,
			}
			a.Name = baseName(c, a)
			byKey[k] = a
			order = append(order, k)
		}
		if ok && wt.Main {
			// prefer what the main worktree says over a linked worktree seen earlier
			a.Cmd, a.Env, a.Install, a.Toggles = c.Cmd, c.Env, c.Install, c.Toggles
			if c.Link != nil {
				a.Link = c.Link
			}
		}
		if a.Toggles == nil && c.Toggles != nil {
			a.Toggles = c.Toggles
		}
		if a.Link == nil && c.Link != nil {
			a.Link = c.Link
		}
		a.Worktrees = append(a.Worktrees, wt)
	}

	// A folder with more than one app (say Vite + Storybook): keep the first name, suffix the rest.
	seenDir := map[string]bool{}
	out := make([]*App, 0, len(order))
	for _, k := range order {
		a := byKey[k]
		dk := key(a.common+a.RepoRoot) + "\x00" + key(a.RelDir)
		if seenDir[dk] {
			a.Name += "-" + a.Recipe
		}
		seenDir[dk] = true
		sort.SliceStable(a.Worktrees, func(i, j int) bool {
			if a.Worktrees[i].Main != a.Worktrees[j].Main {
				return a.Worktrees[i].Main
			}
			return a.Worktrees[i].Name < a.Worktrees[j].Name
		})
		out = append(out, a)
	}
	return out
}

// portsOf is the app's port range: the port it pins in its own config, else the recipe's range.
func portsOf(c candidate) [2]int {
	if c.Ports[0] != 0 {
		return c.Ports
	}
	return c.Recipe.PortRange()
}

func baseName(c candidate, a *App) string {
	if c.PkgName != "" {
		n := c.PkgName
		if i := strings.LastIndex(n, "/"); i >= 0 {
			n = n[i+1:]
		}
		return sanitize(n)
	}
	if a.RelDir == "." || a.RelDir == "" {
		return sanitize(a.Repo)
	}
	return sanitize(filepath.Base(c.Dir))
}

func sanitize(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-.")
	if out == "" {
		return "app"
	}
	return out
}

// applyRepoFiles layers each repository's devberth.json over what was detected.
func applyRepoFiles(res *Result, roots []string) []string {
	var errs []string
	done := map[string]bool{}
	for _, a := range append([]*App(nil), res.Apps...) {
		rk := key(a.RepoRoot)
		if done[rk] {
			continue
		}
		done[rk] = true
		f, err := config.LoadRepoFile(a.RepoRoot)
		if err != nil {
			errs = append(errs, err.Error())
			continue
		}
		if f == nil {
			continue
		}
		applyRepoOverrides(res, a.RepoRoot, f.Apps, roots)
		for g, members := range f.Groups {
			res.Groups[g] = members
		}
	}
	return errs
}

func applyRepoOverrides(res *Result, repoRoot string, ovs map[string]config.AppOverride, roots []string) {
	names := sortedKeys(ovs)
	for _, name := range names {
		ov := ovs[name]
		var target *App
		for _, a := range res.Apps {
			if key(a.RepoRoot) != key(repoRoot) {
				continue
			}
			if ov.Dir != "" && key(filepath.ToSlash(filepath.Clean(ov.Dir))) == key(a.RelDir) {
				target = a
				break
			}
			if a.Name == name {
				target = a
			}
		}
		if target == nil {
			if ov.Cmd == "" || ov.Dir == "" {
				continue
			}
			target = newCustomApp(res, repoRoot, ov.Dir, roots)
			if target == nil {
				continue
			}
		}
		target.Name = name
		apply(target, ov, "repo")
	}
	removeDisabled(res)
}

func applyOverrides(res *Result, ovs map[string]config.AppOverride, source string, roots []string) {
	for _, name := range sortedKeys(ovs) {
		ov := ovs[name]
		target := res.Find(name)
		if target == nil && ov.Cmd != "" && filepath.IsAbs(ov.Dir) && config.Within(ov.Dir, roots) {
			target = newStandaloneApp(res, ov.Dir)
			target.Name = name
		}
		if target != nil {
			apply(target, ov, source)
		}
	}
	removeDisabled(res)
}

func newCustomApp(res *Result, repoRoot, dir string, roots []string) *App {
	rel := filepath.ToSlash(filepath.Clean(dir))
	a := &App{Recipe: "custom", Label: "Custom", Kind: "other", Repo: filepath.Base(repoRoot), RepoRoot: repoRoot, RelDir: rel}
	g, ok := findGit(repoRoot)
	wts := []string{repoRoot}
	if ok {
		wts = listWorktrees(g.Common, g.MainRoot)
	}
	for _, root := range wts {
		d := filepath.Join(root, filepath.FromSlash(rel))
		if st, err := os.Stat(d); err != nil || !st.IsDir() || !config.Within(d, roots) {
			continue
		}
		name := filepath.Base(root)
		if wg, ok := findGit(root); ok && wg.Branch != "" {
			name = wg.Branch
		}
		a.Worktrees = append(a.Worktrees, Worktree{Name: name, Root: root, Dir: d, Main: key(root) == key(repoRoot)})
	}
	if len(a.Worktrees) == 0 {
		return nil
	}
	res.Apps = append(res.Apps, a)
	return a
}

func newStandaloneApp(res *Result, dir string) *App {
	a := &App{Recipe: "custom", Label: "Custom", Kind: "other", Repo: filepath.Base(dir), RepoRoot: dir, RelDir: ".",
		Worktrees: []Worktree{{Name: filepath.Base(dir), Root: dir, Dir: dir, Main: true}}}
	res.Apps = append(res.Apps, a)
	return a
}

func apply(a *App, ov config.AppOverride, source string) {
	a.Source = source
	if ov.Disabled {
		a.Source = "disabled"
		return
	}
	if ov.Cmd != "" {
		a.Cmd = ov.Cmd
	}
	if ov.Kind != "" {
		a.Kind = ov.Kind
	}
	switch len(ov.Ports) {
	case 0:
	case 1:
		a.Ports = [2]int{ov.Ports[0], ov.Ports[0]}
	default:
		a.Ports = [2]int{ov.Ports[0], ov.Ports[1]}
	}
	if len(ov.Env) > 0 {
		if a.Env == nil {
			a.Env = map[string]string{}
		}
		for k, v := range ov.Env {
			a.Env[k] = v
		}
	}
	if len(ov.Toggles) > 0 {
		if a.Toggles == nil {
			a.Toggles = map[string]map[string]string{}
		}
		for k, v := range ov.Toggles {
			a.Toggles[k] = v
		}
	}
	if ov.Link != nil {
		l := *ov.Link
		if a.Link != nil {
			if l.Env == "" {
				l.Env = a.Link.Env
			}
			if l.Tmpl == "" {
				l.Tmpl = a.Link.Tmpl
			}
		}
		if l.Tmpl == "" {
			l.Tmpl = "http://{host}:{port}"
		}
		a.Link = &l
	}
	if ov.Install != "" {
		a.Install = ov.Install
	}
	if ov.InstallIfMissing != "" {
		a.InstallIfMissing = ov.InstallIfMissing
	}
}

func removeDisabled(res *Result) {
	out := res.Apps[:0]
	for _, a := range res.Apps {
		if a.Source != "disabled" {
			out = append(out, a)
		}
	}
	res.Apps = out
}

// uniqueNames prefixes the repository name (then a number) when two apps share a name.
func uniqueNames(apps []*App) {
	count := map[string]int{}
	for _, a := range apps {
		count[a.Name]++
	}
	used := map[string]bool{}
	for _, a := range apps {
		if count[a.Name] > 1 && a.Source == "auto" && !strings.HasPrefix(a.Name, sanitize(a.Repo)+"-") && a.Name != sanitize(a.Repo) {
			a.Name = sanitize(a.Repo) + "-" + a.Name
		}
		n, i := a.Name, 2
		for used[n] {
			n = fmt.Sprintf("%s-%d", a.Name, i)
			i++
		}
		a.Name = n
		used[n] = true
	}
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// key normalises a path for map lookups (case-insensitive on Windows).
func key(p string) string {
	p = filepath.Clean(p)
	if runtime.GOOS == "windows" {
		return strings.ToLower(p)
	}
	return p
}
