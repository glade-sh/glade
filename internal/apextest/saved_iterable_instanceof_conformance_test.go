package apextest

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/testreport"
)

func TestSavedIterableInstanceOfNativeConformance(t *testing.T) {
	const fixture = "../sema/testdata/conformance/iterable_instanceof/saved_classes"
	cases := readReleaseGateTSV(t, filepath.Join(fixture, "cases.tsv"), "id,api,route,members,setup,expression,expected")
	observations := readReleaseGateTSV(t, filepath.Join(fixture, "org.tsv"), "id,api,route,repeat,outcome,save_http,caller_http,test_http,content_type,save_body,caller_body,test_body")
	type key struct{ id, api, route string }
	answers := map[key][][]string{}
	for _, row := range observations {
		k := key{row[0], row[1], row[2]}
		answers[k] = append(answers[k], row)
	}
	sources := map[string]string{}
	for _, kind := range []string{"SavedTest", "SavedClass", "Caller"} {
		sources[kind] = readFixtureFile(t, filepath.Join(fixture, kind+".cls.in"))
	}
	type routeAPI struct{ route, api string }
	coverage := map[routeAPI]int{}
	for _, c := range cases {
		id, api, route := c[0], c[1], c[2]
		k := key{id, api, route}
		rows := answers[k]
		coverage[routeAPI{route, api}]++
		delete(answers, k)
		t.Run(api+"/"+route+"/"+id, func(t *testing.T) {
			// org.tsv retains the original Tooling save/test pair at APIs 60–68.
			// The deployment and synchronous test pair covers every API from 50 to 68.
			pairs := 1
			if (apexversion.Range{Since: 60, Until: 69}).Allows(api) {
				pairs = 2
			}
			if len(rows) != 2*pairs {
				t.Fatalf("got %d native observations for %v, want %d", len(rows), k, 2*pairs)
			}
			want := c[6]
			var saved bool
			for i := 0; i < len(rows); i += 2 {
				first, repeat := rows[i], rows[i+1]
				if first[3] != fmt.Sprint(i+1) || repeat[3] != fmt.Sprint(i+2) || !slices.Equal(first[4:], repeat[4:]) {
					t.Fatalf("independent observations %s and %s disagree for %v", first[3], repeat[3], k)
				}
				if first[4] != want {
					t.Fatalf("native outcome %q, want %q", first[4], want)
				}
				accepted := savedIterableNativeSave(t, first, pairs == 2 && i == 0)
				if i > 0 && accepted != saved {
					t.Fatalf("native captures disagree on save for %v", k)
				}
				saved = accepted
			}
			assert := "System.assert(false, 'OBS=' + result);"
			if id == "control" {
				assert = "System.assert(result);"
			}
			render := strings.NewReplacer("PROBE", "Probe", "CALLER", "Caller", "MEMBERS", c[3], "SETUP", c[4], "EXPRESSION", c[5], "OBSERVE", assert)
			entry := "Probe"
			classes := map[string]string{}
			switch route {
			case "saved-test":
				classes["Probe"] = render.Replace(sources["SavedTest"])
			case "saved-class":
				classes["Probe"] = render.Replace(sources["SavedClass"])
				if saved {
					classes["Caller"] = render.Replace(sources["Caller"])
					entry = "Caller"
				}
			default:
				t.Fatalf("unknown saved route %q", route)
			}
			index := stubDispatchIndex(t, api, nil, classes)
			var messages []string
			for _, d := range append(index.Diagnostics, sema.Analyze(index).Diagnostics...) {
				if d.Severity == diagnostic.Error {
					message := d.NativeMessage
					if message == "" {
						message = d.Message
					}
					messages = append(messages, message)
				}
			}
			if !saved {
				if !slices.Equal(messages, []string{want}) {
					t.Fatalf("save diagnostics = %q, want %q", messages, want)
				}
				return
			}
			if len(messages) != 0 {
				t.Fatalf("native save succeeded, local diagnostics %q", messages)
			}
			run := Run(index, Options{SelectedClasses: []string{entry}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one named test, got %+v", run.Summary())
			}
			result := run.Suites[0].Cases[0]
			got := string(result.Status)
			if result.Problem != nil {
				if result.Status != testreport.StatusFail {
					t.Fatalf("unexpected test status %s: %v", result.Status, result.Problem)
				}
				got = fmt.Sprintf("%s: %s", stubDispatchBuiltinExceptionName(result.Problem.Type), result.Problem.Message)
			}
			if got != want {
				t.Fatalf("test outcome = %q, want %q", got, want)
			}
		})
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		for _, route := range []string{"saved-test", "saved-class"} {
			if n := coverage[routeAPI{route, api}]; n != 26 {
				t.Errorf("%s/%s has %d cases, want 26", api, route, n)
			}
		}
	}
	if len(cases) != 26*2*19 || len(answers) != 0 {
		t.Fatalf("incomplete saved-class matrix: %d cases, %d unmatched observations", len(cases), len(answers))
	}
}

func savedIterableNativeSave(t *testing.T, row []string, tooling bool) bool {
	t.Helper()
	if tooling {
		switch row[5] {
		case "400":
			if row[6] != "-" || row[7] != "-" || row[11] != "-" {
				t.Fatal("Tooling save failed but has a caller or test result")
			}
			return false
		case "201":
			if row[7] != "200" {
				t.Fatalf("Tooling test HTTP %s after a successful save", row[7])
			}
			return true
		default:
			t.Fatalf("unexpected Tooling save HTTP %s", row[5])
		}
	}
	if !slices.Equal(row[5:9], []string{"-", "-", "-", "-"}) {
		t.Fatal("unexpected HTTP receipt for metadata deployment")
	}
	type deployment struct {
		Success    *bool
		ApiVersion string
		Problem    string
	}
	var subject deployment
	if err := json.Unmarshal([]byte(row[9]), &subject); err != nil || subject.Success == nil {
		t.Fatalf("invalid subject deployment result %s", row[9])
	}
	entry := "Probe"
	if row[2] == "saved-class" {
		entry = "Caller"
		var caller deployment
		if err := json.Unmarshal([]byte(row[10]), &caller); err != nil || caller.Success == nil {
			t.Fatalf("invalid caller deployment result %s", row[10])
		}
		if *caller.Success != *subject.Success || (*caller.Success && caller.ApiVersion != row[1]) {
			t.Fatalf("unexpected caller deployment result %s", row[10])
		}
	}
	if !*subject.Success {
		if subject.Problem != row[4] || row[11] != "-" {
			t.Fatalf("expected a subject deployment error with no test result, got %s / %s", row[9], row[11])
		}
		return false
	}
	var method struct{ ApexClass, MethodName, Outcome, Message string }
	if err := json.Unmarshal([]byte(row[11]), &method); err != nil {
		t.Fatal(err)
	}
	if subject.ApiVersion != row[1] || method.ApexClass != entry || method.MethodName != "observe" {
		t.Fatalf("unexpected test result for saved API %s: %s", row[1], row[11])
	}
	if !(method.Outcome == "Pass" && row[4] == "pass" || method.Outcome == "Fail" && method.Message == row[4]) {
		t.Fatalf("method result %s differs from observed outcome %q", row[11], row[4])
	}
	return true
}
