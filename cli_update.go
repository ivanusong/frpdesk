//go:build server

package main

import (
	"archive/tar"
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
	"strings"

	"golang.org/x/mod/semver"
)

const cliReleaseAPI = "https://api.github.com/repos/ivanusong/frpdesk/releases/latest"

func runCLIUpdate(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(stdout, "Usage: frpdesk update\nInstall the latest stable Linux CLI for this architecture from GitHub Releases.")
		return cliExitOK
	}
	if len(args) != 0 {
		fmt.Fprintln(stderr, "usage: frpdesk update")
		return cliExitUsage
	}
	if runtime.GOOS != "linux" {
		fmt.Fprintln(stderr, "CLI updates are available on Linux")
		return cliExitRuntime
	}
	exe, err := os.Executable()
	if err == nil {
		exe, err = filepath.EvalSymlinks(exe)
	}
	if err == nil {
		client := newUpdateHTTPClient()
		client.Timeout = updateDownloadAttemptTimeout
		err = updateCLI(client, cliReleaseAPI, currentVersion, exe, stdout)
	}
	if err != nil {
		fmt.Fprintf(stderr, "[update] %v\n", err)
		return cliExitRuntime
	}
	return cliExitOK
}

func getUpdateBody(client *http.Client, url string) (io.ReadCloser, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return resp.Body, nil
}

func updateCLI(client *http.Client, endpoint, current, exe string, stdout io.Writer) error {
	current = "v" + strings.TrimPrefix(current, "v")
	if !semver.IsValid(current) || semver.Prerelease(current) != "" {
		return fmt.Errorf("cannot compare development build %q with a release", strings.TrimPrefix(current, "v"))
	}
	original, err := os.Stat(exe)
	if err != nil {
		return err
	}
	body, err := getUpdateBody(client, endpoint)
	if err != nil {
		return err
	}
	defer body.Close()
	var release struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(body).Decode(&release); err != nil {
		return err
	}
	if !semver.IsValid(release.Tag) || semver.Prerelease(release.Tag) != "" {
		return fmt.Errorf("invalid stable release tag %q", release.Tag)
	}
	if semver.Compare(current, release.Tag) >= 0 {
		fmt.Fprintf(stdout, "[update] %s is up to date\n", current)
		return nil
	}
	name := fmt.Sprintf("frpdesk-cli-%s-linux-%s.tar.gz", strings.TrimPrefix(release.Tag, "v"), runtime.GOARCH)
	for _, asset := range release.Assets {
		if asset.Name != name {
			continue
		}
		digest, ok := strings.CutPrefix(asset.Digest, "sha256:")
		if !ok || len(digest) != sha256.Size*2 {
			return fmt.Errorf("missing SHA-256 digest for %s", name)
		}
		fmt.Fprintf(stdout, "[update] downloading %s\n", name)
		archive, err := getUpdateBody(client, asset.URL)
		if err != nil {
			return err
		}
		defer archive.Close()
		if err := installCLIArchive(archive, digest, exe, original); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "[update] installed %s. Restart any running server to use it.\n", release.Tag)
		return nil
	}
	return fmt.Errorf("release %s is missing %s", release.Tag, name)
}

func installCLIArchive(archive io.Reader, digest, exe string, original os.FileInfo) error {
	hash := sha256.New()
	compressed := io.TeeReader(archive, hash)
	gz, err := gzip.NewReader(compressed)
	if err != nil {
		return err
	}
	defer gz.Close()
	tarball := tar.NewReader(gz)
	h, err := tarball.Next()
	if err != nil {
		return err
	}
	if h.Name != "frpdesk" || h.Typeflag != tar.TypeReg || h.Size <= 0 {
		return errors.New("expected a regular file named frpdesk in the CLI archive")
	}
	tmp, err := os.CreateTemp(filepath.Dir(exe), ".frpdesk-update-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if _, err := io.Copy(tmp, tarball); err != nil {
		return err
	}
	if _, err := tarball.Next(); err != io.EOF {
		return errors.New("invalid CLI archive: expected exactly one executable")
	}
	// Read through the gzip trailer before comparing the compressed asset digest.
	if _, err := io.Copy(io.Discard, gz); err != nil {
		return err
	}
	if hex.EncodeToString(hash.Sum(nil)) != digest {
		return errors.New("CLI archive SHA-256 mismatch")
	}
	if err := tmp.Chmod(original.Mode().Perm()); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	installed, err := os.Stat(exe)
	if err != nil {
		return err
	}
	if !os.SameFile(original, installed) {
		return errors.New("installed executable changed during update; retry the command")
	}
	return os.Rename(tmp.Name(), exe)
}
