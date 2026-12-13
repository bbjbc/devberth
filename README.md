<p align="center">
  <img alt="devberth" src="web/public/brand/devberth-wordmark-light.png#gh-light-mode-only" width="360">
  <img alt="devberth" src="web/public/brand/devberth-wordmark-dark.png#gh-dark-mode-only" width="360">
</p>

<p align="center">
  <strong>Find the dev servers in your repos and start them on a free port with one click.</strong>
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-blue.svg"></a>
  <img alt="Go 1.27+" src="https://img.shields.io/badge/go-1.27%2B-00ADD8.svg">
  <a href="https://github.com/bbjbc/devberth/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/bbjbc/devberth/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <img alt="Linux · macOS · Windows" src="https://img.shields.io/badge/platform-linux%20%7C%20macos%20%7C%20windows-lightgrey.svg">
  <img alt="Status: early development" src="https://img.shields.io/badge/status-early%20development-orange.svg">
</p>

<p align="center">
  <b>English</b> · <a href="README.ko.md">한국어</a>
</p>

---

Starting a dev server should not take memory and luck: the exact command, a port nobody else is using,
the right worktree, and a terminal you must not close. **devberth** scans your folders, finds every dev
server it can run, and gives each one its own berth — a free port, a log, and a single place to stop it.

It is one binary with a small web screen and a CLI, for your laptop or a server your team shares.

## Contents

