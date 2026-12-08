package server

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

const gate113EvidenceRoot = "../apextest/testdata/conformance/g2p_server"

type gate113Request struct {
	Headers     map[string]string
	Body        string
	BodyBytes   int    `json:"body_bytes"`
	BodyPattern string `json:"body_pattern"`
	BodySHA     string `json:"body_sha256"`
}

type gate113Row struct {
	ledger, api, phase, behavior, method, route, path string
	line, status                                      int
	request                                           gate113Request
	native                                            any
}

func gate113Read(t *testing.T, path, phase string) []gate113Row {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	header, err := reader.Read()
	wantHeader := []string{"ledger", "api", "inventory", "case", "method", "route", "request", "http_status", "observation"}
	if err != nil || !reflect.DeepEqual(header, wantHeader) {
		t.Fatalf("invalid capture header in %s", path)
	}
	var rows []gate113Row
	versions := map[string]map[string]bool{}
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		line, _ := reader.FieldPos(0)
		r := gate113Row{ledger: record[0], api: record[1], phase: record[2], behavior: record[3], method: record[4], route: record[5], path: path, line: line}
		r.status, err = strconv.Atoi(record[7])
		if err != nil || r.status < 100 || r.status > 599 || r.phase != phase {
			t.Fatalf("%s:%d invalid status or phase", path, line)
		}
		if err = json.Unmarshal([]byte(record[6]), &r.request); err != nil {
			t.Fatalf("%s:%d request: %v", path, line, err)
		}
		if err = json.Unmarshal([]byte(record[8]), &r.native); err != nil {
			t.Fatalf("%s:%d native: %v", path, line, err)
		}
		if versions[r.api] == nil {
			versions[r.api] = map[string]bool{}
		}
		key := strings.Join([]string{r.ledger, r.behavior, r.method, r.route, record[6]}, "\x00")
		if versions[r.api][key] {
			t.Fatalf("%s:%d duplicate row", path, line)
		}
		versions[r.api][key] = true
		rows = append(rows, r)
	}
	lo, hi, perAPI := 50, 68, 10
	switch phase {
	case "empty":
		perAPI = 11
	case "core":
		perAPI = 97
	case "relationship":
		perAPI = 2
	case "user_boolean":
		lo, hi, perAPI = 67, 67, 4
	case "other", "lwc", "production":
	default:
		t.Fatalf("unknown capture inventory %q", phase)
	}
	if len(versions) != hi-lo+1 {
		t.Fatalf("%s has %d versions, want %d", path, len(versions), hi-lo+1)
	}
	for v := lo; v <= hi; v++ {
		api := fmt.Sprintf("%d.0", v)
		if got := len(versions[api]); got != perAPI {
			t.Fatalf("%s %s has %d cases, want %d", path, api, got, perAPI)
		}
	}
	return rows
}

