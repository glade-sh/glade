package apextest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testutil"
	"github.com/glade-sh/glade/internal/vm"
)

const whatIDTiebreakFixture = "testdata/conformance/whatid_targets_tiebreak"

// whatIDTiebreakRows reads org.tsv as org -> api|route|probe -> observation.
func whatIDTiebreakRows(t *testing.T) map[string]map[string]string {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(whatIDTiebreakFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(body)), "\n")
	if len(lines) != 169 || lines[0] != "org\tapi\troute\tprobe\tobservation" {
		t.Fatalf("incomplete WhatId tiebreak rows: %d", len(lines))
	}
	rows := map[string]map[string]string{}
	for _, line := range lines[1:] {
		cells := strings.SplitN(line, "\t", 5)
		if len(cells) != 5 {
			t.Fatalf("invalid row %q", line)
		}
		if rows[cells[0]] == nil {
			rows[cells[0]] = map[string]string{}
		}
		rows[cells[0]][cells[1]+"|"+cells[2]+"|"+cells[3]] = cells[4]
	}
	return rows
}

// whatIDTiebreakObservation runs the captured probe body and returns its JSON.
func whatIDTiebreakObservation(t *testing.T, api, route string) map[string]any {
	t.Helper()
	return whatIDObservationForShape(t, api, route, "P")
}

