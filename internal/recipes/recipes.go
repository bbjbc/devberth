// Package recipes loads app detection recipes: the built-in ones embedded in the
// binary plus any YAML files the user drops into their recipes folder.
package recipes

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	builtin "github.com/bbjbc/devberth/recipes"
	"go.yaml.in/yaml/v3"
)

// StringList accepts either a single YAML string or a list of strings.
type StringList []string

func (s *StringList) UnmarshalYAML(n *yaml.Node) error {
	switch n.Kind {
	case yaml.ScalarNode:
		*s = StringList{n.Value}
		return nil
	case yaml.SequenceNode:
		var out []string
		if err := n.Decode(&out); err != nil {
			return err
		}
		*s = out
		return nil
	}
	return fmt.Errorf("line %d: expected a string or a list of strings", n.Line)
}

// Recipe describes how to recognize one kind of dev server and how to run it.
type Recipe struct {
	ID               string                `yaml:"id"`
	Label            string                `yaml:"label"`
	Kind             string                `yaml:"kind"` // web | api | other
	Match            Match                 `yaml:"match"`
	Run              string                `yaml:"run"`
	Env              map[string]string     `yaml:"env"`
	Ports            []int                 `yaml:"ports"`
	InstallIfMissing string                `yaml:"install_if_missing"`
	Install          string                `yaml:"install"`
	LinkFromEnv      string                `yaml:"link_from_env"`
	PythonFrom       string                `yaml:"python_from"`
	PortFrom         *PortFrom             `yaml:"port_from"`
	TogglesFromCode  map[string]ToggleRule `yaml:"toggles_from_code"`

	Source string `yaml:"-"` // where the recipe came from (for error messages)

	scriptRe *regexp.Regexp
	fileRe   *regexp.Regexp
	linkRe   *regexp.Regexp
	portRe   *regexp.Regexp
}

// Match says when a folder holds this kind of app.
type Match struct {
	File     StringList   `yaml:"file"`     // candidate files, first existing one wins
	Contains string       `yaml:"contains"` // regexp the file content must match
	Script   *ScriptMatch `yaml:"script"`   // package.json script check
}

// ScriptMatch checks package.json scripts. Name is one script name or a list; the first
// listed script that exists, matches and is not taken by an earlier recipe is used, and
// "{run}" in the recipe's run command starts that script.
type ScriptMatch struct {
	Name    StringList `yaml:"name"`
	Pattern string     `yaml:"pattern"` // regexp
}

// PortFrom reads a port the app pins in its own config file. Some tools let that setting
// win over the --port devberth passes (VitePress does), so devberth must use the same port.
type PortFrom struct {
	File    StringList `yaml:"file"`    // candidate config files, first existing one wins
	Pattern string     `yaml:"pattern"` // regexp whose first group is the port
}

// ToggleRule adds a toggle when the pattern appears in the app's source files.
type ToggleRule struct {
	Pattern string            `yaml:"pattern"`
	Ext     StringList        `yaml:"ext"`
	Env     map[string]string `yaml:"env"`

	re *regexp.Regexp
}

// Set is an ordered list of recipes plus the global script exclusions.
type Set struct {
	Recipes  []*Recipe
	Excludes []*regexp.Regexp
}

// ScriptRe returns the compiled script pattern (nil when the recipe has no script check).
func (r *Recipe) ScriptRe() *regexp.Regexp { return r.scriptRe }

// PortRe returns the compiled port_from pattern (nil when the recipe has none).
func (r *Recipe) PortRe() *regexp.Regexp { return r.portRe }

// FileRe returns the compiled file content pattern (nil when not set).
func (r *Recipe) FileRe() *regexp.Regexp { return r.fileRe }

// LinkRe returns the compiled env-key pattern used to find an API link (nil when not set).
func (r *Recipe) LinkRe() *regexp.Regexp { return r.linkRe }

// Re returns the compiled toggle pattern.
func (t ToggleRule) Re() *regexp.Regexp { return t.re }

// PortRange returns the recipe's port range, defaulting to a single port when only one is given.
func (r *Recipe) PortRange() [2]int {
	switch len(r.Ports) {
	case 0:
		return [2]int{0, 0}
	case 1:
		return [2]int{r.Ports[0], r.Ports[0]}
	}
	return [2]int{r.Ports[0], r.Ports[1]}
}

