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

func TestCLIUserService(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("systemd service commands require Linux")
	}
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir)
	if err := os.WriteFile(filepath.Join(dir, "systemctl"), []byte("#!/bin/sh\necho \"$@\"\n"), 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "systemd", "user", serviceName)
	var out bytes.Buffer
	for _, tc := range []struct {
		args []string
		want []string
	}{
		{[]string{"install", "--user"}, []string{"daemon-reload", "enable --now frpdesk.service"}},
		{[]string{"--user", "status"}, []string{"status frpdesk.service"}},
		{[]string{"start", "--user"}, []string{"start frpdesk.service"}},
		{[]string{"--user", "stop"}, []string{"stop frpdesk.service"}},
		{[]string{"restart", "--user"}, []string{"restart frpdesk.service"}},
		{[]string{"--user", "uninstall"}, []string{"disable --now frpdesk.service", "daemon-reload"}},
	} {
		out.Reset()
		if code := runCLIService(tc.args, &out, &out); code != cliExitOK {
			t.Fatalf("%v: code %d, %s", tc.args, code, &out)
		}
		for _, call := range tc.want {
			if !strings.Contains(out.String(), "--no-pager --user "+call+"\n") {
				t.Fatalf("%v: systemctl calls = %q", tc.args, &out)
			}
		}
		if tc.args[0] == "install" {
			data, err := os.ReadFile(path)
			if err != nil || !strings.Contains(string(data), "WantedBy=default.target") || !strings.Contains(string(data), `serve --host "127.0.0.1" --port 9888`+"\n") || strings.Contains(string(data), "DynamicUser=") {
				t.Fatalf("user unit = %s, %v", data, err)
			}
		}
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("uninstalled user unit: %v", err)
	}
}

func TestCLIServiceScope(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("systemd service commands require Linux")
	}
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := os.WriteFile(filepath.Join(dir, "systemctl"), []byte("#!/bin/sh\necho \"$@\"\n"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		user bool
	}{
		{[]string{"status"}, os.Geteuid() != 0},
		{[]string{"status", "--system"}, false},
		{[]string{"--system", "status"}, false},
		{[]string{"status", "--user"}, true},
	} {
		var out bytes.Buffer
		if code := runCLIService(tc.args, &out, &out); code != cliExitOK || strings.Contains(out.String(), "--user") != tc.user {
			t.Fatalf("%v: exit %d, systemctl args %q", tc.args, code, &out)
		}
	}
	if code := runCLIService([]string{"--user", "status", "--system"}, io.Discard, io.Discard); code != cliExitUsage {
		t.Fatalf("conflicting scopes: exit %d", code)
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
		if err := installService(path, "/opt/frp desk/frpdesk", opts, false, ctl); err != nil {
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
	if err := installService(path, "/bin/frpdesk", opts, false, ctl); err == nil {
		t.Fatal("replaced hand-written unit")
	}
	if err := uninstallService(path, ctl); err == nil {
		t.Fatal("removed hand-written unit")
	}
}
