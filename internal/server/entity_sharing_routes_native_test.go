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
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestEntitySharingRoutesNative(t *testing.T) {
	for _, edition := range []string{"developer", "enterprise"} {
		base := filepath.Join("..", "apextest", "testdata", "conformance", "g2p_sharing_"+edition)
		file, err := os.Open(filepath.Join(base, "org.tsv"))
		if err != nil {
			t.Fatal(err)
		}
		reader := csv.NewReader(file)
		reader.Comma = '\t'
		rows, err := reader.ReadAll()
		file.Close()
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) == 0 || !slices.Equal(rows[0], []string{"overlay", "api", "route", "control", "status", "value"}) {
			t.Fatal("missing native sharing capture columns")
		}
		type evidence struct {
			status, value string
			line          int
		}
		native := make(map[[4]string]evidence)
		for i, row := range rows[1:] {
			key := [4]string{row[0], row[1], row[2], row[3]}
			if _, seen := native[key]; seen {
				t.Fatalf("%s/org.tsv:%d duplicates %v", base, i+2, key)
			}
			native[key] = evidence{row[4], row[5], i + 2}
		}
		overlays := []string{"transfer"}
		if edition == "developer" {
			overlays = []string{"omitted", "lead-read", "read-write", "transfer"}
		}
		if len(native) != len(overlays)*19*3*2 {
			t.Fatalf("%s: incomplete native matrix (%d rows)", base, len(native))
		}
		if edition == "developer" {
			overlays = append(overlays, "dependency-supplied")
		}
		for _, variant := range overlays {
			t.Run(edition+"/"+variant, func(t *testing.T) {
				dependency := variant == "dependency-supplied"
				overlay := variant
				if dependency {
					overlay = "omitted"
				}
				host := entitySharingRouteServer(t, base, overlay, dependency)
				for version := 50; version <= 68; version++ {
					api := fmt.Sprintf("%d.0", version)
					for _, route := range []string{"rest", "static", "dynamic"} {
						for _, control := range []string{"models", "absent"} {
							key := [4]string{overlay, api, route, control}
							row, ok := native[key]
							if !ok {
								t.Fatalf("missing %s %v", base, key)
							}
							t.Run(api+"/"+route+"/"+control, func(t *testing.T) {
								t.Logf("NATIVE %s %s/org.tsv:%d %s %s", control+"-"+overlay+"-"+row.status, "internal/apextest/testdata/conformance/g2p_sharing_"+edition, row.line, route, api)
								resource, extension, parameter := "tooling/executeAnonymous/", ".apex", "anonymousBody"
								if route == "rest" {
									resource, extension, parameter = "query", ".soql", "q"
								}
								source, err := os.ReadFile(filepath.Join(base, route+"-"+control+extension))
								if err != nil {
									t.Fatal(err)
								}
								requestBody := string(source)
								if route == "rest" {
									requestBody = strings.TrimSuffix(requestBody, "\n")
								}
								path := "/services/data/v" + api + "/" + resource + "?" + parameter + "=" + url.QueryEscape(requestBody)
								rec := httptest.NewRecorder()
								request := httptest.NewRequest(http.MethodGet, path, nil)
								request.Header.Set("Accept", "application/json")
								host.ServeHTTP(rec, request)
								status, value := entitySharingRouteOutcome(t, rec, route)
								if status != row.status || value != row.value {
									t.Fatalf("Glade %s %s, native %s %s", status, value, row.status, row.value)
								}
							})
						}
					}
				}
			})
		}
	}
}

