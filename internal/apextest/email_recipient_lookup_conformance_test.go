package apextest

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestEmailRecipientLookupNativeConformance(t *testing.T) {
	fixture := filepath.Join("testdata", "conformance", "email_recipient_lookup")
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			want := map[string]string{}
			for _, row := range rows {
				if row["api"] == api {
					want[row["id"]] = row["observation"]
				}
			}
			for _, method := range []string{"computed", "literal", "missing"} {
				if want[method] == "" {
					t.Fatalf("missing native observation for %s", method)
				}
			}

			root := t.TempDir()
			writeEmailObservationProject(t, root, api)
			classes := installEmailObservationClasses(t, root, api, fixture)
			index := loadTestIndex(t, root)
			if index.HasErrors() {
				t.Fatal(index.Diagnostics)
			}
			run := Run(index, Options{SelectedClasses: classes, Parallelism: 1, NoDiskCache: true})
			if len(run.Suites) != 1 || run.Summary().Failed != 3 || run.Summary().Total != 3 {
				t.Fatalf("expected three observation assertions, got %+v: %s", run.Summary(), firstRunProblem(run))
			}
			for _, c := range run.Suites[0].Cases {
				if c.Problem == nil || !strings.HasSuffix(c.Problem.Type, "AssertException") {
					t.Fatalf("%s: expected observation assertion, got %+v", c.MethodName, c.Problem)
				}
				_, got, found := strings.Cut(c.Problem.Message, "RECIPIENT_ROW|")
				expected, ok := want[c.MethodName]
				if !ok || !found || got != expected {
					t.Errorf("%s:\nSalesforce %q\nGlade      %q", c.MethodName, expected, c.Problem.Message)
				}
				delete(want, c.MethodName)
			}
			if len(want) != 0 {
				t.Fatalf("unexecuted native observations: %v", want)
			}
		})
	}
}
