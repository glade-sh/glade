package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestMetadataApexRetirementNativeConformance(t *testing.T) {
	type deployProblem struct {
		ComponentType, FullName, FileName, ProblemType, Problem string
		LineNumber, ColumnNumber                                int
		Success                                                 bool
	}
	const dir = "../apextest/testdata/conformance/api68_native/versioning/retirement"
	rows := validationRows(t, dir, "org.tsv", "deployment\tclass\tapi\troute\tstatus\tposition\tmessage")
	if len(rows) != 13 {
		t.Fatalf("got %d retirement observations", len(rows))
	}
	groups := map[string][][]string{}
	for _, row := range rows {
		groups[row[0]] = append(groups[row[0]], row)
	}
	for name, cases := range groups {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
			writeServerTestFile(t, filepath.Join(root, "manifest/package.xml"), "<Package><types><members>*</members><name>ApexClass</name></types><version>68.0</version></Package>")
			for _, row := range cases {
				body, err := os.ReadFile(filepath.Join(dir, row[1]+".cls"))
				if err != nil {
					t.Fatal(err)
				}
				file := filepath.Join(root, "force-app/main/default/classes", row[1]+".cls")
				writeServerTestFile(t, file, string(body))
				writeServerTestFile(t, file+"-meta.xml", "<ApexClass><apiVersion>"+row[2]+"</apiVersion></ApexClass>")
			}
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			source, err := NewSourceMetadataFromProject(p)
			if err != nil {
				t.Fatal(err)
			}
			org := storage.NewOrgState()
			handler := NewWithSource(&org, source)
			t.Cleanup(func() { handler.Close() })
			route := serverTestDataPath + "/metadata/deployRequest"
			request := httptest.NewRecorder()
			handler.ServeHTTP(request, httptest.NewRequest(http.MethodPost, route, strings.NewReader(`{"deployOptions":{"checkOnly":true}}`)))
			var job struct {
				ID, Status string
				Success    bool
			}
			if request.Code != 200 || json.Unmarshal(request.Body.Bytes(), &job) != nil || job.ID == "" || job.Success != (name == "valid") {
				t.Fatalf("unexpected deployment response, status %d and success %t", request.Code, job.Success)
			}
			for _, suffix := range []string{"results", "deployDetails"} {
				out := httptest.NewRecorder()
				handler.ServeHTTP(out, httptest.NewRequest(http.MethodGet, route+"/"+job.ID+"/"+suffix, nil))
				raw := out.Body.Bytes()
				if suffix == "deployDetails" {
					var env struct{ Details json.RawMessage }
					if err := json.Unmarshal(raw, &env); err != nil {
						t.Fatal(err)
					}
					raw = env.Details
				}
				var result struct {
					Status             string
					Success            bool
					ComponentFailures  []deployProblem
					ComponentSuccesses []struct {
						FullName string
						Success  bool
					}
				}
				if out.Code != 200 || json.Unmarshal(raw, &result) != nil || result.Success != job.Success || result.Status != job.Status {
					t.Fatalf("unexpected %s result", suffix)
				}
				if (result.Status == "Succeeded") != result.Success {
					t.Errorf("%s status = %s, success = %t", suffix, result.Status, result.Success)
				}
				problems := make(map[string][]deployProblem)
				success := map[string]int{}
				for _, d := range result.ComponentFailures {
					problems[d.FullName] = append(problems[d.FullName], d)
				}
				for _, c := range result.ComponentSuccesses {
					if c.Success {
						success[c.FullName]++
					}
				}
				for _, row := range cases {
					class, status := row[1], row[4]
					ds := problems[class]
					delete(problems, class)
					if status == "compiled" {
						if len(ds) != 0 || success[class] != 1 {
							t.Errorf("%s: %s expected compiled, got %+v and %d successes", suffix, class, ds, success[class])
						}
						continue
					}
					if len(ds) != 1 {
						t.Errorf("%s: %s expected %s, got %+v", suffix, class, status, ds)
						continue
					}
					d := ds[0]
					if !strings.EqualFold(d.ProblemType, status) || d.Problem != row[6] || fmt.Sprintf("%d:%d", d.LineNumber, d.ColumnNumber) != row[5] || d.ComponentType != "ApexClass" || d.Success != (status == "warning") {
						t.Errorf("%s: %s got %+v, native %s at %s: %s", suffix, class, d, status, row[5], row[6])
					}
				}
				if len(problems) > 0 {
					t.Errorf("unexpected additional deployment problems: %+v", problems)
				}
			}
		})
	}
}

func TestApexRetirementIgnoresUnselectedTrigger(t *testing.T) {
	root := t.TempDir()
	class := filepath.Join(root, "Sample.cls")
	trigger := filepath.Join(root, "Sample.trigger")
	writeServerTestFile(t, class, "public class Sample { public static String ping() { return 'ok'; } }")
	writeServerTestFile(t, class+"-meta.xml", "<ApexClass><apiVersion>19.0</apiVersion></ApexClass>")
	writeServerTestFile(t, trigger, "trigger Sample on Account (before insert) { AuthProvider p = new AuthProvider(); Id i = p.FlowDefaultAccountId; }")
	writeServerTestFile(t, trigger+"-meta.xml", "<ApexTrigger><apiVersion>61.0</apiVersion><status>Active</status></ApexTrigger>")
	source := SourceMetadata{Project: project.Project{Root: root, SourceAPIVersion: "68.0", ApexFiles: []string{class, trigger}}}
	for _, member := range []string{"*", "Sample"} {
		var job metadataLocalJob
		source.addApexRetirementProblems(&job, map[string]bool{metadataComponentKey("ApexClass", member): true})
		if len(job.Failures) != 0 || len(job.Warnings) != 1 || job.Warnings[0].FullName != "Sample" {
			t.Errorf("ApexClass %s: warnings %v, failures %v", member, job.Warnings, job.Failures)
		}
	}
}
