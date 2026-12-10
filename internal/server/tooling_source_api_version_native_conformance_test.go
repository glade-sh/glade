package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestToolingSourceAPIVersionNativeConformance(t *testing.T) {
	fixtures := readToolingSourceVersionTSV(t, "cases.tsv", "object,name,path,source,sidecar")
	observations := readToolingSourceVersionTSV(t, "org.tsv", "object,name,sidecar_api_version,tooling_api_version")
	if len(fixtures) != 12 || len(observations) != 4*(68-49+1) {
		t.Fatalf("incomplete Tooling API version capture: %d fixtures, %d observations", len(fixtures), len(observations))
	}
	nativeVersions := make(map[[2]string]string, len(observations))
	for _, row := range observations {
		nativeVersions[[2]string{row[0], row[1]}] = row[3]
	}
	if len(nativeVersions) != len(observations) {
		t.Fatal("duplicate Tooling API version observation")
	}

	const projectVersion = "68.0"
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+projectVersion+`"}`)

	type queryCase struct {
		object, name, wantVersion string
		filterByVersion           bool
	}
	var queries []queryCase
	writeFixture := func(row []string, version string, filterByVersion bool) {
		path := filepath.Join(root, "force-app/main/default", row[2])
		writeServerTestFile(t, path, row[3]+"\n")
		if row[4] != "" {
			writeServerTestFile(t, path+"-meta.xml", row[4]+"\n")
		}
		queries = append(queries, queryCase{row[0], row[1], version, filterByVersion})
	}
	// The API 62 fixtures are the templates for the additional native versions.
	for _, row := range append([][]string(nil), fixtures...) {
		if !strings.HasSuffix(row[1], "62") {
			continue
		}
		for major := 50; major < 68; major++ {
			if major == 62 {
				continue
			}
			suffix := strconv.Itoa(major)
			rename := strings.NewReplacer(row[1], strings.TrimSuffix(row[1], "62")+suffix, "<apiVersion>62.0</apiVersion>", "<apiVersion>"+suffix+".0</apiVersion>")
			fixtures = append(fixtures, []string{row[0], rename.Replace(row[1]), rename.Replace(row[2]), rename.Replace(row[3]), rename.Replace(row[4])})
		}
	}
	for _, row := range fixtures {
		key := [2]string{row[0], row[1]}
		version, ok := nativeVersions[key]
		if !ok {
			t.Fatalf("missing native Tooling observation for %s %s", row[0], row[1])
		}
		delete(nativeVersions, key)
		writeFixture(row, version, false)
	}

	// These local controls exercise fallback for missing and versionless sidecars.
	for _, row := range [][]string{
		{"ApexClass", "NoClassSidecar", "classes/NoClassSidecar.cls", "public class NoClassSidecar {}", ""},
		{"ApexClass", "VersionlessClass", "classes/VersionlessClass.cls", "public class VersionlessClass {}", "<ApexClass><status>Active</status></ApexClass>"},
		{"ApexTrigger", "NoTriggerSidecar", "triggers/NoTriggerSidecar.trigger", "trigger NoTriggerSidecar on Account (before insert) {}", ""},
		{"ApexTrigger", "VersionlessTrigger", "triggers/VersionlessTrigger.trigger", "trigger VersionlessTrigger on Account (before insert) {}", "<ApexTrigger><status>Active</status></ApexTrigger>"},
	} {
		writeFixture(row, projectVersion, false)
	}

	// Glade also accepts a leading v on Apex sidecar versions.
	for _, row := range [][]string{
		{"ApexClass", "PrefixedClassVersion", "classes/PrefixedClassVersion.cls", "public class PrefixedClassVersion {}", "<ApexClass><apiVersion>v68.0</apiVersion><status>Active</status></ApexClass>"},
		{"ApexTrigger", "PrefixedTriggerVersion", "triggers/PrefixedTriggerVersion.trigger", "trigger PrefixedTriggerVersion on Account (before insert) {}", "<ApexTrigger><apiVersion>v68.0</apiVersion><status>Active</status></ApexTrigger>"},
	} {
		writeFixture(row, "68.0", true)
	}

	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := testOrg()
	handler := NewWithSource(&org, source)
	t.Cleanup(func() { handler.Close() })

	for _, tc := range queries {
		t.Run(tc.object+"/"+tc.name, func(t *testing.T) {
			query := fmt.Sprintf("SELECT Name, ApiVersion FROM %s WHERE Name = '%s'", tc.object, tc.name)
			if tc.filterByVersion {
				query += " AND ApiVersion = " + tc.wantVersion
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/services/data/v68.0/tooling/query?q="+url.QueryEscape(query), nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("Tooling query returned %d: %s", rec.Code, rec.Body.String())
			}
			var payload struct {
				Records []struct {
					Name       string
					APIVersion *float64
				}
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			if len(payload.Records) != 1 || payload.Records[0].Name != tc.name {
				t.Fatalf("expected exactly one record for %s: %s", tc.name, rec.Body.String())
			}
			want, err := strconv.ParseFloat(tc.wantVersion, 64)
			if err != nil {
				t.Fatal(err)
			}
			got := payload.Records[0].APIVersion
			if got == nil {
				t.Fatal("missing numeric ApiVersion")
			}
			if *got != want {
				t.Fatalf("ApiVersion = %g, want %s", *got, tc.wantVersion)
			}
		})
	}
}

func readToolingSourceVersionTSV(t *testing.T, name, header string) [][]string {
	t.Helper()
	file, err := os.Open(filepath.Join("testdata/conformance/tooling-source-api-version", name))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 || strings.Join(rows[0], ",") != header {
		t.Fatalf("unexpected header in %s", name)
	}
	return rows[1:]
}
