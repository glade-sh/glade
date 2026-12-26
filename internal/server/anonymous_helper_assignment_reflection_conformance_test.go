package server

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	gladeschema "github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestAnonymousHelperAssignmentAndReflectionObservations(t *testing.T) {
	const base = "../apextest/testdata/conformance"
	baseline := anonymousObservationServer(t, base, "")
	collision := anonymousObservationServer(t, base, "anon")
	for _, family := range []string{"g2p_anonymous_helpers", "g2p_any_reflection", "g2p_assignment_update"} {
		dir := filepath.Join(base, family)
		f, err := os.Open(filepath.Join(dir, "org.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		reader := csv.NewReader(f)
		reader.Comma = '\t'
		rows, err := reader.ReadAll()
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		for index, row := range rows[1:] {
			if len(row) != 5 {
				t.Fatal("malformed observation")
			}
			id, api, route := row[0], row[1], row[2]
			if route == "istest" {
				continue
			}
			t.Run(family+"/"+api+"/"+route+"/"+id, func(t *testing.T) {
				t.Logf("NATIVE %s internal/apextest/testdata/conformance/%s/org.tsv:%d %s %s", id, family, index+2, route, api)
				handler := baseline
				if id == "savedQualified" || id == "savedCollision" || id == "qualifiedLocal" || strings.HasPrefix(id, "savedContext") {
					handler = collision
				}
				var src string
				if route == "named" {
					src = "System.assert(false,'OBS|' + ReflectionNamed" + strings.TrimSuffix(api, ".0") + ".observe());"
				} else {
					sourceID := id
					if name, ok := strings.CutPrefix(id, "savedContext"); ok {
						sourceID = strings.ToLower(name[:1]) + name[1:]
					}
					data, err := os.ReadFile(filepath.Join(dir, sourceID+".apex"))
					if err != nil {
						t.Fatal(err)
					}
					src = string(data)
					if strings.HasPrefix(id, "savedContext") && sourceID != "changedReadback" {
						src = "Integer gateSourceVersion = " + strings.TrimSuffix(api, ".0") + ";\n" + src
					}
				}
				stage, value := executeAnonymousObservation(t, handler, route, api, src)
				if stage != row[3] || value != row[4] {
					t.Errorf("response = %s %q, want %s %q", stage, value, row[3], row[4])
				}
			})
		}
	}
}

func TestAnonymousAssignmentSavedOwnerWithBlockHelper(t *testing.T) {
	const base = "../apextest/testdata/conformance"
	const rejected = "System.AssertException: Assertion Failed: OBS|CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|Operation failed due to fields being inaccessible on Sobject PermissionSetAssignment, check errors on Exception or Result!  fieldNames: AssigneeId,PermissionSetId"
	handler := anonymousObservationServer(t, base, "Anon")
	for _, test := range []struct {
		name string
		want string
	}{
		{"changedAssignee", rejected},
		{"changedReadback", rejected + "/1/true/false/true/false"},
	} {
		body, err := os.ReadFile(filepath.Join(base, "g2p_assignment_update", test.name+".apex"))
		if err != nil {
			t.Fatal(err)
		}
		for _, api := range []string{"67.0", "68.0"} {
			for _, route := range []string{"anonymous", "apex-soap"} {
				t.Run(test.name+"/"+api+"/"+route, func(t *testing.T) {
					source := "void unrelated() {}\nunrelated();\n" + string(body)
					stage, value := executeAnonymousObservation(t, handler, route, api, source)
					if stage != "exception" || value != test.want {
						t.Errorf("response = %s %q, want exception %q", stage, value, test.want)
					}
				})
			}
		}
	}
}

// Direct assignment readback from r6flow_assignment_active/org.tsv.
func TestAnonymousDirectRevocationActivity(t *testing.T) {
	handler := anonymousObservationServer(t, "../apextest/testdata/conformance", "")
	const body = `Id target = [SELECT Id FROM PermissionSet WHERE Name='ProbeA'].Id;
PermissionSetAssignment a = new PermissionSetAssignment(AssigneeId=UserInfo.getUserId(), PermissionSetId=target);
insert a;
System.assertEquals(true, [SELECT IsActive FROM PermissionSetAssignment WHERE Id=:a.Id].IsActive);
a.IsRevoked = true;
update a;
a = [SELECT IsActive, IsRevoked FROM PermissionSetAssignment WHERE Id=:a.Id ALL ROWS];
System.assert(false, 'OBS|' + a.IsActive + '/' + a.IsRevoked);`
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			if stage, value := executeAnonymousObservation(t, handler, "anonymous", api, body); stage != "exception" || value != "System.AssertException: Assertion Failed: OBS|false/true" {
				t.Fatalf("%s %s", stage, value)
			}
		})
	}
}

