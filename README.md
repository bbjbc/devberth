<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="web/public/brand/devberth-wordmark-dark.png">
    <source media="(prefers-color-scheme: light)" srcset="web/public/brand/devberth-wordmark-light.png">
    <img alt="devberth" src="web/public/brand/devberth-wordmark-light.png" width="360">
  </picture>
</p>

<p align="center">Find the dev servers in your repos and start them on a free port with one click.</p>

Status: early development.

## What it does

- **Finds apps without config.** Scans your folders for Next.js, Vite, Astro, Storybook, Node servers and FastAPI.
  Detection rules are YAML recipes, so adding a framework is one file.
- **Knows about git worktrees.** The same app checked out in several worktrees shows up once, with a worktree picker.
- **Starts on the next free port** and stops the whole process tree (package manager wrapper and children).
- **Survives restarts.** Servers keep running when devberth exits; it recognises them again next time
  (pid + process start time, so a reused pid is never mistaken for one of yours).
- **Shows every listening port** on the machine and who owns it. Other people's ports are view-only.
- **Links a web app to an API**: pick the API port and devberth fills in the env var (e.g. `VITE_API_BASE_URL`).

Linux, macOS and Windows. One binary, no service manager needed.

## Usage

```bash
devberth                       # web screen at http://127.0.0.1:5190
devberth roots add ~/dev       # folders to scan
devberth ls                    # apps found and servers running
devberth up shop-web           # next free port
devberth up shop-web -p 5199 --wt feature-login --toggle no-auth --link shop-api:8000
devberth down shop-web:5199
devberth logs shop-web:5199 -f
devberth ports                 # every listening port and its owner
```

## devberth.json

Commit this at the repository root when detection is not enough. It is layered over what devberth finds.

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
    }
  },
  "groups": { "shop": ["shop-api", "shop-web"] }
}
```

Placeholders: `{port}`, `{host}`, `{bind}`, `{origins:web}` (comma list), `{origins:web:json}`.

## Security

devberth runs commands, so it is conservative by default: it listens on `127.0.0.1`, checks the `Host`
header (DNS rebinding) and the `Origin` of every change (CSRF). With `--host 0.0.0.0` every API call
needs the access token stored in the settings folder. It refuses to run as root and only starts apps
inside the folders you told it to scan.

## Building

The web screen is a React app in `web/`, built into `web/dist` and embedded into the binary.

```bash
make build            # pnpm --dir web install && pnpm --dir web build && go build ./cmd/devberth
```

`go build` alone also works; the binary then shows a short "screen not built" page and the CLI works as usual.
For screen work, run `devberth serve --no-open` and `pnpm --dir web dev` (hot reload on http://localhost:5189).

## License

MIT
