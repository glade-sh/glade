package apextest

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestG2PShareRoleHierarchyReadNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/g2p_share"
	classes := []string{"GpSCaseQh", "GpSCaseQm", "GpSCaseU", "GpSLeadQh", "GpSLeadQm", "GpSROQh", "GpSROQm", "GpSROD", "GpSOwd"}
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 32*19 {
		t.Fatalf("got %d native rows, want %d", len(rows), 32*19)
	}
	for _, api := range conformanceAPIs50Through68() {
		t.Run(api, func(t *testing.T) {
			root := newSalesforceSurfaceProject(t, fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api)).root
			md := filepath.Join(root, "force-app/main/default")
			copyTreePlain(t, filepath.Join(fixture, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"))
			copyTreePlain(t, filepath.Join(fixture, "source/objects"), filepath.Join(md, "objects"))
			copyTreePlain(t, filepath.Join(fixture, "source/roles"), filepath.Join(md, "roles"))
			// The capture has hierarchy access on Gp_RO__c and public read/write on Account.
			writeFile(t, filepath.Join(root, "glade.yml"), "org:\n  hierarchyAccessObjects: [Gp_RO__c]\n")
			writeFile(t, filepath.Join(md, "objects/Account/Account.object-meta.xml"), "<CustomObject><sharingModel>ReadWrite</sharingModel></CustomObject>")
			for _, class := range append([]string{"Gp"}, classes...) {
				copyTreePlain(t, filepath.Join(fixture, "source/classes", class+".cls"), filepath.Join(md, "classes", class+".cls"))
				meta := class + ".cls-meta.xml"
				data := readTestFile(t, filepath.Join(fixture, "source/classes", meta))
				writeFile(t, filepath.Join(md, "classes", meta), strings.ReplaceAll(data, "__API__", api))
			}

			want := make(map[string]string, len(classes))
			for _, row := range rows {
				class := row["id"]
				if row["api"] != api || !slices.Contains(classes, class) {
					continue
				}
				if want[class] != "" || row["route"] != "istest" || row["compiled"] != "true" ||
					row["success"] != "Failed" || row["class_api"] != api || row["outcome"] == "" {
					t.Fatalf("invalid native row for %s at %s", class, api)
				}
				want[class] = row["outcome"]
			}
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: classes, NoDiskCache: true, Parallelism: 1})
			got := make(map[string]string, len(classes))
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					if got[c.ClassName] != "" || c.MethodName != "probe" || c.Status != testreport.StatusFail || c.Problem == nil {
						t.Fatalf("unexpected result for %s.%s: %s", c.ClassName, c.MethodName, c.Status)
					}
					got[c.ClassName] = "probe=Fail " + c.Problem.Type + ": " + c.Problem.Message
				}
			}
			if len(want) != len(classes) || !maps.Equal(got, want) {
				t.Errorf("got %v\nnative %v", got, want)
			}
			if api == "62.0" {
				writeFile(t, filepath.Join(root, "glade.yml"), "org:\n  hierarchyAccessObjects: []\n")
				if got := runIsTestRouteProbe(t, loadTestIndex(t, root), "GpSROQh", "probe"); !strings.Contains(got, "st=INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY") {
					t.Fatalf("custom hierarchy edit with grant disabled: %s", got)
				}
			}
		})
	}
}