func executeAnonymousObservation(t *testing.T, handler *Server, route, api, src string) (stage, value string) {
	t.Helper()
	rec := httptest.NewRecorder()
	var req *http.Request
	if route == "apex-soap" {
		var escaped bytes.Buffer
		if err := xml.EscapeText(&escaped, []byte(src)); err != nil {
			t.Fatal(err)
		}
		body := nativeApexSOAPEnvelope("<apex:executeAnonymous><apex:apexcode>" + escaped.String() + "</apex:apexcode></apex:executeAnonymous>")
		req = httptest.NewRequest(http.MethodPost, "/services/Soap/s/"+api+"/local", strings.NewReader(body))
		req.Header.Set("SOAPAction", "executeAnonymous")
		req.Header.Set("Content-Type", "text/xml; charset=utf-8")
	} else {
		req = httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous?"+url.Values{"anonymousBody": {src}}.Encode(), nil)
	}
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("endpoint returned HTTP %d", rec.Code)
	}
	var compiled, success json.RawMessage
	var compileProblem, exceptionMessage string
	if route == "apex-soap" {
		fields := decodeSOAPResult(t, rec.Body.String(), apexSOAPNamespace)
		compiled, success = json.RawMessage(fields["compiled"]), json.RawMessage(fields["success"])
		compileProblem, exceptionMessage = fields["compileProblem"], fields["exceptionMessage"]
	} else {
		var payload struct {
			Compiled, Success                json.RawMessage
			CompileProblem, ExceptionMessage string
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		compiled, success = payload.Compiled, payload.Success
		compileProblem, exceptionMessage = payload.CompileProblem, payload.ExceptionMessage
	}
	stage, err := anonymousObservationStage(compiled, success)
	if err != nil {
		t.Fatal(err)
	}
	switch stage {
	case "compile":
		return stage, compileProblem
	case "exception":
		return stage, exceptionMessage
	default:
		return stage, ""
	}
}

func anonymousObservationStage(compiled, success json.RawMessage) (string, error) {
	switch string(compiled) {
	case "true":
		switch string(success) {
		case "true":
			return "success", nil
		case "false":
			return "exception", nil
		}
	case "false":
		if string(success) == "false" {
			return "compile", nil
		}
	}
	return "", fmt.Errorf("executeAnonymous returned missing, invalid, or inconsistent compiled and success flags")
}

func TestAnonymousObservationStage(t *testing.T) {
	for _, tc := range []struct {
		name, compiled, success, stage string
	}{
		{"success", "true", "true", "success"},
		{"exception", "true", "false", "exception"},
		{"compile", "false", "false", "compile"},
		{"missing response", "", "", ""},
		{"missing compiled", "", "true", ""},
		{"missing success", "false", "", ""},
		{"string compiled", `"true"`, "true", ""},
		{"string success", "true", `"false"`, ""},
		{"null success", "true", "null", ""},
		{"inconsistent", "false", "true", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := anonymousObservationStage(json.RawMessage(tc.compiled), json.RawMessage(tc.success))
			if got != tc.stage || (err != nil) != (tc.stage == "") {
				t.Fatalf("stage = %q, err = %v, want stage %q", got, err, tc.stage)
			}
		})
	}
}

func anonymousObservationServer(t *testing.T, base, savedClassName string) *Server {
	t.Helper()
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	writeServerTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	dest := filepath.Join(root, "force-app/main/default")
	if err := os.CopyFS(dest, os.DirFS(filepath.Join(base, "g2p_assignment_update", "metadata"))); err != nil {
		t.Fatal(err)
	}
	putClass := func(name, api, source string) {
		path := filepath.Join(dest, "classes", name+".cls")
		writeServerTestFile(t, path, source)
		writeServerTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	}
	if savedClassName != "" {
		source, err := os.ReadFile(filepath.Join(base, "g2p_anonymous_helpers", "anon.cls"))
		if err != nil {
			t.Fatal(err)
		}
		putClass(savedClassName, "68.0", strings.Replace(string(source), "class anon ", "class "+savedClassName+" ", 1))
	} else {
		text, err := os.ReadFile(filepath.Join(base, "g2p_any_reflection", "ReflectionNamed.cls"))
		if err != nil {
			t.Fatal(err)
		}
		for i := 50; i <= 68; i++ {
			name := fmt.Sprintf("ReflectionNamed%d", i)
			putClass(name, fmt.Sprintf("%d.0", i), strings.Replace(string(text), "class ReflectionNamed ", "class "+name+" ", 1))
		}
	}
	return observationProjectServer(t, root)
}

func observationProjectServer(t *testing.T, root string) *Server {
	t.Helper()
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	schema, err := gladeschema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, schema)
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := apextest.OrgFromIndex(index)
	s := newLightningTestServer(t, &org, source)
	s.SetProjectIndex(index)
	if s.runtimeErr != nil {
		t.Fatal(s.runtimeErr)
	}
	return s
}
