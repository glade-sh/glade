package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

func TestCartBillingAddressNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/cart_billing_address"
	cases := readNativeTSV(t, filepath.Join(fixture, "cases.tsv"))
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(cases) != 7 || len(rows) != 3*len(cases) {
		t.Fatalf("incomplete capture: %d cases, %d native rows", len(cases), len(rows))
	}

	native := map[string]map[string]string{}
	for _, row := range rows {
		native[row["id"]+"/"+row["api"]] = row
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		for _, c := range cases {
			t.Run(c["id"]+"/"+api, func(t *testing.T) {
				row := native[c["id"]+"/"+api]
				if row["compiled"] != "true" || row["outcome"] != "Pass" || row["route"] != "istest" {
					t.Fatalf("missing passing native row: %v", row)
				}
				// Compile each member form independently, as in the native capture.
				root := t.TempDir()
				project := filepath.Join(fixture, "project")
				for _, file := range []string{"sfdx-project.json", "config/project-scratch-def.json"} {
					copyTree(t, filepath.Join(project, file), filepath.Join(root, file), api)
				}
				class := c["class"]
				for _, name := range []string{"BillingAddressData", class} {
					for _, ext := range []string{".cls", ".cls-meta.xml"} {
						file := filepath.Join("force-app/main/default/classes", name+ext)
						copyTree(t, filepath.Join(project, file), filepath.Join(root, file), api)
					}
				}
				index := loadTestIndex(t, root)
				analysis := sema.Analyze(index)
				if index.HasErrors() || analysis.HasErrors() {
					t.Fatalf("native compiled; Glade diagnostics: %v %v", index.Diagnostics, analysis.Diagnostics)
				}
				run := Run(index, Options{SelectedClasses: []string{class}, SelectedMethod: "observe", NoDiskCache: true})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one selected test, got %+v", run.Summary())
				}
				if run.Summary().Passed != 1 {
					t.Fatalf("native passed; Glade: %+v", run.Suites[0].Cases[0].Problem)
				}
			})
		}
	}
}
