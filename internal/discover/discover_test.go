package discover

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bbjbc/devberth/internal/config"
	"github.com/bbjbc/devberth/internal/recipes"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// fakeRepo lays out a git repository by hand (no git binary needed):
// a main worktree and one linked worktree on branch feature-login.
func fakeRepo(t *testing.T, root string) (mainRoot, wtRoot string) {
	mainRoot = filepath.Join(root, "shop")
	wtRoot = filepath.Join(root, "shop-feature-login")
	write(t, filepath.Join(mainRoot, ".git", "HEAD"), "ref: refs/heads/main\n")
	wtGit := filepath.Join(mainRoot, ".git", "worktrees", "shop-feature-login")
	write(t, filepath.Join(wtGit, "HEAD"), "ref: refs/heads/feature-login\n")
	write(t, filepath.Join(wtGit, "commondir"), "../..\n")
	write(t, filepath.Join(wtGit, "gitdir"), filepath.ToSlash(filepath.Join(wtRoot, ".git"))+"\n")
	write(t, filepath.Join(wtRoot, ".git"), "gitdir: "+filepath.ToSlash(wtGit)+"\n")

	for _, r := range []string{mainRoot, wtRoot} {
		write(t, filepath.Join(r, "package.json"), `{"name":"shop","scripts":{"dev":"turbo run dev"}}`)
		write(t, filepath.Join(r, "pnpm-lock.yaml"), "")
		write(t, filepath.Join(r, "apps", "shop-web", "package.json"),
			`{"name":"@shop/shop-web","scripts":{"dev":"vite","storybook":"storybook dev -p 6006","build":"vite build"}}`)
		write(t, filepath.Join(r, "apps", "shop-web", ".env.development"), "VITE_API_BASE_URL=http://localhost:8000/api/v1\n")
		write(t, filepath.Join(r, "apps", "shop-api", "app", "main.py"), "from fastapi import FastAPI\napp = FastAPI()\n")
		write(t, filepath.Join(r, "apps", "shop-api", "app", "deps.py"), "import os\nif os.getenv('AUTH_DISABLED'): pass\n")
		write(t, filepath.Join(r, "apps", "shop-api", "Dockerfile"), "FROM python:3.11-slim\n")
		write(t, filepath.Join(r, "packages", "ui", "package.json"), `{"name":"@shop/ui","scripts":{"dev":"tsup --watch"}}`)
	}
	return mainRoot, wtRoot
}

func scan(t *testing.T, roots ...string) *Result {
	t.Helper()
	set, err := recipes.Load("")
	if err != nil {
		t.Fatal(err)
	}
	return Scan(set, &config.Settings{Roots: roots, Depth: 4})
}

func TestScanGroupsWorktreesAndDetects(t *testing.T) {
	root := t.TempDir()
	mainRoot, _ := fakeRepo(t, root)
	write(t, filepath.Join(root, "blog", "package.json"), `{"name":"blog","scripts":{"dev":"next dev"}}`)
	write(t, filepath.Join(root, "blog", "package-lock.json"), "{}")

	res := scan(t, root)
	names := map[string]*App{}
	for _, a := range res.Apps {
		names[a.Name] = a
	}
	for _, want := range []string{"shop-web", "shop-web-storybook", "shop-api", "blog"} {
		if names[want] == nil {
			t.Fatalf("missing app %q; got %v", want, keys(names))
		}
	}
	if len(res.Apps) != 4 {
		t.Fatalf("want 4 apps (turbo root and tsup library excluded), got %v", keys(names))
	}

	web := names["shop-web"]
	if len(web.Worktrees) != 2 || !web.Worktrees[0].Main || web.Worktrees[1].Name != "feature-login" {
		t.Fatalf("worktrees: %+v", web.Worktrees)
	}
	if web.Cmd != "pnpm run dev --port {port} --host {bind} --strictPort" {
		t.Fatalf("vite cmd: %q", web.Cmd)
	}
	if web.Link == nil || web.Link.Env != "VITE_API_BASE_URL" || web.Link.Tmpl != "http://{host}:{port}/api/v1" {
		t.Fatalf("link: %+v", web.Link)
	}
	if web.RepoRoot != mainRoot {
		t.Fatalf("repo root %q", web.RepoRoot)
	}

	api := names["shop-api"]
	if api.Cmd != "uv run --python 3.11 python -m uvicorn app.main:app --host {bind} --port {port} --reload" {
		t.Fatalf("fastapi cmd: %q", api.Cmd)
	}
	if api.Toggles["no-auth"]["AUTH_DISABLED"] != "true" {
		t.Fatalf("toggles: %+v", api.Toggles)
	}

	if names["blog"].Cmd != "npm run dev -- --port {port} --hostname {bind}" {
		t.Fatalf("next cmd: %q", names["blog"].Cmd)
	}
}

