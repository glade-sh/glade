package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
)

func captureSourceAPIs() []string {
	return testutil.NativeCaptureAPIs()
}

func archivedCaptureAPI(api string) bool {
	return api == "62.0" || api == "67.0"
}

func versionedCaptureRows(t *testing.T, fixture, route, api string) []byte {
	t.Helper()
	raw, err := testutil.ReadNativeTSVForAPI(filepath.Join(fixture, "native", route+"-versioned.tsv"), api)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}
