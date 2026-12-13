// Package config reads the personal settings file and the per-repository devberth.json.
//
// Layering (later wins): auto-detection -> repository devberth.json -> personal settings.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bbjbc/devberth/internal/jsonc"
	"github.com/bbjbc/devberth/internal/paths"
)

// RepoFileName is the file a team commits at the repository root.
const RepoFileName = "devberth.json"

// DefaultPort is where the web screen listens.
const DefaultPort = 5190

// Link says "this web app talks to that API app": devberth fills Env with the API address.
type Link struct {
	Env  string `json:"env"`
	To   string `json:"to,omitempty"`
	Tmpl string `json:"tmpl,omitempty"` // e.g. "http://{host}:{port}/api/v1"
}

// AppOverride is an app definition from devberth.json or the personal settings.
// Empty fields keep what auto-detection found.
type AppOverride struct {
	Dir              string                       `json:"dir,omitempty"`
	Cmd              string                       `json:"cmd,omitempty"`
	Kind             string                       `json:"kind,omitempty"`
	Ports            []int                        `json:"ports,omitempty"`
	Env              map[string]string            `json:"env,omitempty"`
	Toggles          map[string]map[string]string `json:"toggles,omitempty"`
	Link             *Link                        `json:"link,omitempty"`
	Install          string                       `json:"install,omitempty"`
	InstallIfMissing string                       `json:"install_if_missing,omitempty"`
	Disabled         bool                         `json:"disabled,omitempty"`
}

// RepoFile is the content of devberth.json.
type RepoFile struct {
	Apps   map[string]AppOverride `json:"apps,omitempty"`
	Groups map[string][]string    `json:"groups,omitempty"`
}

// Settings is the personal settings file.
type Settings struct {
	Roots  []string               `json:"roots"`
	Host   string                 `json:"host,omitempty"`
	Port   int                    `json:"port,omitempty"`
	Depth  int                    `json:"depth,omitempty"`
	Apps   map[string]AppOverride `json:"apps,omitempty"`
	Groups map[string][]string    `json:"groups,omitempty"`
	// PublicHost is the host name other machines reach this one by. It fills {host} in links
	// and CORS origins when a server is started without a browser request (CLI, agents).
	PublicHost string `json:"public_host,omitempty"`
	// UpdateCheck lets the web screen ask GitHub whether a newer release exists (default on).
	UpdateCheck *bool `json:"update_check,omitempty"`
}

// CheckUpdates reports whether the web screen may look for a newer release.
func (s *Settings) CheckUpdates() bool { return s.UpdateCheck == nil || *s.UpdateCheck }

// SettingsPath is the personal settings file location.
func SettingsPath() string { return filepath.Join(paths.ConfigDir(), "config.json") }

// UserRecipesDir is where users can add their own recipe YAML files.
func UserRecipesDir() string { return filepath.Join(paths.ConfigDir(), "recipes") }

// LoadSettings reads the personal settings, filling defaults when the file is missing.
func LoadSettings() (*Settings, error) {
	s := &Settings{}
	data, err := os.ReadFile(SettingsPath())
	switch {
	case errors.Is(err, os.ErrNotExist):
		s.Roots = defaultRoots()
	case err != nil:
		return nil, err
	default:
		if err := jsonc.Unmarshal(data, s); err != nil {
			return nil, fmt.Errorf("%s: %w", SettingsPath(), err)
		}
	}
	if s.Port == 0 {
		s.Port = DefaultPort
	}
	if s.Host == "" {
		s.Host = "127.0.0.1"
	}
	if s.Depth == 0 {
		s.Depth = 4
	}
	clean := s.Roots[:0]
	for _, r := range s.Roots {
		if r = expandHome(r); r != "" {
			clean = append(clean, filepath.Clean(r))
		}
	}
	s.Roots = clean
	return s, nil
}

// Save writes the personal settings.
func (s *Settings) Save() error {
	if err := os.MkdirAll(filepath.Dir(SettingsPath()), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(SettingsPath(), append(data, '\n'), 0o644)
}

// AddRoot adds an absolute folder to scan. It reports whether the list changed.
func (s *Settings) AddRoot(dir string) (bool, error) {
	abs, err := filepath.Abs(expandHome(dir))
	if err != nil {
		return false, err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return false, err
	}
	if !st.IsDir() {
		return false, fmt.Errorf("%s is not a folder", abs)
	}
	for _, r := range s.Roots {
		if samePath(r, abs) {
			return false, nil
		}
	}
	s.Roots = append(s.Roots, abs)
	return true, nil
}

// RemoveRoot removes a folder from the scan list. It reports whether the list changed.
func (s *Settings) RemoveRoot(dir string) bool {
	abs, err := filepath.Abs(expandHome(dir))
	if err != nil {
		abs = dir
	}
	for i, r := range s.Roots {
		if samePath(r, abs) {
			s.Roots = append(s.Roots[:i], s.Roots[i+1:]...)
			return true
		}
	}
	return false
}

// LoadRepoFile reads devberth.json from a repository root. A missing file is not an error.
func LoadRepoFile(repoRoot string) (*RepoFile, error) {
	p := filepath.Join(repoRoot, RepoFileName)
	data, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f RepoFile
	if err := jsonc.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	return &f, nil
}

func defaultRoots() []string {
	h, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	var out []string
	for _, d := range []string{"dev", "src", "code", "projects", "repos"} {
		p := filepath.Join(h, d)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			out = append(out, p)
		}
	}
	return out
}

func expandHome(p string) string {
	p = strings.TrimSpace(p)
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, p[1:])
		}
	}
	return p
}

// Within reports whether path lies inside one of the roots.
func Within(path string, roots []string) bool {
	abs, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	for _, r := range roots {
		rel, err := filepath.Rel(r, abs)
		if err != nil {
			continue
		}
		if rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)) {
			return true
		}
	}
	return false
}

func samePath(a, b string) bool {
	if filepath.Separator == '\\' {
		return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
	}
	return filepath.Clean(a) == filepath.Clean(b)
}
