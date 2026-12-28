package server

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestToolingAnonymousDeclarationsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/anonymous_declarations"
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	const expectedRows = 1 + (68-50+1)*2*3 // Header, APIs, routes, and invalid declarations.
	if err != nil || len(rows) != expectedRows {
		t.Fatalf("invalid native matrix (%d rows): %v", len(rows), err)
	}
	handler := newEmptyCompileResultsServer(t)
	for _, row := range rows[1:] {
		t.Run(row[0], func(t *testing.T) {
			if row[3] != "false" || row[4] != "false" {
				t.Fatalf("invalid rejection capture: %v", row)
			}
			kind := strings.Split(row[0], "_")[5]
			source, err := os.ReadFile(filepath.Join(dir, "26-invalid-"+kind+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			got := toolingDeclarationResponse(t, handler, row[2], row[1], source)
			want := strings.TrimPrefix(row[5], "compile error: ")
			if got["compiled"] != "false" || got["success"] != "false" ||
				got["line"]+":"+got["column"]+" "+got["compileProblem"] != want {
				t.Fatalf("Tooling response = %v, want rejection %q", got, want)
			}
		})
	}
	for _, api := range []string{"65.0", "66.0", "67.0", "68.0"} {
		for _, route := range []string{"tooling-rest", "tooling-soap"} {
			for _, kind := range []string{"class", "interface", "enum"} {
				t.Run(api+"/"+route+"/"+kind, func(t *testing.T) {
					source, err := os.ReadFile(filepath.Join(dir, "26-"+kind+".apex"))
					if err != nil {
						t.Fatal(err)
					}
					got := toolingDeclarationResponse(t, handler, route, api, source)
					if got["compiled"] != "true" || got["success"] != "true" {
						t.Fatalf("Tooling response = %v, want successful declaration execution", got)
					}
				})
			}
		}
	}
}

func TestToolingAnonymousLocalClassCallsBlockMethod(t *testing.T) {
	source, err := os.ReadFile("../apextest/testdata/conformance/anonymous_local_methods_c4/anon/lm_class_calls_method.apex")
	if err != nil {
		t.Fatal(err)
	}
	handler := newEmptyCompileResultsServer(t)
	for _, tc := range []struct{ api, route string }{
		{"62.0", "tooling-rest"},
		{"67.0", "tooling-rest"},
		{"67.0", "tooling-soap"},
	} {
		t.Run(tc.api+"/"+tc.route, func(t *testing.T) {
			got := toolingDeclarationResponse(t, handler, tc.route, tc.api, source)
			if got["compiled"] != "true" || got["success"] != "true" {
				t.Fatalf("local class call failed: %v", got)
			}
		})
	}
}

func toolingDeclarationResponse(t *testing.T, handler *Server, route, api string, source []byte) map[string]string {
	t.Helper()
	switch route {
	case "tooling-rest":
		rec := httptest.NewRecorder()
		query := url.Values{"anonymousBody": {string(source)}}
		request := httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous?"+query.Encode(), nil)
		handler.ServeHTTP(rec, request)
		var payload map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("REST status %d: %s (%v)", rec.Code, rec.Body.String(), err)
		}
		fields := map[string]string{}
		for _, name := range []string{"compiled", "success", "line", "column", "compileProblem"} {
			fields[name] = fmt.Sprint(payload[name])
		}
		return fields
	case "tooling-soap":
		rec := postNativeAnonymousSOAPAt(t, handler, "/services/Soap/s/"+api+"/local", string(source))
		return decodeSOAPResult(t, rec.Body.String(), apexSOAPNamespace)
	default:
		t.Fatalf("unexpected native route %q", route)
		return nil
	}
}

