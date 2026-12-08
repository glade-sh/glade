package apextest

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

func TestContactShareFieldAssignmentNativeDeploy(t *testing.T) {
	const oracle = "testdata/conformance/g2p_contact_share_field/org.tsv"
	rows := readReleaseGateTSV(t, oracle, "contact_model,api,route,class,outcome,line,column,message")
	if len(rows) != 38 {
		t.Fatalf("expected two native deployments of 19 classes, got %d rows", len(rows))
	}
	template := readTestFile(t, filepath.Join(contactNeighborsFamily, "classes/G2ShareField.cls.tmpl"))
	for _, model := range []string{"ControlledByParent", "Private"} {
		t.Run(model, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "force-app/main/default")
			const xmlns = `xmlns="http://soap.sforce.com/2006/04/metadata"`
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
			for _, object := range []string{"Account", "Contact", "Opportunity", "Case"} {
				sharing := "Private"
				if object == "Contact" {
					sharing = model
				}
				writeFile(t, filepath.Join(dir, "objects", object, object+".object-meta.xml"),
					fmt.Sprintf("<CustomObject %s><externalSharingModel>%s</externalSharingModel><sharingModel>%s</sharingModel></CustomObject>", xmlns, sharing, sharing))
			}
			for major := 50; major <= 68; major++ {
				version := strconv.Itoa(major)
				name := "G2ShareField" + version
				writeFile(t, filepath.Join(dir, "classes", name+".cls"), strings.ReplaceAll(template, "{{.Major}}", version))
				writeFile(t, filepath.Join(dir, "classes", name+".cls-meta.xml"), fmt.Sprintf("<ApexClass %s><apiVersion>%s.0</apiVersion><status>Active</status></ApexClass>", xmlns, version))
			}
			result := sema.Analyze(loadTestIndex(t, root))
			errorsByClass := map[string][]diagnostic.Diagnostic{}
			for _, d := range result.Diagnostics {
				if d.Severity == diagnostic.Error {
					name := strings.TrimSuffix(filepath.Base(d.File), ".cls")
					errorsByClass[name] = append(errorsByClass[name], d)
				}
			}
			seen := map[string]bool{}
			for i, row := range rows {
				if row[0] != model {
					continue
				}
				api, route, name, outcome := row[1], row[2], row[3], row[4]
				major, err := strconv.Atoi(strings.TrimSuffix(api, ".0"))
				if err != nil || major < 50 || major > 68 || api != fmt.Sprintf("%d.0", major) || name != "G2ShareField"+strconv.Itoa(major) || seen[api] || route != "Metadata API deploy" {
					t.Fatalf("invalid native row %s:%d", oracle, i+2)
				}
				seen[api] = true
				diags := errorsByClass[name]
				delete(errorsByClass, name)
				citation := fmt.Sprintf("NATIVE %s %s internal/apextest/%s:%d %s %s", model, outcome, oracle, i+2, route, api)
				switch outcome {
				case "accepted":
					if len(diags) != 0 {
						t.Errorf("%s, unexpected compiler errors %v", citation, diags)
					}
				case "rejected":
					if len(diags) != 1 || diags[0].NativeMessage != row[7] || diags[0].Range == nil || strconv.Itoa(diags[0].Range.Start.Line) != row[5] || strconv.Itoa(diags[0].Range.Start.Column) != row[6] {
						t.Errorf("%s, want %q at %s:%s, got %+v", citation, row[7], row[5], row[6], diags)
					}
				default:
					t.Fatalf("%s, unknown outcome", citation)
				}
			}
			if len(seen) != 19 || len(errorsByClass) != 0 {
				t.Fatalf("observed %d APIs, unmatched diagnostics %v", len(seen), errorsByClass)
			}
		})
	}
}
