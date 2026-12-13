<p align="center">
  <img alt="devberth" src="web/public/brand/devberth-wordmark-light.png#gh-light-mode-only" width="360">
  <img alt="devberth" src="web/public/brand/devberth-wordmark-dark.png#gh-dark-mode-only" width="360">
</p>

<p align="center">
  <strong>프로젝트 폴더에서 개발 서버를 찾아, 비어 있는 포트로 바로 실행합니다.</strong>
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-blue.svg"></a>
  <img alt="Go 1.27+" src="https://img.shields.io/badge/go-1.27%2B-00ADD8.svg">
  <a href="https://github.com/bbjbc/devberth/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/bbjbc/devberth/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <img alt="Linux · macOS · Windows" src="https://img.shields.io/badge/platform-linux%20%7C%20macos%20%7C%20windows-lightgrey.svg">
  <img alt="Status: early development" src="https://img.shields.io/badge/status-early%20development-orange.svg">
</p>

<p align="center">
  <a href="README.md">English</a> · <b>한국어</b>
</p>

---

개발 서버 하나 띄우려고 해도 실행 명령을 다시 찾아보고, 포트가 겹치지 않는지 확인하고, 지금 어느 worktree에
있는지 따져 봐야 합니다. 띄운 뒤에는 터미널을 닫으면 안 되고요.

**devberth**는 등록한 폴더에서 실행할 수 있는 개발 서버를 찾아 줍니다. 실행 버튼을 누르면 비어 있는 포트로
서버를 띄우고, 로그 확인과 종료도 한 화면에서 할 수 있습니다. 웹 화면과 CLI를 모두 제공하고, 개인 PC와
팀 공용 개발 서버에서 똑같이 쓸 수 있습니다.

## 목차

