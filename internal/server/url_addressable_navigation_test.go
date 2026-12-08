package server

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// Native rows for the URL-addressable LWC navigation route
// (url_addressable_navigation/org.tsv, rendered-page capture 2026-11-23 on a
// scratch org deleted and verified after the run; see native-run.md). The
// native route /lightning/cmp/<namespace>__<Component> serves a
// lightning__UrlAddressable component at both bundle API 60.0 and 61.0 (no
// version boundary, matching the release note's own wording), the
// CurrentPageReference wire delivers a standard__component page reference
// whose componentName is namespace__Component, `c__` state keys are carried,
// and a non-`c__` state key is dropped from both the page reference and the
// URL rather than rejected. Body assertions use the rows' own serialization
// (compact JSON, the shape the org.tsv page_reference column stores).
func TestURLAddressableNavigationNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "url_addressable_navigation")
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 5 {
		t.Fatalf("invalid native URL-addressable navigation table: rows=%d err=%v", len(rows), err)
	}
	if strings.Join(rows[0], ",") != "variant,page_reference,generate_urls,page_location" {
		t.Fatalf("unexpected native table header: %v", rows[0])
	}
	type navRow struct {
		variant  string
		probe    string
		location string
		pageref  map[string]any
	}
	var natives []navRow
	for _, row := range rows[1:] {
		if len(row) != 4 {
			t.Fatalf("invalid native row: %v", row)
		}
		var pageref map[string]any
		if err := json.Unmarshal([]byte(row[1]), &pageref); err != nil {
			t.Fatalf("native page reference row is not JSON: %q (%v)", row[1], err)
		}
		var generated map[string]string
		if err := json.Unmarshal([]byte(row[2]), &generated); err != nil {
			t.Fatalf("native generate-urls row is not JSON: %q (%v)", row[2], err)
		}
		// The GenerateUrl output names the native route and accepts both
		// componentName input shapes; the shell's navigation service is
		// pinned by its own module tests, so the replay asserts the served
		// route and the delivered page reference.
		if !strings.HasPrefix(generated["cmp"], "/lightning/cmp/c__") {
			t.Fatalf("native generate-urls row %s does not use the c__ cmp route: %v", row[0], generated)
		}
		probe := strings.TrimSuffix(strings.TrimPrefix(generated["cmp"], "/lightning/cmp/c__"), "?c__gen=made")
		if probe == "" {
			t.Fatalf("native generate-urls row %s has no probe component: %v", row[0], generated)
		}
		natives = append(natives, navRow{variant: row[0], probe: probe, location: row[3], pageref: pageref})
	}
	if len(natives) != 4 {
		t.Fatalf("incomplete native matrix: %d rows", len(natives))
	}

	root := t.TempDir()
	// The captured org deployed two exposed probes — navProbe60 (bundle
	// apiVersion 60.0) and navProbe61 (61.0), per native-run.md — and the
	// rows name each by its own component name.
	for _, probe := range []struct{ name, apiVersion string }{{"navProbe60", "60.0"}, {"navProbe61", "61.0"}} {
		writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/"+probe.name+"/"+probe.name+".js-meta.xml", `<LightningComponentBundle xmlns="http://soap.sforce.com/2006/04/metadata">
	  <apiVersion>`+probe.apiVersion+`</apiVersion>
	  <isExposed>true</isExposed>
	  <targets><target>lightning__UrlAddressable</target></targets>
	</LightningComponentBundle>`)
		writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/"+probe.name+"/"+probe.name+".js", `import { LightningElement } from 'lwc';
export default class NavProbe extends LightningElement {}`)
		writeLWCShellServerTestFile(t, root, "force-app/main/default/lwc/"+probe.name+"/"+probe.name+".html", `<template><p>nav</p></template>`)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	handler := newLightningTestServer(t, &storage.OrgState{}, SourceMetadata{Project: p})
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	for _, native := range natives {
		t.Run(native.variant, func(t *testing.T) {
			request := "/lightning/cmp/c__" + native.probe
			state, ok := native.pageref["state"].(map[string]any)
			if !ok {
				t.Fatalf("native page reference row has no state object: %#v", native.pageref)
			}
			if len(state) > 0 {
				if query := queryFromNativeLocation(native.location); query != "" {
					request += "?" + query
				}
			} else {
				// The Plain rows carry the captured boundary input:
				// native-run.md records that these pages were opened
				// with a non-`c__` state key (plainname=1), and the
				// page_location column shows native answering with the
				// stripped route and an empty page-reference state
				// rather than a rejection.
				request += "?plainname=1"
			}
			response, err := server.Client().Get(server.URL + request)
			if err != nil {
				t.Fatal(err)
			}
			defer response.Body.Close()
			if got := response.Request.URL.RequestURI(); got != native.location {
				t.Errorf("final location = %s, want %s", got, native.location)
			}
			raw, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			if response.StatusCode != http.StatusOK {
				t.Fatalf("native serves %s; Glade answers %d: %s", request, response.StatusCode, raw)
			}
			body := string(raw)
			for _, want := range []string{
				`"type":"standard__component"`,
				`"componentName":"c__` + native.probe + `"`,
			} {
				if !strings.Contains(body, want) {
					t.Fatalf("native %s page reference is missing %q in:\n%s", native.variant, want, body)
				}
			}
			for key, value := range state {
				text, ok := value.(string)
				if !ok {
					t.Fatalf("native state value for %q is not a string: %#v", key, value)
				}
				if !strings.Contains(body, `"`+key+`":"`+text+`"`) {
					t.Fatalf("native state %q=%q missing from the served page in:\n%s", key, text, body)
				}
			}
			if len(state) == 0 {
				if !strings.Contains(body, `"state":{}`) {
					t.Fatalf("native %s carries an empty page-reference state; the served page does not in:\n%s", native.variant, body)
				}
				if strings.Contains(body, "plainname") {
					t.Fatalf("native drops the non-c__ state key from the page reference; the served page carries it in:\n%s", body)
				}
			}
		})
	}
}

func queryFromNativeLocation(location string) string {
	if marker := strings.Index(location, "?"); marker >= 0 {
		return location[marker+1:]
	}
	return ""
}
