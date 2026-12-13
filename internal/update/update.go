// Package update replaces the devberth binary with the latest GitHub release.
//
// It downloads the archive for this OS and architecture, checks it against the
// release's checksums.txt, takes the binary out and swaps it in place of the running
// one. Windows does not allow overwriting a running program but does allow renaming
// it, so there the old binary is moved aside to "<exe>.old" and removed on a later run.
package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Repo is where releases are published.
const Repo = "bbjbc/devberth"

// Client talks to GitHub. The zero value uses the public API.
type Client struct {
	API       string // default https://api.github.com
	HTTP      *http.Client
	UserAgent string
}

// Release is the part of a GitHub release that matters here.
type Release struct {
	Tag    string  `json:"tag_name"`
	URL    string  `json:"html_url"`
	Assets []Asset `json:"assets"`
}

// Asset is one downloadable file of a release.
type Asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

func (c *Client) http() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: 2 * time.Minute}
}

func (c *Client) get(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", c.UserAgent)
	resp, err := c.http().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 200<<20))
}

// Latest returns the newest published release.
func (c *Client) Latest() (*Release, error) {
	api := c.API
	if api == "" {
		api = "https://api.github.com"
	}
	b, err := c.get(api + "/repos/" + Repo + "/releases/latest")
	if err != nil {
		return nil, fmt.Errorf("look up the latest release: %w", err)
	}
	var r Release
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("look up the latest release: %w", err)
	}
	if r.Tag == "" {
		return nil, errors.New("look up the latest release: no tag in the answer")
	}
	return &r, nil
}

// ArchiveName is the release file for a version ("v0.1.4") on an OS and architecture.
func ArchiveName(tag, goos, goarch string) string {
	ext := "tar.gz"
	if goos == "windows" {
		ext = "zip"
	}
	return fmt.Sprintf("devberth_%s_%s_%s.%s", strings.TrimPrefix(tag, "v"), goos, goarch, ext)
}

// Download fetches this platform's archive and returns the devberth binary inside it,
// after checking the archive against checksums.txt.
func (c *Client) Download(r *Release, goos, goarch string) ([]byte, error) {
	name := ArchiveName(r.Tag, goos, goarch)
	var archiveURL, sumsURL string
	for _, a := range r.Assets {
		switch a.Name {
		case name:
			archiveURL = a.URL
		case "checksums.txt":
			sumsURL = a.URL
		}
	}
	if archiveURL == "" {
		return nil, fmt.Errorf("%s has no build for %s/%s", r.Tag, goos, goarch)
	}
	if sumsURL == "" {
		return nil, fmt.Errorf("%s has no checksums.txt", r.Tag)
	}
	sums, err := c.get(sumsURL)
	if err != nil {
		return nil, err
	}
	archive, err := c.get(archiveURL)
	if err != nil {
		return nil, err
	}
	if err := Verify(sums, name, archive); err != nil {
		return nil, err
	}
	return Extract(archive, name, goos)
}

// Verify checks data against its line in a checksums.txt ("<sha256>  <name>").
func Verify(sums []byte, name string, data []byte) error {
	for _, line := range strings.Split(string(sums), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && f[1] == name {
			sum := sha256.Sum256(data)
			if !strings.EqualFold(f[0], hex.EncodeToString(sum[:])) {
				return fmt.Errorf("%s does not match its checksum; not installing it", name)
			}
			return nil
		}
	}
	return fmt.Errorf("checksums.txt has no line for %s", name)
}

// Extract takes the devberth binary out of a release archive.
func Extract(archive []byte, name, goos string) ([]byte, error) {
	bin := "devberth"
	if goos == "windows" {
		bin += ".exe"
	}
	if strings.HasSuffix(name, ".zip") {
		zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return nil, err
		}
		for _, f := range zr.File {
			if filepath.Base(f.Name) == bin && !f.FileInfo().IsDir() {
				rc, err := f.Open()
				if err != nil {
					return nil, err
				}
				defer rc.Close()
				return io.ReadAll(rc)
			}
		}
		return nil, fmt.Errorf("%s has no %s", name, bin)
	}
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil, fmt.Errorf("%s has no %s", name, bin)
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag == tar.TypeReg && filepath.Base(h.Name) == bin {
			return io.ReadAll(tr)
		}
	}
}

// Replace puts data in place of the binary at exe, keeping its permissions.
func Replace(exe string, data []byte) error {
	st, err := os.Stat(exe)
	if err != nil {
		return err
	}
	tmp := exe + ".new"
	if err := os.WriteFile(tmp, data, st.Mode().Perm()); err != nil {
		return fmt.Errorf("cannot write next to %s (%w); install the new version by hand, or run the update with the rights to change that folder", exe, err)
	}
	if runtime.GOOS == "windows" {
		old := exe + ".old"
		_ = os.Remove(old) // left by an earlier update
		if err := os.Rename(exe, old); err != nil {
			os.Remove(tmp)
			return err
		}
		if err := os.Rename(tmp, exe); err != nil {
			_ = os.Rename(old, exe) // put the old one back
			os.Remove(tmp)
			return err
		}
		return nil
	}
	if err := os.Rename(tmp, exe); err != nil { // replacing a running binary is fine on Unix
		os.Remove(tmp)
		return err
	}
	return nil
}

// RemoveOld deletes the binary an earlier update moved aside (Windows), once nothing runs it.
func RemoveOld(exe string) {
	_ = os.Remove(exe + ".old")
}

// Newer reports whether tag is a later version than current. Development builds
// ("dev", or anything that is not vX.Y.Z) are never considered older.
func Newer(tag, current string) bool {
	a, ok1 := parse(tag)
	b, ok2 := parse(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

// parse reads "v1.2.3" (a "-suffix" is ignored).
func parse(v string) ([3]int, bool) {
	var out [3]int
	v, _, _ = strings.Cut(strings.TrimPrefix(v, "v"), "-")
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// IsRelease reports whether v looks like a released version rather than a development build.
func IsRelease(v string) bool {
	_, ok := parse(v)
	return ok
}
