package selfupdate

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Keep both proxy and direct GitHub requests on the fixture server.
type releaseTransport struct{ server *httptest.Server }

func (tr releaseTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.URL.Scheme = "http"
	if r.URL.Host != tr.server.Listener.Addr().String() {
		r.URL.Path = "/" + r.URL.Host + "/" + path.Base(r.URL.Path)
	}
	r.URL.Host = tr.server.Listener.Addr().String()
	return tr.server.Client().Transport.RoundTrip(r)
}

func testUpdater(t *testing.T, handler http.HandlerFunc) *Updater {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	exe := filepath.Join(t.TempDir(), "opsvault")
	if err := os.WriteFile(exe, []byte("original"), 0755); err != nil {
		t.Fatal(err)
	}
	u := New(Options{
		OS: "linux", Arch: "amd64", CurrentVersion: "v1.0.0", TargetTag: "v1.0.1",
		ExecutablePath: exe, Proxies: []string{"https://mirror.test/"},
		HTTPClient: &http.Client{Transport: releaseTransport{server}, Timeout: 3 * time.Second},
	})
	u.policy.window = 150 * time.Millisecond
	u.policy.probeTimeout = time.Second
	return u
}

func checkInstalled(t *testing.T, u *Updater, want []byte) {
	t.Helper()
	got, err := os.ReadFile(u.opts.ExecutablePath)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("installed binary size %d, want %d, err=%v", len(got), len(want), err)
	}
	files, err := os.ReadDir(filepath.Dir(u.opts.ExecutablePath))
	if err != nil || len(files) != 1 {
		t.Fatalf("unexpected leftovers: %v, %v", files, err)
	}
}

func checksum(name string, data []byte) string {
	return fmt.Sprintf("%x  %s\n", sha256.Sum256(data), name)
}

