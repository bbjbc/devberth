package discover

import (
	"bufio"
	"encoding/json"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/bbjbc/devberth/internal/config"
	"github.com/bbjbc/devberth/internal/recipes"
)

// candidate is one recipe match in one folder.
type candidate struct {
	Dir              string
	File             string // the file that matched, absolute
	Recipe           *recipes.Recipe
	PkgName          string
	Cmd              string
	Env              map[string]string
	Install          string
	InstallIfMissing string
	Toggles          map[string]map[string]string
	Link             *config.Link
	Ports            [2]int // a port the app pins in its config (port_from); zero when none
}

type packageJSON struct {
	Name           string            `json:"name"`
	Scripts        map[string]string `json:"scripts"`
	PackageManager string            `json:"packageManager"`
}

// skipDirs are never scanned.
var skipDirs = map[string]bool{
	"node_modules": true, "dist": true, "build": true, "out": true, "target": true,
	"vendor": true, "venv": true, "__pycache__": true, "coverage": true, "tmp": true,
	"site-packages": true, "bower_components": true,
}

func skipDir(name string) bool {
	return strings.HasPrefix(name, ".") || skipDirs[name]
}

// detect checks one folder against every recipe.
// A package.json script can be claimed by only one recipe (the first in order).
func detect(dir, stopAt string, set *recipes.Set) []candidate {
	var (
		out     []candidate
		pkg     *packageJSON
		pkgRead bool
		claimed = map[string]bool{}
	)
	loadPkg := func() *packageJSON {
		if !pkgRead {
			pkgRead = true
			if b, err := os.ReadFile(filepath.Join(dir, "package.json")); err == nil {
				var p packageJSON
				if json.Unmarshal(b, &p) == nil {
					pkg = &p
				}
			}
		}
		return pkg
	}

	for _, r := range set.Recipes {
		file := firstFile(dir, r.Match.File)
		if file == "" {
			continue
		}
		run := r.Run
		if r.Match.Script != nil {
			p := loadPkg()
			if p == nil {
				continue
			}
			name := ""
			for _, n := range r.Match.Script.Name {
				script, ok := p.Scripts[n]
				if ok && !claimed[n] && !set.Excluded(script) && r.ScriptRe().MatchString(script) {
					name = n
					break
				}
			}
			if name == "" {
				continue
			}
			claimed[name] = true
			run = strings.ReplaceAll(run, "{run}", "{run:"+name+"}")
		}
		if re := r.FileRe(); re != nil {
			b, err := os.ReadFile(filepath.Join(dir, file))
			if err != nil || !re.Match(b) {
				continue
			}
		}

		c := candidate{Dir: dir, File: filepath.Join(dir, filepath.FromSlash(file)), Recipe: r, InstallIfMissing: r.InstallIfMissing}
		if p := loadPkg(); p != nil {
			c.PkgName = p.Name
		}
		vars := map[string]string{
			"module":      moduleName(file),
			"python_flag": "",
			"python_deps": "",
		}
		usesNode := strings.Contains(run, "{pm}") || strings.Contains(run, "{run:") || strings.Contains(r.Install, "{pm}")
		pm := "npm"
		if usesNode {
			pm = packageManager(dir, stopAt, loadPkg())
		}
		if r.PythonFrom != "" {
			if v := pythonVersion(dir, stopAt, r.PythonFrom); v != "" {
				vars["python_flag"] = " --python " + v
			}
		}
		if strings.Contains(run, "{python_deps}") || strings.Contains(r.Install, "{python_deps}") {
			vars["python_deps"] = pythonDeps(dir, stopAt)
		}
		expand := func(s string) string { return expandDetect(s, pm, vars) }
		c.Cmd = expand(run)
		if re := r.PortRe(); re != nil {
			c.Ports = pinnedPort(dir, r.PortFrom.File, re)
		}
		c.Install = expand(r.Install)
		if len(r.Env) > 0 {
			c.Env = map[string]string{}
			for k, v := range r.Env {
				c.Env[k] = expand(v)
			}
		}
		if len(r.TogglesFromCode) > 0 {
			c.Toggles = findToggles(dir, r.TogglesFromCode)
		}
		if re := r.LinkRe(); re != nil {
			c.Link = findLink(dir, re)
		}
		out = append(out, c)
	}
	return out
}

