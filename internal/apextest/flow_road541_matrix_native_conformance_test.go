package apextest_test

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

func TestFlowRoad541MatrixNativeConformance(t *testing.T) {
	apextest.RunFlowRoad541Matrix(t, func(t *testing.T, root, id, api string) string {
		t.Helper()
		prefix, _, _ := strings.Cut(id, "_")
		member := "Crit" + strings.ToUpper(strings.TrimSuffix(prefix, "custom")) // Both pricebook tests exercise CritPB.
		manifest := fmt.Sprintf(`<Package xmlns="http://soap.sforce.com/2006/04/metadata"><types><members>%s</members><name>Flow</name></types><version>%s</version></Package>`, member, api)
		c12WriteFile(t, filepath.Join(root, "manifest", "package.xml"), []byte(manifest))
		p, err := project.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		source, err := server.NewSourceMetadataFromProject(p)
		if err != nil {
			t.Fatal(err)
		}
		org := storage.NewOrgState()
		handler := server.NewWithSource(&org, source)
		const endpoint = "/services/data/v68.0/metadata/deployRequest"
		type component struct {
			ComponentType, FullName, Problem string
			Success                          bool
		}
		type deployment struct {
			ID, Status                                             string
			Done, CheckOnly                                        bool
			Success                                                *bool
			NumberComponentsTotal, NumberComponentsDeployed        int
			ComponentErrors, ComponentFailures, ComponentSuccesses []component
		}
		request := func(method, path string, body io.Reader) deployment {
			t.Helper()
			out := httptest.NewRecorder()
			handler.ServeHTTP(out, httptest.NewRequest(method, path, body))
			var reply struct {
				deployment
				Details deployment
			}
			if err := json.Unmarshal(out.Body.Bytes(), &reply); err != nil || out.Code != http.StatusOK {
				t.Fatalf("%s %s: %d %s", method, path, out.Code, out.Body.String())
			}
			if strings.HasSuffix(path, "/deployDetails") {
				return reply.Details
			}
			return reply.deployment
		}
		job := request(http.MethodPost, endpoint, strings.NewReader(`{"deployOptions":{"checkOnly":true}}`))
		if job.ID == "" || !job.Done || !job.CheckOnly || job.Success == nil {
			t.Fatalf("selected %s: deploy job %+v", member, job)
		}
		var rejected string
		var successes []component
		if *job.Success {
			if job.Status != "Succeeded" || job.NumberComponentsTotal != len(source.Components) || job.NumberComponentsDeployed != len(source.Components) || len(job.ComponentErrors) != 0 {
				t.Fatalf("selected %s: unexpected successful job %+v", member, job)
			}
			for _, c := range source.Components {
				successes = append(successes, component{ComponentType: c.Type, FullName: c.FullName, Success: true})
			}
		} else {
			if job.Status != "Failed" || job.NumberComponentsTotal != 1 || job.NumberComponentsDeployed != 0 || len(job.ComponentErrors) != 1 {
				t.Fatalf("selected %s: unexpected failed job %+v", member, job)
			}
			row := job.ComponentErrors[0]
			if row.ComponentType != "Flow" || row.FullName != member || row.Problem == "" || row.Success {
				t.Fatalf("selected %s: unexpected component error %+v", member, row)
			}
			rejected = fmt.Sprintf("Deploy error: %s: %s", member, row.Problem)
		}
		for _, suffix := range []string{"", "/results", "/deployDetails"} {
			path := endpoint + "/" + job.ID + suffix
			got := request(http.MethodGet, path, nil)
			if got.ID != job.ID || !got.Done || !got.CheckOnly || got.Status != job.Status || got.Success == nil || *got.Success != *job.Success {
				t.Fatalf("GET %s: inconsistent deployment %+v", path, got)
			}
			if suffix == "" {
				if got.NumberComponentsTotal != job.NumberComponentsTotal || got.NumberComponentsDeployed != job.NumberComponentsDeployed || !slices.Equal(got.ComponentErrors, job.ComponentErrors) {
					t.Fatalf("GET %s: deployment %+v, want %+v", path, got, job)
				}
			} else if !slices.Equal(got.ComponentFailures, job.ComponentErrors) || !slices.Equal(got.ComponentSuccesses, successes) {
				t.Fatalf("GET %s: failures %+v, successes %+v; want %+v, %+v", path, got.ComponentFailures, got.ComponentSuccesses, job.ComponentErrors, successes)
			}
		}
		return rejected
	})
}
