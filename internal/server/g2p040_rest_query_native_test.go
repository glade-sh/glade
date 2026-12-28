package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Replays the g2p-040 native capture of REST query, queryAll and Tooling query
// requests (ledger rows 1058-1064, 1076). Each row is cited as
// NATIVE <behavior> internal/server/testdata/conformance/g2p_rest_query/org.tsv:<line> <route> <api>.
//
// This capture does not record number spelling: none of its rows has a decimal
// point, including the custom Number field Val__c, so bodies are compared by
// numeric value. Spelling comes from the unparsed capture, for example
// NATIVE integer-field SUM is a decimal internal/server/testdata/conformance/g2p_rest_agg_typing/org.tsv:13 rest 50.0
// NATIVE Number(18,0) value is a decimal internal/server/testdata/conformance/g2p_rest_agg_typing/org.tsv:12 rest 50.0
func TestG2P040RESTQueryNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/g2p_rest_query/"
	cases := map[string][]string{}
	for _, row := range readG2PTSV(t, dir+"cases.tsv") {
		cases[row[0]] = row
	}
	handlers := map[string]*Server{}
	names := map[string]map[string]string{}
	replayed := map[string]bool{}
	defer func() {
		// Every registered gap must still name a row this replay runs.
		for name := range g2pRESTGaps {
			if !replayed[name] {
				t.Errorf("scripts/ci-server-native-gaps.json names no replayed row: %s", name)
			}
		}
	}()
	for line, row := range readG2PTSV(t, dir+"org.tsv") {
		seed, api, name, want := row[0], row[1], row[2], row[3]
		c, ok := cases[name]
		if !ok {
			t.Fatalf("org.tsv:%d has no case %s", line+2, name)
		}
		if handlers[seed] == nil {
			handlers[seed], names[seed] = g2pRESTSeed(t, seed)
		}
		h, seedNames := handlers[seed], names[seed]
		leaf := fmt.Sprintf("org.tsv:%d/%s/%s", line+2, api, name)
		replayed[t.Name()+"/"+leaf] = true
		t.Run(leaf, func(t *testing.T) {
			g2pRESTSkipKnownGap(t)
			path := strings.ReplaceAll(c[4], "{api}", api)
			var req *http.Request
			if c[3] == http.MethodGet {
				req = httptest.NewRequest(http.MethodGet, path+"?q="+url.QueryEscape(c[5]), nil)
			} else {
				var body any
				if err := json.Unmarshal([]byte(c[5]), &body); err != nil {
					t.Fatal(err)
				}
				raw, _ := json.Marshal(body)
				req = httptest.NewRequest(c[3], path, strings.NewReader(string(raw)))
			}
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			got := fmt.Sprintf("HTTP %d\n%s", rec.Code, strings.TrimSpace(rec.Body.String()))
			// The capture hides the running user's Id in record URLs.
			if strings.Contains(want, "005REDACTED") {
				got = strings.ReplaceAll(got, "/User/"+string(h.currentUser(nil, "").ID), "/User/005REDACTED")
			}
			got = g2pNormalizeIDs(got, seedNames)
			got = strings.ReplaceAll(got, `"`+userDisplayName(h.currentUser(nil, ""), "")+`"`, `"@adminname"`)
			// Only the status line ends in an escape of the table. A `\n` in
			// the body is the captured JSON's own.
			wantStatus, wantBody, _ := strings.Cut(want, `\n`)
			wantText := wantStatus + "\n" + wantBody
			if !g2pSameBody(got, wantText) {
				t.Fatalf("NATIVE %s %s\ngot  %s\nwant %s", name, api, got, wantText)
			}
		})
	}
}

func g2pSameBody(got, want string) bool {
	gs, gb, _ := strings.Cut(got, "\n")
	ws, wb, _ := strings.Cut(want, "\n")
	if gs != ws {
		return false
	}
	var g, w any
	if json.Unmarshal([]byte(gb), &g) != nil || json.Unmarshal([]byte(wb), &w) != nil {
		return gb == wb
	}
	return reflect.DeepEqual(g, w)
}

var g2pIDToken = regexp.MustCompile(`[0-9A-Za-z]{15}(?:[0-9A-Za-z]{3})?`)

// Names the seeded records and numbers every other ID by first appearance per key prefix,
// exactly as the native rows were scrubbed.
func g2pNormalizeIDs(text string, seeded map[string]string) string {
	extra := map[string]string{}
	count := map[string]int{}
	var b strings.Builder
	last := 0
	for _, loc := range g2pIDToken.FindAllStringIndex(text, -1) {
		s, e := loc[0], loc[1]
		if (s > 0 && isAlnum(text[s-1])) || (e < len(text) && isAlnum(text[e])) {
			continue
		}
		token := text[s:e]
		if !strings.ContainsAny(token, "0123456789") {
			continue
		}
		repl := ""
		if name, ok := seeded[token]; ok {
			repl = name
		} else if name, ok := seeded[token[:15]]; ok {
			repl = name
		} else if name, ok := extra[token[:15]]; ok {
			repl = name
		} else {
			repl = fmt.Sprintf("@%s%d", token[:3], count[token[:3]])
			count[token[:3]]++
			extra[token[:15]] = repl
		}
		b.WriteString(text[last:s])
		b.WriteString(repl)
		last = e
	}
	b.WriteString(text[last:])
	return b.String()
}