// pinnedPort reads the port an app fixes in its own config file, if any.
func pinnedPort(dir string, files []string, re *regexp.Regexp) [2]int {
	f := firstFile(dir, files)
	if f == "" {
		return [2]int{}
	}
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f)))
	if err != nil {
		return [2]int{}
	}
	m := re.FindSubmatch(b)
	if m == nil {
		return [2]int{}
	}
	p, err := strconv.Atoi(string(m[1]))
	if err != nil || p <= 0 || p > 65535 {
		return [2]int{}
	}
	return [2]int{p, p}
}

func firstFile(dir string, names []string) string {
	for _, n := range names {
		if st, err := os.Stat(filepath.Join(dir, filepath.FromSlash(n))); err == nil && st.Mode().IsRegular() {
			return n
		}
	}
	return ""
}

// moduleName turns "app/main.py" into "app.main".
func moduleName(file string) string {
	f := strings.TrimSuffix(filepath.ToSlash(file), ".py")
	return strings.ReplaceAll(f, "/", ".")
}

var runRe = regexp.MustCompile(`\{run:([A-Za-z0-9:_.\-]+)\}`)

// expandDetect fills the placeholders known at scan time: {pm}, {run:script}, {module}, {python_flag}, {python_deps}.
// A bare {run} has already been turned into {run:<the script that matched>}.
// Launch-time placeholders such as {port} are left alone.
func expandDetect(s, pm string, vars map[string]string) string {
	s = runRe.ReplaceAllStringFunc(s, func(m string) string {
		script := runRe.FindStringSubmatch(m)[1]
		if pm == "npm" {
			return "npm run " + script + " --"
		}
		return pm + " run " + script
	})
	s = strings.ReplaceAll(s, "{pm}", pm)
	for k, v := range vars {
		s = strings.ReplaceAll(s, "{"+k+"}", v)
	}
	return s
}

// packageManager picks pnpm / yarn / bun / npm from the packageManager field or a lock file,
// looking upward until stopAt (the worktree root) so monorepo lock files count.
func packageManager(dir, stopAt string, pkg *packageJSON) string {
	if pkg != nil && pkg.PackageManager != "" {
		name, _, _ := strings.Cut(pkg.PackageManager, "@")
		switch name {
		case "pnpm", "yarn", "bun", "npm":
			return name
		}
	}
	locks := []struct{ file, pm string }{
		{"pnpm-lock.yaml", "pnpm"}, {"yarn.lock", "yarn"}, {"bun.lock", "bun"}, {"bun.lockb", "bun"}, {"package-lock.json", "npm"},
	}
	found := ""
	walkUp(dir, stopAt, func(p string) bool {
		for _, l := range locks {
			if _, err := os.Stat(filepath.Join(p, l.file)); err == nil {
				found = l.pm
				return true
			}
		}
		if p != dir {
			if b, err := os.ReadFile(filepath.Join(p, "package.json")); err == nil {
				var root packageJSON
				if json.Unmarshal(b, &root) == nil && root.PackageManager != "" {
					name, _, _ := strings.Cut(root.PackageManager, "@")
					found = name
					return true
				}
			}
		}
		return false
	})
	if found == "" {
		return "npm"
	}
	return found
}

var fromPythonRe = regexp.MustCompile(`(?mi)^\s*FROM\s+(?:\S+/)?python:(\d+\.\d+)`)

// pythonVersion reads "FROM python:3.11" from the given file (usually Dockerfile).
// It returns "" when a .python-version file exists, because uv already honours it.
func pythonVersion(dir, stopAt, from string) string {
	v := ""
	walkUp(dir, stopAt, func(p string) bool {
		if _, err := os.Stat(filepath.Join(p, ".python-version")); err == nil {
			return true
		}
		if b, err := os.ReadFile(filepath.Join(p, from)); err == nil {
			if m := fromPythonRe.FindSubmatch(b); m != nil {
				v = string(m[1])
				return true
			}
		}
		return false
	})
	return v
}

