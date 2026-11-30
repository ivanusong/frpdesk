//go:build server

package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestCLIUpdateRelease(t *testing.T) {
	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	tw := tar.NewWriter(gz)
	const payload = "updated executable"
	if err := tw.WriteHeader(&tar.Header{Name: "frpdesk", Mode: 0755, Size: int64(len(payload))}); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(tw, payload); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, current, digest, want string
		fail                        bool
	}{
		{"upgrade", "1.9.0", fmt.Sprintf("%x", sha256.Sum256(archive.Bytes())), payload, false},
		{"checksum mismatch", "1.9.0", strings.Repeat("a", 64), "original", true},
		{"equal", "1.10.0", "", "original", false},
		{"newer installed", "1.11.0", "", "original", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/latest":
					fmt.Fprintf(w, `{"tag_name":"v1.10.0","assets":[{"name":"frpdesk-1.10.0-linux-%s.tar.gz"},{"name":"frpdesk-cli-1.10.0-linux-%s.tar.gz","digest":"sha256:%s","browser_download_url":"http://%s/cli"}]}`, runtime.GOARCH, runtime.GOARCH, tc.digest, r.Host)
				case "/cli":
					w.Write(archive.Bytes())
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			exe := filepath.Join(t.TempDir(), "frpdesk")
			if err := os.WriteFile(exe, []byte("original"), 0755); err != nil {
				t.Fatal(err)
			}
			err := updateCLI(server.Client(), server.URL+"/latest", tc.current, exe, io.Discard)
			if (err != nil) != tc.fail {
				t.Fatalf("updateCLI returned %v", err)
			}
			data, err := os.ReadFile(exe)
			if err != nil || string(data) != tc.want {
				t.Fatalf("installed file = %q, %v", data, err)
			}
		})
	}
}

func TestCLIServiceLifecycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), serviceName)
	var calls []string
	ctl := func(args ...string) error {
		calls = append(calls, strings.Join(args, " "))
		return nil
	}
	opts := serveOptions{Host: "fe80::1%eth0", Port: 8081}
	for range 2 {
		if err := installService(path, "/opt/frp desk/frpdesk", opts, ctl); err != nil {
			t.Fatal(err)
		}
	}
	unit, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(unit), `serve --host "fe80::1%%eth0" --port 8081`) {
		t.Fatalf("generated unit = %s, %v", unit, err)
	}
	for range 2 {
		if err := uninstallService(path, ctl); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("uninstalled unit stat: %v", err)
	}
	want := []string{"daemon-reload", "enable --now frpdesk.service", "daemon-reload", "enable --now frpdesk.service", "disable --now frpdesk.service", "daemon-reload", "daemon-reload"}
	if !slices.Equal(calls, want) {
		t.Fatalf("systemctl calls = %v", calls)
	}
	if err := os.WriteFile(path, []byte("manual unit"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := installService(path, "/bin/frpdesk", opts, ctl); err == nil {
		t.Fatal("replaced hand-written unit")
	}
	if err := uninstallService(path, ctl); err == nil {
		t.Fatal("removed hand-written unit")
	}
}