func gate113Server(t *testing.T, phase string) *Server {
	t.Helper()
	root := t.TempDir()
	writeServerTestFile(t, root+"/sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0","namespace":""}`)
	writeServerTestFile(t, root+"/config/project-scratch-def.json", `{"edition":"Developer"}`)
	dir := root + "/force-app/main/default/"
	ns := `xmlns="http://soap.sforce.com/2006/04/metadata"`
	if phase != "empty" && phase != "core" {
		writeServerTestFile(t, dir+"lwc/gateprobe/gateprobe.js", "import { LightningElement } from 'lwc'; export default class Gateprobe extends LightningElement {}")
		writeServerTestFile(t, dir+"lwc/gateprobe/gateprobe.html", "<template><span>Gate 113</span></template>")
		writeServerTestFile(t, dir+"lwc/gateprobe/gateprobe.js-meta.xml", "<LightningComponentBundle "+ns+"><apiVersion>62.0</apiVersion><isExposed>false</isExposed></LightningComponentBundle>")
	}
	if phase == "other" || phase == "production" {
		writeServerTestFile(t, dir+"permissionsets/G2PGate113.permissionset-meta.xml", "<PermissionSet "+ns+"><label>Gate 113</label></PermissionSet>")
	}
	if phase == "production" {
		writeServerTestFile(t, dir+"classes/G2PGate113.cls", "public class G2PGate113 { public static Integer sample() { return 113; } }")
		writeServerTestFile(t, dir+"classes/G2PGate113.cls-meta.xml", "<ApexClass "+ns+"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>")
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	idx := typesys.Build(p, sch)
	source, err := NewSourceMetadataFromProject(p)
	if err != nil {
		t.Fatal(err)
	}
	org := apextest.OrgFromIndex(idx)
	if phase == "core" {
		// The fresh Developer scratch org contains sample Accounts. The bounded
		// relationship query needs a single linked record to exercise projection.
		storage.EnsureStandardObject(&org, "Account")
		accounts := org.Objects["Account"]
		if len(accounts.Records) == 0 {
			const accountID = "001000000000113AAA"
			accounts.PutRecord(accountID, storage.Record{ID: accountID, Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Gate 113")}, System: storage.SystemFields{CreatedByID: storage.DefaultUserID}})
			org.Objects["Account"] = accounts
		}
	}
	h := NewWithSource(&org, source)
	h.SetProjectIndex(idx)
	t.Cleanup(func() { h.Close() })
	return h
}

func gate113Keys(row map[string]any) []string {
	keys := make([]string, 0, len(row))
	for key := range row {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func gate113Select(row map[string]any, fields ...string) map[string]any {
	out := map[string]any{}
	for _, key := range fields {
		if v, ok := row[key]; ok {
			out[key] = v
		}
	}
	return out
}

func gate113User(v any) any {
	r, ok := v.(map[string]any)
	if !ok {
		return v
	}
	return gate113Select(r, "Id", "Name", "ProfileId", "UserType", "Profile", "attributes")
}

func gate113MapList(v any, fn func(any) any) any {
	items, ok := v.([]any)
	if !ok {
		return v
	}
	out := make([]any, len(items))
	for i, item := range items {
		out[i] = fn(item)
	}
	return out
}

func gate113Projection(row gate113Row, code int, body any) any {
	if code < 200 || code >= 300 {
		return body
	}
	obj, ok := body.(map[string]any)
	recent := row.ledger == "2972" && strings.HasPrefix(row.behavior, "recent")
	if !ok {
		if recent {
			return gate113MapList(body, gate113User)
		}
		return body
	}
	switch {
	case row.ledger == "2970":
		if rec, ok := obj["records"]; ok {
			obj["records"] = gate113MapList(rec, gate113User)
		}
	case row.ledger == "2971" || (row.ledger == "2972" && row.behavior == "well-formed"):
		return map[string]any{"returnedKeys": gate113Keys(obj), "values": gate113User(obj)}
	case recent:
		items := obj["recentItems"]
		if items == nil {
			items = []any{}
		}
		return map[string]any{"returnedKeys": gate113Keys(obj), "recentItems": gate113MapList(items, gate113User)}
	case row.ledger == "2973" || (row.ledger == "2972" && row.behavior == "describe"):
		projected := gate113Select(obj, "name", "label", "queryable", "retrieveable")
		fields := obj["fields"]
		if fields == nil {
			fields = []any{}
		}
		projected["fields"] = gate113MapList(fields, func(v any) any {
			if field, ok := v.(map[string]any); ok {
				return field["name"]
			}
			return v
		})
		return projected
	case row.ledger == "2974,2975":
		if rec, ok := obj["records"]; ok {
			obj["records"] = gate113MapList(rec, func(v any) any {
				if record, ok := v.(map[string]any); ok {
					return gate113Keys(record)
				}
				return v
			})
		}
	}
	return obj
}

var gate113IDSlot = regexp.MustCompile(`<ID_([A-Za-z0-9]{3})_([0-9]+)>`)

// Anonymized native identifiers are bound to the corresponding local identities
// using user type, display name and profile, before issuing any captured request.
// Both input URLs and actual response links use the same one-to-one mapping.
type gate113Identities struct {
	local  map[string]string
	labels map[string]string
}

func (ids *gate113Identities) bind(label, local string) {
	if label == "" || local == "" || !strings.HasPrefix(label, "<") {
		return
	}
	if _, ok := ids.local[label]; ok {
		return
	}
	if _, ok := ids.labels[local]; ok {
		return
	}
	ids.local[label] = local
	ids.labels[local] = label
	if gate113IDSlot.MatchString(label) && len(local) >= 15 {
		ids.labels[local[:15]] = label
		ids.labels[storage.ID18(local[:15])] = label
	}
}

func gate113String(v any) string {
	s, _ := v.(string)
	return s
}

func gate113IDs(h *Server, rows []gate113Row) *gate113Identities {
	ids := &gate113Identities{local: map[string]string{}, labels: map[string]string{}}
	var native []any
	for _, row := range rows {
		if row.ledger == "2970" && row.behavior == "all" && row.status == 200 {
			if obj, ok := row.native.(map[string]any); ok {
				native, _ = obj["records"].([]any)
			}
			if len(native) > 0 {
				break
			}
		}
	}
	if len(native) == 0 {
		return ids
	}
	const text = "SELECT Id,Name,UserType,ProfileId,Profile.Name FROM User ORDER BY Name"
	req := httptest.NewRequest(http.MethodGet, "/services/data/v67.0/query?q="+url.QueryEscape(text), nil)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var current struct{ Records []map[string]any }
	if json.Unmarshal(rec.Body.Bytes(), &current) != nil {
		return ids
	}
	used := make(map[int]bool)
	for _, v := range native {
		nr, ok := v.(map[string]any)
		if !ok {
			continue
		}
		name, userType := gate113String(nr["Name"]), gate113String(nr["UserType"])
		for i, lr := range current.Records {
			localName := gate113String(lr["Name"])
			if used[i] || userType != gate113String(lr["UserType"]) {
				continue
			}
			if strings.HasPrefix(name, "<USER_NAME_") {
				nProf, _ := nr["Profile"].(map[string]any)
				lProf, _ := lr["Profile"].(map[string]any)
				if gate113String(nProf["Name"]) != gate113String(lProf["Name"]) {
					continue
				}
			} else if name != localName {
				continue
			}
			used[i] = true
			ids.bind(name, localName)
			ids.bind(gate113String(nr["Id"]), gate113String(lr["Id"]))
			ids.bind(gate113String(nr["ProfileId"]), gate113String(lr["ProfileId"]))
			break
		}
	}
	return ids
}

func (ids *gate113Identities) route(route string) string {
	return gate113IDSlot.ReplaceAllStringFunc(route, func(slot string) string {
		if local, ok := ids.local[slot]; ok {
			return local
		}
		// No matching local record. Send a valid, unique identifier of the same
		// sObject type so native success vs local record absence remains observable.
		part := gate113IDSlot.FindStringSubmatch(slot)
		seq, _ := strconv.Atoi(part[2])
		id := storage.ID18(fmt.Sprintf("%szz%010d", part[1], seq))
		ids.bind(slot, id)
		return id
	})
}

func (ids *gate113Identities) normalize(v any) any {
	switch value := v.(type) {
	case string:
		if label, ok := ids.labels[value]; ok {
			return label
		}
		if at := strings.LastIndexByte(value, '/'); at >= 0 {
			if label, ok := ids.labels[value[at+1:]]; ok {
				return value[:at+1] + label
			}
		}
		return value
	case []any:
		for i := range value {
			value[i] = ids.normalize(value[i])
		}
	case map[string]any:
		for key, child := range value {
			value[key] = ids.normalize(child)
		}
	}
	return v
}

// Compare the first structural difference without logging potentially identifying values.
func gate113Difference(path string, want, got any) string {
	if reflect.DeepEqual(want, got) {
		return ""
	}
	switch x := want.(type) {
	case map[string]any:
		y, ok := got.(map[string]any)
		if !ok {
			break
		}
		for _, k := range gate113Keys(x) {
			z, exists := y[k]
			if !exists {
				return path + "." + k + " absent locally"
			}
			if d := gate113Difference(path+"."+k, x[k], z); d != "" {
				return d
			}
		}
		for _, k := range gate113Keys(y) {
			if _, ok := x[k]; !ok {
				return path + "." + k + " unexpected locally"
			}
		}
	case []any:
		y, ok := got.([]any)
		if !ok {
			break
		}
		if len(x) != len(y) {
			return fmt.Sprintf("%s length %d, local %d", path, len(x), len(y))
		}
		for i, v := range x {
			if d := gate113Difference(fmt.Sprintf("%s[%d]", path, i), v, y[i]); d != "" {
				return d
			}
		}
	}
	return path + " differs"
}

func gate113Replay(t *testing.T, h *Server, ids *gate113Identities, row gate113Row) {
	t.Helper()
	path := "internal/" + strings.TrimPrefix(filepath.ToSlash(row.path), "../")
	cite := fmt.Sprintf("NATIVE %s %s:%d %s %s", row.behavior, path, row.line, strings.SplitN(row.route, "?", 2)[0], row.api)
	t.Log(cite)
	body := row.request.Body
	if row.request.BodyBytes > 0 {
		if row.request.BodyPattern != "{} followed by ASCII spaces" || row.request.BodyBytes < 2 || row.request.BodyBytes > 16000000 {
			t.Fatalf("%s invalid oversized input", cite)
		}
		body = "{}" + strings.Repeat(" ", row.request.BodyBytes-2)
		if fmt.Sprintf("%x", sha256.Sum256([]byte(body))) != row.request.BodySHA {
			t.Fatalf("%s oversized input checksum", cite)
		}
	}
	var payload io.Reader
	if row.method != http.MethodGet {
		payload = strings.NewReader(body)
	}
	req := httptest.NewRequest(row.method, "/services/data/v"+row.api+"/"+ids.route(row.route), payload)
	for name, v := range row.request.Headers {
		req.Header.Set(name, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var got any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		got = rec.Body.String()
	}
	got = ids.normalize(gate113Projection(row, rec.Code, got))
	// Marshal both projections to compare arrays including their order, key
	// membership, nulls, scalars, and exact native diagnostics.
	wantJSON, err := json.Marshal(row.native)
	if err != nil {
		t.Fatal(err)
	}
	gotJSON, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Code != row.status || string(gotJSON) != string(wantJSON) {
		var gotDecoded any
		if err := json.Unmarshal(gotJSON, &gotDecoded); err != nil {
			t.Fatal(err)
		}
		t.Errorf("%s native HTTP %d body %x, Glade HTTP %d body %x; %s", cite, row.status, sha256.Sum256(wantJSON), rec.Code, sha256.Sum256(gotJSON), gate113Difference("$", row.native, gotDecoded))
	}
}

func TestGate113NativeServer(t *testing.T) {
	for _, phase := range []string{"empty", "lwc", "other", "production", "core"} {
		t.Run(phase, func(t *testing.T) {
			rows := gate113Read(t, filepath.Join(gate113EvidenceRoot, phase, "org.tsv"), phase)
			h := gate113Server(t, phase)
			ids := gate113IDs(h, rows)
			// Salesforce serves built-in symbols independently of local index completeness.
			// Exercise the native observation with both a missing index and a subset.
			absent := New(h.Org)
			t.Cleanup(func() { absent.Close() })
			partial := NewWithSource(h.Org, h.Source)
			idx := *h.Index
			idx.Subset = true
			partial.SetProjectIndex(idx)
			t.Cleanup(func() { partial.Close() })
			for _, row := range rows {
				name := fmt.Sprintf("%d/%s/%s", row.line, row.api, row.behavior)
				t.Run(name, func(t *testing.T) {
					gate113Replay(t, h, ids, row)
					if row.ledger == "2976" {
						t.Run("missing-index", func(t *testing.T) { gate113Replay(t, absent, ids, row) })
						t.Run("partial-index", func(t *testing.T) { gate113Replay(t, partial, ids, row) })
					}
				})
			}
		})
	}
}
