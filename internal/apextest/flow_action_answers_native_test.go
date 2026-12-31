package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// NATIVE flow_action_answers/org.tsv. Each deliberate assertion reports the
// observation from one fresh interview or Invocable.Action call.
func TestFlowActionAnswersNative(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "flow_action_answers")
	f := newRouteRowsFixture(t, dir, "62.0")
	for _, d := range f.projectErrors() {
		t.Errorf("%s: %s", filepath.Base(d.File), routeRowsDiagnosticText(d))
	}
	results := map[string]string{}
	for _, s := range Run(f.index, Options{NoDiskCache: true, Parallelism: 1}).Suites {
		for _, c := range s.Cases {
			got := "no observation"
			if c.Problem != nil {
				got = capturedObservation(c.Problem.Type + ": " + c.Problem.ResultMessage())
			}
			results[c.ClassName+"."+c.MethodName] = got
		}
	}
	methods := map[string]string{}
	for _, c := range readReleaseGateTSV(t, filepath.Join(dir, "cases.tsv"), "id,method") {
		methods[c[0]] = c[1]
	}
	rows := readRouteRows(t, dir)
	if len(rows) != 141 {
		t.Fatalf("got %d rows", len(rows))
	}
	for _, r := range rows {
		id, route, want := r.fields["id"], r.fields["route"], r.fields["outcome"]
		t.Run(route+"/"+id, func(t *testing.T) {
			got := results[methods[id]]
			if route == "anonymous" {
				got = capturedObservation(capturedAnonymousAnswer(t, f, id+".apex"))
				if strings.HasPrefix(id, "12.") {
					want = strings.ReplaceAll(strings.ReplaceAll(want, "'", "\""), ", ", ",")
				}
			} else {
				delete(results, methods[id])
			}
			// The local org has its own name and no configured SOAP origin.
			// Compare the whole local diagnostic for that unavailable resource.
			switch {
			case strings.Contains(id, "_partnerUrl_"):
				prefix := "RuntimeError: "
				if route == "anonymous" {
					prefix = "error: "
				}
				resource := "$Api.Partner_Server_URL_620"
				if strings.HasSuffix(id, "_default") {
					resource += " (the default of x)"
				}
				want = prefix + "dml: the action element Call of flow " + strings.TrimPrefix(id, "5.") + " fills vals with " + resource + ", which Glade cannot read"
			case strings.Contains(id, "_orgName_"):
				want = strings.Replace(want, `length 13 "glade capture"`, `length 15 "GLADE Local Org"`, 1)
			case strings.Contains(id, "_guid_"):
				// The two orgs observed lengths 42 through 44.
				want = "OBS done | calls 1: got text of length 44 with dashes"
			case strings.Contains(want, "error ID: ID"):
				want = strings.ReplaceAll(want, "error ID: ID", "error ID: 0-0 (0)")
			}
			if got != want {
				t.Errorf("org.tsv:%d want %q, got %q", r.line, want, got)
			}
		})
	}
	for name := range results {
		t.Errorf("unexpected observation %s", name)
	}
}

// The captured recAfter start points straight at Upd. Also exercise Set
// before Upd with true on the incoming record so a default cannot pass.
func TestFlowEmptyBooleanAfterSaveAssignment(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", "flow_action_answers")
	f := newRouteRowsFixture(t, dir, "62.0", func(root string) {
		body := "@IsTest private class BoxWrites {"
		for _, v := range []string{"none", "v49", "v50"} {
			name := "Aq1_" + v + "_recAfter"
			p := filepath.Join(root, "force-app/main/default/flows", name+".flow-meta.xml")
			data, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			pre, start, _ := strings.Cut(string(data), "<start>")
			writeFile(t, p, pre+"<start>"+strings.Replace(start, ">Upd<", ">Set<", 1))
			body += "@IsTest static void check_" + v + "(){ AqT__c r = new AqT__c(Name='r', Kind__c='" + name + "', Box__c=true); insert r; System.assertEquals(false,[SELECT Box__c FROM AqT__c WHERE Id=:r.Id].Box__c); }"
		}
		writeFile(t, filepath.Join(root, "force-app/main/default/classes/BoxWrites.cls"), body+"}")
	})
	seen := 0
	for _, suite := range Run(f.index, Options{SelectedClasses: []string{"BoxWrites"}, NoDiskCache: true}).Suites {
		for _, c := range suite.Cases {
			seen++
			if c.Problem != nil {
				t.Errorf("%s: %s", c.MethodName, c.Problem.ResultMessage())
			}
		}
	}
	if seen != 3 {
		t.Fatalf("ran %d of 3 methods", seen)
	}
}
