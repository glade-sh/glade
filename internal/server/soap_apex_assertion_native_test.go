package server

import (
	"encoding/json"
	"encoding/xml"
	"html"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestSOAPApexEmailFieldCaseAssertionNative(t *testing.T) {
	const dir = "../apextest/testdata/conformance/"
	raw, err := os.ReadFile(dir + "email_field_case.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		APIVersions         []string
		FixtureSourcesByAPI map[string]map[string]string
		Rows                []struct {
			ID    string
			Cells []struct {
				APIVersion, Route, Anonymous, NativeEnvelopeJSON string
			}
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if strings.Join(fixture.APIVersions, ",") != "62.0,67.0,68.0" || len(fixture.Rows) != 9 {
		t.Fatal("incomplete native Email/Text assertion matrix")
	}
	grant, err := os.ReadFile(dir + "email_field_case_capture_assignment/ProbeP7Access.permissionset-meta.xml")
	if err != nil {
		t.Fatal(err)
	}

	type result struct {
		Logs                string `xml:"-" json:"logs"`
		Compiled            bool   `xml:"compiled"`
		Success             bool   `xml:"success"`
		Line                string `xml:"line"`
		Column              string `xml:"column"`
		CompileProblem      string `xml:"compileProblem"`
		ExceptionMessage    string `xml:"exceptionMessage"`
		ExceptionStackTrace string `xml:"exceptionStackTrace"`
	}
	for _, api := range fixture.APIVersions {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeServerTestFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [ProbeP7Access]\n")
			writeServerTestFile(t, filepath.Join(root, "force-app/permissionsets/ProbeP7Access.permissionset-meta.xml"), string(grant))
			sources := fixture.FixtureSourcesByAPI[api]
			if len(sources) != 7 {
				t.Fatal("incomplete native fixture sources")
			}
			for name, source := range sources {
				writeServerTestFile(t, filepath.Join(root, "force-app", name), source)
			}
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			loaded, err := schema.LoadProject(p)
			if err != nil {
				t.Fatal(err)
			}
			index := typesys.Build(p, loaded)
			org, err := apextest.OrgFromIndexWithConfiguredPermissions(index)
			if err != nil {
				t.Fatal(err)
			}
			handler := New(&org)
			handler.SetProjectIndex(index)
			if handler.runtimeErr != nil {
				t.Fatal("captured Email/Text runtime setup failed")
			}

			triggerRows := 0
			for _, row := range fixture.Rows {
				t.Run(row.ID, func(t *testing.T) {
					var source string
					var native struct {
						Payload struct{ Data *result }
					}
					for _, cell := range row.Cells {
						if cell.APIVersion != api || cell.Route != "anonymous" {
							continue
						}
						if source != "" {
							t.Fatal("duplicate native anonymous assertion")
						}
						source = cell.Anonymous
						if err := json.Unmarshal([]byte(cell.NativeEnvelopeJSON), &native); err != nil {
							t.Fatal("malformed native anonymous assertion")
						}
					}
					want := native.Payload.Data
					if source == "" || want == nil || !want.Compiled || want.Success || want.ExceptionStackTrace == "" {
						t.Fatal("missing native anonymous assertion result")
					}

					body := soapEnvelope(`<executeAnonymous xmlns="` + apexSOAPNamespace + `"><apexcode>` + html.EscapeString(source) + `</apexcode></executeAnonymous>`)
					body = strings.Replace(body, "<soapenv:Body>", `<soapenv:Header><DebuggingHeader xmlns="`+apexSOAPNamespace+`"><debugLevel>DEBUGONLY</debugLevel></DebuggingHeader></soapenv:Header><soapenv:Body>`, 1)
					rec := httptest.NewRecorder()
					handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/services/Soap/s/"+api+"/local", strings.NewReader(body)))
					if rec.Code != http.StatusOK {
						t.Fatalf("SOAP HTTP status = %d, want %d", rec.Code, http.StatusOK)
					}
					var response struct {
						Log    string  `xml:"Header>DebuggingInfo>debugLog"`
						Result *result `xml:"Body>executeAnonymousResponse>result"`
					}
					if err := xml.Unmarshal(rec.Body.Bytes(), &response); err != nil || response.Result == nil {
						t.Fatal("SOAP anonymous result missing or malformed")
					}
					if response.Log == "" {
						t.Fatal("SOAP DebuggingInfo did not contain a log")
					}
					wantUnits := apexTriggerCodeUnits(want.Logs)
					if len(wantUnits) != 0 {
						triggerRows++
					}
					if gotUnits := apexTriggerCodeUnits(response.Log); !slices.Equal(gotUnits, wantUnits) {
						t.Errorf("SOAP trigger code units = %q, native %q", gotUnits, wantUnits)
					}
					got := response.Result
					if got.ExceptionStackTrace != want.ExceptionStackTrace {
						t.Error("SOAP exception stack differs from the native assertion stack")
					}
					if got.Compiled != want.Compiled || got.Success != want.Success || got.Line != want.Line || got.Column != want.Column {
						t.Error("SOAP result status or location differs from the native assertion")
					}
					if got.CompileProblem != want.CompileProblem || got.ExceptionMessage != want.ExceptionMessage {
						t.Error("SOAP diagnostics differ from the native assertion")
					}
				})
			}
			if triggerRows != 6 {
				t.Fatalf("read %d native trigger rows, want 6", triggerRows)
			}
		})
	}
}

// Trigger records from Salesforce include org-specific IDs on CODE_UNIT_STARTED.
// Compare the event, description, and qualified trigger path from the capture.
func apexTriggerCodeUnits(log string) []string {
	var units []string
	for _, line := range strings.Split(log, "\n") {
		fields := strings.Split(line, "|")
		if len(fields) < 4 || (fields[1] != "CODE_UNIT_STARTED" && fields[1] != "CODE_UNIT_FINISHED") {
			continue
		}
		description := fields[len(fields)-2]
		if strings.Contains(description, " trigger event ") {
			units = append(units, fields[1]+"|"+description+"|"+fields[len(fields)-1])
		}
	}
	return units
}