- [Features](#features)
- [Quick start](#quick-start)
- [Supported frameworks](#supported-frameworks)
- [CLI](#cli)
- [Configuration](#configuration)
- [How it works](#how-it-works)
- [Security](#security)
- [Building from source](#building-from-source)
- [Roadmap](#roadmap)
- [Contributing](#contributing)
- [License](#license)

## Features

- **Finds apps with zero config** — Next.js, Nuxt, React Router, Vite (SvelteKit), VitePress, Astro, Angular,
  Docusaurus, Gatsby, Storybook, Node servers, FastAPI, Django, Flask and Rails.
  Detection rules are plain YAML recipes, so supporting a new framework is one file.
- **Knows about git worktrees** — the same app checked out in several worktrees shows up once,
  with a worktree picker.
- **Picks a free port for you** — every app has a port range; devberth starts on the next port nobody is using.
- **Stops the whole tree** — the package manager wrapper (`pnpm`, `uv`, …) and every child it spawned.
- **Survives restarts** — servers keep running when devberth or your terminal exits, and devberth
  recognises them again next time.
- **Links a web app to an API** — pick a running API and devberth fills in the address
  (e.g. `VITE_API_BASE_URL`) for you.
- **Toggles** — switch on bundles of env vars such as `AUTH_DISABLED=true` with one click.
- **Groups** — start an API and its web app together.
- **Port map** — every listening port on the machine and who owns it. Other people's ports are view-only.
- **Agent friendly** — AI coding agents can use the same CLI, so servers they start show up on the
  screen and can be stopped like any other, instead of lingering as forgotten processes.

## Quick start

Download the archive for your platform from the [latest release](https://github.com/bbjbc/devberth/releases/latest),
unpack it and put `devberth` (`devberth.exe` on Windows) somewhere on your `PATH`.
Archives are published for Linux, macOS and Windows (amd64 and arm64).

Tell devberth where your repositories live, then open the web screen at http://127.0.0.1:5190.

Linux:

```bash
devberth roots add ~/dev
devberth
```

Windows (PowerShell):

```powershell
devberth roots add C:\dev
devberth
```

`devberth` starts the screen in the background and gives the prompt back, so you can close the terminal
or the SSH session; the screen keeps running. Run `devberth` again to get its address back.
Stop it with the power button on the screen or `devberth quit` — servers you started keep running.
On a server your team shares, start it with `devberth --host 0.0.0.0` and open the printed link from your
own machine.

To move to a newer release later, run `devberth update`: it downloads the archive for your platform,
checks it against the release's `checksums.txt`, replaces the binary and restarts the screen where it was
listening. `devberth update --check` only tells you whether there is one. The web screen also shows a notice
when a newer release is out: devberth asks GitHub at most every six hours, and never for a development build or
with `"update_check": false` in `config.json`.

On the screen, every app is a card. Choose a port (or keep the suggested one) and press **Start**.
The log opens right away; the card shows the running server with buttons to open it, read its log
or stop it. On your own machine you can also add folders with the system folder picker.

Prefer the terminal?

```bash
devberth ls                       # apps found and servers running
devberth up shop-web              # start on the next free port
devberth logs shop-web -f         # follow its log
devberth down shop-web            # stop it
```

## Supported frameworks

| Recipe       | Detected by                                          | Default ports |
|--------------|------------------------------------------------------|---------------|
| Next.js      | `next` in the `dev` or `docs:dev` script             | 3000–3009     |
| Nuxt         | `nuxt dev` in the `dev` or `docs:dev` script         | 3010–3019     |
| React Router | `react-router dev` in the `dev` script               | 5220–5229     |
| Vite         | `vite` in the `dev` script (SvelteKit's `vite dev` too) | 5196–5205  |
| VitePress    | `vitepress` in the `dev` or `docs:dev` script        | 5210–5219     |
| Astro        | `astro` in the `dev` or `docs:dev` script            | 4321–4330     |
| Angular      | `ng serve` in the `start` or `dev` script            | 4200–4209     |
| Docusaurus   | `docusaurus start` in `start`, `dev` or `docs:dev`   | 3020–3029     |
| Gatsby       | `gatsby develop` in `develop`, `dev` or `start`      | 8100–8109     |
| Storybook    | `storybook dev` in the `storybook` script            | 6006–6015     |
| FastAPI      | `FastAPI(` in `app/main.py` or `main.py`             | 8000–8009     |
| Django       | `manage.py` that sets `DJANGO_SETTINGS_MODULE`       | 8010–8019     |
| Flask        | `Flask(` in `app.py`, `wsgi.py` or `main.py`         | 5050–5059     |
| Rails        | `gem "rails"` in the `Gemfile`                       | 3030–3039     |
| Node         | `node` / `nodemon` / `tsx` / `bun` in `dev`          | 3100–3109     |

Python apps (FastAPI, Django, Flask) run through [`uv`](https://docs.astral.sh/uv/), and Rails through Bundler,
so those need to be installed.

Along the way devberth also:

- picks `pnpm`, `yarn`, `bun` or `npm` from the lock file (monorepo lock files count);
- runs the install step first when `node_modules` is missing;
- reads the Python version for `uv` from your `Dockerfile` (unless `.python-version` exists);
- installs a FastAPI app's `requirements.txt` through `uv` when there is no `pyproject.toml` for it;
- uses the port a VitePress site pins in its config (`vite: { server: { port } }`), since VitePress lets it win over `--port`;
- skips scripts that start several apps at once or only watch-build a library
  (`turbo`, `concurrently`, `tsup --watch`, …);
- offers an API link when a `.env` file has a variable like `VITE_API_URL`.

Recipes live in [`recipes/`](recipes). Drop your own YAML files into `<settings>/recipes/` to add a
framework or override a built-in one with the same `id`.

## CLI

```text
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
```

```bash
# a specific port, worktree and toggle, talking to a running API
devberth up shop-web -p 5199 --wt feature-login --toggle no-auth --link shop-api:8000

# see what would run without starting anything
devberth up shop-api --dry-run
```

## Configuration

Detection covers most apps. When it is not enough, add a `devberth.json` at the repository root and
commit it — the whole team gets the same app definitions. It is layered over what devberth finds;
empty fields keep the detected values.

```jsonc
{
  "apps": {
    "shop-api": {
      "dir": "apps/shop-api",
      "ports": [8026, 8035],
      "env": { "CORS_ORIGINS": "{origins:web}" },
      "toggles": { "no-auth": { "AUTH_DISABLED": "true" } }
    },
    "shop-web": {
      "dir": "apps/shop-web",
      "link": { "env": "VITE_API_BASE_URL", "to": "shop-api", "tmpl": "http://{host}:{port}/api/v1" }
    },
    "worker": { "dir": "apps/worker", "cmd": "node worker.js --port {port}", "ports": [9000] },
    "legacy-admin": { "disabled": true }
  },
  "groups": { "shop": ["shop-api", "shop-web"] }
}
```

| Field      | Meaning                                                                   |
|------------|---------------------------------------------------------------------------|
| `dir`      | App folder, relative to the repository root                               |
| `cmd`      | Command to run (defines a new app when nothing was detected there)        |
| `ports`    | Port range `[from, to]`, or a single port                                 |
| `env`      | Extra environment variables                                               |
| `toggles`  | Named bundles of env vars you can switch on per launch                    |
| `link`     | "This web app talks to that API": the env var to fill and its template     |
| `disabled` | Hide a detected app                                                       |
| `groups`   | Apps started together with `devberth up <group>` or the group button       |

Placeholders: `{port}`, `{host}`, `{bind}`, `{origins:web}` (comma-separated web origins) and
`{origins:web:json}` (the same as a JSON array).

**Layering** (later wins): auto-detection → repository `devberth.json` → personal settings.

Personal settings live in `config.json` in the settings folder (`roots`, `host`, `port`, `depth`, and
the same `apps` / `groups` overrides). Edits to it and to your own recipes take effect on the next scan,
without restarting; only `host` and `port` need a restart. With `--host 0.0.0.0`, apps started from the
CLI link to this machine's LAN address; set `public_host` to use another name:

| OS            | Settings                                   | Run records and logs                       |
|---------------|--------------------------------------------|--------------------------------------------|
| Linux / macOS | `$XDG_CONFIG_HOME/devberth` or `~/.config/devberth` | `$XDG_STATE_HOME/devberth` or `~/.local/state/devberth` |
| Windows       | `%AppData%\devberth`                       | `%LOCALAPPDATA%\devberth`                  |

## How it works

devberth does not depend on systemd or any other service manager, so it behaves the same everywhere.
The screen itself runs as `devberth serve --fg`, detached from the terminal the same way as the helpers
below; its output goes to `devberth.log` in the run records folder. Some Linux systems stop every process of a
user at logout (systemd-logind `KillUserProcesses=yes`); there, run `loginctl enable-linger` once.
Each server runs under a small detached helper (`devberth _run`) that owns its log and process tree:

- **Linux / macOS** — the helper starts a new session (`setsid`); stopping signals the whole process
  group (`SIGTERM`, then `SIGKILL`).
- **Windows** — the helper joins a named Job Object with kill-on-close; stopping terminates the job.

Every server leaves a small record (`<app>--<port>.json`) with the helper's pid **and process start time**,
so devberth can recognise its servers after a restart without ever mistaking a reused pid for one of them.
Each launch starts a fresh log; the previous run is kept as `<log>.1`.

Dev servers are meant for people, so variables that AI coding agents set for their own sessions
(`CLAUDECODE`, `AI_AGENT`, …) are not passed on to them.

## Security

devberth runs commands, so its defaults are conservative:

- It listens on `127.0.0.1` unless you pass `--host`.
- On any other address, every API call needs the access token stored in the settings folder
  (created with `0600` permissions). The link printed at startup carries it once as `#t=…`.
- On loopback the `Host` header must be a loopback name, which blocks DNS rebinding.
- State-changing calls must be JSON `POST`s from the same origin, which blocks CSRF.
- It only starts apps inside the folders you told it to scan, and refuses to run as root.
- Other accounts' ports show only the account and the port number — never their commands or folders.

## Building from source

Requirements: Go 1.27+, Node.js 22+ and pnpm.

```bash
git clone https://github.com/bbjbc/devberth.git
cd devberth
make build        # builds the web screen, then the Go binary into bin/
```

The web screen is a React app in [`web/`](web), built into `web/dist` and embedded into the binary.
A plain `go build ./cmd/devberth` also works — the CLI is complete, and the browser shows a short
"screen not built" page instead of the UI.

Working on the screen:

```bash
devberth serve --fg --no-open   # API on :5190
pnpm --dir web dev           # screen with hot reload on http://localhost:5189
make test                    # Go tests, TypeScript check, Biome lint and screen tests
```

Every push runs the Go tests on Linux, macOS and Windows. Pushing a `v*` tag publishes a release with
[GoReleaser](https://goreleaser.com) (see [`.goreleaser.yaml`](.goreleaser.yaml)). Its notes come from
[`.github/release-notes/<tag>.md`](.github/release-notes), followed by the shared install section in
`_install.md`; commit that file before pushing the tag, or the release stops.

## Roadmap

- [x] Detection recipes, worktrees, start/stop, logs, port map, web screen (English/Korean)
- [x] Automated tests on Linux, macOS and Windows (CI) and releases with GoReleaser
- [ ] Homebrew, winget, Scoop
- [ ] `devberth service install` — start at login (systemd, launchd, Task Scheduler)
- [ ] Import servers you started by hand
- [x] More recipes: Nuxt, React Router, VitePress, Angular, Docusaurus, Gatsby, Django, Flask, Rails
- [ ] More recipes: Go (air), Spring Boot
- [ ] Several machines on one screen

## Contributing

The easiest way to help is a new recipe: copy one from [`recipes/`](recipes), adjust `match` and `run`,
and open a pull request. Bug reports with the output of `devberth ls --json` are very welcome.

Before sending code, please run `make test`.

## License

[MIT](LICENSE)
