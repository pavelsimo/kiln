package cmd

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
)

const installScriptRelPath = "../docs/install.sh"

func fakeReleaseArchive(t *testing.T, scriptBody string) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	body := []byte(scriptBody)
	hdr := &tar.Header{
		Name: "kiln",
		Mode: 0o755,
		Size: int64(len(body)),
	}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}

	sum := sha256.Sum256(buf.Bytes())
	return buf.Bytes(), hex.EncodeToString(sum[:])
}

func runInstallScript(t *testing.T, extraEnv ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("sh", installScriptRelPath)
	env := make([]string, 0, len(os.Environ())+len(extraEnv))
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "KILN_") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, extraEnv...)
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestInstallScript(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skipf("install.sh targets linux/darwin, skipping on %s", runtime.GOOS)
	}
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not available")
	}

	archiveName := fmt.Sprintf("kiln_%s_%s.tar.gz", runtime.GOOS, runtime.GOARCH)
	archiveBytes, archiveSum := fakeReleaseArchive(t, "#!/bin/sh\necho 'kiln 0.2.0' >&2\n")

	t.Run("syntax check", func(t *testing.T) {
		cmd := exec.Command("sh", "-n", installScriptRelPath)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("sh -n failed: %v\n%s", err, out)
		}
	})

	t.Run("installs latest release and hints when dir not in PATH", func(t *testing.T) {
		var latestHits atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/releases/latest":
				latestHits.Add(1)
				http.Redirect(w, r, "/releases/tag/v0.2.0", http.StatusFound)
			case "/releases/tag/v0.2.0":
				w.WriteHeader(http.StatusOK)
			case "/releases/download/v0.2.0/checksums.txt", "/releases/latest/download/checksums.txt":
				if strings.HasPrefix(r.URL.Path, "/releases/latest/") {
					latestHits.Add(1)
				}
				fmt.Fprintf(w, "%s  %s\n", archiveSum, archiveName)
			case "/releases/download/v0.2.0/" + archiveName, "/releases/latest/download/" + archiveName:
				w.Write(archiveBytes)
			default:
				http.NotFound(w, r)
			}
		}))
		defer srv.Close()

		installDir := filepath.Join(t.TempDir(), "bin")
		out, err := runInstallScript(
			t,
			"KILN_REPO_URL="+srv.URL,
			"KILN_INSTALL_DIR="+installDir,
		)
		if err != nil {
			t.Fatalf("install.sh failed: %v\n%s", err, out)
		}
		if latestHits.Load() == 0 {
			t.Fatalf("expected /releases/latest to be requested")
		}
		if !strings.Contains(out, "not in your PATH") {
			t.Errorf("expected PATH hint in output, got:\n%s", out)
		}

		binPath := filepath.Join(installDir, "kiln")
		wantInstalled := fmt.Sprintf("Installed %s (kiln 0.2.0)", binPath)
		if !strings.Contains(out, wantInstalled) {
			t.Errorf("expected %q in output, got:\n%s", wantInstalled, out)
		}

		got, err := exec.Command(binPath, "version").CombinedOutput()
		if err != nil {
			t.Fatalf("running installed binary failed: %v\n%s", err, got)
		}
		if strings.TrimSpace(string(got)) != "kiln 0.2.0" {
			t.Fatalf("unexpected binary output: %q", string(got))
		}
	})

	t.Run("installs pinned version without v prefix and omits PATH hint when in PATH", func(t *testing.T) {
		var latestHits atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/releases/latest":
				latestHits.Add(1)
				http.NotFound(w, r)
			case "/releases/download/v0.2.0/checksums.txt":
				fmt.Fprintf(w, "%s  %s\n", archiveSum, archiveName)
			case "/releases/download/v0.2.0/" + archiveName:
				w.Write(archiveBytes)
			default:
				http.NotFound(w, r)
			}
		}))
		defer srv.Close()

		installDir := filepath.Join(t.TempDir(), "bin")
		out, err := runInstallScript(
			t,
			"KILN_REPO_URL="+srv.URL,
			"KILN_INSTALL_DIR="+installDir+"/",
			"KILN_VERSION=0.2.0",
			"PATH="+installDir+":"+os.Getenv("PATH"),
		)
		if err != nil {
			t.Fatalf("install.sh failed: %v\n%s", err, out)
		}
		if latestHits.Load() != 0 {
			t.Fatalf("expected /releases/latest not to be requested when KILN_VERSION is set")
		}
		if strings.Contains(out, "not in your PATH") {
			t.Errorf("did not expect PATH hint when installDir is in PATH, got:\n%s", out)
		}
	})

	t.Run("replaces existing binary cleanly", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/releases/download/v0.2.0/checksums.txt":
				fmt.Fprintf(w, "%s  %s\n", archiveSum, archiveName)
			case "/releases/download/v0.2.0/" + archiveName:
				w.Write(archiveBytes)
			default:
				http.NotFound(w, r)
			}
		}))
		defer srv.Close()

		installDir := t.TempDir()
		existing := filepath.Join(installDir, "kiln")
		if err := os.WriteFile(existing, []byte("#!/bin/sh\necho 'kiln v0.1.0'\n"), 0o755); err != nil {
			t.Fatal(err)
		}

		out, err := runInstallScript(
			t,
			"KILN_REPO_URL="+srv.URL,
			"KILN_INSTALL_DIR="+installDir,
			"KILN_VERSION=v0.2.0",
		)
		if err != nil {
			t.Fatalf("upgrade failed: %v\n%s", err, out)
		}

		got, err := exec.Command(existing, "version").CombinedOutput()
		if err != nil {
			t.Fatalf("running upgraded binary failed: %v\n%s", err, got)
		}
		if strings.TrimSpace(string(got)) != "kiln 0.2.0" {
			t.Fatalf("expected upgraded binary, got %q", string(got))
		}

		entries, err := os.ReadDir(installDir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 1 || entries[0].Name() != "kiln" {
			t.Fatalf("expected only kiln in installDir, got %d entries", len(entries))
		}
	})

	t.Run("rejects checksum mismatch", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/releases/download/v0.2.0/checksums.txt":
				fmt.Fprintf(w, "%s  %s\n", strings.Repeat("0", 64), archiveName)
			case "/releases/download/v0.2.0/" + archiveName:
				w.Write(archiveBytes)
			default:
				http.NotFound(w, r)
			}
		}))
		defer srv.Close()

		installDir := filepath.Join(t.TempDir(), "bin")
		out, err := runInstallScript(
			t,
			"KILN_REPO_URL="+srv.URL,
			"KILN_INSTALL_DIR="+installDir,
			"KILN_VERSION=v0.2.0",
		)
		if err == nil {
			t.Fatalf("expected checksum mismatch to fail, output:\n%s", out)
		}
		if !strings.Contains(strings.ToLower(out), "checksum") {
			t.Errorf("expected checksum error message, got:\n%s", out)
		}
		if _, statErr := os.Stat(filepath.Join(installDir, "kiln")); !os.IsNotExist(statErr) {
			t.Fatalf("expected kiln not to be installed on checksum mismatch")
		}
	})

	t.Run("fails when archive is missing from checksums.txt", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/releases/download/v0.2.0/checksums.txt":
				fmt.Fprintln(w, "deadbeef  kiln_other_arch.tar.gz")
			case "/releases/download/v0.2.0/" + archiveName:
				w.Write(archiveBytes)
			default:
				http.NotFound(w, r)
			}
		}))
		defer srv.Close()

		installDir := filepath.Join(t.TempDir(), "bin")
		out, err := runInstallScript(
			t,
			"KILN_REPO_URL="+srv.URL,
			"KILN_INSTALL_DIR="+installDir,
			"KILN_VERSION=v0.2.0",
		)
		if err == nil {
			t.Fatalf("expected missing checksum entry to fail, output:\n%s", out)
		}
		if !strings.Contains(strings.ToLower(out), "checksum") {
			t.Errorf("expected checksum error message, got:\n%s", out)
		}
		if _, statErr := os.Stat(filepath.Join(installDir, "kiln")); !os.IsNotExist(statErr) {
			t.Fatalf("expected kiln not to be installed when checksum entry is missing")
		}
	})
}
