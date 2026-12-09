package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"testing"
)

type anonymousErrorAnswer struct {
	Compiled         bool
	Success          bool
	CompileProblem   *string
	ExceptionMessage *string
	ErrorCode        *string
	Line, Column     int
}

func TestToolingAnonymousErrorRows(t *testing.T) {
	const evidence = "../apextest/testdata/conformance/"
	handler := newEmptyCompileResultsServer(t)
	replay := func(t *testing.T, api, source string, want anonymousErrorAnswer) {
		t.Helper()
		query := url.Values{"anonymousBody": {source}}
		req := httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous?"+query.Encode(), nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("HTTP status = %d, want %d", rec.Code, http.StatusOK)
		}
		var got anonymousErrorAnswer
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("Glade %s, want %s", anonymousErrorJSON(got), anonymousErrorJSON(want))
		}
	}
	t.Run("final-local", func(t *testing.T) {
		var fixture struct {
			Rows []struct {
				ID, Anonymous string
				Answers       map[string]anonymousErrorAnswer
			}
		}
		readAnonymousErrorRows(t, evidence+"final_local_scope.json", &fixture)
		count := 0
		for _, row := range fixture.Rows {
			for api, want := range row.Answers {
				if want.ExceptionMessage != nil {
					count++
					t.Run(api+"/"+row.ID, func(t *testing.T) {
						replay(t, api, row.Anonymous, want)
					})
				}
			}
		}
		if count != 12 {
			t.Fatalf("loaded %d final-local failures, want 12", count)
		}
	})
	for _, matrix := range []struct {
		name, file string
		ids        map[string]bool
		count      int
	}{
		{"missing-method", "native_transport_control.json", map[string]bool{"C126CONTROL_002": true}, 3},
		{"iterator", "iterator_argument_boundary.json", nil, 30},
		{"direct-list-cast", "list_sobject_cast/direct-typed-casts.json", nil, 27},
		{"abstract-redeclaration", "abstract_redeclaration.json", nil, 9},
		{"typed-null", "typed_null_transport_boundaries.json", map[string]bool{
			"C156TN_087": true, "C156TN_088": true, "C156TN_089": true,
		}, 9},
	} {
		t.Run(matrix.name, func(t *testing.T) {
			var fixture struct {
				Rows []struct {
					ID     string
					Routes struct {
						Anonymous struct {
							Anonymous     string
							ExpectedByAPI map[string]struct {
								Diagnostics *anonymousErrorAnswer
								Native      *struct {
									anonymousErrorAnswer
									Diagnostics *anonymousErrorAnswer
								}
							}
						}
					}
				}
			}
			readAnonymousErrorRows(t, evidence+matrix.file, &fixture)
			count := 0
			for _, row := range fixture.Rows {
				if matrix.ids != nil && !matrix.ids[row.ID] {
					continue
				}
				route := row.Routes.Anonymous
				for api, cell := range route.ExpectedByAPI {
					want := cell.Diagnostics
					if want == nil && cell.Native != nil {
						want = cell.Native.Diagnostics
						if want == nil {
							want = &cell.Native.anonymousErrorAnswer
						}
					}
					if want == nil || want.CompileProblem == nil && want.ExceptionMessage == nil {
						continue
					}
					count++
					t.Run(api+"/"+row.ID, func(t *testing.T) {
						replay(t, api, route.Anonymous, *want)
					})
				}
			}
			if count != matrix.count {
				t.Fatalf("loaded %d native errors, want %d", count, matrix.count)
			}
		})
	}
}

func TestToolingAnonymousSetCreatedDateDenial(t *testing.T) {
	source, err := os.ReadFile("../apextest/testdata/conformance/re_timestamps/eligibility/existing_user.apex")
	if err != nil {
		t.Fatal(err)
	}
	handler := newEmptyCompileResultsServer(t)
	query := url.Values{"anonymousBody": {string(source)}}
	const want = "System.NoAccessException: Use Test.setCreatedDate() within tests."
	for major := 60; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		t.Run(api, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/services/data/v"+api+"/tooling/executeAnonymous?"+query.Encode(), nil)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("HTTP status = %d, want %d", rec.Code, http.StatusOK)
			}
			var got anonymousErrorAnswer
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if !got.Compiled || got.Success || got.CompileProblem != nil || got.ExceptionMessage == nil || *got.ExceptionMessage != want {
				t.Fatalf("Glade %s, want a runtime failure with exceptionMessage %q", anonymousErrorJSON(got), want)
			}
		})
	}
}

func readAnonymousErrorRows(t *testing.T, path string, fixture any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, fixture); err != nil {
		t.Fatal(err)
	}
}

func anonymousErrorJSON(answer anonymousErrorAnswer) string {
	data, _ := json.Marshal(answer)
	return string(data)
}
