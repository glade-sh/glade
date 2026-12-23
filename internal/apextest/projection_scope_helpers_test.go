package apextest_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
)

// Shared by the API 68 query projection scope tests: they rewrite one saved
// Apex fixture, run one method and read its capture payload.

func replaceProjectionTestSource(t *testing.T, path, old, replacement string) {
	t.Helper()
	source := string(c12Read(t, path))
	if !strings.Contains(source, old) {
		t.Fatalf("fixture does not contain %q", old)
	}
	c12WriteFile(t, path, []byte(strings.ReplaceAll(source, old, replacement)))
}

func runProjectionScopeTest(t *testing.T, root, class, method, marker string) []byte {
	t.Helper()
	index := c12LoadIndex(t, root)
	report := apextest.Run(index, apextest.Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true, Parallelism: 1})
	if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
		t.Fatalf("expected one saved Apex test, got %v", report)
	}
	raw, err := c12CapturePayload(report.Suites[0].Cases[0], class, method, marker)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// Move the entire operation, preserving the runAs, local bind, statement
// and selected field declarations. The entry still supplies the test setup.
func moveProjectionToHelper(t *testing.T, path, class, method, route string) {
	t.Helper()
	declaration := "@IsTest static void " + method + "()"
	if route == "same class helper" {
		replaceProjectionTestSource(t, path, declaration, declaration+"{ readRows(); } private static void readRows()")
		return
	}
	if route != "utility at same API" && route != "utility at different API" {
		return
	}
	api := projectionEntryAPI(t, path)
	if route == "utility at different API" {
		api = differentProjectionAPI(t, api)
	}
	const helper = "ProjectionReader"
	utility := strings.Replace(string(c12Read(t, path)), "private without sharing class "+class, "public without sharing class "+helper, 1)
	utility = strings.Replace(utility, declaration, "public static void readRows()", 1)
	utility = strings.ReplaceAll(utility, "@TestSetup static void", "private static void")
	utility = strings.ReplaceAll(utility, "@IsTest static void", "private static void")
	helperPath := filepath.Join(filepath.Dir(path), helper+".cls")
	c12WriteFile(t, helperPath, []byte(utility))
	c12WriteFile(t, helperPath+"-meta.xml", []byte("<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>"))
	replaceProjectionTestSource(t, path, declaration, declaration+"{ "+helper+".readRows(); } private static void original()")
}

// projectionEntryAPI reads the apiVersion of the entry class, so the same-API
// utility route always compiles at the entry version.
func projectionEntryAPI(t *testing.T, path string) string {
	t.Helper()
	api := project.EffectiveSourceAPIVersion(path, "")
	if api == "" {
		t.Fatalf("entry %s has no apiVersion", path)
	}
	return api
}

// differentProjectionAPI derives a version seven releases from the entry
// (below it while that stays at or above 50.0, above it otherwise), so the
// different-API utility route never compiles at the entry version.
func differentProjectionAPI(t *testing.T, entry string) string {
	t.Helper()
	major, err := strconv.Atoi(strings.TrimSuffix(entry, ".0"))
	if err != nil {
		t.Fatalf("unsupported entry apiVersion %q", entry)
	}
	if major-7 >= 50 {
		return strconv.Itoa(major-7) + ".0"
	}
	return strconv.Itoa(major+7) + ".0"
}

// assertTypeofOrder checks the populated-field order of the one captured row.
// Native: What first and Id last on Task, and exactly [field, Id] on What
// (NATIVE typeof projection order
// internal/apextest/testdata/conformance/soql_field_resolution_versions/org.tsv:27).
// Merge base: WhatId before What and exactly [Id, field] on What.
func assertTypeofOrder(t *testing.T, raw []byte, field string, native bool) {
	t.Helper()
	if err := typeofOrderError(raw, field, native); err != nil {
		t.Fatal(err)
	}
}

func typeofOrderError(raw []byte, field string, native bool) error {
	var capture struct {
		Status string
		Rows   []json.RawMessage
	}
	if err := json.Unmarshal(raw, &capture); err != nil || capture.Status != "observed" || len(capture.Rows) != 1 {
		return fmt.Errorf("expected one observed TYPEOF row, got %s", raw)
	}
	outer, nested, err := typeofKeyOrder(capture.Rows[0])
	if err != nil {
		return err
	}
	what, whatID := slices.Index(outer, "What"), slices.Index(outer, "WhatId")
	if what < 0 || whatID < 0 || len(nested) != 2 || !slices.Contains(nested, field) {
		return fmt.Errorf("expected What, WhatId and %s, got %s", field, capture.Rows[0])
	}
	if native {
		if what != 0 || whatID != 1 || outer[len(outer)-1] != "Id" || !slices.Equal(nested, []string{field, "Id"}) {
			return fmt.Errorf("expected the native order What, WhatId, ..., Id with What keys [%s Id], got %s", field, capture.Rows[0])
		}
		return nil
	}
	if whatID > what || !slices.Equal(nested, []string{"Id", field}) {
		return fmt.Errorf("expected the merge-base order with WhatId before What and What keys [Id %s], got %s", field, capture.Rows[0])
	}
	return nil
}

func typeofKeyOrder(row []byte) (outer, nested []string, err error) {
	keys := func(raw []byte) ([]string, error) {
		decoder := json.NewDecoder(bytes.NewReader(raw))
		if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
			return nil, fmt.Errorf("expected an object, got %s", raw)
		}
		var names []string
		for decoder.More() {
			token, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			names = append(names, token.(string))
			var skip json.RawMessage
			if err := decoder.Decode(&skip); err != nil {
				return nil, err
			}
		}
		return names, nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(row, &fields); err != nil {
		return nil, nil, err
	}
	if outer, err = keys(row); err != nil {
		return nil, nil, err
	}
	if nested, err = keys(fields["What"]); err != nil {
		return nil, nil, err
	}
	return outer, nested, nil
}

func TestProjectionEntryAPIIgnoresXMLComments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Entry.cls")
	meta := "<ApexClass><!-- <apiVersion>68.0</apiVersion> --><apiVersion>62.0</apiVersion></ApexClass>"
	c12WriteFile(t, path+"-meta.xml", []byte(meta))
	api := projectionEntryAPI(t, path)
	if api != "62.0" {
		t.Fatalf("entry API = %q, want 62.0", api)
	}
	if got := differentProjectionAPI(t, api); got != "55.0" {
		t.Fatalf("different API = %q, want 55.0", got)
	}
}