- [주요 기능](#주요-기능)
- [시작하기](#시작하기)
- [지원 프레임워크](#지원-프레임워크)
- [CLI](#cli)
- [설정](#설정)
- [동작 원리](#동작-원리)
- [보안](#보안)
- [소스 빌드](#소스-빌드)
- [로드맵](#로드맵)
- [기여](#기여)
- [라이선스](#라이선스)

## 주요 기능

- **설정 없이 찾기**: Next.js, Nuxt, React Router, Vite(SvelteKit), VitePress, Astro, Angular, Docusaurus, Gatsby, Storybook, Node 서버, FastAPI, Django, Flask, Rails 프로젝트를 자동으로 찾습니다.
  감지 규칙은 YAML 파일(레시피)이라서, 새 프레임워크는 레시피 파일 하나만 추가하면 됩니다.
- **worktree 지원**: 같은 앱이 여러 worktree에 있으면 카드 하나로 합쳐 보여 주고, 실행할 worktree를 고를 수 있습니다.
- **포트 자동 배정**: 앱마다 쓸 포트 범위가 있고, 그중 비어 있는 포트로 실행합니다.
- **깔끔한 종료**: `pnpm`, `uv` 같은 실행 도구와 그 아래에서 뜬 프로세스까지 모두 종료합니다.
- **재시작해도 유지**: devberth나 터미널을 꺼도 서버는 그대로 돌고, devberth를 다시 켜면 실행 중인 서버를 그대로 이어서 관리합니다.
- **API 주소 연결**: 웹 앱을 실행할 때 붙을 API를 고르면, `VITE_API_BASE_URL` 같은 API 주소 변수를 자동으로 채워 줍니다.
- **토글**: `AUTH_DISABLED=true`처럼 자주 쓰는 환경 변수 조합을 실행할 때마다 켜고 끌 수 있습니다.
- **그룹 실행**: API 서버와 웹 앱처럼 같이 쓰는 앱을 한 번에 실행합니다.
- **포트 현황**: 이 컴퓨터에서 사용 중인 포트와 그 포트를 쓰는 계정을 보여 줍니다. 다른 계정의 포트는 보기만 할 수 있습니다.
- **AI 에이전트와 함께 쓰기**: 에이전트도 같은 CLI로 서버를 실행합니다. 에이전트가 띄우고 잊은 서버도 화면에서 확인하고 끌 수 있습니다.

## 시작하기

[최신 릴리스](https://github.com/bbjbc/devberth/releases/latest)에서 내 OS에 맞는 압축 파일을 받아 풀고,
`devberth`(Windows는 `devberth.exe`)를 `PATH`에 있는 폴더에 넣으세요.
Linux·macOS·Windows용 파일(amd64, arm64)을 모두 제공합니다.

저장소가 모여 있는 폴더를 등록한 뒤 웹 화면(http://127.0.0.1:5190)을 엽니다.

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

`devberth`는 화면을 백그라운드로 띄우고 바로 프롬프트를 돌려줍니다. 터미널이나 SSH 접속을 닫아도 화면은 계속 떠 있고,
주소를 잊었으면 `devberth`를 다시 치면 됩니다. 끌 때는 화면의 전원 버튼이나 `devberth quit`을 씁니다.
화면만 꺼지고, 띄워 둔 서버는 계속 실행됩니다. 팀이 같이 쓰는 서버에서는 `devberth --host 0.0.0.0`으로 켜고,
출력된 링크를 내 컴퓨터의 브라우저에서 엽니다.

새 버전이 나오면 `devberth update`를 실행하세요. 내 OS에 맞는 파일을 받아 릴리스의 `checksums.txt`로 검증한 뒤
실행 파일을 바꾸고, 화면이 떠 있었다면 같은 주소로 다시 켭니다. `devberth update --check`는 새 버전이 있는지만 알려 줍니다.
새 버전이 나오면 웹 화면에도 알림이 뜹니다. devberth가 GitHub에 6시간에 한 번까지만 묻고, 개발 빌드이거나
`config.json`에 `"update_check": false`를 적어 두면 묻지 않습니다.

웹 화면에는 앱마다 카드가 하나씩 있습니다. 포트를 고르고(추천 포트를 그대로 써도 됩니다) **실행**을 누르면
로그 창이 열리고, 카드에 실행 중인 서버가 나타납니다. 거기서 브라우저로 열거나, 로그를 보거나, 종료할 수 있습니다.
내 컴퓨터에서 쓸 때는 폴더 선택 창으로 폴더를 등록할 수도 있습니다.

터미널에서는 이렇게 씁니다.

```bash
devberth ls                       # 찾은 앱과 실행 중인 서버 보기
devberth up shop-web              # 비어 있는 포트로 실행
devberth logs shop-web -f         # 로그 실시간으로 보기
devberth down shop-web            # 종료
```

## 지원 프레임워크

| 레시피       | 이런 프로젝트를 찾습니다                                   | 기본 포트   |
|--------------|------------------------------------------------------------|-------------|
| Next.js      | `dev`나 `docs:dev` 스크립트에 `next`가 있음                  | 3000–3009   |
| Nuxt         | `dev`나 `docs:dev` 스크립트에 `nuxt dev`가 있음              | 3010–3019   |
| React Router | `dev` 스크립트에 `react-router dev`가 있음                   | 5220–5229   |
| Vite         | `dev` 스크립트에 `vite`가 있음 (SvelteKit의 `vite dev` 포함)  | 5196–5205   |
| VitePress    | `dev`나 `docs:dev` 스크립트에 `vitepress`가 있음             | 5210–5219   |
| Astro        | `dev`나 `docs:dev` 스크립트에 `astro`가 있음                 | 4321–4330   |
| Angular      | `start`나 `dev` 스크립트에 `ng serve`가 있음                 | 4200–4209   |
| Docusaurus   | `start`·`dev`·`docs:dev` 스크립트에 `docusaurus start`가 있음 | 3020–3029   |
| Gatsby       | `develop`·`dev`·`start` 스크립트에 `gatsby develop`이 있음    | 8100–8109   |
| Storybook    | `storybook` 스크립트에 `storybook dev`가 있음                | 6006–6015   |
| FastAPI      | `app/main.py` 또는 `main.py`에 `FastAPI(`가 있음             | 8000–8009   |
| Django       | `manage.py`에 `DJANGO_SETTINGS_MODULE`이 있음                | 8010–8019   |
| Flask        | `app.py`·`wsgi.py`·`main.py`에 `Flask(`가 있음               | 5050–5059   |
| Rails        | `Gemfile`에 `gem "rails"`가 있음                             | 3030–3039   |
| Node         | `dev` 스크립트가 `node` / `nodemon` / `tsx` / `bun`으로 실행됨 | 3100–3109   |

Python 앱(FastAPI, Django, Flask)은 [`uv`](https://docs.astral.sh/uv/)로, Rails는 Bundler로 실행하므로 미리 설치되어 있어야 합니다.

그 밖에 이런 것도 자동으로 처리합니다.

- 잠금 파일을 보고 `pnpm`, `yarn`, `bun`, `npm` 중 맞는 패키지 매니저를 씁니다. 모노레포 루트에 있는 잠금 파일도 인식합니다.
- `node_modules`가 없으면 패키지를 먼저 설치하고 실행합니다.
- `uv`로 실행할 Python 버전은 `Dockerfile`을 보고 정합니다. `.python-version` 파일이 있으면 그 버전을 씁니다.
- FastAPI 앱에 `pyproject.toml`이 없고 `requirements.txt`만 있으면, `uv`가 그 패키지를 설치하고 실행합니다.
- VitePress 사이트가 설정 파일에 포트를 고정해 두었으면(`vite: { server: { port } }`) 그 포트를 씁니다. VitePress에서는 이 설정이 `--port`보다 우선하기 때문입니다.
- `turbo`, `concurrently`처럼 여러 앱을 한꺼번에 띄우는 스크립트나, `tsup --watch` 같은 라이브러리 빌드 스크립트는 앱으로 치지 않습니다.
- `.env`에 `VITE_API_URL` 같은 변수가 있으면, 카드에 API를 고르는 칸이 생깁니다.

레시피는 [`recipes/`](recipes)에 있습니다. `<설정 폴더>/recipes/`에 YAML 파일을 넣으면 새 프레임워크를 추가하거나,
`id`가 같은 기본 레시피를 내 것으로 바꿀 수 있습니다.

## CLI

```text
devberth [serve] [--host H] [--port P] [--no-open] [--fg]
                                                    웹 화면을 백그라운드로 실행
                                                    (--fg: 지금 터미널에서 실행)
devberth quit [--port P]                            웹 화면 끄기 (서버는 계속 실행)
devberth update [--check]                           최신 릴리스로 업데이트 (화면도 다시 켬)
devberth ls [--json]                                찾은 앱과 실행 중인 서버 보기
devberth up <앱|그룹> [-p 포트] [--wt worktree] [--toggle 이름]... [--link API:포트] [--dry-run]
devberth down <앱[:포트]|id>                         서버 종료 (이미 꺼진 서버는 기록만 삭제)
devberth logs <앱[:포트]|id> [-f] [-n 줄 수]         로그 보기
devberth ports [--json]                             사용 중인 포트와 계정 보기
devberth roots [add|rm 폴더]                         등록한 폴더 보기·추가·삭제
devberth version
```

```bash
# 포트, worktree, 토글을 정하고 실행 중인 API에 연결해서 실행
devberth up shop-web -p 5199 --wt feature-login --toggle no-auth --link shop-api:8000

# 실제로 실행하지 않고 어떤 명령이 실행될지만 확인
devberth up shop-api --dry-run
```

## 설정

자동으로 찾은 결과가 부족하면 저장소 루트에 `devberth.json`을 만들어 커밋하세요. 팀원 모두 같은 설정으로 실행합니다.
이 파일에 적은 값만 자동 감지 결과를 덮어쓰고, 적지 않은 값은 감지된 값을 그대로 씁니다.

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

| 항목       | 설명                                                              |
|------------|-------------------------------------------------------------------|
| `dir`      | 앱 폴더. 저장소 루트 기준 경로                                      |
| `cmd`      | 실행 명령. 자동으로 찾지 못한 폴더에 적으면 앱이 새로 추가됩니다      |
| `ports`    | 쓸 포트 범위 `[시작, 끝]`. 포트 하나만 적어도 됩니다                  |
| `env`      | 실행할 때 추가할 환경 변수                                          |
| `toggles`  | 실행할 때마다 켜고 끌 환경 변수 조합                                 |
| `link`     | 웹 앱이 붙을 API와, 그 주소를 넣을 변수 이름·주소 형식                |
| `disabled` | 자동으로 찾은 앱을 목록에서 숨김                                     |
| `groups`   | 함께 실행할 앱 목록. `devberth up <그룹>`이나 화면의 그룹 버튼으로 실행 |

명령과 값에 쓸 수 있는 변수: `{port}`, `{host}`, `{bind}`, `{origins:web}`(웹 앱 주소 목록, 쉼표로 구분),
`{origins:web:json}`(같은 목록을 JSON 배열로)

**설정 우선순위**(뒤로 갈수록 우선): 자동 감지 → 저장소의 `devberth.json` → 개인 설정

개인 설정은 설정 폴더의 `config.json`에 저장됩니다. 등록한 폴더(`roots`), 화면 주소(`host`, `port`),
폴더를 몇 단계까지 찾을지(`depth`)를 정하고, `apps`와 `groups`도 같은 형식으로 덮어쓸 수 있습니다.
이 파일과 직접 추가한 레시피는 고치면 다시 켜지 않아도 다음 스캔부터 반영됩니다. `host`와 `port`만 다시 켜야 반영됩니다. `--host 0.0.0.0`으로 켰을 때 CLI로 실행한 앱의 링크에는
이 컴퓨터의 내부망 IP가 들어갑니다. 다른 이름을 쓰려면 `public_host`를 적습니다.

| OS            | 설정 폴더                                   | 실행 기록·로그 폴더                            |
|---------------|---------------------------------------------|------------------------------------------------|
| Linux / macOS | `$XDG_CONFIG_HOME/devberth` 또는 `~/.config/devberth` | `$XDG_STATE_HOME/devberth` 또는 `~/.local/state/devberth` |
| Windows       | `%AppData%\devberth`                        | `%LOCALAPPDATA%\devberth`                      |

## 동작 원리

devberth는 systemd 같은 서비스 관리 도구 없이 직접 서버를 관리합니다. 그래서 OS가 달라도 같은 방식으로 동작합니다.
화면도 `devberth serve --fg`로 아래 헬퍼와 같은 방식으로 터미널에서 떼어 내 실행하고, 출력은 실행 기록 폴더의 `devberth.log`에 남깁니다.
로그아웃할 때 사용자 프로세스를 모두 끄는 Linux(systemd-logind `KillUserProcesses=yes`)에서는 `loginctl enable-linger`를 한 번 실행해 두세요.
서버를 하나 실행할 때마다 작은 헬퍼 프로세스(`devberth _run`)가 따로 떠서, 그 서버의 로그와 하위 프로세스를 맡습니다.

- **Linux / macOS**: 헬퍼를 새 세션(`setsid`)으로 띄웁니다. 종료할 때는 프로세스 그룹 전체에 `SIGTERM`을 보내고,
  그래도 남아 있으면 `SIGKILL`로 정리합니다.
- **Windows**: 헬퍼를 Job Object에 넣고 kill-on-close를 켜 둡니다. 종료할 때는 Job을 통째로 끝냅니다.

서버마다 헬퍼의 pid와 **프로세스 시작 시각**을 적은 기록 파일(`<앱>--<포트>.json`)이 남습니다.
devberth를 다시 켜면 이 파일로 실행 중인 서버를 다시 찾습니다. pid만 보지 않고 시작 시각까지 비교하기 때문에,
같은 pid를 물려받은 엉뚱한 프로세스를 내 서버로 착각하지 않습니다.
로그는 실행할 때마다 새 파일에 쓰고, 바로 이전 실행의 로그는 `<로그>.1`로 남겨 둡니다.

Claude Code 같은 AI 코딩 에이전트가 자기 세션을 위해 설정한 환경 변수(`CLAUDECODE`, `AI_AGENT` 등)는
개발 서버로 넘기지 않습니다.

## 보안

devberth는 명령을 실행하는 도구라서 기본값을 안전한 쪽으로 정했습니다.

- 기본으로는 내 컴퓨터(`127.0.0.1`)에서만 화면에 접속할 수 있습니다. 다른 곳에서도 열려면 `--host`를 지정합니다.
- 외부에서 접속할 수 있게 열면 모든 API 요청에 접속 토큰이 필요합니다. 토큰은 설정 폴더에 본인만 읽을 수 있게(`0600`)
  저장되고, devberth를 켤 때 터미널에 나오는 주소 끝에 `#t=…`로 붙어 있습니다.
- 내 컴퓨터에서만 열었을 때는 요청의 `Host` 헤더가 `localhost`나 `127.0.0.1`인지 확인합니다. 다른 사이트가
  DNS rebinding으로 화면을 호출하지 못하게 막기 위해서입니다.
- 서버를 실행하거나 끄는 요청은 같은 화면에서 보낸 JSON `POST`만 받습니다. CSRF를 막기 위해서입니다.
- 등록한 폴더 안에 있는 앱만 실행하고, root 계정으로 실행하면 거부합니다.
- 다른 계정이 쓰는 포트는 계정 이름과 포트 번호만 보여 주고, 실행 명령이나 폴더 경로는 보여 주지 않습니다.

## 소스 빌드

준비물: Go 1.27 이상, Node.js 22 이상, pnpm

```bash
git clone https://github.com/bbjbc/devberth.git
cd devberth
make build        # 웹 화면을 빌드하고 bin/에 실행 파일을 만듭니다
```

웹 화면은 [`web/`](web)에 있는 React 앱입니다. 빌드 결과(`web/dist`)는 실행 파일 안에 함께 들어갑니다.
`go build ./cmd/devberth`만 해도 실행 파일은 만들어집니다. 이때는 CLI 기능은 모두 쓸 수 있지만,
브라우저에는 화면 대신 "화면이 빌드되지 않았다"는 안내만 나옵니다.

웹 화면을 개발할 때는 이렇게 띄웁니다.

```bash
devberth serve --fg --no-open   # API 서버 (5190 포트)
pnpm --dir web dev           # 수정하면 바로 반영되는 개발 화면 (http://localhost:5189)
make test                    # Go 테스트, 타입 검사, Biome 린트, 화면 테스트
```

푸시할 때마다 Linux·macOS·Windows에서 Go 테스트가 돌아갑니다. `v*` 태그를 올리면
[GoReleaser](https://goreleaser.com)가 릴리스를 만듭니다([`.goreleaser.yaml`](.goreleaser.yaml) 참고).
릴리스 노트는 [`.github/release-notes/<태그>.md`](.github/release-notes)에 직접 쓰고, 뒤에 공통 설치 안내(`_install.md`)가 붙습니다.
태그를 푸시하기 전에 이 파일을 커밋해 두어야 하며, 없으면 릴리스가 멈춥니다.

## 로드맵

- [x] 레시피로 앱 찾기, worktree, 실행·종료, 로그, 포트 현황, 웹 화면(영어/한국어)
- [x] Linux·macOS·Windows 자동 테스트(CI), GoReleaser로 릴리스
- [ ] Homebrew, winget, Scoop
- [ ] `devberth service install`: 로그인할 때 자동 실행 (systemd, launchd, 작업 스케줄러)
- [ ] 직접 띄운 서버를 devberth로 가져오기
- [x] 레시피 추가: Nuxt, React Router, VitePress, Angular, Docusaurus, Gatsby, Django, Flask, Rails
- [ ] 레시피 추가: Go(air), Spring Boot
- [ ] 여러 서버의 devberth를 한 화면에서 관리

## 기여

새 레시피를 추가하는 게 가장 쉬운 기여 방법입니다. [`recipes/`](recipes)에서 비슷한 레시피를 복사해
`match`와 `run`만 고친 뒤 PR을 보내 주세요. 버그를 제보할 때 `devberth ls --json` 결과를 같이 붙여 주시면
원인을 훨씬 빨리 찾을 수 있습니다.

코드를 보내기 전에는 `make test`를 꼭 돌려 주세요.

## 라이선스

[MIT](LICENSE)