func whatIDObservationForShape(t *testing.T, api, route, shape string) map[string]any {
	t.Helper()
	anon, err := os.ReadFile(filepath.Join(whatIDTiebreakFixture, "project", "anon.apex"))
	if err != nil {
		t.Fatal(err)
	}
	major := strings.TrimSuffix(api, ".0")
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	if shape == "R" {
		source := filepath.Join("..", "server", "testdata", "conformance", "record_type_null_routes", "project")
		for _, dir := range []string{"config", "force-app"} {
			copyTree(t, filepath.Join(source, dir), filepath.Join(root, dir), api)
		}
	} else {
		edition := map[string]string{"P": "Developer", "E": "Enterprise"}[shape]
		if edition == "" {
			t.Fatalf("unknown WhatId shape %q", shape)
		}
		writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"orgName": "laneC3 plain probe", "edition": "`+edition+`"}`)
	}
	classes := filepath.Join(root, "force-app", "main", "default", "classes")
	if route == "isTest" {
		sourceMajor := major
		if major != "62" && major != "67" {
			sourceMajor = "62"
		}
		for _, suffix := range []string{".cls", ".cls-meta.xml"} {
			body, err := os.ReadFile(filepath.Join(whatIDTiebreakFixture, "project", "classes", "WhatIdTie"+sourceMajor+suffix))
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(classes, "WhatIdTie"+major+suffix), strings.NewReplacer("WhatIdTie"+sourceMajor, "WhatIdTie"+major, "<apiVersion>"+sourceMajor+".0</apiVersion>", "<apiVersion>"+api+"</apiVersion>").Replace(string(body)))
		}
	}
	index := loadTestIndex(t, root)
	if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("project compilation: %v %v", index.Diagnostics, analysis.Diagnostics)
	}
	var observed string
	if route == "isTest" {
		run := Run(index, Options{SelectedClasses: []string{"WhatIdTie" + major}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
		if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
			t.Fatalf("expected the probe observation: %+v", run.Summary())
		}
		_, body, ok := strings.Cut(run.Suites[0].Cases[0].Problem.Message, "CAPTURE|")
		if !ok {
			t.Fatalf("missing observation: %s", run.Suites[0].Cases[0].Problem.Message)
		}
		observed = body
	} else {
		org := capturedFixtureOrg(t, index, api)
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true})
		program, err := vm.CompileAnonymousWithOptions(string(anon), vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		result, err := runner.execute(program)
		if err != nil {
			t.Fatal(err)
		}
		for _, line := range result.Debug {
			if _, body, ok := strings.Cut(line, "CAPTURE|"); ok {
				observed = body
			}
		}
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(observed), &got); err != nil {
		t.Fatalf("observation %q: %v", observed, err)
	}
	return got
}

// Native rows: whatid_targets_tiebreak org.tsv (two fresh plain Developer
// orgs, 2026-11-07). Both orgs agree at every API and route; earlier captures
// that disagree are recorded as drift in ORG-RUN.txt. Glade follows these rows
// on the anonymous route at APIs 62.0 through 68.0, and in saved tests at
// APIs 62.0 and 67.0. The probe compares the Task and Event WhatId lists and
// the global describe membership of the eight disputed objects.
func TestWhatIDTargetsTiebreakNativeConformance(t *testing.T) {
	rows := whatIDTiebreakRows(t)
	for _, key := range []string{"62.0|anonymous", "62.0|isTest", "67.0|anonymous", "67.0|isTest", "68.0|anonymous"} {
		for _, probe := range []string{"task", "event", "global8"} {
			if rows["A"][key+"|"+probe] != rows["B"][key+"|"+probe] {
				t.Fatalf("orgs A and B disagree on %s %s", key, probe)
			}
		}
	}
	for _, api := range testutil.ApexCaptureAPIs() {
		org := "A"
		if apexversion.Before(api, 62) {
			org = "C"
		}
		for _, route := range []string{"anonymous", "isTest"} {
			key := api + "|" + route
			if rows[org][key+"|task"] == "" {
				if org == "C" {
					t.Fatalf("missing native observation for %s", key)
				}
				continue // Org A's named tests were captured at 62.0 and 67.0.
			}
			if org == "A" && (rows["A"][key+"|task"] != rows["B"][key+"|task"] || rows["A"][key+"|global8"] != rows["B"][key+"|global8"]) {
				t.Fatalf("orgs A and B disagree on %s %s", api, route)
			}
			t.Run(api+"/"+route, func(t *testing.T) {
				got := whatIDTiebreakObservation(t, api, route)
				for _, probe := range []string{"task", "event", "global8"} {
					var want any
					if err := json.Unmarshal([]byte(rows[org][key+"|"+probe]), &want); err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(want, got[probe]) {
						t.Errorf("%s: native %v; Glade %v", probe, want, got[probe])
					}
				}
			})
		}
	}
}

// whatIDTargetsDriftObjects are the eight targets the earlier orgs disagree on.
var whatIDTargetsDriftObjects = []string{"DevopsActivityLog", "DevopsEnvDeployment", "DevopsEnvDeploymentMbr", "DevopsEnvironment", "DevopsRequestInfo", "PayGroup", "PayPeriod", "SfdcPartnerSbscrOffer"}

// The earlier captures that disagree with the tiebreak (record_type_shape org
// A at 67.0: 85 targets; plain_global_describe at 62.0: 93 targets) differ from
// it by exactly the eight drift objects. The rows stay as captured; Glade
// follows the tiebreak (whatid_targets_tiebreak ORG-RUN.txt).
func TestWhatIDTargetsDriftRows(t *testing.T) {
	majority := map[string][]string{}
	for _, api := range []string{"62.0", "67.0"} {
		var list []string
		if err := json.Unmarshal([]byte(whatIDTiebreakRows(t)["A"][api+"|anonymous|task"]), &list); err != nil {
			t.Fatal(err)
		}
		majority[api] = list
	}
	differ := func(t *testing.T, name string, got, want []string) []string {
		t.Helper()
		in := map[string]int{}
		for _, item := range got {
			in[item]++
		}
		for _, item := range want {
			in[item]--
		}
		var diff []string
		for item, count := range in {
			if count != 0 {
				diff = append(diff, item)
			}
		}
		sort.Strings(diff)
		return diff
	}
	drift := strings.Join(whatIDTargetsDriftObjects, ",")
	body, err := os.ReadFile(filepath.Join(plainGlobalDescribeFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	plain := 0
	for _, line := range strings.Split(strings.TrimSpace(string(body)), "\n")[1:] {
		cells := strings.Split(line, "\t")
		if majority[cells[0]] == nil || (cells[3] != "Task.WhatId" && cells[3] != "Event.WhatId") {
			continue
		}
		plain++
		var list []string
		if err := json.Unmarshal([]byte(cells[4]), &list); err != nil {
			t.Fatal(err)
		}
		want := ""
		if cells[0] == "62.0" {
			want = drift
		}
		if got := strings.Join(differ(t, cells[3], list, majority[cells[0]]), ","); got != want {
			t.Errorf("plain_global_describe %s %s: drift %q; want %q", cells[0], cells[3], got, want)
		}
	}
	body, err = os.ReadFile(filepath.Join("testdata", "conformance", "record_type_shape", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	shape := 0
	for _, line := range strings.Split(strings.TrimSpace(string(body)), "\n")[1:] {
		cells := strings.SplitN(line, "\t", 5)
		var observation map[string]any
		if err := json.Unmarshal([]byte(cells[4]), &observation); err != nil {
			t.Fatal(err)
		}
		refs, ok := observation["whatRefs"]
		if !ok {
			continue
		}
		shape++
		var list []string
		switch value := refs.(type) {
		case string:
			list = strings.Split(value, ",")
		case []any:
			for _, item := range value {
				list = append(list, item.(string))
			}
		}
		want := ""
		if cells[0] == "67.0" {
			want = drift
		}
		if got := strings.Join(differ(t, cells[1], list, majority[cells[0]]), ","); got != want {
			t.Errorf("record_type_shape %s %s %s: drift %q; want %q", cells[0], cells[1], cells[2], got, want)
		}
	}
	if plain != 4 || shape != 8 {
		t.Fatalf("drift rows: plain %d, record type shape %d", plain, shape)
	}
}

// Native rows: whatid_targets_fresh org.tsv (2026-11-08). Three more fresh orgs
// repeat the tiebreak, and the REST describe gives the same lists as Apex. The
// Developer orgs list 85 targets at 62.0 and 93 at 67.0; Glade compares whole
// lists against them on the plain Developer shape. Enterprise lists 27 and 33,
// so the list depends on edition: TestWhatIDTargetsFreshEnterpriseRows records it.
func TestWhatIDTargetsFreshNativeConformance(t *testing.T) {
	rows, metadata := whatIDFreshRows(t)
	apisByOrg := map[string][]string{"P": whatIDFreshAPIs(), "R": whatIDFreshAPIs()}
	for key := range rows {
		if api, ok := strings.CutPrefix(key, "Batch|"); ok {
			if api, ok := strings.CutSuffix(api, "|anonymous|task"); ok {
				apisByOrg["Batch"] = append(apisByOrg["Batch"], api)
			}
		}
	}
	sort.Strings(apisByOrg["Batch"])
	for _, org := range []string{"P", "R", "Batch"} {
		for _, api := range apisByOrg[org] {
			t.Run(org+"/"+api, func(t *testing.T) {
				shape := org
				if org == "Batch" {
					shape = "P"
				}
				got := whatIDObservationForShape(t, api, "anonymous", shape)
				checkWhatIDOrg(t, metadata, org, api, got)
				for _, probe := range []string{"task", "event"} {
					want := rows[org+"|"+api+"|anonymous|"+probe]
					if !reflect.DeepEqual(want, whatIDFreshSorted(rows[org+"|"+api+"|restDescribe|"+probe])) {
						t.Errorf("%s: native Apex and REST describe differ", probe)
					}
					if !reflect.DeepEqual(any(want), whatIDFreshStrings(got[probe])) {
						t.Errorf("%s: native %v; Glade %v", probe, want, got[probe])
					}
				}
			})
		}
	}
}

func whatIDFreshStrings(value any) any {
	items, ok := value.([]any)
	if !ok {
		return value
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		text, _ := item.(string)
		out = append(out, text)
	}
	return out
}

func whatIDFreshSorted(list []string) []string {
	out := append([]string(nil), list...)
	sort.Strings(out)
	return out
}

func whatIDFreshAPIs() []string {
	var apis []string
	for major := 50; major <= 68; major++ {
		apis = append(apis, strconv.Itoa(major)+".0")
	}
	return apis
}

// whatIDFreshRows reads the target lists as org|api|route|probe -> list.
func whatIDFreshRows(t *testing.T) (map[string][]string, map[string]any) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", "native-capture", "whatid_targets_fresh", "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string][]string{}
	var historical int
	batch := map[string]int{}
	metadata := map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(string(body)), "\n")[1:] {
		cells := strings.SplitN(line, "\t", 5)
		if len(cells) != 5 {
			t.Fatal("malformed WhatId native row")
		}
		if cells[3] != "task" && cells[3] != "event" {
			if cells[2] != "anonymous" || (cells[3] != "orgType" && cells[3] != "global8" && cells[3] != "globalCount") {
				t.Fatalf("unexpected WhatId metadata key %v", cells[:4])
			}
			key := strings.Join(cells[:4], "|")
			if _, duplicate := metadata[key]; duplicate {
				t.Fatalf("duplicate WhatId metadata row %s", key)
			}
			var value any
			if err := json.Unmarshal([]byte(cells[4]), &value); err != nil {
				t.Fatal(err)
			}
			metadata[key] = value
			continue
		}
		var list []string
		if err := json.Unmarshal([]byte(cells[4]), &list); err != nil {
			t.Fatal(err)
		}
		key := strings.Join(cells[:4], "|")
		if _, exists := rows[key]; exists {
			t.Fatalf("duplicate target list row %s", key)
		}
		rows[key] = list
		if cells[0] == "Batch" {
			batch[cells[1]]++
		} else {
			historical++
		}
	}
	const wantReplayedTargets = 19 * 3 * 4 // P, E, R x routes x fields
	if historical != wantReplayedTargets {
		t.Fatalf("P, E and R target list rows = %d; want %d", historical, wantReplayedTargets)
	}
	if len(batch) != 5 {
		t.Fatalf("batch target list APIs = %d; want 5", len(batch))
	}
	for api, count := range batch {
		if count != 4 {
			t.Fatalf("batch target list rows at API %s = %d; want 4", api, count)
		}
	}
	wantMetadata := (19*3 + len(batch)) * 3
	if len(metadata) != wantMetadata {
		t.Fatalf("org metadata rows = %d; want %d", len(metadata), wantMetadata)
	}
	return rows, metadata
}

func checkWhatIDOrg(t *testing.T, metadata map[string]any, shape, api string, got map[string]any) {
	t.Helper()
	for _, probe := range []string{"global8", "orgType", "globalCount"} {
		want, found := metadata[shape+"|"+api+"|anonymous|"+probe]
		if !found || !reflect.DeepEqual(want, got[probe]) {
			t.Errorf("%s/%s %s: native %v; Glade %v", shape, api, probe, want, got[probe])
		}
	}
}

// The Enterprise twin is a strict subset of the Developer lists at both APIs.
func TestWhatIDTargetsFreshEnterpriseRows(t *testing.T) {
	rows, metadata := whatIDFreshRows(t)
	counts := map[string]int{"62.0": 27, "63.0": 27, "64.0": 28, "65.0": 33, "66.0": 33, "67.0": 33, "68.0": 33}
	for _, api := range whatIDFreshAPIs() {
		got := whatIDObservationForShape(t, api, "anonymous", "E")
		checkWhatIDOrg(t, metadata, "E", api, got)
		for _, probe := range []string{"task", "event"} {
			enterprise := rows["E|"+api+"|anonymous|"+probe]
			rest := rows["E|"+api+"|restDescribe|"+probe]
			if !reflect.DeepEqual(any(enterprise), whatIDFreshStrings(got[probe])) {
				t.Errorf("%s %s: Enterprise native %v; Glade %v", api, probe, enterprise, got[probe])
			}
			if len(enterprise) == 0 || !reflect.DeepEqual(enterprise, whatIDFreshSorted(rest)) {
				t.Errorf("%s %s: Enterprise Apex and REST targets differ or are missing", api, probe)
			}
			count, ok := counts[api]
			if !ok {
				count = 24
			}
			if len(enterprise) != count {
				t.Errorf("%s: Enterprise targets = %d; want %d", api, len(enterprise), count)
			}
			developer := map[string]bool{}
			for _, name := range rows["P|"+api+"|anonymous|"+probe] {
				developer[name] = true
			}
			for _, name := range enterprise {
				if !developer[name] {
					t.Errorf("%s: Enterprise target %s is not a Developer target", api, name)
				}
			}
		}
	}
}
