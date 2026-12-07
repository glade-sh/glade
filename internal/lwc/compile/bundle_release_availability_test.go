package compile

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/lwc"
)

// Native rows for the floor-50 LWC release-availability gates
// (bundle_release_availability/org.tsv, one bundle deployed alone per row
// against one scratch org, captured 2026-11-23): the lightning__RecordAction
// quick-action target with its ScreenAction config (G-51-52-02, pair
// 51->52), the lightning-flow screen-flow component (G-55-56-03, pair
// 55->56) and the lwc:if / lwc:elseif / lwc:else directives with their
// legacy if:true control (G-56-57-03, pair 56->57) all deploy at BOTH
// versions of their boundary on a current org. None of the three release
// notes is a saved-bundle compile cutoff — they are release availability,
// the USER_MODE GA precedent — so no version key exists or is needed, and
// the rows pin the identity.
//
// Metadata and template validation replay the captured files with their
// declared versions. The window sweep compiles these bundle sources at every
// version from 50 through 68; older versions use the compiler's 58.0 config.
func TestBundleReleaseAvailabilityNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "bundle_release_availability")
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	// Succeeded rows lose their trailing empty-error column to the
	// whitespace strip, so rows may carry two or three fields.
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 9 || strings.Join(rows[0], ",") != "variant,deploy_status,first_error" {
		t.Fatalf("invalid native table: rows=%d err=%v", len(rows), err)
	}
	for _, row := range rows[1:] {
		variant, status := row[0], row[1]
		if status != "Succeeded" {
			t.Fatalf("native rejected %s with %q; the capture recorded release availability on both sides", variant, row[len(row)-1])
		}
		t.Run(variant, func(t *testing.T) {
			bundle := filepath.Join(dir, "bundles", variant)
			meta, err := lwc.ParseComponentMeta(filepath.Join(bundle, variant+".js-meta.xml"))
			if err != nil {
				t.Fatalf("native deployed %s; Glade metadata parse error: %v", variant, err)
			}
			if err := meta.ValidateCompilerConfiguration(); err != nil {
				t.Fatalf("native deployed %s at its declared API %s; Glade metadata validation rejected it: %v", variant, meta.APIVersion, err)
			}
			body, err := os.ReadFile(filepath.Join(bundle, variant+".html"))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := lwc.ParseTemplate(string(body)); err != nil {
				t.Fatalf("native deployed %s; Glade template parse error: %v", variant, err)
			}
		})
	}
}
