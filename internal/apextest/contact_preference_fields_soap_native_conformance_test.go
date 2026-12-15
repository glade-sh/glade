package apextest_test

import (
	"bytes"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestContactPreferenceFieldsSOAPNativeConformance(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		replaySOAPRows(t, "contact_preference_fields_ungranted", api, "", "")
		replaySOAPRows(t, "contact_preference_fields_granted", api, "CapContactPreferenceR2", "")
	}
}

func TestHistoricalSOAPAnonymousNativeConformance(t *testing.T) {
	for _, api := range []string{"63.0", "64.0"} {
		replaySOAPRows(t, "call_stack_depth_routes", api, "", "")
	}
	replaySOAPRows(t, "auth_flow_default_positions", "64.0", "", "")
	for _, api := range []string{"60.0", "64.0"} {
		replaySOAPRows(t, "instanceof_iterable_erasure", api, "", "")
	}
}

func TestCallStackTriggerSOAPNativeConformance(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		replaySOAPRows(t, "call_stack_depth_routes", api, "", "depth_trigger_")
		replaySOAPRows(t, "call_stack_depth_granted_routes", api, "CapDepthProbeR2", "depth_trigger_")
	}
}

func nativeRouteServer(t *testing.T, fixture, api, permission string) *server.Server {
	t.Helper()
	root := t.TempDir()
	apextest.CopyNativeRouteProject(t, filepath.Join(fixture, "project"), root, api)
	if permission != "" {
		if err := os.WriteFile(filepath.Join(root, "glade.yml"), []byte("test:\n  permissionSets: ["+permission+"]\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, sch)
	org, err := apextest.OrgFromIndexWithConfiguredPermissions(index)
	if err != nil {
		t.Fatal(err)
	}
	org.APIVersion = api
	handler := server.NewWithStoreAndSource(&org, nil, server.SourceMetadata{Project: p})
	handler.SetProjectIndex(index)
	return handler
}

func replaySOAPRows(t *testing.T, family, api, permission, prefix string) {
	t.Helper()
	t.Run(family+"/"+api, func(t *testing.T) {
		fixture := filepath.Join("testdata", "conformance", family)
		handler := nativeRouteServer(t, fixture, api, permission)
		positions := apextest.NativeRoutePositions(t, fixture)
		seen := 0
		for _, row := range apextest.ReadNativeRouteTSV(t, filepath.Join(fixture, "org.tsv")) {
			id := row["id"]
			if row["api"] != api || row["route"] != "anonymous" || !strings.HasPrefix(id, prefix) {
				continue
			}
			seen++
			t.Run(id, func(t *testing.T) {
				source, err := os.ReadFile(filepath.Join(fixture, "anonymous", id+".apex"))
				if err != nil {
					t.Fatal(err)
				}
				got := executeSOAPAnonymous(t, handler, api, source)
				if !strings.EqualFold(got.Compiled, row["compiled"]) || !strings.EqualFold(got.Success, row["success"]) {
					t.Fatalf("SOAP result = %v, want compiled=%s success=%s", got, row["compiled"], row["success"])
				}
				if got.Success == "false" {
					problem := got.ExceptionMessage
					if got.Compiled == "false" {
						problem = got.CompileProblem
					}
					if want := strings.ReplaceAll(strings.ReplaceAll(row["outcome"], `\n`, "\n"), "&#124;", "|"); problem != want {
						t.Errorf("SOAP problem = %q, want %q", problem, want)
					}
				}
				if want := positions[id+"/"+api]; len(want) != 0 && got.Line+":"+got.Column != want[0] {
					t.Errorf("SOAP caret %s:%s, want %s", got.Line, got.Column, want[0])
				}
			})
		}
		if seen == 0 {
			t.Fatalf("no anonymous rows with prefix %q", prefix)
		}
	})
}

type soapAnonymousResult struct {
	Compiled         string `xml:"compiled"`
	Success          string `xml:"success"`
	Line             string `xml:"line"`
	Column           string `xml:"column"`
	CompileProblem   string `xml:"compileProblem"`
	ExceptionMessage string `xml:"exceptionMessage"`
}

func executeSOAPAnonymous(t *testing.T, handler http.Handler, api string, source []byte) *soapAnonymousResult {
	t.Helper()
	var escaped bytes.Buffer
	if err := xml.EscapeText(&escaped, source); err != nil {
		t.Fatal(err)
	}
	body := `<?xml version="1.0" encoding="UTF-8"?>
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:apex="http://soap.sforce.com/2006/08/apex">
	<soapenv:Body><apex:executeAnonymous><apex:String>` + escaped.String() + `</apex:String></apex:executeAnonymous></soapenv:Body>
</soapenv:Envelope>`
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/services/Soap/s/"+api, strings.NewReader(body)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("SOAP status %d: %s", recorder.Code, recorder.Body)
	}
	var response struct {
		Result *soapAnonymousResult `xml:"Body>executeAnonymousResponse>result"`
	}
	if err := xml.Unmarshal(recorder.Body.Bytes(), &response); err != nil || response.Result == nil {
		t.Fatalf("invalid SOAP response: %s (%v)", recorder.Body, err)
	}
	return response.Result
}

func TestSOAPAnonymousRuntimeFaultNativeConformance(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		replaySOAPRows(t, "visualforce_exception_test_routes", api, "", "vf_anon_fail_direct")
		replaySOAPRows(t, "reduction_order_draft_suffix", api, "", "order_draft_report")
		replaySOAPRows(t, "reduction_order_draft_suffix", api, "", "order_draft_uncaught")
	}
}
