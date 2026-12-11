package gladehome

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/url"
	"os"
	"testing"
)

type dataWeaveTestTransport func(*http.Request) (*http.Response, error)

func (f dataWeaveTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestDataWeaveReleaseDownloadVerifiesBeforeInstallation(t *testing.T) {
	t.Setenv("GLADE_HOME", t.TempDir())
	helper := buildDataWeaveFixture(t, "glade-dataweave go-2\n")
	body, err := os.ReadFile(helper)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(body)
	checksum := hex.EncodeToString(digest[:])
	const download = "https://github.com/glade-sh/glade/releases/download/v0.4.0/glade-dataweave_v0.4.0_darwin_arm64"
	client := &http.Client{Transport: dataWeaveTestTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() != download || req.Method != http.MethodGet {
			t.Fatalf("unexpected release request: %s %s", req.Method, req.URL)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(body))}, nil
	})}
	installed, err := installDownloadedDataWeaveRelease(t.Context(), client, download, checksum)
	if err != nil || !installed.OK || installed.EngineSHA256 != checksum {
		t.Fatalf("install = %+v, %v", installed, err)
	}
	body = append(body, 0)
	if _, err := installDownloadedDataWeaveRelease(t.Context(), client, download, checksum); err == nil {
		t.Fatal("accepted altered release helper")
	}
	if status := DataWeaveStatus(); status != installed {
		t.Fatalf("failed install changed status: %+v", status)
	}
}

func TestDataWeaveReleaseRedirectAuthority(t *testing.T) {
	for _, row := range []struct {
		raw     string
		allowed bool
	}{
		{"https://release-assets.githubusercontent.com/owned-fixture?a=b", true},
		{"https://objects.githubusercontent.com/owned-fixture?a=b", true},
		{"http://release-assets.githubusercontent.com/owned-fixture", false},
		{"https://release-assets.githubusercontent.com.example.test/owned-fixture", false},
		{"https://github.com/glade-sh/glade/releases/download/v0.4.0/glade-dataweave_v0.4.0_linux_amd64", true},
		{"https://github.com/glade-sh/glade/releases/download/v0.4.0/dir/glade-dataweave_v0.4.0_linux_amd64", false},
	} {
		u, err := url.Parse(row.raw)
		if err != nil {
			t.Fatal(err)
		}
		if got := dataWeaveReleaseRedirect(u); got != row.allowed {
			t.Errorf("redirect %s allowed = %v, want %v", row.raw, got, row.allowed)
		}
	}
}
