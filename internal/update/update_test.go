package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		tag, cur string
		want     bool
	}{
		{"v0.1.4", "v0.1.3", true},
		{"v0.2.0", "v0.1.9", true},
		{"v0.1.10", "v0.1.9", true},
		{"v0.1.3", "v0.1.3", false},
		{"v0.1.2", "v0.1.3", false},
		{"v0.1.4", "dev", false}, // never "update" a development build by accident
		{"v0.1.4", "v0.1.4-snapshot", false},
		{"nonsense", "v0.1.3", false},
	}
	for _, c := range cases {
		if got := Newer(c.tag, c.cur); got != c.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.tag, c.cur, got, c.want)
		}
	}
}

func TestArchiveName(t *testing.T) {
	if got := ArchiveName("v0.1.4", "windows", "amd64"); got != "devberth_0.1.4_windows_amd64.zip" {
		t.Error(got)
	}
	if got := ArchiveName("v0.1.4", "linux", "arm64"); got != "devberth_0.1.4_linux_arm64.tar.gz" {
		t.Error(got)
	}
}

// archive builds a release archive the way GoReleaser does: the binary inside a folder.
func archive(t *testing.T, name, goos string, bin []byte) []byte {
	t.Helper()
	dir := strings.TrimSuffix(strings.TrimSuffix(name, ".zip"), ".tar.gz")
	exe := "devberth"
	if goos == "windows" {
		exe += ".exe"
	}
	var buf bytes.Buffer
	if strings.HasSuffix(name, ".zip") {
		zw := zip.NewWriter(&buf)
		for _, f := range []struct {
			path string
			data []byte
		}{{dir + "/README.md", []byte("readme")}, {dir + "/" + exe, bin}} {
			w, err := zw.Create(f.path)
			if err != nil {
				t.Fatal(err)
			}
			_, _ = w.Write(f.data)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: dir + "/", Typeflag: tar.TypeDir, Mode: 0o755})
	_ = tw.WriteHeader(&tar.Header{Name: dir + "/" + exe, Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(bin))})
	_, _ = tw.Write(bin)
	_ = tw.Close()
	_ = gz.Close()
	return buf.Bytes()
}

func TestExtract(t *testing.T) {
	for _, goos := range []string{"windows", "linux"} {
		name := ArchiveName("v1.0.0", goos, "amd64")
		got, err := Extract(archive(t, name, goos, []byte("new binary")), name, goos)
		if err != nil || string(got) != "new binary" {
			t.Errorf("%s: got %q, %v", goos, got, err)
		}
	}
}

// fakeGitHub serves a "latest release" with this platform's archive and checksums.
func fakeGitHub(t *testing.T, tag string, bin []byte, corrupt bool) *httptest.Server {
	t.Helper()
	name := ArchiveName(tag, runtime.GOOS, runtime.GOARCH)
	arc := archive(t, name, runtime.GOOS, bin)
	sum := sha256.Sum256(arc)
	sums := hex.EncodeToString(sum[:]) + "  " + name + "\n"
	if corrupt {
		arc = append(arc, 0)
	}
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	mux.HandleFunc("/repos/"+Repo+"/releases/latest", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(Release{Tag: tag, Assets: []Asset{
			{Name: name, URL: srv.URL + "/dl/" + name},
			{Name: "checksums.txt", URL: srv.URL + "/dl/checksums.txt"},
		}})
	})
	mux.HandleFunc("/dl/"+name, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(arc) })
	mux.HandleFunc("/dl/checksums.txt", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(sums)) })
	t.Cleanup(srv.Close)
	return srv
}

func TestLatestDownloadReplace(t *testing.T) {
	srv := fakeGitHub(t, "v9.9.9", []byte("new binary"), false)
	c := &Client{API: srv.URL, UserAgent: "devberth-test"}
	r, err := c.Latest()
	if err != nil {
		t.Fatal(err)
	}
	if r.Tag != "v9.9.9" || !Newer(r.Tag, "v0.1.3") {
		t.Fatalf("tag %q", r.Tag)
	}
	bin, err := c.Download(r, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Fatal(err)
	}

	exe := filepath.Join(t.TempDir(), "devberth")
	if err := os.WriteFile(exe, []byte("old binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Replace(exe, bin); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "new binary" {
		t.Fatalf("binary is %q", b)
	}
	if _, err := os.Stat(exe + ".new"); !os.IsNotExist(err) {
		t.Error("temporary file left behind")
	}
	RemoveOld(exe)
	if _, err := os.Stat(exe + ".old"); !os.IsNotExist(err) {
		t.Error(".old not removed")
	}
}

func TestDownloadRefusesBadChecksum(t *testing.T) {
	srv := fakeGitHub(t, "v9.9.9", []byte("new binary"), true)
	c := &Client{API: srv.URL, UserAgent: "devberth-test"}
	r, err := c.Latest()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Download(r, runtime.GOOS, runtime.GOARCH); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("want a checksum error, got %v", err)
	}
}

func TestDownloadWithoutBuildForPlatform(t *testing.T) {
	srv := fakeGitHub(t, "v9.9.9", []byte("x"), false)
	c := &Client{API: srv.URL, UserAgent: "devberth-test"}
	r, _ := c.Latest()
	if _, err := c.Download(r, "plan9", "mips"); err == nil {
		t.Fatal("want an error for a platform without a build")
	}
}