func entitySharingRouteServer(t *testing.T, base, overlay string, dependency bool) *Server {
	t.Helper()
	root := filepath.Join(t.TempDir(), "consumer")
	config, err := os.ReadFile(filepath.Join(base, "project-scratch-def.json"))
	if err != nil {
		t.Fatal(err)
	}
	writeServerTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(config))
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	if err := os.MkdirAll(filepath.Join(root, "force-app"), 0755); err != nil {
		t.Fatal(err)
	}
	models := map[string][2]string{
		"lead-read": {"ReadWrite", "Read"}, "read-write": {"ReadWrite", "ReadWrite"},
		"transfer": {"ReadWriteTransfer", "ReadWriteTransfer"},
	}
	if strings.HasSuffix(base, "enterprise") {
		writeServerTestFile(t, filepath.Join(root, "force-app/main/default/objects/Account/Account.object-meta.xml"),
			`<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	}
	if overlay != "omitted" {
		for i, name := range []string{"Case", "Lead"} {
			writeServerTestFile(t, filepath.Join(root, "force-app/main/default/objects", name, name+".object-meta.xml"),
				`<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><sharingModel>`+models[overlay][i]+`</sharingModel></CustomObject>`)
		}
	}
	// Compare the split project's effective capabilities with the complete
	// scratch definition actually used to provision the native org.
	want := project.OrgShapeFeatures(root)
	if dependency {
		entitySharingRouteDependency(t, root, config)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if dependency {
		if len(p.ManagedPackageDependencies) != 1 || p.ManagedPackageDependencies[0].Status != "loaded" {
			t.Fatalf("Communities dependency was not loaded: %v", p.DependencyDiagnostics)
		}
		got := project.EffectiveOrgShapeFeatures(p)
		slices.Sort(want)
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("dependency-supplied effective features %v, provisioning definition %v", got, want)
		}
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(p, sch)
	if index.HasErrors() {
		t.Fatal(index.Diagnostics)
	}
	projectOrg := apextest.OrgFromIndex(index)
	// Retain the deployed object definitions and effective scratch shape.
	// A full inventory copy for each executeAnonymous request is unnecessary.
	org := storage.NewOrgState()
	org.Features = projectOrg.Features
	for _, name := range []string{"Account", "Case", "Lead"} {
		org.Objects[name] = projectOrg.Objects[name]
	}
	host := New(&org)
	t.Cleanup(func() { host.Close() })
	host.SetProjectIndex(index)
	return host
}

// Only the consumer supplies the edition and the additional feature. The
// declared local SFDX package supplies the Communities feature and settings.
func entitySharingRouteDependency(t *testing.T, root string, config []byte) {
	t.Helper()
	type definition struct {
		Edition  string                     `json:"edition,omitempty"`
		Features []string                   `json:"features,omitempty"`
		Settings map[string]json.RawMessage `json:"settings,omitempty"`
	}
	var consumer definition
	if err := json.Unmarshal(config, &consumer); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(consumer.Features, "Communities") || len(consumer.Settings["communitiesSettings"]) == 0 {
		t.Fatal("missing effective native Communities configuration")
	}
	dependency := definition{Features: []string{"Communities"}, Settings: map[string]json.RawMessage{"communitiesSettings": consumer.Settings["communitiesSettings"]}}
	consumer.Features = slices.DeleteFunc(consumer.Features, func(f string) bool { return f == "Communities" })
	delete(consumer.Settings, "communitiesSettings")
	dep := filepath.Join(filepath.Dir(root), "communities")
	for path, scratch := range map[string]definition{root: consumer, dep: dependency} {
		data, err := json.Marshal(scratch)
		if err != nil {
			t.Fatal(err)
		}
		writeServerTestFile(t, filepath.Join(path, "config/project-scratch-def.json"), string(data))
	}
	writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true,"dependencies":[{"package":"G2PCommunities"}]}]}`)
	writeServerTestFile(t, filepath.Join(root, "glade.yml"), "project:\n  dependencyPaths: [\"../communities\"]\n")
	writeServerTestFile(t, filepath.Join(dep, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true,"package":"G2PCommunities"}]}`)
	if err := os.MkdirAll(filepath.Join(dep, "force-app"), 0755); err != nil {
		t.Fatal(err)
	}
	local := project.OrgShapeFeatures(root)
	if slices.Contains(local, "Communities") || slices.Contains(local, "NetworksEnabled") {
		t.Fatalf("unexpected consumer-local Communities settings: %v", local)
	}
}

func entitySharingRouteOutcome(t *testing.T, rec *httptest.ResponseRecorder, route string) (string, string) {
	t.Helper()
	if rec.Code != http.StatusOK {
		var failures []struct{ ErrorCode, Message string }
		if err := json.Unmarshal(rec.Body.Bytes(), &failures); err != nil || len(failures) != 1 {
			t.Fatalf("unexpected HTTP %d: %s", rec.Code, rec.Body.String())
		}
		return fmt.Sprintf("http-%d", rec.Code), entitySharingRouteDiagnostic(failures[0].ErrorCode + " " + failures[0].Message)
	}
	observed := []string{}
	if route == "rest" {
		// Each record also contains an attributes object. Decode only the projected fields.
		var response struct {
			TotalSize int
			Done      bool
			Records   []map[string]json.RawMessage
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		if !response.Done || response.TotalSize != len(response.Records) {
			t.Fatalf("incomplete REST query result")
		}
		for _, record := range response.Records {
			fields := []string{}
			for _, name := range []string{"QualifiedApiName", "InternalSharingModel", "ExternalSharingModel"} {
				var value *string
				if err := json.Unmarshal(record[name], &value); err != nil {
					t.Fatalf("invalid projected field %s: %v", name, err)
				}
				text := "null"
				if value != nil {
					text = *value
				}
				fields = append(fields, text)
			}
			observed = append(observed, strings.Join(fields, "|"))
		}
	} else {
		var result struct {
			Compiled, Success                *bool
			CompileProblem, ExceptionMessage string
			Line, Column                     *int
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || result.Compiled == nil || result.Success == nil {
			t.Fatalf("unexpected Tooling response: %s", rec.Body.String())
		}
		if !*result.Compiled {
			if result.Line == nil || result.Column == nil {
				t.Fatal("missing compile diagnostic location")
			}
			return "compile", entitySharingRouteDiagnostic(fmt.Sprintf("%d:%d: %s", *result.Line, *result.Column, result.CompileProblem))
		}
		if *result.Success {
			t.Fatal("anonymous capture missed its assertion transport")
		}
		_, payload, ok := strings.Cut(result.ExceptionMessage, "G2P005MODELS=")
		if !ok {
			return "exception", entitySharingRouteDiagnostic(result.ExceptionMessage)
		}
		if err := json.Unmarshal([]byte(payload), &observed); err != nil {
			t.Fatal(err)
		}
	}
	value, err := json.Marshal(observed)
	if err != nil {
		t.Fatal(err)
	}
	return "rows", string(value)
}

func entitySharingRouteDiagnostic(message string) string {
	return strings.NewReplacer(`\`, `\\`, "\r", `\r`, "\n", `\n`, "\t", `\t`).Replace(message)
}

func TestEntitySharingHistoricalRESTPagination(t *testing.T) {
	org := storage.NewOrgState()
	names := make([]string, maxQueryBatchSize+1)
	for i := range names {
		name := fmt.Sprintf("PageEntity%d__c", i)
		org.Objects[name] = storage.ObjectState{Definition: storage.ObjectDefinition{APIName: name}}
		names[i] = "'" + name + "'"
	}
	host := New(&org)
	t.Cleanup(func() { host.Close() })

	query := "SELECT QualifiedApiName, InternalSharingModel, ExternalSharingModel FROM EntityDefinition WHERE QualifiedApiName IN (" + strings.Join(names, ",") + ")"
	type page struct {
		TotalSize      int              `json:"totalSize"`
		Done           bool             `json:"done"`
		NextRecordsURL string           `json:"nextRecordsUrl"`
		Records        []map[string]any `json:"records"`
	}
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		host.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec
	}
	readPage := func(t *testing.T, rec *httptest.ResponseRecorder) page {
		t.Helper()
		var payload page
		if rec.Code != http.StatusOK {
			t.Fatalf("HTTP %d: %s", rec.Code, rec.Body)
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		return payload
	}
	for _, major := range []int{50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 61} {
		t.Run(fmt.Sprint(major), func(t *testing.T) {
			route := fmt.Sprintf("/services/data/v%d.0/query", major)
			first := readPage(t, get(route+"?q="+url.QueryEscape(query)))
			if first.Done || first.TotalSize != len(names) || len(first.Records) != maxQueryBatchSize || !strings.HasPrefix(first.NextRecordsURL, route+"/") {
				t.Fatalf("first page: done=%t, total=%d, records=%d, next=%q", first.Done, first.TotalSize, len(first.Records), first.NextRecordsURL)
			}
			wrongVersion := 50
			if major == 50 {
				wrongVersion = 51
			}
			wrongURL := fmt.Sprintf("/services/data/v%d.0/query", wrongVersion) + strings.TrimPrefix(first.NextRecordsURL, route)
			if rec := get(wrongURL); rec.Code != http.StatusNotFound {
				t.Fatalf("locator requested at a different historical version: HTTP %d", rec.Code)
			}
			last := readPage(t, get(first.NextRecordsURL))
			if !last.Done || last.TotalSize != len(names) || len(last.Records) != 1 || last.NextRecordsURL != "" {
				t.Fatalf("last page: done=%t, total=%d, records=%d, next=%q", last.Done, last.TotalSize, len(last.Records), last.NextRecordsURL)
			}
			finalName := last.Records[0]["QualifiedApiName"]
			for _, row := range first.Records {
				if row["QualifiedApiName"] == finalName {
					t.Fatalf("last page repeats an entity from the first page: %v", finalName)
				}
			}
			if finalName == nil {
				t.Fatal("last page is missing QualifiedApiName")
			}
			if rec := get(first.NextRecordsURL); rec.Code != http.StatusNotFound {
				t.Fatalf("consumed locator: HTTP %d", rec.Code)
			}
		})
	}
}