func isAlnum(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func readG2PTSV(t *testing.T, path string) [][]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	return rows[1:]
}

// Seed set A mirrors the scratch org of the first capture: the shipped sample Account, two
// probe Accounts, a linked Contact and a loose one, two Cases and four GpNb__c rows.
// Set B has the sample Account, one Account with a Task, and the same GpNb__c rows.
func g2pRESTSeed(t *testing.T, set string) (*Server, map[string]string) {
	t.Helper()
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	named := map[string]string{}
	put := func(object, name, id string, fields map[string]storage.Value) {
		storage.EnsureStandardObject(&org, object)
		state := org.Objects[object]
		state.PutRecord(storage.ID(id), storage.Record{ID: storage.ID(id), Object: object, Fields: fields,
			System: storage.SystemFields{OwnerID: storage.DefaultUserID}})
		org.Objects[object] = state
		if name != "" {
			named[id] = name
		}
	}
	S, I := storage.StringValue, storage.IntegerValue
	put("Account", "", "001000000000900AAA", map[string]storage.Value{"Name": S("Sample Account for Entitlements")})
	if set == "A" {
		put("Account", "@a1", "001000000000901AAA", map[string]storage.Value{"Name": S("GpR1 One"), "Industry": S("Technology"), "NumberOfEmployees": I(10)})
		put("Account", "@a2", "001000000000902AAA", map[string]storage.Value{"Name": S("GpR1 Two"), "NumberOfEmployees": I(20)})
		put("Contact", "@c1", "003000000000901AAA", map[string]storage.Value{"LastName": S("GpR1 Con"), "Name": S("GpR1 Con"), "AccountId": storage.IDValue("001000000000901AAA")})
		put("Contact", "@c2", "003000000000902AAA", map[string]storage.Value{"LastName": S("GpR1 Orphan"), "Name": S("GpR1 Orphan")})
		put("Case", "@k1", "500000000000901AAA", map[string]storage.Value{"Subject": S("GpR1 case"), "AccountId": storage.IDValue("001000000000901AAA")})
		put("Case", "@k2", "500000000000902AAA", map[string]storage.Value{"Subject": S("GpR1 loose case")})
	} else {
		put("Account", "@a9", "001000000000909AAA", map[string]storage.Value{"Name": S("GpR1 TaskAcct")})
		put("Task", "@t1", "00T000000000901AAA", map[string]storage.Value{"Subject": S("GpR1 task"), "WhatId": storage.IDValue("001000000000909AAA")})
	}
	org.Objects["GpNb__c"] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: "GpNb__c", KeyPrefix: "a0N", Fields: map[string]storage.Field{
			"Name": {APIName: "Name", Type: storage.FieldString}, "Val__c": {APIName: "Val__c", Type: storage.FieldDecimal},
		}}}
	for i := 0; i < 4; i++ {
		id := fmt.Sprintf("a0N000000000%03dAAA", 900+i)
		state := org.Objects["GpNb__c"]
		state.PutRecord(storage.ID(id), storage.Record{ID: storage.ID(id), Object: "GpNb__c", Fields: map[string]storage.Value{
			"Name": S(fmt.Sprintf("GpR1 nb %d", i)), "Val__c": storage.DecimalValue(fmt.Sprint(i % 2))},
			System: storage.SystemFields{OwnerID: storage.DefaultUserID}})
		org.Objects["GpNb__c"] = state
		named[id] = fmt.Sprintf("@n%d", i)
	}
	h := New(&org)
	t.Cleanup(func() { h.Close() })
	return h, named
}

// g2pRESTSkipKnownGap skips the exact captured rows Glade does not match yet
// (rollup order, aggregate aliases, parent and polymorphic projections, SOQL
// error text and codes, Tooling v62-68 routes). The inventory is the one the CI
// result validator reads, so a skipped row outside it rejects the lane and a
// row removed from it must match the native capture.
func g2pRESTSkipKnownGap(t *testing.T) {
	t.Helper()
	g2pRESTGapsOnce.Do(func() {
		body, err := os.ReadFile("../../scripts/ci-server-native-gaps.json")
		if err != nil {
			g2pRESTGapsErr = err
			return
		}
		var names []string
		if g2pRESTGapsErr = json.Unmarshal(body, &names); g2pRESTGapsErr != nil {
			return
		}
		g2pRESTGaps = make(map[string]bool, len(names))
		for _, name := range names {
			g2pRESTGaps[name] = true
		}
	})
	if g2pRESTGapsErr != nil {
		t.Fatal(g2pRESTGapsErr)
	}
	if g2pRESTGaps[t.Name()] {
		t.Skip("captured native observation has a known local gap")
	}
}

var (
	g2pRESTGapsOnce sync.Once
	g2pRESTGaps     map[string]bool
	g2pRESTGapsErr  error
)
