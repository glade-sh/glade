package gladehome

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/dataweave"
)

func downloadDataWeaveRelease(ctx context.Context, releaseURL, checksum string) (DataWeaveToolchainStatus, error) {
	client := http.Client{
		Timeout: 60 * time.Second,
		CheckRedirect: func(next *http.Request, via []*http.Request) error {
			if len(via) >= 5 || !dataWeaveReleaseRedirect(next.URL) {
				return errors.New("unexpected DataWeave release asset redirect")
			}
			return nil
		},
	}
	return installDownloadedDataWeaveRelease(ctx, &client, releaseURL, checksum)
}

func installDownloadedDataWeaveRelease(ctx context.Context, client *http.Client, releaseURL, checksum string) (DataWeaveToolchainStatus, error) {
	var status DataWeaveToolchainStatus
	asset, err := url.Parse(releaseURL)
	if err != nil || !dataWeaveReleaseURL(asset) {
		return status, errors.New("invalid DataWeave release asset URL")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.String(), nil)
	if err != nil {
		return status, errors.New("invalid DataWeave release request")
	}
	resp, err := client.Do(request)
	if err != nil {
		if ctx.Err() != nil {
			return status, ctx.Err()
		}
		// Redirect URLs may carry credentials for temporary asset delivery.
		return status, errors.New("could not download the DataWeave release helper")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return status, fmt.Errorf("DataWeave release helper download returned HTTP %d", resp.StatusCode)
	}

	dir, err := os.MkdirTemp("", "glade-dataweave-download-")
	if err != nil {
		return status, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, dataweave.ExecutableName())
	got, err := copyDataWeaveEngine(resp.Body, path)
	if err != nil {
		return status, fmt.Errorf("copy DataWeave release helper: %w", err)
	}
	if !strings.EqualFold(got, checksum) {
		return status, errors.New("DataWeave release helper checksum mismatch")
	}
	return installDataWeave(ctx, path, checksum)
}

func dataWeaveReleaseURL(asset *url.URL) bool {
	if asset.Scheme != "https" || asset.Host != "github.com" || asset.User != nil ||
		asset.RawQuery != "" || asset.Fragment != "" || asset.RawPath != "" {
		return false
	}
	relative, ok := strings.CutPrefix(asset.Path, "/glade-sh/glade/releases/download/")
	version, basename, split := strings.Cut(relative, "/")
	if !ok || !split || version == "" || version == "." || version == ".." {
		return false
	}
	return strings.HasPrefix(basename, "glade-dataweave_"+version+"_") && !strings.Contains(basename, "/")
}

func dataWeaveReleaseRedirect(asset *url.URL) bool {
	if asset.Scheme != "https" || asset.User != nil || asset.Fragment != "" {
		return false
	}
	switch asset.Host {
	case "release-assets.githubusercontent.com", "objects.githubusercontent.com":
		return true
	default:
		return dataWeaveReleaseURL(asset)
	}
}
