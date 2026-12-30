package server

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"mime"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

const gatePageSeed = "G2Page001122"

type gatePageState struct {
	server  *Server
	seeded  bool
	next    string
	job     string
	locator string
}

type gatePageResult struct {
	code   int
	media  string
	data   any
	header http.Header
	raw    []byte
}

func (s *gatePageState) send(method, path string, body []byte, options map[string]string) gatePageResult {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range options {
		req.Header.Set(k, v)
	}
	s.server.ServeHTTP(w, req)
	raw := w.Body.Bytes()
	if method == http.MethodHead {
		raw = nil
	}
	var data any
	if json.Unmarshal(raw, &data) != nil {
		data = string(raw)
	}
	media, _, _ := mime.ParseMediaType(w.Header().Get("Content-Type"))
	if media == "" {
		media = "text/plain"
	}
	return gatePageResult{w.Code, media, data, w.Header(), raw}
}

func gateBase(api string) string {
	return "/services/data/v" + strings.TrimSuffix(api, ".0") + ".0/"
}

func gateJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func gateObject(v any) map[string]any { obj, _ := v.(map[string]any); return obj }
func gateText(v any) string           { str, _ := v.(string); return str }

func gateErrors(data any) any {
	switch v := data.(type) {
	case map[string]any:
		out := map[string]any{}
		for _, k := range []string{"errorCode", "message", "fields", "error", "error_description", "errors", "output", "detail", "statusCode"} {
			if val, ok := v[k]; ok {
				out[k] = val
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, val := range v {
			out[i] = gateErrors(val)
		}
		return out
	}
	return data
}

func gateEmptyOrErrors(r gatePageResult) any {
	if r.code >= 300 {
		return gateErrors(r.data)
	}
	return map[string]any{}
}

func gatePageObservation(r gatePageResult) any {
	obj := gateObject(r.data)
	records, ok := obj["records"].([]any)
	if !ok {
		return gateErrors(r.data)
	}
	var first, last any
	if len(records) > 0 {
		first = gateObject(records[0])["Name"]
		last = gateObject(records[len(records)-1])["Name"]
	}
	page := map[string]any{"done": obj["done"], "total": obj["totalSize"], "size": len(records),
		"next": gateText(obj["nextRecordsUrl"]) != "", "keys": slices.Sorted(maps.Keys(obj)), "first": first, "last": last}
	for _, key := range []string{"size", "entityTypeName", "queryLocator"} {
		if value, ok := obj[key]; ok {
			if key == "queryLocator" && gateText(value) != "" {
				value = "issued"
			}
			page["envelope_"+key] = value
		}
	}
	return page
}

func gateQuery(base, route, obj string) string {
	sql := "SELECT Id,Name FROM " + obj + " WHERE Name LIKE '" + gatePageSeed + "%' ORDER BY Name"
	return base + route + "?q=" + url.QueryEscape(sql)
}

func (s *gatePageState) seedTooling() {
	if s.seeded {
		return
	}
	for _, fixture := range []struct {
		obj, prefix, suffix string
		count               int
	}{
		{"StaticResource", "081", "R", 2003}, {"ApexPage", "066", "P", 403},
	} {
		for i := 0; i < fixture.count; i++ {
			name := fmt.Sprintf("%s%s%04d", gatePageSeed, fixture.suffix, i)
			s.server.Source.addToolingRecord(fixture.obj, sequenceID(fixture.prefix, i+1), map[string]storage.Value{"Name": storage.StringValue(name)})
		}
	}
	s.seeded = true
}

func (s *gatePageState) tooling(t *testing.T, api, route, label string) (gatePageResult, any) {
	t.Helper()
	parts := strings.Split(label, "/")
	base := gateBase(api)
	if parts[0] != "before-seed" {
		s.seedTooling()
	}
	method, path := http.MethodGet, ""
	hdr := map[string]string{}
	var body []byte
	if route == "tooling/" {
		r := s.send(method, base+route, nil, nil)
		if m := gateObject(r.data); m != nil && r.code == 200 {
			return r, slices.Sorted(maps.Keys(m))
		}
		return r, gateErrors(r.data)
	}
	if strings.HasPrefix(route, "tooling/queryAll") {
		if route == "tooling/queryAll/<locator>" {
			path = s.next
		} else {
			method = parts[1]
			path = gateQuery(base, route, "StaticResource")
			switch parts[2] {
			case "7":
				hdr["Accept"] = "text/csv"
			case "8":
				hdr["Sforce-Query-Options"] = "batchSize=201"
			}
			if method == "POST" || method == "PATCH" || method == "PUT" {
				body = []byte("{}")
			}
		}
	} else {
		obj, option := parts[0], parts[1]
		path = gateQuery(base, "tooling/query", obj)
		var query, batch string
		if route == "tooling/query/<locator>" {
			path = s.next
			switch option {
			case "unchanged":
				batch = "200"
			case "changed":
				batch = "205"
			case "url":
				query = "202"
			case "invalid":
				query = "no"
			case "invalid-header":
				batch = "bad"
			case "conflict":
				query, batch = "202", "207"
			default:
				t.Fatalf("unknown continuation option %q", option)
			}
		} else if len(parts) == 3 && parts[2] == "issue" {
			batch = "200"
		} else {
			switch option {
			case "default":
			case "url":
				query = "201"
			case "header":
				batch = "201"
			case "invalid":
				query = "no"
			case "header-invalid":
				batch = "bogus"
			case "conflict":
				query, batch = "203", "201"
			default:
				t.Fatalf("unknown issue option %q", option)
			}
		}
		if path != "" && query != "" {
			sep := "?"
			if strings.Contains(path, "?") {
				sep = "&"
			}
			path += sep + "batchSize=" + query
		}
		if batch != "" {
			hdr["Sforce-Query-Options"] = "batchSize=" + batch
		}
	}
	if path == "" {
		t.Fatal("Glade did not issue the locator required by this native row")
	}
	r := s.send(method, path, body, hdr)
	s.next = gateText(gateObject(r.data)["nextRecordsUrl"])
	return r, gatePageObservation(r)
}

func (s *gatePageState) bulk(t *testing.T, api, route, label string) (gatePageResult, any) {
	t.Helper()
	parts := strings.Split(label, "/")
	base := gateBase(api)
	if route == "jobs/query" {
		pattern := gatePageSeed
		if parts[1] == "empty" {
			pattern += "ZZZ"
		}
		query := "SELECT Name,Id FROM Account WHERE Name LIKE '" + pattern + "%' ORDER BY Name"
		r := s.send("POST", base+route, gateJSON(t, map[string]string{"operation": parts[0], "query": query, "contentType": "CSV"}), nil)
		s.job = gateText(gateObject(r.data)["id"])
		s.locator = ""
		return r, gateEmptyOrErrors(r)
	}
	if s.job == "" {
		t.Fatal("Glade did not create the job required by this native row")
	}
	label = parts[3]
	options := map[string]string{"whole": "", "issue-locator": "maxRecords=1", "page": "maxRecords=1",
		"invalid-max": "maxRecords=no", "invalid-locator": "locator=invalid", "repeated-max": "maxRecords=1&maxRecords=bad",
		"repeated-locator": "locator=no&locator=other"}
	if label == "locator-issued-at-create-api" {
		if s.locator == "" {
			t.Fatal("Glade did not return the locator required by this native row")
		}
		options[label] = "locator=" + url.QueryEscape(s.locator) + "&maxRecords=1"
	}
	query, ok := options[label]
	if !ok {
		t.Fatalf("unknown bulk result case %q", label)
	}
	path := base + "jobs/query/" + s.job + "/results"
	if query != "" {
		path += "?" + query
	}
	r := s.send("GET", path, nil, map[string]string{"Accept": "text/csv"})
	if r.code != 200 {
		return r, gateErrors(r.data)
	}
	rows, err := csv.NewReader(bytes.NewReader(r.raw)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if rows == nil {
		rows = [][]string{}
	}
	for _, row := range rows {
		for col, cell := range row {
			for i, suffix := range []string{"A", "B", "C"} {
				if cell == string(sequenceID("001", i+101)) {
					row[col] = "<account-" + suffix + ">"
				}
			}
		}
	}
	var count, locator any
	if v := r.header.Get("Sforce-NumberOfRecords"); v != "" {
		count = v
	}
	if v := r.header.Get("Sforce-Locator"); v != "" {
		locator = v
		if v != "null" {
			locator = "issued"
			if label == "issue-locator" {
				s.locator = v
			}
		}
	}
	return r, map[string]any{"csv": rows, "records": count, "locator": locator}
}

func gateMetaBody(t *testing.T, name, api, suffix string) []byte {
	t.Helper()
	return gateMetaBodyContent(t, name, api, suffix, "gate")
}

func gateMetaBodyContent(t *testing.T, name, api, suffix, content string) []byte {
	t.Helper()
	const ns = "http://soap.sforce.com/2006/04/metadata"
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	for _, f := range []struct{ path, content string }{
		{"package.xml", fmt.Sprintf(`<Package xmlns="%s"><types><members>%s</members><name>StaticResource</name></types><version>%s.0</version></Package>`, ns, name, strings.TrimSuffix(api, ".0"))},
		{"staticresources/" + name + ".resource", content},
		{"staticresources/" + name + ".resource-meta.xml", `<StaticResource xmlns="` + ns + `"><cacheControl>Private</cacheControl><contentType>text/plain</contentType></StaticResource>`},
	} {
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
	var out bytes.Buffer
	out.WriteString("--G2Bound\r\nContent-Disposition: form-data; name=\"json\"\r\nContent-Type: application/json\r\n\r\n")
	out.WriteString(`{"deployOptions":{"rollbackOnError":true,"singlePackage":true}}` + suffix)
	out.WriteString("\r\n--G2Bound\r\nContent-Disposition: form-data; name=\"file\"; filename=\"gate.zip\"\r\nContent-Type: application/zip\r\n\r\n")
	out.Write(archive.Bytes())
	out.WriteString("\r\n--G2Bound--\r\n")
	return out.Bytes()
}

func (s *gatePageState) count(t *testing.T, object, name string) any {
	t.Helper()
	route := "query"
	if object != "Account" {
		route = "tooling/query"
	}
	path := gateBase("67") + route + "?q=" + url.QueryEscape("SELECT Id FROM "+object+" WHERE Name = '"+name+"'")
	r := s.send("GET", path, nil, nil)
	if r.code != 200 {
		t.Fatalf("Glade witness query for %s returned HTTP %d: %s", object, r.code, r.raw)
	}
	return gateObject(r.data)["totalSize"]
}

func (s *gatePageState) writes(t *testing.T, api, route, label string, line int, expected string) (gatePageResult, any) {
	t.Helper()
	if strings.HasPrefix(route, "jobs/ingest") {
		// Each native case opens its own job; release its independent local fixture on return.
		org := testOrg()
		s = &gatePageState{server: New(&org)}
		defer s.server.Close()
	}
	name := fmt.Sprintf("%s%08x", gatePageSeed, line)
	// A diagnostic can include the generated name. Use the name actually observed in that case.
	if suffix := gateWitnessName.FindStringSubmatch(expected); len(suffix) == 2 {
		name = gatePageSeed + suffix[1]
	}
	base := gateBase(api)
	multipart := strings.HasPrefix(label, "multipart/")
	variant := strings.TrimPrefix(label, "multipart/")
	if before, _, found := strings.Cut(variant, "/"); found {
		variant = before
	}
	suffix, ok := map[string]string{"valid": "", "scalar": " true", "number": " 42", "suffix": " }!"}[variant]
	if !ok {
		t.Fatalf("unknown write variant %q", label)
	}
	path := base + route
	method, object := "POST", "Account"
	hdr := map[string]string{}
	var doc any
	var before any
	if strings.HasPrefix(route, "jobs/ingest") {
		setup := s.send("POST", base+"jobs/ingest", gateJSON(t, map[string]string{"object": "Account", "operation": "insert", "contentType": "CSV", "lineEnding": "LF"}), nil)
		if strings.HasSuffix(label, "/setup") {
			return setup, gateEmptyOrErrors(setup)
		}
		id := gateText(gateObject(setup.data)["id"])
		if id == "" {
			t.Fatalf("Glade could not create a synthetic ingest job: HTTP %d", setup.code)
		}
		method, path = "PATCH", base+"jobs/ingest/"+id
		r := s.send("GET", path, nil, nil)
		if r.code != 200 {
			t.Fatalf("Glade ingest state read returned HTTP %d", r.code)
		}
		before = gateObject(r.data)["state"]
		doc = map[string]string{"state": "Aborted"}
	} else {
		switch route {
		case "composite":
			doc = map[string]any{"compositeRequest": []map[string]any{{"method": "POST", "url": base + "sobjects/Account", "referenceId": "synthetic", "body": map[string]string{"Name": name}}}}
		case "ui-api/records":
			doc = map[string]any{"apiName": "Account", "fields": map[string]string{"Name": name}}
		case "metadata/deployRequest":
			object = "StaticResource"
			doc = map[string]any{"deployOptions": map[string]bool{"singlePackage": true, "rollbackOnError": true}}
		case "tooling/sobjects/MetadataContainer":
			object = "MetadataContainer"
			doc = map[string]string{"Name": name}
		case "sobjects/Account":
			doc = map[string]string{"Name": name}
		default:
			t.Fatalf("unknown write route %q", route)
		}
		before = s.count(t, object, name)
	}
	body := append(gateJSON(t, doc), suffix...)
	if multipart {
		body = gateMetaBody(t, name, api, suffix)
		hdr["Content-Type"] = "multipart/form-data; boundary=G2Bound"
	}
	r := s.send(method, path, body, hdr)
	details := map[string]any{"before": before, "response": gateErrors(r.data)}
	if route == "ui-api/records" && r.code < 300 {
		record := gateObject(r.data)
		returned := gateText(record["id"])
		witness := s.send("GET", gateBase("67")+"query?q="+url.QueryEscape("SELECT Id FROM Account WHERE Name = '"+name+"'"), nil, nil)
		if witness.code != 200 {
			t.Fatalf("UI API independent witness: HTTP %d", witness.code)
		}
		records, _ := gateObject(witness.data)["records"].([]any)
		idMatches := len(records) == 1 && returned != "" && gateText(gateObject(records[0])["Id"]) == returned
		fields := gateObject(record["fields"])
		details["response"] = map[string]any{"nameMatches": gateText(gateObject(fields["Name"])["value"]) == name, "idMatches": idMatches}
	}
	if entries, ok := gateObject(r.data)["compositeResponse"].([]any); ok {
		subresults := []any{}
		for _, x := range entries {
			sub := gateObject(x)
			subresults = append(subresults, map[string]any{"status": sub["httpStatusCode"], "body": gateErrors(sub["body"])})
		}
		details["responses"] = subresults
	}
	if route == "metadata/deployRequest" && r.code < 300 {
		if id := gateText(gateObject(r.data)["id"]); id != "" {
			stat := s.send("GET", path+"/"+id+"?includeDetails=false", nil, nil)
			if stat.code >= 300 {
				details["deploy-status-read"] = []any{stat.code, gateErrors(stat.data)}
			} else {
				status := gateObject(stat.data)
				if nested := gateObject(status["deployResult"]); nested != nil {
					status = nested
				}
				if done, _ := status["done"].(bool); !done {
					t.Fatal("synthetic local deployment did not finish")
				}
				details["deploy-status"] = status["status"]
			}
		}
	}
	if strings.HasPrefix(route, "jobs/ingest") {
		stat := s.send("GET", path, nil, nil)
		if stat.code != 200 {
			t.Fatalf("Glade ingest state read returned HTTP %d", stat.code)
		}
		details["after"] = gateObject(stat.data)["state"]
	} else {
		details["after"] = s.count(t, object, name)
	}
	return r, details
}

var gateWitnessName = regexp.MustCompile(`<seed>([0-9a-f]{8})\b`)
var gateRecordID = regexp.MustCompile(`\b[0-9][A-Za-z0-9]{14}([A-Za-z0-9]{3})?\b`)

func TestNativeGate113PagingAndWriteRows(t *testing.T) {
	for _, topic := range []string{"tooling", "bulk", "writes"} {
		t.Run(topic, func(t *testing.T) {
			path := filepath.Join("..", "apextest", "testdata", "conformance", "g2p_"+topic, "org.tsv")
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			rd := csv.NewReader(f)
			rd.Comma = '\t'
			rd.FieldsPerRecord = 6
			header, err := rd.Read()
			if err != nil || !slices.Equal(header, []string{"api", "route", "case", "status", "media_type", "observation"}) {
				t.Fatalf("invalid native schema %v: %v", header, err)
			}
			org := testOrg()
			for i, suffix := range []string{"A", "B", "C"} {
				addAccountForTest(&org, sequenceID("001", i+101), gatePageSeed+suffix)
			}
			source, err := NewSourceMetadataFromProject(project.Project{})
			if err != nil {
				t.Fatal(err)
			}
			state := gatePageState{server: NewWithSource(&org, source)}
			t.Cleanup(func() { state.server.Close() })
			total := 0
			for {
				row, err := rd.Read()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				line, _ := rd.FieldPos(0)
				total++
				api, route, label := row[0], row[1], row[2]
				citation := fmt.Sprintf("NATIVE %s internal/apextest/testdata/conformance/g2p_%s/org.tsv:%d %s %s.0", label, topic, line, route, strings.TrimSuffix(api, ".0"))
				t.Run(fmt.Sprintf("%d/%s", line, label), func(t *testing.T) {
					t.Log(citation)
					var r gatePageResult
					var got any
					switch topic {
					case "tooling":
						r, got = state.tooling(t, api, route, label)
					case "bulk":
						r, got = state.bulk(t, api, route, label)
					case "writes":
						r, got = state.writes(t, api, route, label, line, row[5])
					}
					wantCode, err := strconv.Atoi(row[3])
					if err != nil {
						t.Fatal(err)
					}
					var native, local any
					if err := json.Unmarshal([]byte(row[5]), &native); err != nil {
						t.Fatal(err)
					}
					// Normalize only the synthetic fixture identities that the capture scrubbed.
					text := strings.ReplaceAll(string(gateJSON(t, got)), gatePageSeed, "<seed>")
					text = gateRecordID.ReplaceAllString(text, "<id>")
					if err := json.Unmarshal([]byte(text), &local); err != nil {
						t.Fatal(err)
					}
					if r.code != wantCode || r.media != row[4] || !reflect.DeepEqual(local, native) {
						t.Errorf("%s\nGlade: HTTP %d %s %s\nSalesforce: HTTP %d %s %s", citation, r.code, r.media, text, wantCode, row[4], row[5])
					}
				})
			}
			wantRows := map[string]int{"bulk": 6060, "tooling": 1064, "writes": 532}[topic]
			if total != wantRows {
				t.Fatalf("expected %d native rows, got %d", wantRows, total)
			}
		})
	}
}

func TestGate113ToolingAccountWithBatch(t *testing.T) {
	const evidence = "../apextest/testdata/conformance/g2p_tooling_account/org.tsv"
	f, err := os.Open(evidence)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.FieldsPerRecord = 9
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 11 {
		t.Fatalf("expected ten native cases, got %d", len(rows)-1)
	}
	state := gatePageState{server: modeledApexClassLocatorTestServer(t, 34)}
	for i, row := range rows[1:] {
		t.Run(row[1]+"/"+row[3], func(t *testing.T) {
			api, method, route := row[1], row[4], row[5]
			citation := fmt.Sprintf("NATIVE %s internal/apextest/testdata/conformance/g2p_tooling_account/org.tsv:%d %s %s", row[3], i+2, route, api)
			t.Log(citation)
			var request struct{ Headers map[string]string }
			if err := json.Unmarshal([]byte(row[6]), &request); err != nil {
				t.Fatal(err)
			}
			rec := state.send(method, gateBase(api)+route, nil, request.Headers)
			got := rec.data
			if rec.code < 300 {
				obj := gateObject(got)
				records, ok := obj["records"].([]any)
				if !ok {
					t.Fatalf("%s: missing result rows", citation)
				}
				keys := make([][]string, len(records))
				for j, record := range records {
					keys[j] = slices.Sorted(maps.Keys(gateObject(record)))
				}
				obj["records"] = keys
			}
			var want, local any
			if err := json.Unmarshal([]byte(row[8]), &want); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(gateJSON(t, got), &local); err != nil {
				t.Fatal(err)
			}
			if strconv.Itoa(rec.code) != row[7] || !reflect.DeepEqual(local, want) {
				t.Errorf("%s: HTTP %d %v, want HTTP %s %v", citation, rec.code, local, row[7], want)
			}
		})
	}
}

func TestGate113ExtraJSONLocations(t *testing.T) {
	const evidence = "../apextest/testdata/conformance/g2p_json_controls/org.tsv"
	f, err := os.Open(evidence)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rd := csv.NewReader(f)
	rd.Comma = '\t'
	rd.FieldsPerRecord = 8
	rows, err := rd.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 9 {
		t.Fatalf("expected eight JSON diagnostic controls, got %d", len(rows)-1)
	}
	org := testOrg()
	state := gatePageState{server: New(&org)}
	t.Cleanup(func() { state.server.Close() })
	for i, row := range rows[1:] {
		t.Run(row[2], func(t *testing.T) {
			citation := fmt.Sprintf("NATIVE %s internal/apextest/testdata/conformance/g2p_json_controls/org.tsv:%d %s %s", row[2], i+2, row[1], row[0])
			t.Log(citation)
			var body string
			if err := json.Unmarshal([]byte(row[3]), &body); err != nil {
				t.Fatal(err)
			}
			var input struct{ Name string }
			if err := json.NewDecoder(strings.NewReader(body)).Decode(&input); err != nil || input.Name == "" {
				t.Fatalf("invalid control prefix: %v", err)
			}
			before := state.count(t, "Account", input.Name)
			method, route, ok := strings.Cut(row[1], " ")
			if !ok {
				t.Fatal("invalid native route")
			}
			result := state.send(method, gateBase(row[0])+route, []byte(body), nil)
			after := state.count(t, "Account", input.Name)
			var diagnostic any
			if err := json.Unmarshal([]byte(row[5]), &diagnostic); err != nil {
				t.Fatal(err)
			}
			// Staged HTTP bodies are files. A streaming caller must get the same
			// cursor when a scalar ends at the boundary of a read.
			req := httptest.NewRequest(method, gateBase(row[0])+route, iotest.OneByteReader(strings.NewReader(body)))
			if _, err := (&Server{Org: new(storage.OrgState)}).decodeRecord(req, "Account", ""); err == nil || err.Error() != gateObject(diagnostic.([]any)[0])["message"] {
				t.Errorf("single-byte reads: %v; expected %s", err, row[5])
			}
			if strconv.Itoa(result.code) != row[4] || !reflect.DeepEqual(result.data, diagnostic) || fmt.Sprint(before) != row[6] || fmt.Sprint(after) != row[7] {
				t.Errorf("%s: HTTP %d %s, witness %v -> %v; expected HTTP %s %s, witness %s -> %s", citation, result.code, result.raw, before, after, row[4], row[5], row[6], row[7])
			}
		})
	}
}

func TestRecordJSONTrailingWhitespaceAllocation(t *testing.T) {
	body := strings.NewReader(`{"Name":"Memory"}` + strings.Repeat("\n", 4<<20))
	req := httptest.NewRequest(http.MethodPost, "/services/data/v67.0/sobjects/Account", body)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	record, err := (&Server{Org: new(storage.OrgState)}).decodeRecord(req, "Account", "")
	runtime.ReadMemStats(&after)
	if err != nil || record.Fields["Name"].String != "Memory" {
		t.Fatalf("decodeRecord returned %v, %v", record, err)
	}
	if allocated := after.TotalAlloc - before.TotalAlloc; allocated > 8<<20 {
		t.Errorf("decoding 4 MiB of trailing whitespace allocated %d bytes", allocated)
	}
}