var pyProjectRe = regexp.MustCompile(`(?m)^\s*\[(project|tool\.uv\.workspace)\]`)

// pythonDeps tells uv where the app's dependencies are.
// The nearest pyproject.toml (one uv treats as a project) needs nothing: uv finds and installs it.
// Without one, the nearest requirements.txt is passed as --with-requirements, so the app does not
// start against whatever happens to be installed system-wide.
func pythonDeps(dir, stopAt string) string {
	out := ""
	walkUp(dir, stopAt, func(p string) bool {
		if b, err := os.ReadFile(filepath.Join(p, "pyproject.toml")); err == nil && pyProjectRe.Match(b) {
			return true
		}
		req := filepath.Join(p, "requirements.txt")
		if st, err := os.Stat(req); err == nil && st.Mode().IsRegular() {
			rel, err := filepath.Rel(dir, req)
			if err != nil {
				return true
			}
			rel = filepath.ToSlash(rel)
			if strings.ContainsAny(rel, " \t") {
				rel = `"` + rel + `"`
			}
			out = " --with-requirements " + rel
			return true
		}
		return false
	})
	return out
}

// walkUp calls fn for dir and each parent up to and including stopAt, until fn returns true.
func walkUp(dir, stopAt string, fn func(string) bool) {
	p := dir
	for {
		if fn(p) {
			return
		}
		if stopAt == "" || strings.EqualFold(p, stopAt) {
			return
		}
		parent := filepath.Dir(p)
		if parent == p {
			return
		}
		p = parent
	}
}

const maxToggleFiles = 3000

// findToggles looks for each toggle pattern in the app's source files.
func findToggles(dir string, rules map[string]recipes.ToggleRule) map[string]map[string]string {
	out := map[string]map[string]string{}
	pending := map[string]recipes.ToggleRule{}
	for k, v := range rules {
		pending[k] = v
	}
	seen := 0
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if len(pending) == 0 {
			return fs.SkipAll
		}
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			if p != dir && skipDir(d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		seen++
		if seen > maxToggleFiles {
			return fs.SkipAll
		}
		ext := filepath.Ext(p)
		var data []byte
		for name, rule := range pending {
			if len(rule.Ext) > 0 && !contains(rule.Ext, ext) {
				continue
			}
			if data == nil {
				if data, err = os.ReadFile(p); err != nil {
					return nil
				}
			}
			if rule.Re().Match(data) {
				out[name] = rule.Env
				delete(pending, name)
			}
		}
		return nil
	})
	if len(out) == 0 {
		return nil
	}
	return out
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if strings.EqualFold(v, s) {
			return true
		}
	}
	return false
}

// findLink looks in the app's .env files for a variable that points at an API,
// and turns its value into an address template.
func findLink(dir string, keyRe *regexp.Regexp) *config.Link {
	files := []string{".env.development.local", ".env.local", ".env.development", ".env", ".env.example", ".env.sample"}
	for _, f := range files {
		fh, err := os.Open(filepath.Join(dir, f))
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(fh)
		var hits [][2]string
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			line = strings.TrimPrefix(line, "export ")
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			k = strings.TrimSpace(k)
			if keyRe.MatchString(k) {
				hits = append(hits, [2]string{k, strings.Trim(strings.TrimSpace(v), `"'`)})
			}
		}
		fh.Close()
		if len(hits) == 0 {
			continue
		}
		sort.SliceStable(hits, func(i, j int) bool { return len(hits[i][0]) < len(hits[j][0]) })
		return &config.Link{Env: hits[0][0], Tmpl: tmplFromValue(hits[0][1])}
	}
	return nil
}

// tmplFromValue turns "http://localhost:8000/api/v1" into "http://{host}:{port}/api/v1".
func tmplFromValue(v string) string {
	u, err := url.Parse(v)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "http://{host}:{port}"
	}
	return u.Scheme + "://{host}:{port}" + strings.TrimSuffix(u.EscapedPath(), "/")
}
