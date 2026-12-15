package server

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/visualforce"
	"golang.org/x/net/html"
)

func TestVisualforcePageUpdateNativeConformance(t *testing.T) {
	replayPageDeployments(t, filepath.Join("..", "visualforce", "testdata", "page_update_retention"))
}
func TestVisualforceColdQualifiedIncludeNativeConformance(t *testing.T) {
	replayPageDeployments(t, filepath.Join("..", "visualforce", "testdata", "page_update_retention", "cold"))
}
func replayPageDeployments(t *testing.T, folder string) {
	t.Helper()
	receipts := map[string][][]string{}
	for _, row := range validationRows(t, folder, "org.tsv", "id\trepeat\tutc\thttp\tbody") {
		receipts[row[0]] = append(receipts[row[0]], row)
	}
	cases := validationRows(t, folder, "cases.tsv", "id\tapi\tmethod\ttarget\tsource")
	if len(receipts) != len(cases) {
		t.Fatal("missing observations")
	}
	var family, root string
	var p project.Project
	var handler *Server
	for _, f := range cases {
		id, api, route, page := f[0], f[1], f[2], f[3]
		key := strings.Split(id, "-")[0]
		if key == "include" || key == "cold" {
			key += "-" + api
		}
		if family != key {
			family = key
			root = t.TempDir()
			handler = nil
			writeServerTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"65.0"}`)
		}
		turns := receipts[id]
		if len(turns) != 2 || turns[0][1] != "1" || turns[1][1] != "2" || turns[0][4] != turns[1][4] {
			t.Fatalf("%s: expected two agreeing observations", id)
		}
		var httpStats [][]json.RawMessage
		if err := json.Unmarshal([]byte(turns[0][3]), &httpStats); err != nil || len(httpStats) == 0 || len(httpStats[len(httpStats)-1]) != 2 {
			t.Fatalf("%s: malformed HTTP observation", id)
		}
		endpointStatus, err := strconv.Atoi(string(httpStats[len(httpStats)-1][0]))
		if err != nil {
			t.Fatal(err)
		}
		expectedBody := turns[0][4]
		if route == "GET" && !reflect.DeepEqual(turns[0][3:], turns[1][3:]) {
			t.Fatalf("%s: GET repetitions disagree", id)
		}
		if route == "Metadata deploy" {
			var src string
			if err := json.Unmarshal([]byte(f[4]), &src); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, "force-app/main/default/pages", page+".page")
			writeServerTestFile(t, path, src)
			writeServerTestFile(t, path+"-meta.xml", "<ApexPage><apiVersion>"+api+"</apiVersion></ApexPage>")
			var nativeDeploy struct {
				Success  string
				Failures []struct{ Problem string }
			}
			if err := json.Unmarshal([]byte(expectedBody), &nativeDeploy); err != nil {
				t.Fatal(err)
			}
			next, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			names, rejections := visualforce.PageNamesWithDiagnostics(next, nil)
			runtime.KeepAlive(p)
			p = next
			var gotMessages, wantMessages []string
			for _, failure := range nativeDeploy.Failures {
				wantMessages = append(wantMessages, failure.Problem)
			}
			for _, failure := range rejections {
				if failure.File == path {
					gotMessages = append(gotMessages, failure.Message)
				}
			}
			if !slices.Equal(gotMessages, wantMessages) {
				t.Errorf("%s diagnostic = %q, native %q", id, gotMessages, wantMessages)
			}
			if accepted := slices.Contains(names, page) && len(gotMessages) == 0; accepted != (nativeDeploy.Success == "true") {
				t.Errorf("%s accepted=%t, native success=%s", id, accepted, nativeDeploy.Success)
			}
			// Build the handler after the parent initial deployment, then keep
			// it alive across the attempted update and both subsequent GETs.
			continue
		}
		if route != "GET" {
			t.Fatalf("%s unknown route %q", id, route)
		}
		if handler == nil {
			meta, err := NewSourceMetadataFromProject(p)
			if err != nil {
				t.Fatal(err)
			}
			org := testOrg()
			handler = newVisualforceHTMLTestServer(t, &org, meta)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, page, nil))
		var contentType string
		if err := json.Unmarshal(httpStats[len(httpStats)-1][1], &contentType); err != nil {
			t.Fatal(err)
		}
		nativeMedia, _, err := mime.ParseMediaType(contentType)
		if err != nil {
			t.Fatal(err)
		}
		localMedia, _, err := mime.ParseMediaType(rec.Header().Get("Content-Type"))
		if err != nil || nativeMedia != localMedia {
			t.Errorf("%s media type %q, native %q", id, localMedia, nativeMedia)
		}
		var want map[string]any
		if err := json.Unmarshal([]byte(expectedBody), &want); err != nil {
			t.Fatal(err)
		}
		if rec.Code != endpointStatus {
			t.Errorf("%s status=%d, want %d", id, rec.Code, endpointStatus)
		}
		for _, key := range []string{"VfOriginalReceipt", "VfReplacementReceipt", "VfIncludingReceipt"} {
			got := strings.Contains(rec.Body.String(), key)
			if got != want[key] {
				t.Errorf("%s %s=%v, want %v", id, key, got, want[key])
			}
		}
		doc, err := html.Parse(strings.NewReader(rec.Body.String()))
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for node := range doc.Descendants() {
			if node.Type == html.ElementNode && node.Data == "input" && slices.ContainsFunc(node.Attr, func(a html.Attribute) bool { return a.Key == "type" && strings.EqualFold(a.Val, "text") }) {
				n++
			}
		}
		if want["textInput"] != float64(n) {
			t.Errorf("%s has %d text inputs, native %v", id, n, want["textInput"])
		}
	}
}
