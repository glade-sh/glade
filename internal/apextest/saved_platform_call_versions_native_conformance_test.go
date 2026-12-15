package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

func TestPaginationFactorySavedNativeConformance(t *testing.T) {
	replaySavedTestAssertionObservations(t, "pagination_and_override_versions", "PaginationProbe")
}

func TestPaginationAccessControlSavedNativeConformance(t *testing.T) {
	replaySavedTestAssertionObservations(t, "pagination_and_override_versions", "AccessControl")
}

func TestPaginationOverrideSavedNativeConformance(t *testing.T) {
	const family = "testdata/conformance/pagination_and_override_versions"
	sources := make(map[string]string)
	for _, class := range []string{"AccessBase", "AccessChild", "AccessTest"} {
		body, err := os.ReadFile(filepath.Join(family, "source", class+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		sources[class] = string(body)
	}
	for _, row := range readNativeTSV(t, filepath.Join(family, "org.tsv")) {
		if row["id"] != "AccessTest" {
			continue
		}
		api := row["api"]
		t.Run(api, func(t *testing.T) {
			if row["route"] != "istest" || row["compiled"] != "false" || row["success"] != "false" {
				t.Fatalf("unexpected native row: %v", row)
			}
			result := sema.Analyze(nativeBoundaryIndex(t, api, sources, nil))
			if len(result.Diagnostics) == 0 || "AccessChild: "+result.Diagnostics[0].NativeMessage != row["outcome"] {
				t.Fatalf("native %q; Glade %v", row["outcome"], result.Diagnostics)
			}
		})
	}
}

func TestContentAssetMasterLabelNativeConformance(t *testing.T) {
	replaySavedTestAssertionObservations(t, "content_asset_master_label", "AssetMasterLabelProbe")
}

func replaySavedTestAssertionObservations(t *testing.T, family, class string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile(filepath.Join(dir, "source", class+".cls"))
	if err != nil {
		t.Fatal(err)
	}
	replayed := 0
	for _, row := range rows[1:] {
		if row[0] != class {
			continue
		}
		api := row[1]
		want, ok := strings.CutPrefix(row[5], "probe=Fail System.AssertException: Assertion Failed: ")
		if row[2] != "istest" || row[3] != "true" || !ok {
			t.Fatalf("unexpected native row: %v", row)
		}
		replayed++
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, string(source))
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion></ApexClass>")
			index := loadTestIndex(t, root)
			if analysis := sema.Analyze(index); analysis.HasErrors() {
				t.Fatalf("native saved test compiled: %v", analysis.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("expected the native assertion transport: %+v", run.Summary())
			}
			message := run.Suites[0].Cases[0].Problem.Message
			_, got, ok := strings.Cut(message, "Assertion Failed: ")
			if !ok || strings.TrimSpace(got) != want {
				t.Fatalf("native %q; Glade %q", want, message)
			}
		})
	}
	if replayed == 0 {
		t.Fatal("no matching native rows")
	}
}
