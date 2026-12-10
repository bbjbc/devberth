package discover

import (
	"os"
	"path/filepath"
	"strings"
)

// gitInfo describes the worktree a folder belongs to.
type gitInfo struct {
	WtRoot   string // top folder of this worktree
	Common   string // shared .git folder of the repository
	MainRoot string // top folder of the main worktree
	Branch   string // checked-out branch, "" when detached
}

// findGit walks up from dir looking for a .git folder or file, without running git.
// A .git folder marks the main worktree; a .git file ("gitdir: ...") marks a linked worktree.
func findGit(dir string) (gitInfo, bool) {
	p := dir
	for {
		g := filepath.Join(p, ".git")
		if st, err := os.Stat(g); err == nil {
			var gitdir string
			if st.IsDir() {
				gitdir = g
			} else {
				gitdir = readGitdirFile(g)
				if gitdir == "" {
					return gitInfo{}, false
				}
				if !filepath.IsAbs(gitdir) {
					gitdir = filepath.Join(p, gitdir)
				}
			}
			common := gitdir
			if b, err := os.ReadFile(filepath.Join(gitdir, "commondir")); err == nil {
				c := filepath.FromSlash(strings.TrimSpace(string(b)))
				if !filepath.IsAbs(c) {
					c = filepath.Join(gitdir, c)
				}
				common = filepath.Clean(c)
			}
			info := gitInfo{WtRoot: p, Common: common, Branch: readBranch(gitdir)}
			if strings.EqualFold(filepath.Base(common), ".git") {
				info.MainRoot = filepath.Dir(common)
			} else {
				info.MainRoot = common // bare repository
			}
			return info, true
		}
		parent := filepath.Dir(p)
		if parent == p {
			return gitInfo{}, false
		}
		p = parent
	}
}

func readGitdirFile(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	s := strings.TrimSpace(string(b))
	if !strings.HasPrefix(s, "gitdir:") {
		return ""
	}
	return filepath.Clean(filepath.FromSlash(strings.TrimSpace(strings.TrimPrefix(s, "gitdir:"))))
}

func readBranch(gitdir string) string {
	b, err := os.ReadFile(filepath.Join(gitdir, "HEAD"))
	if err != nil {
		return ""
	}
	s := strings.TrimSpace(string(b))
	if ref, ok := strings.CutPrefix(s, "ref: "); ok {
		return strings.TrimPrefix(ref, "refs/heads/")
	}
	return ""
}

// listWorktrees returns the top folders of every worktree of a repository: the main one first.
func listWorktrees(common, mainRoot string) []string {
	out := []string{mainRoot}
	entries, err := os.ReadDir(filepath.Join(common, "worktrees"))
	if err != nil {
		return out
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(common, "worktrees", e.Name(), "gitdir"))
		if err != nil {
			continue
		}
		dotgit := filepath.Clean(filepath.FromSlash(strings.TrimSpace(string(b))))
		root := filepath.Dir(dotgit)
		if st, err := os.Stat(root); err == nil && st.IsDir() {
			out = append(out, root)
		}
	}
	return out
}
