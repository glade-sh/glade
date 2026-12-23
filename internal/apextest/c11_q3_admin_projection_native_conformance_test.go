package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var c11q3RecordID = regexp.MustCompile(`\b(a0[01]|a[0-9A-Za-z]{2}|00e|005|00D)(?:[0-9A-Za-z]{15}|[0-9A-Za-z]{12}|REDACTED)\b`)

// c11q3Shape replaces each record Id by its key prefix and order of first use,
// so equal Ids stay equal and a different object stays different.
func c11q3Shape(text string) string {
	seen := map[string]string{}
	return c11q3RecordID.ReplaceAllStringFunc(text, func(id string) string {
		if seen[id] == "" {
			seen[id] = fmt.Sprintf("<%s #%d>", id[:3], len(seen))
		}
		return seen[id]
	})
}

// A child subquery in a dynamic USER_MODE query returns the parent lookup in
// the child's populated map although the child SELECT omits it, and the first
// two custom objects of an org have the key prefixes a00 and a01. Three orgs,
// APIs 50.0-68.0 (org.tsv).
func TestC11Q3AdminProjectionNativeConformance(t *testing.T) {
	conformance := filepath.Join("testdata", "conformance")
	rows := readReleaseGateTSV(t, filepath.Join(conformance, "c11_q3_admin_projection", "org.tsv"),
		"capture,id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	apis := nativeAPIs50Through68()
	if len(rows) != 3*2*len(apis) {
		t.Fatalf("incomplete capture: %d rows", len(rows))
	}
	native := map[string]string{}
	for i, row := range rows {
		for _, part := range regexp.MustCompile(`; (?:positive)`).Split(row[6], -1) {
			part = strings.TrimPrefix(part, "baseline=Pass; ")
			if !strings.HasPrefix(part, "childProjection=") {
				continue
			}
			key := row[1] + "/" + row[2]
			shape := c11q3Shape(strings.TrimPrefix(part, "childProjection=Fail System.AssertException: "))
			if native[key] != "" && native[key] != shape {
				t.Fatalf("captures disagree at org.tsv:%d", i+2)
			}
			native[key] = shape
		}
	}
	for _, source := range []string{"62.0", "67.0"} {
		class := "C11Q3A" + source[:2] + "C1"
		for _, api := range apis {
			t.Run(class+"/"+api, func(t *testing.T) {
				root := t.TempDir()
				if err := os.CopyFS(root, os.DirFS(filepath.Join(conformance, "c11_q3_repair_admin", "project", source))); err != nil {
					t.Fatal(err)
				}
				for _, rel := range []string{"sfdx-project.json", filepath.Join("packet", "classes", class+".cls-meta.xml")} {
					path := filepath.Join(root, rel)
					body, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, []byte(strings.ReplaceAll(string(body), source, api)), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				report := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: "childProjection", NoDiskCache: true, Parallelism: 1})
				if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 || report.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("expected one failing probe: %+v", report.Summary())
				}
				got := c11q3Shape(report.Suites[0].Cases[0].Problem.Message)
				want := native[class+"/"+api]
				// The capture tool redacts the user and org Ids.
				got = regexp.MustCompile(`"(userId|orgId)":"<[^>]*>"`).ReplaceAllString(got, `"$1":""`)
				want = regexp.MustCompile(`"(userId|orgId)":"<[^>]*>"`).ReplaceAllString(want, `"$1":""`)
				if want == "" || got != want {
					t.Errorf("NATIVE %s %s\nSalesforce %s\nGlade      %s", class, api, want, got)
				}
			})
		}
	}
}