func TestToolingAnonymousDeclarationDiagnosticsNativeConformance(t *testing.T) {
	const evidence = "../apextest/testdata/conformance"
	handler := newEmptyCompileResultsServer(t)
	assertDiagnostic := func(t *testing.T, api string, source []byte, want, line, column string) {
		t.Helper()
		for _, route := range []string{"tooling-rest", "tooling-soap"} {
			t.Run(route, func(t *testing.T) {
				got := toolingDeclarationResponse(t, handler, route, api, source)
				if got["compiled"] != "false" || got["success"] != "false" || got["compileProblem"] != want ||
					got["line"] != line || (column != "" && got["column"] != column) {
					t.Fatalf("Tooling response = %v, want rejection %q at %s:%s", got, want, line, column)
				}
			})
		}
	}
	t.Run("G2-30", func(t *testing.T) {
		source, err := os.ReadFile(filepath.Join(evidence, "override_visibility_window/neighbor-g2-30/30-anonymous.apex"))
		if err != nil {
			t.Fatal(err)
		}
		assertDiagnostic(t, "67.0", source, "Cannot reduce the visibility of method: void G2Tiara.visit()", "2", "47")
	})
	t.Run("C126FINAL", func(t *testing.T) {
		var data struct {
			Rows []struct {
				ID     string
				Routes struct {
					Anonymous struct {
						Anonymous     string
						ExpectedByAPI map[string]struct {
							Diagnostics *struct {
								CompileProblem string
								Line, Column   int
							}
						}
					}
				}
			}
		}
		raw, err := os.ReadFile(filepath.Join(evidence, "inherited_final_assignment.json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &data); err != nil {
			t.Fatal(err)
		}
		for _, row := range data.Rows {
			for _, api := range []string{"67.0", "68.0"} {
				d := row.Routes.Anonymous.ExpectedByAPI[api].Diagnostics
				if d == nil {
					continue
				}
				t.Run(row.ID+"/"+api, func(t *testing.T) {
					assertDiagnostic(t, api, []byte(row.Routes.Anonymous.Anonymous), d.CompileProblem, fmt.Sprint(d.Line), fmt.Sprint(d.Column))
				})
			}
		}
	})
	// The lifecycle captures report line 1 although both declarations start
	// on line 6 of the anonymous request.
	for _, tc := range []struct {
		id, source, problem string
	}{
		{"C013", "virtual class B {} class D extends B {} D x=new D();", "classes are by default virtual"},
		{"C048", "global class Probe {global Integer x=1;} Probe p=new Probe();", "Enclosing type for global fields in apex classes must be declared as global"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			source := strings.Repeat("\n", 5) + tc.source
			assertDiagnostic(t, "67.0", []byte(source), tc.problem, "1", "")
		})
	}
	// Constructor diagnostics use the body token's position in the full request.
	for _, tc := range []struct {
		id, source, problem, column string
	}{
		{"C014", "abstract class B {public abstract String tag();} B x=new B();", "Abstract classes cannot be constructed: B", "54"},
		{"C031", "enum Mode {A,B} Mode x=new Mode();", "Type cannot be constructed: Mode", "24"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			source := strings.Repeat("\n", 5) + tc.source
			assertDiagnostic(t, "67.0", []byte(source), tc.problem, "6", tc.column)
		})
	}
	t.Run("C043", func(t *testing.T) {
		source := strings.Repeat("\n", 5) + "class Probe {public static Integer x {get;set;}}"
		assertDiagnostic(t, "67.0", []byte(source), "static can only be used on fields of a top level type", "-1", "")
	})
	t.Run("NC005", func(t *testing.T) {
		source := strings.Repeat("\n", 5) + "Object r; with sharing without sharing class A28Conflicting {}"
		assertDiagnostic(t, "67.0", []byte(source), "withSharing classes cannot be withoutSharing", "6", "")
	})
}

func TestToolingAnonymousReservedNameStaticPriority(t *testing.T) {
	const evidence = "testdata/conformance/anonymous_declarations/reserved_static/org.tsv"
	file, err := os.Open(evidence)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 3 {
		t.Fatalf("invalid native matrix (%d rows): %v", len(rows), err)
	}

	handler := newEmptyCompileResultsServer(t)
	for _, row := range rows[1:] {
		t.Run(row[0], func(t *testing.T) {
			got := toolingDeclarationResponse(t, handler, row[2], row[1], []byte(row[8]))
			want := map[string]string{
				"compiled": row[3], "success": row[4], "compileProblem": row[5],
				"line": row[6], "column": row[7],
			}
			for field, value := range want {
				if got[field] != value {
					t.Errorf("%s = %q, want %q", field, got[field], value)
				}
			}
		})
	}
}

func TestToolingAnonymousPrefixInMethod(t *testing.T) {
	handler := newEmptyCompileResultsServer(t)
	for _, route := range []string{"tooling-rest", "tooling-soap"} {
		for _, source := range []string{
			"List<Integer> unused, xs = new List<Integer>{1}; void bump() { ++xs[0]; } bump(); System.assertEquals(2, xs[0]);",
			"void bump(List<Integer> xs) { ++xs[0]; } List<Integer> vals = new List<Integer>{1}; bump(vals); System.assertEquals(2, vals[0]);",
			"class Counter { void bump(List<Integer> xs) { ++xs[0]; } } List<Integer> xs = new List<Integer>{1}; new Counter().bump(xs); System.assertEquals(2, xs[0]);",
		} {
			got := toolingDeclarationResponse(t, handler, route, "67.0", []byte(source))
			if got["compiled"] != "true" || got["success"] != "true" {
				t.Errorf("%s %s: %v", route, source, got)
			}
		}
	}
}
