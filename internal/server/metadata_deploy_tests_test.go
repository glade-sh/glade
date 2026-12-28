package server

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"
)

// glade-dx META-01: a check-only multipart deploy names its options part
// entity_content and asks for RunSpecifiedTests. It must never report
// Succeeded without having run the named tests.
func TestMetadataDeployRunSpecifiedTestsIsNotReportedAsSucceeded(t *testing.T) {
	const ns = "http://soap.sforce.com/2006/04/metadata"
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	files := []struct{ path, content string }{{"package.xml", `<Package xmlns="` + ns + `"><types><members>GladeDxHttpCheck</members><members>GladeDxHttpCheckTest</members><members>GladeDxHttpUnselectedTest</members><name>ApexClass</name></types><version>67.0</version></Package>`}}
	for name, body := range map[string]string{
		"GladeDxHttpCheck":          "public class GladeDxHttpCheck { public static Decimal units(Id recordId) { return [SELECT Inspected_Units__c FROM Dock_Inspection__c WHERE Id = :recordId WITH SYSTEM_MODE].Inspected_Units__c; } }",
		"GladeDxHttpCheckTest":      "@IsTest private class GladeDxHttpCheckTest { @IsTest static void checksPersistedUnits() { System.assertEquals(Decimal.valueOf('19'), 19, 'Glade DX HTTP expected assertion'); } }",
		"GladeDxHttpUnselectedTest": "@IsTest private class GladeDxHttpUnselectedTest { @IsTest static void mustNotRun() { System.assert(false, 'Unselected Glade DX HTTP test ran'); } }",
	} {
		files = append(files,
			struct{ path, content string }{"classes/" + name + ".cls", body},
			struct{ path, content string }{"classes/" + name + ".cls-meta.xml", `<ApexClass xmlns="` + ns + `"><apiVersion>67.0</apiVersion><status>Active</status></ApexClass>`})
	}
	for _, f := range files {
		file, err := zw.Create(f.path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(file, f.content); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	multipartBody := func(options string, zipBytes []byte) []byte {
		var out bytes.Buffer
		out.WriteString("--B\r\nContent-Disposition: form-data; name=\"entity_content\"\r\nContent-Type: application/json\r\n\r\n" + options)
		out.WriteString("\r\n--B\r\nContent-Disposition: form-data; name=\"file\"; filename=\"glade-dx.zip\"\r\nContent-Type: application/zip\r\n\r\n")
		out.Write(zipBytes)
		out.WriteString("\r\n--B--\r\n")
		return out.Bytes()
	}
	const testOptions = `{"deployOptions":{"checkOnly":true,"rollbackOnError":true,"singlePackage":true,"testLevel":"RunSpecifiedTests","runTests":["GladeDxHttpCheckTest"]}}`
	for _, tc := range []struct {
		name, body, contentType, want string
		status                        int
	}{
		// The named test never calls GladeDxHttpCheck and the object it reads
		// is missing, so the validation fails.
		{"multipart entity_content", string(multipartBody(testOptions, archive.Bytes())), "multipart/form-data; boundary=B", `"id"`, http.StatusCreated},
		// Native: metadata_deploy_run_tests/org.tsv runtests_without_level.
		{"multipart runTests without level", string(multipartBody(`{"deployOptions":{"checkOnly":true,"runTests":["GladeDxHttpCheckTest"]}}`, archive.Bytes())), "multipart/form-data; boundary=B", "runTests can only be used with a testLevel of RunSpecifiedTests", http.StatusForbidden},
		// Native: g2p_writes/org.tsv metadata/deployRequest "valid". A JSON
		// body with deployOptions is a quick-deploy request and is refused.
		{"json substitute", testOptions, "application/json", "ARGUMENT_OBJECT_PARSE_ERROR", http.StatusBadRequest},
		// Without the JSON media type the local job would otherwise report success.
		{"json body without json media type", testOptions, "text/plain", "does not run Apex tests", http.StatusNotImplemented},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := testOrg()
			s := &gatePageState{server: New(&org)}
			defer s.server.Close()
			response := s.send("POST", gateBase("67")+"metadata/deployRequest", []byte(tc.body), map[string]string{"Content-Type": tc.contentType})
			if response.code != tc.status || !strings.Contains(string(response.raw), tc.want) {
				t.Errorf("deploy returned HTTP %d %s, want %d containing %q", response.code, response.raw, tc.status, tc.want)
			}
			for _, job := range s.server.metadataJobs {
				if job.status() != "Failed" {
					t.Errorf("deploy job status = %s, want Failed", job.status())
				}
			}
			want := 0
			if tc.status == http.StatusCreated {
				want = 1
			}
			if got := len(s.server.metadataJobs); got != want {
				t.Errorf("deploy published %d jobs, want %d", got, want)
			}
		})
	}

	// The entity_content part carries the deploy options: checkOnly is honored.
	org := testOrg()
	s := &gatePageState{server: New(&org)}
	defer s.server.Close()
	body := gateMetaBody(t, "EntityContentProbe", "67.0", "")
	body = bytes.Replace(body, []byte(`name="json"`), []byte(`name="entity_content"`), 1)
	body = bytes.Replace(body, []byte(`{"deployOptions":{"rollbackOnError":true,"singlePackage":true}}`), []byte(`{"deployOptions":{"checkOnly":true,"rollbackOnError":true,"singlePackage":true}}`), 1)
	response := s.send("POST", gateBase("67")+"metadata/deployRequest", body, map[string]string{"Content-Type": "multipart/form-data; boundary=G2Bound"})
	if response.code != http.StatusCreated {
		t.Fatalf("entity_content deploy returned HTTP %d %s, want 201", response.code, response.raw)
	}
	if _, published := s.server.Source.componentBy[metadataComponentKey("StaticResource", "EntityContentProbe")]; published {
		t.Errorf("check-only entity_content deploy published its resource")
	}
	for _, job := range s.server.metadataJobs {
		if !job.CheckOnly {
			t.Errorf("entity_content deploy job checkOnly = false, want true")
		}
	}
}