func TestRepoFileOverrides(t *testing.T) {
	root := t.TempDir()
	mainRoot, _ := fakeRepo(t, root)
	write(t, filepath.Join(mainRoot, config.RepoFileName), `{
  // team settings
  "apps": {
    "api": { "dir": "apps/shop-api", "ports": [8026, 8035], "env": { "CORS_ORIGINS": "{origins:web}" } },
    "worker": { "dir": "packages/ui", "cmd": "node worker.js --port {port}", "ports": [9000] },
    "shop-web-storybook": { "disabled": true },
  },
  "groups": { "shop": ["api", "shop-web"] },
}`)
	res := scan(t, root)
	api := res.Find("api")
	if api == nil || api.Ports != [2]int{8026, 8035} || api.Env["CORS_ORIGINS"] != "{origins:web}" || api.Source != "repo" {
		t.Fatalf("api override: %+v", api)
	}
	if res.Find("shop-api") != nil {
		t.Fatal("renamed app still present under its old name")
	}
	w := res.Find("worker")
	if w == nil || len(w.Worktrees) != 2 || w.Ports != [2]int{9000, 9000} {
		t.Fatalf("custom app: %+v", w)
	}
	if res.Find("shop-web-storybook") != nil {
		t.Fatal("disabled app still listed")
	}
	if len(res.Groups["shop"]) != 2 {
		t.Fatalf("groups: %+v", res.Groups)
	}
}

func TestWorktreeOutsideRootsIsIgnored(t *testing.T) {
	root := t.TempDir()
	_, wtRoot := fakeRepo(t, root)
	res := scan(t, filepath.Join(root, "shop"))
	for _, a := range res.Apps {
		for _, w := range a.Worktrees {
			if w.Root == wtRoot {
				t.Fatalf("worktree outside the roots was picked up: %+v", w)
			}
		}
	}
}

func keys(m map[string]*App) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestFastAPIDependencies(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string // relative to the repo root
		want  string
	}{
		{"nothing", nil, ""},
		{"requirements only", map[string]string{"api/requirements.txt": "fastapi\n"}, " --with-requirements requirements.txt"},
		{"pyproject project", map[string]string{"api/pyproject.toml": "[project]\nname = \"api\"\n", "api/requirements.txt": "fastapi\n"}, ""},
		{"pyproject in a parent", map[string]string{"pyproject.toml": "[project]\nname = \"mono\"\n", "api/requirements.txt": "x\n"}, " --with-requirements requirements.txt"},
		{"uv workspace root", map[string]string{"pyproject.toml": "[tool.uv.workspace]\nmembers = [\"api\"]\n"}, ""},
		{"tool-only pyproject", map[string]string{"api/pyproject.toml": "[tool.ruff]\nline-length = 100\n", "api/requirements.txt": "fastapi\n"}, " --with-requirements requirements.txt"},
		{"requirements in a parent", map[string]string{"requirements.txt": "fastapi\n"}, " --with-requirements ../requirements.txt"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "repo")
			write(t, filepath.Join(root, ".git", "HEAD"), "ref: refs/heads/main\n")
			write(t, filepath.Join(root, "api", "main.py"), "from fastapi import FastAPI\napp = FastAPI()\n")
			for f, c := range tc.files {
				write(t, filepath.Join(root, filepath.FromSlash(f)), c)
			}
			api := scan(t, root).Find("api")
			if api == nil {
				t.Fatal("api not detected")
			}
			want := "uv run" + tc.want + " python -m uvicorn main:app --host {bind} --port {port} --reload"
			if api.Cmd != want {
				t.Fatalf("cmd:\n got %q\nwant %q", api.Cmd, want)
			}
		})
	}
}

