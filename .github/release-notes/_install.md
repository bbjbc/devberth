## Install

Download the archive for your platform below, unpack it and put `devberth` (`devberth.exe` on Windows) on your `PATH`:

```bash
devberth roots add ~/dev   # Windows: devberth roots add C:\dev
devberth                   # http://127.0.0.1:5190, runs in the background
devberth quit              # stop the screen; servers keep running
```

Verify a download with `checksums.txt` (SHA-256).

| Platform | Status |
|----------|--------|
| Linux amd64 | Tested by hand (WSL2) and in CI |
| Windows amd64 | Tested by hand and in CI |
| macOS (Intel, Apple silicon) | Tested in CI |
| Linux / Windows arm64 | Built, not yet tested |

On macOS the binary is not notarized: if Gatekeeper blocks it, run `xattr -d com.apple.quarantine ./devberth` once.
