package server

import (
	"compress/gzip"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

func TestEnterpriseRESTPermissionDescribeNativeConformance(t *testing.T) {
	type describe struct {
		Fields []struct{ Name string }
	}
	containsField := func(payload describe) bool {
		for _, field := range payload.Fields {
			if field.Name == "PermissionsFieldServiceAccess" {
				return true
			}
		}
		return false
	}
	const fixture = "../apextest/testdata/conformance/standard_describe_profiles/P11"
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionEnterprise})
	storage.EnsureDeterministicPlatformData(&org)
	server := New(&org)
	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			file, err := os.Open(filepath.Join(fixture, "api"+api, "default", "describes.json.gz"))
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			decoded, err := gzip.NewReader(file)
			if err != nil {
				t.Fatal(err)
			}
			defer decoded.Close()
			var capture struct{ Describes map[string]describe }
			if err := json.NewDecoder(decoded).Decode(&capture); err != nil {
				t.Fatal(err)
			}
			want, got := map[string]bool{}, map[string]bool{}
			version := "v" + api + ".0"
			for _, object := range []string{"Profile", "PermissionSet"} {
				payload, ok := capture.Describes[object]
				if !ok || len(payload.Fields) == 0 {
					t.Fatalf("missing native %s describe", object)
				}
				want[object] = containsField(payload)
				recorder := httptest.NewRecorder()
				req := httptest.NewRequest(http.MethodGet, "/services/data/"+version+"/sobjects/"+object+"/describe", nil)
				// The partial REST API window leaves v62 outside ServeHTTP.
				server.handleObject(recorder, req, version, []string{object, "describe"})
				var actual describe
				if err := json.Unmarshal(recorder.Body.Bytes(), &actual); err != nil || len(actual.Fields) == 0 || recorder.Code != http.StatusOK {
					t.Fatalf("%s describe HTTP %d, fields %d, decode %v", object, recorder.Code, len(actual.Fields), err)
				}
				got[object] = containsField(actual)
			}
			if !maps.Equal(got, want) {
				t.Fatalf("native %v, Glade %v", want, got)
			}
		})
	}
}

func TestLegacyEnterprisePermissionDescribe(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionEnterprise})
	storage.EnsureDeterministicPlatformData(&org)
	h := New(&org)
	org.Features = nil
	if profile, _ := storage.StandardAPI68DescribeProfile(org.ResolvedFeaturesReadOnly()); profile != "P11" {
		t.Fatal("fixture did not restore Enterprise shape")
	}
	rec := neighborHTTPRequest(h, http.MethodGet, "/services/data/v67.0/sobjects/Profile/describe", "", "")
	var desc struct{ Fields []struct{ Name string } }
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &desc) != nil || len(desc.Fields) == 0 {
		t.Fatalf("describe status %d", rec.Code)
	}
	for _, field := range desc.Fields {
		if field.Name == "PermissionsFieldServiceAccess" {
			t.Fatal("restored Enterprise describe included PermissionsFieldServiceAccess")
		}
	}
}