func TestScanFindsVitePress(t *testing.T) {
	root := t.TempDir()
	// A monorepo whose docs site has its own "dev"; the root only forwards to it with --filter.
	mono := filepath.Join(root, "charts")
	write(t, filepath.Join(mono, "package.json"),
		`{"name":"charts-monorepo","scripts":{"docs:dev":"pnpm --filter @charts/site dev","build":"pnpm -r build"}}`)
	write(t, filepath.Join(mono, "pnpm-lock.yaml"), "")
	write(t, filepath.Join(mono, "site", "package.json"), `{"name":"@charts/site","scripts":{"dev":"vitepress dev"}}`)
	// The site pins its port in its config; VitePress lets that win over --port.
	write(t, filepath.Join(mono, "site", ".vitepress", "config.ts"),
		"export default defineConfig({\n  vite: {\n    server: { port: 5310 },\n  },\n})\n")
	// The layout from the VitePress guide: docs next to the app, started with "docs:dev".
	write(t, filepath.Join(root, "guide", "package.json"),
		`{"name":"guide","scripts":{"docs:dev":"vitepress dev docs","dev":"node server.js"}}`)
	write(t, filepath.Join(root, "guide", "package-lock.json"), "{}")
	// Plain Vite must not be taken for VitePress, nor the other way round.
	write(t, filepath.Join(root, "web", "package.json"), `{"name":"web","scripts":{"dev":"vite"}}`)

	res := scan(t, root)
	byDir := map[string]*App{}
	for _, a := range res.Apps {
		byDir[filepath.Base(a.Worktrees[0].Dir)+"/"+a.Recipe] = a
	}
	site := byDir["site/vitepress"]
	if site == nil || site.Cmd != "pnpm run dev --port {port} --host {bind} --strictPort" {
		t.Fatalf("site: %+v (apps %v)", site, byDirKeys(byDir))
	}
	if site.Ports != [2]int{5310, 5310} {
		t.Fatalf("site should use the port pinned in its config, got %v", site.Ports)
	}
	guide := byDir["guide/vitepress"]
	if guide == nil || guide.Cmd != "npm run docs:dev -- --port {port} --host {bind} --strictPort" {
		t.Fatalf("guide docs: %+v", guide)
	}
	if guide.Ports != [2]int{5210, 5219} {
		t.Fatalf("guide has no pinned port, want the recipe range, got %v", guide.Ports)
	}
	if byDir["guide/node"] == nil {
		t.Fatalf("guide's own node dev server should still be found: %v", byDirKeys(byDir))
	}
	if web := byDir["web/vite"]; web == nil {
		t.Fatalf("plain vite app missing: %v", byDirKeys(byDir))
	}
	if len(res.Apps) != 4 {
		t.Fatalf("want 4 apps, got %v", byDirKeys(byDir))
	}
}

func TestScanUsesDocsDevScript(t *testing.T) {
	root := t.TempDir()
	// A library whose only dev server is its documentation site, started with "docs:dev".
	write(t, filepath.Join(root, "lib", "package.json"),
		`{"name":"lib","scripts":{"build":"tsc","docs:dev":"next dev"}}`)
	write(t, filepath.Join(root, "lib", "pnpm-lock.yaml"), "")
	res := scan(t, root)
	if len(res.Apps) != 1 || res.Apps[0].Recipe != "next" ||
		res.Apps[0].Cmd != "pnpm run docs:dev --port {port} --hostname {bind}" {
		t.Fatalf("apps: %+v", res.Apps)
	}
}

func byDirKeys(m map[string]*App) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
