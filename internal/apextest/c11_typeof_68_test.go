package apextest_test

import (
	"encoding/json"
	"io/fs"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/sema"
)

func TestC11CustomTypeofAPI68(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "c11sharing_typeof_custom")
	rows := map[string]map[string]any{}
	nativeRows := map[string]json.RawMessage{}
	var apis []string
	for _, line := range strings.Split(strings.TrimSpace(string(c12Read(t, filepath.Join(root, "org.tsv")))), "\n")[1:] {
		p := strings.SplitN(line, "\t", 4)
		if len(p) != 4 {
			t.Fatal("invalid native row")
		}
		var v map[string]any
		if err := json.Unmarshal([]byte(p[3]), &v); err != nil {
			t.Fatal(err)
		}
		key := p[0] + "/" + p[1] + "/" + p[2]
		if rows[key] != nil {
			t.Fatalf("duplicate native row %s", key)
		}
		rows[key] = v
		var raw struct{ Rows json.RawMessage }
		if err := json.Unmarshal([]byte(p[3]), &raw); err != nil {
			t.Fatal(err)
		}
		nativeRows[key] = raw.Rows
		if !slices.Contains(apis, p[0]) {
			apis = append(apis, p[0])
		}
	}
	if !slices.Contains(apis, "68.0") || len(rows) != 4*len(apis) {
		t.Fatal("incomplete native TYPEOF matrix")
	}
	// RUN-FACTS lists the APIs of the run that kept getPopulatedFieldsAsMap
	// order (What, WhatId, Id). The 62.0, 67.0 and 68.0 rows list keys in
	// sorted order and are compared as maps only.
	orderPreserving := c11OrderPreservingAPIs(t, filepath.Join(root, "RUN-FACTS.txt"))
	if len(orderPreserving) == 0 || slices.Contains(orderPreserving, "62.0") || slices.Contains(orderPreserving, "67.0") || slices.Contains(orderPreserving, "68.0") {
		t.Fatalf("unexpected order-preserving APIs %v", orderPreserving)
	}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			project := filepath.Join(root, "project")
			staged := t.TempDir()
			err := filepath.WalkDir(project, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				rel, err := filepath.Rel(project, path)
				if err != nil {
					return err
				}
				body := c12Read(t, path)
				if rel == "sfdx-project.json" || strings.HasSuffix(rel, ".cls-meta.xml") {
					body = []byte(strings.ReplaceAll(string(body), "68.0", api))
				}
				c12WriteFile(t, filepath.Join(staged, rel), body)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			index := c12LoadIndex(t, staged)
			analysis := sema.Analyze(index)
			if index.HasErrors() || analysis.HasErrors() {
				t.Fatal("source diagnostics")
			}
			for _, arm := range []struct{ label, class, marker string }{{"restricted", "C11Q5R68C1", "c11.Q5.restricted.api68"}, {"admin", "C11Q5A68C1", "c11.Q5.admin.api68"}} {
				for _, method := range []string{"typeofAllowed", "typeofDenied"} {
					t.Run(arm.label+"/"+method, func(t *testing.T) {
						c12VerifyContext(t, index, arm.class, "", api)
						report := apextest.Run(index, apextest.Options{SelectedClasses: []string{arm.class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
						if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
							t.Fatal("selection mismatch")
						}
						raw, err := c12CapturePayload(report.Suites[0].Cases[0], arm.class, method, arm.marker+"|Q5."+method)
						if err != nil {
							t.Fatal(err)
						}
						var got map[string]any
						if err := json.Unmarshal(raw, &got); err != nil {
							t.Fatal(err)
						}
						actual := map[string]any{"status": got["status"], "stage": got["stage"]}
						if exc, ok := got["exception"]; ok {
							actual["exception"] = exc
						}
						if observed, ok := got["rows"].([]any); ok {
							var payload struct{ Rows json.RawMessage }
							if err := json.Unmarshal(raw, &payload); err != nil || len(observed) != 1 {
								t.Fatal("expected one serialized TYPEOF row")
							}
							for _, item := range observed {
								row := item.(map[string]any)
								rowID, rowOK := row["Id"].(string)
								targetID, targetOK := row["WhatId"].(string)
								what, whatOK := row["What"].(map[string]any)
								projectedID, projectedOK := what["Id"].(string)
								if !rowOK || !targetOK || !whatOK || !projectedOK || !originalValid18(rowID) || !originalValid18(targetID) || targetID != projectedID || rowID == targetID {
									t.Fatal("invalid TYPEOF identity projection")
								}
								// Rule T2: the restricted reader's row keeps the native
								// serialized order where the row preserves it.
								if arm.label == "restricted" && slices.Contains(orderPreserving, api) {
									redacted := strings.NewReplacer(rowID, "<ID:REDACTED>", targetID, "<ID:REDACTED>").Replace(string(payload.Rows))
									if want := string(nativeRows[api+"/"+arm.label+"/"+method]); redacted != want {
										t.Fatalf("serialized order: native=%s; Glade=%s", want, redacted)
									}
								}
								row["Id"] = "<ID:REDACTED>"
								row["WhatId"] = "<ID:REDACTED>"
								what["Id"] = "<ID:REDACTED>"
							}
							actual["rows"] = observed
						}
						if !reflect.DeepEqual(actual, rows[api+"/"+arm.label+"/"+method]) {
							t.Fatalf("native=%v; Glade=%v", rows[api+"/"+arm.label+"/"+method], actual)
						}
					})
				}
			}
		})
	}
}

// c11OrderPreservingAPIs reads the source API versions of the run whose
// rows kept serialized key order.
func c11OrderPreservingAPIs(t *testing.T, path string) []string {
	t.Helper()
	for _, line := range strings.Split(string(c12Read(t, path)), "\n") {
		if list, ok := strings.CutPrefix(line, "Source API versions:"); ok {
			var apis []string
			for _, api := range strings.Split(list, ",") {
				apis = append(apis, strings.TrimSpace(api))
			}
			return apis
		}
	}
	t.Fatal("RUN-FACTS has no source API versions")
	return nil
}
