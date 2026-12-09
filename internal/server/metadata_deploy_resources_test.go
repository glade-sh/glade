package server

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestMetadataMultipartRequiresValidOptionsAndClosingBoundary(t *testing.T) {
	const name = "DeployBoundaryProbe"
	for _, tc := range []struct {
		name    string
		options string
		closing string
		status  int
		created bool
	}{
		{"publish", `{"deployOptions":{"checkOnly":false}}`, "--G2Bound--\r\n", http.StatusCreated, true},
		{"validate only", `{"deployOptions":{"checkOnly":true}}`, "--G2Bound--", http.StatusCreated, false},
		{"string option", `{"deployOptions":{"checkOnly":"true"}}`, "--G2Bound--\r\n", http.StatusBadRequest, false},
		{"null option", `{"deployOptions":{"checkOnly":null}}`, "--G2Bound--\r\n", http.StatusBadRequest, false},
		{"null options", `{"deployOptions":null}`, "--G2Bound--\r\n", http.StatusBadRequest, false},
		{"truncated close", `{"deployOptions":{"checkOnly":false}}`, "--G2Bound-", http.StatusBadRequest, false},
		{"truncated delimiter", `{"deployOptions":{"checkOnly":false}}`, "--G2Bound", http.StatusBadRequest, false},
		{"truncated next part headers", `{"deployOptions":{"checkOnly":false}}`, "--G2Bound\r\n", http.StatusBadRequest, false},
		{"boundary text in a part", `{"deployOptions":{"checkOnly":false}}`, "--G2Bound\r\nContent-Disposition: form-data; name=\"ignored\"\r\n\r\ntext\n--G2Bound--\ntext\r\n--G2Bound\r\n", http.StatusBadRequest, false},
		{"multipart epilogue", `{"deployOptions":{"checkOnly":false}}`, "--G2Bound--\r\nepilogue", http.StatusCreated, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := testOrg()
			s := &gatePageState{server: New(&org)}
			defer s.server.Close()
			body := gateMetaBody(t, name, "67.0", "")
			body = bytes.Replace(body, []byte(`{"deployOptions":{"rollbackOnError":true,"singlePackage":true}}`), []byte(tc.options), 1)
			body = append(bytes.TrimSuffix(body, []byte("--G2Bound--\r\n")), tc.closing...)
			response := s.send("POST", gateBase("67")+"metadata/deployRequest", body, map[string]string{"Content-Type": "multipart/form-data; boundary=G2Bound"})
			if response.code != tc.status {
				t.Errorf("deploy returned HTTP %d, want %d: %s", response.code, tc.status, response.raw)
			}
			_, created := s.server.Source.componentBy[metadataComponentKey("StaticResource", name)]
			if created != tc.created {
				t.Errorf("published = %t, want %t", created, tc.created)
			}
			if got := len(s.server.metadataJobs); (got == 1) != (tc.status == http.StatusCreated) {
				t.Errorf("unexpected job count %d", got)
			}
		})
	}
}

func TestMetadataDeploymentPublishesResourceReadback(t *testing.T) {
	org := testOrg()
	org.Metadata.StaticResources = []storage.StaticResourceMetadata{{Name: "Replaced", Content: "old"}}
	s := &gatePageState{server: New(&org)}
	defer s.server.Close()
	base := gateBase("67")
	deploy := func(name, content string) {
		t.Helper()
		response := s.send("POST", base+"metadata/deployRequest", gateMetaBodyContent(t, name, "67.0", "", content), map[string]string{"Content-Type": "multipart/form-data; boundary=G2Bound"})
		if response.code != http.StatusCreated {
			t.Fatalf("%s deployment returned %d: %s", name, response.code, response.raw)
		}
	}
	resource := func(name string, status int, content string) {
		t.Helper()
		response := s.send("GET", "/resource/"+name, nil, nil)
		if response.code != status || status == http.StatusOK && string(response.raw) != content {
			t.Errorf("%s GET returned %d %q, want %d %q", name, response.code, response.raw, status, content)
		}
	}
	toolingRows := func() []any {
		t.Helper()
		response := s.send("GET", base+"tooling/query?q="+url.QueryEscape("SELECT Id, Name FROM StaticResource"), nil, nil)
		rows, _ := gateObject(response.data)["records"].([]any)
		if response.code != http.StatusOK || len(rows) != 2 {
			t.Errorf("Tooling get returned %d %s, want two records", response.code, response.raw)
		}
		return rows
	}
	var archive bytes.Buffer
	z := zip.NewWriter(&archive)
	entry, err := z.Create("scripts/main.js")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("bundle")); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}

	resource("NewAssets", http.StatusNotFound, "")
	resource("Replaced", http.StatusOK, "old")
	deploy("NewAssets", archive.String())
	deploy("Replaced", "replacement")
	resource("NewAssets", http.StatusOK, archive.String())
	resource("NewAssets/scripts/main.js", http.StatusOK, "bundle")
	resource("NewAssets/scripts/absent.js", http.StatusNotFound, "")
	resource("Replaced", http.StatusOK, "replacement")
	if got, ok := resourceForName(org.Metadata.StaticResources, "Replaced"); !ok || got.Content != "replacement" {
		t.Errorf("registry content = %q", got.Content)
	}
	response := s.send("GET", base+"query?q="+url.QueryEscape("SELECT BodyLength FROM StaticResource WHERE Name='Replaced'"), nil, nil)
	rows, _ := gateObject(response.data)["records"].([]any)
	if response.code != http.StatusOK || len(rows) != 1 || gateObject(rows[0])["BodyLength"] != float64(len("replacement")) {
		t.Errorf("ordinary StaticResource query returned %d %s", response.code, response.raw)
	}
	ids := func(rows []any) map[any]bool {
		result := map[any]bool{}
		for _, row := range rows {
			result[gateObject(row)["Id"]] = true
		}
		return result
	}
	before := ids(toolingRows())
	root := t.TempDir()
	writeServerTestFile(t, filepath.Join(root, "staticresources", "rePLACED.resource"), "unrelated disk bytes")
	t.Chdir(root)
	deploy("rePLACED", "")
	resource("Replaced", http.StatusOK, "")
	response = s.send("GET", base+"metadata/components/StaticResource/Replaced", nil, nil)
	if response.code != http.StatusOK || gateObject(response.data)["content"] != "" {
		t.Errorf("empty Metadata resource returned %d %s", response.code, response.raw)
	}
	after := ids(toolingRows())
	for id := range before {
		if !after[id] {
			t.Errorf("case-only update lost the Tooling ID %v", id)
		}
	}
}