func (r *Recipe) compile() error {
	if r.ID == "" {
		return fmt.Errorf("%s: recipe has no id", r.Source)
	}
	if r.Run == "" {
		return fmt.Errorf("%s: recipe %q has no run command", r.Source, r.ID)
	}
	if len(r.Match.File) == 0 {
		return fmt.Errorf("%s: recipe %q has no match.file", r.Source, r.ID)
	}
	if r.Label == "" {
		r.Label = r.ID
	}
	if r.Kind == "" {
		r.Kind = "other"
	}
	var err error
	if r.Match.Script != nil {
		if len(r.Match.Script.Name) == 0 {
			return fmt.Errorf("%s: recipe %q: match.script needs a name", r.Source, r.ID)
		}
		if r.scriptRe, err = regexp.Compile(orAny(r.Match.Script.Pattern)); err != nil {
			return fmt.Errorf("%s: recipe %q: script pattern: %w", r.Source, r.ID, err)
		}
	}
	if r.Match.Contains != "" {
		if r.fileRe, err = regexp.Compile(r.Match.Contains); err != nil {
			return fmt.Errorf("%s: recipe %q: contains: %w", r.Source, r.ID, err)
		}
	}
	if r.PortFrom != nil {
		if len(r.PortFrom.File) == 0 || r.PortFrom.Pattern == "" {
			return fmt.Errorf("%s: recipe %q: port_from needs file and pattern", r.Source, r.ID)
		}
		if r.portRe, err = regexp.Compile(r.PortFrom.Pattern); err != nil {
			return fmt.Errorf("%s: recipe %q: port_from: %w", r.Source, r.ID, err)
		}
		if r.portRe.NumSubexp() < 1 {
			return fmt.Errorf("%s: recipe %q: port_from pattern needs a group for the port", r.Source, r.ID)
		}
	}
	if r.LinkFromEnv != "" {
		if r.linkRe, err = regexp.Compile("^(" + r.LinkFromEnv + ")$"); err != nil {
			return fmt.Errorf("%s: recipe %q: link_from_env: %w", r.Source, r.ID, err)
		}
	}
	for name, t := range r.TogglesFromCode {
		if t.re, err = regexp.Compile(t.Pattern); err != nil {
			return fmt.Errorf("%s: recipe %q: toggle %q: %w", r.Source, r.ID, name, err)
		}
		r.TogglesFromCode[name] = t
	}
	return nil
}

func orAny(p string) string {
	if p == "" {
		return ".*"
	}
	return p
}

type excludesFile struct {
	Scripts []string `yaml:"scripts"`
}

// Load reads the built-in recipes and then the user's recipe folder (if any).
// A user recipe with the same id replaces the built-in one in place.
func Load(userDir string) (*Set, error) {
	set := &Set{}
	if err := loadFS(set, builtin.FS, ".", "builtin"); err != nil {
		return nil, err
	}
	if userDir != "" {
		if st, err := os.Stat(userDir); err == nil && st.IsDir() {
			if err := loadFS(set, os.DirFS(userDir), ".", userDir); err != nil {
				return nil, err
			}
		}
	}
	return set, nil
}

func loadFS(set *Set, fsys fs.FS, dir, label string) error {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !(strings.HasSuffix(n, ".yaml") || strings.HasSuffix(n, ".yml")) {
			continue
		}
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		data, err := fs.ReadFile(fsys, n)
		if err != nil {
			return err
		}
		src := filepath.Join(label, n)
		if strings.TrimSuffix(strings.TrimSuffix(n, ".yaml"), ".yml") == "excludes" {
			var ex excludesFile
			if err := yaml.Unmarshal(data, &ex); err != nil {
				return fmt.Errorf("%s: %w", src, err)
			}
			for _, p := range ex.Scripts {
				re, err := regexp.Compile(p)
				if err != nil {
					return fmt.Errorf("%s: %w", src, err)
				}
				set.Excludes = append(set.Excludes, re)
			}
			continue
		}
		var r Recipe
		if err := yaml.Unmarshal(data, &r); err != nil {
			return fmt.Errorf("%s: %w", src, err)
		}
		r.Source = src
		if err := r.compile(); err != nil {
			return err
		}
		set.add(&r)
	}
	return nil
}

func (s *Set) add(r *Recipe) {
	for i, old := range s.Recipes {
		if old.ID == r.ID {
			s.Recipes[i] = r
			return
		}
	}
	s.Recipes = append(s.Recipes, r)
}

// Excluded reports whether a script command must never be treated as a dev server.
func (s *Set) Excluded(script string) bool {
	for _, re := range s.Excludes {
		if re.MatchString(script) {
			return true
		}
	}
	return false
}

// Get returns the recipe with the given id, or nil.
func (s *Set) Get(id string) *Recipe {
	for _, r := range s.Recipes {
		if r.ID == id {
			return r
		}
	}
	return nil
}