func makeArchive(t *testing.T, member string, payload []byte, windows bool) []byte {
	t.Helper()
	var buf bytes.Buffer
	if windows {
		z := zip.NewWriter(&buf)
		f, err := z.Create(member)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write(payload); err != nil {
			t.Fatal(err)
		}
		if err = z.Close(); err != nil {
			t.Fatal(err)
		}
	} else {
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		for _, file := range []string{"configs/default.yaml", member} {
			if err := tw.WriteHeader(&tar.Header{Name: file, Mode: 0755, Size: int64(len(payload))}); err != nil {
				t.Fatal(err)
			}
			if _, err := tw.Write(payload); err != nil {
				t.Fatal(err)
			}
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := gz.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return buf.Bytes()
}

func TestUpgradePrefersReleaseArchive(t *testing.T) {
	for _, tc := range []struct{ os, arch, archive, member, binary string }{
		{"linux", "amd64", "opsvault-linux-amd64-v1.0.1.tar.gz", "opsvault-linux-amd64/opsvault", "opsvault-linux-amd64"},
		{"darwin", "arm64", "opsvault-darwin-arm64-v1.0.1.tar.gz", "opsvault-darwin-arm64/opsvault", "opsvault-darwin-arm64"},
		{"windows", "amd64", "opsvault-windows-amd64-v1.0.1.zip", "opsvault-windows-amd64/opsvault.exe", "opsvault-windows-amd64.exe"},
	} {
		t.Run(tc.os, func(t *testing.T) {
			payload := bytes.Repeat([]byte("binary"), 9000)
			packed := makeArchive(t, tc.member, payload, tc.os == "windows")
			u := testUpdater(t, func(w http.ResponseWriter, r *http.Request) {
				switch path.Base(r.URL.Path) {
				case "checksums.txt":
					io.WriteString(w, checksum(tc.archive, packed)+checksum(tc.binary, payload))
				case tc.archive:
					w.Write(packed) // Mirrors may ignore Range.
				default:
					t.Errorf("unexpected asset %s", r.URL.Path)
					http.NotFound(w, r)
				}
			})
			u.opts.OS, u.opts.Arch = tc.os, tc.arch
			var done []ProgressEvent
			u.opts.OnProgress = func(ev ProgressEvent) {
				if ev.Done {
					done = append(done, ev)
				}
			}
			if _, err := u.Run(); err != nil {
				t.Fatal(err)
			}
			if len(done) != 1 || done[0].Downloaded != int64(len(packed)) {
				t.Fatalf("progress: %+v", done)
			}
			checkInstalled(t, u, payload)
		})
	}
}

func TestParallelSpeedProbe(t *testing.T) {
	payload := bytes.Repeat([]byte("a"), 2*probeBytes)
	slowStarted := make(chan struct{})
	slowCanceled := make(chan struct{})
	u := testUpdater(t, func(w http.ResponseWriter, r *http.Request) {
		if path.Base(r.URL.Path) == "checksums.txt" {
			io.WriteString(w, checksum("opsvault-linux-amd64", payload))
			return
		}
		if r.Header.Get("Range") != "" {
			if r.Header.Get("Range") != "bytes=0-65535" {
				t.Errorf("unexpected Range %q", r.Header.Get("Range"))
			}
			w.WriteHeader(http.StatusPartialContent)
			if strings.HasPrefix(r.URL.Path, "/mirror.test/") {
				w.Write(payload[:1])
				w.(http.Flusher).Flush()
				close(slowStarted)
				<-r.Context().Done()
				close(slowCanceled)
				return
			}
			select {
			case <-slowStarted:
			case <-r.Context().Done():
				return
			}
			w.Write(payload[:probeBytes])
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/github.com/") {
			t.Errorf("chose slow source %s", r.URL.Path)
		}
		select {
		case <-slowCanceled:
			t.Error("waited for the slow probe before downloading")
		default:
		}
		w.Write(payload)
	})
	if _, err := u.Run(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-slowCanceled:
	case <-time.After(time.Second):
		t.Fatal("outstanding probe not canceled")
	}
	checkInstalled(t, u, payload)
}

func TestSwitchDuringDownload(t *testing.T) {
	for _, mode := range []string{"stall", "body stall", "trickle", "bad checksum"} {
		t.Run(mode, func(t *testing.T) {
			payload := bytes.Repeat([]byte("b"), probeBytes)
			primaryStarted := make(chan struct{})
			var fallback atomic.Int32
			u := testUpdater(t, func(w http.ResponseWriter, r *http.Request) {
				primary := strings.HasPrefix(r.URL.Path, "/mirror.test/")
				if path.Base(r.URL.Path) == "checksums.txt" {
					io.WriteString(w, checksum("opsvault-linux-amd64", payload))
					return
				}
				if r.Header.Get("Range") != "" {
					if !primary {
						select {
						case <-primaryStarted:
						case <-r.Context().Done():
							return
						}
					}
					w.Write(payload)
					return
				}
				if !primary {
					fallback.Add(1)
					w.Write(payload)
					return
				}
				close(primaryStarted)
				switch mode {
				case "stall":
					<-r.Context().Done()
				case "body stall":
					w.Write(payload[:1])
					w.(http.Flusher).Flush()
					<-r.Context().Done()
				case "bad checksum":
					io.WriteString(w, "corrupt binary")
				case "trickle":
					ticker := time.NewTicker(10 * time.Millisecond)
					defer ticker.Stop()
					for {
						select {
						case <-r.Context().Done():
							return
						case <-ticker.C:
							io.WriteString(w, "x")
							w.(http.Flusher).Flush()
						}
					}
				}
			})
			start := time.Now()
			if _, err := u.Run(); err != nil {
				t.Fatal(err)
			}
			if fallback.Load() != 1 || time.Since(start) > 2*time.Second {
				t.Fatal("expected prompt switch to backup")
			}
			checkInstalled(t, u, payload)
		})
	}
}

func TestOnlyAvailableMirrorCanBeSlow(t *testing.T) {
	primaryStarted := make(chan struct{})
	u := testUpdater(t, func(w http.ResponseWriter, r *http.Request) {
		if path.Base(r.URL.Path) == "checksums.txt" {
			io.WriteString(w, checksum("opsvault-linux-amd64", []byte("abc")))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/github.com/") {
			select {
			case <-primaryStarted:
			case <-r.Context().Done():
				return
			}
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Range") != "" {
			io.WriteString(w, "abc")
			return
		}
		close(primaryStarted)
		for _, c := range "abc" {
			fmt.Fprintf(w, "%c", c)
			w.(http.Flusher).Flush()
			time.Sleep(70 * time.Millisecond)
		}
	})
	if _, err := u.Run(); err != nil {
		t.Fatal(err)
	}
	checkInstalled(t, u, []byte("abc"))
}

func TestArchiveFallbackWithRangeUnsupported(t *testing.T) {
	const archive = "opsvault-linux-amd64-v1.0.1.tar.gz"
	const binary = "opsvault-linux-amd64"
	payload := []byte("fallback")
	var archiveRequests, rejected atomic.Int32
	u := testUpdater(t, func(w http.ResponseWriter, r *http.Request) {
		switch path.Base(r.URL.Path) {
		case "checksums.txt":
			io.WriteString(w, checksum(archive, []byte("missing"))+checksum(binary, payload))
		case archive:
			archiveRequests.Add(1)
			http.NotFound(w, r)
		case binary:
			if r.Header.Get("Range") != "" {
				rejected.Add(1)
				w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
				return
			}
			w.Write(payload)
		default:
			t.Errorf("unexpected asset: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	})
	if _, err := u.Run(); err != nil {
		t.Fatal(err)
	}
	if archiveRequests.Load() == 0 || rejected.Load() == 0 {
		t.Fatal("expected archive and Range attempts")
	}
	checkInstalled(t, u, payload)
}

func TestFailedUpgradeKeepsOriginal(t *testing.T) {
	const archive = "opsvault-linux-amd64-v1.0.1.tar.gz"
	const binary = "opsvault-linux-amd64"
	packed := makeArchive(t, binary+"/opsvault", []byte("bad"), false)
	wrongPath := makeArchive(t, "../opsvault", []byte("bad"), false)
	for _, tc := range []struct {
		name, manifest string
		data           []byte
	}{
		{"archive checksum mismatch", checksum(archive, []byte("another archive")), packed},
		{"binary checksum mismatch", checksum(archive, packed) + checksum(binary, []byte("good")), packed},
		{"malformed archive", checksum(archive, []byte("invalid")), []byte("invalid")},
		{"wrong member", checksum(archive, wrongPath), wrongPath},
		{"missing checksum entry", checksum("other", packed), packed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := testUpdater(t, func(w http.ResponseWriter, r *http.Request) {
				switch path.Base(r.URL.Path) {
				case "checksums.txt":
					io.WriteString(w, tc.manifest)
				case archive:
					w.Write(tc.data)
				default:
					http.NotFound(w, r)
				}
			})
			if _, err := u.Run(); err == nil {
				t.Fatal("expected upgrade failure")
			}
			checkInstalled(t, u, []byte("original"))
		})
	}
}

func TestCheckOnlyDoesNotProbeDownloads(t *testing.T) {
	u := testUpdater(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected download: %s", r.URL)
		http.NotFound(w, r)
	})
	u.opts.CheckOnly = true
	if result, err := u.Run(); err != nil || result.Updated {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	checkInstalled(t, u, []byte("original"))
}

func TestLegacyStandaloneWithoutManifest(t *testing.T) {
	u := testUpdater(t, func(w http.ResponseWriter, r *http.Request) {
		switch path.Base(r.URL.Path) {
		case "checksums.txt":
			http.NotFound(w, r)
		case "opsvault-linux-amd64":
			io.WriteString(w, "legacy")
		default:
			t.Errorf("unexpected asset: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	})
	if _, err := u.Run(); err != nil {
		t.Fatal(err)
	}
	checkInstalled(t, u, []byte("legacy"))
}
