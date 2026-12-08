package apextest

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/vm"
)

func TestSObjectListConcreteViewNativeConformance(t *testing.T) {
	runSavedListNativeConformance(t, "sobject-list-concrete-view-assertion")
}

func runSavedListNativeConformance(t *testing.T, family string) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", family)
	read := func(name string) [][]string {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		r := csv.NewReader(f)
		r.Comma = '\t'
		rows, err := r.ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		return rows
	}
	cases := map[string][]string{}
	for _, row := range read("cases.tsv")[1:] {
		cases[row[0]] = row
	}
	for _, row := range read("org.tsv")[1:] {
		row := row
		t.Run(row[1]+"/"+row[0], func(t *testing.T) {
			c, ok := cases[row[0]]
			if !ok {
				t.Fatal("missing case")
			}
			if row[2] == "anonymous" {
				src, err := os.ReadFile(filepath.Join(dir, c[2]))
				if err != nil {
					t.Fatal(err)
				}
				index := nativeBoundaryIndex(t, row[1], nil, nil)
				approved := sema.ApprovedAnonymousPrefixStatements(index, string(src), row[1])
				program, err := vm.CompileAnonymousWithOptions(string(src), vm.CompileOptions{APIVersion: row[1], ApprovedPrefixStatements: approved})
				if err != nil {
					t.Fatal(err)
				}
				_, err = vm.New(nil).Execute(program)
				var fault *vm.RuntimeError
				if !errors.As(err, &fault) {
					t.Fatalf("expected runtime error: %v", err)
				}
				var want struct {
					ExceptionType string `json:"exception_type"`
					Exception     string `json:"exception"`
					Compiled      bool   `json:"compiled"`
					Success       bool   `json:"success"`
				}
				if err := json.Unmarshal([]byte(row[3]), &want); err != nil || !want.Compiled || want.Success {
					t.Fatalf("invalid native row: %v", err)
				}
				if fault.Type != want.ExceptionType || fault.Message != want.Exception {
					t.Errorf("got %s: %s; want %s: %s", fault.Type, fault.Message, want.ExceptionType, want.Exception)
				}
				return
			}
			if row[2] != "istest" {
				t.Fatalf("unknown route %s", row[2])
			}
			src, err := os.ReadFile(filepath.Join(dir, c[2]))
			if err != nil {
				t.Fatal(err)
			}
			name := strings.TrimSuffix(c[2], ".cls")
			index := nativeBoundaryIndex(t, row[1], map[string]string{name: string(src)}, nil)
			if index.HasErrors() {
				t.Fatalf("index: %v", index.Diagnostics)
			}
			result := Run(index, Options{SelectedClasses: []string{name}, SelectedMethod: strings.Split(c[3], ".")[1], Parallelism: 1, NoDiskCache: true})
			if len(result.Suites) != 1 || len(result.Suites[0].Cases) != 1 || result.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing failure: %#v", result)
			}
			var want []struct {
				ExceptionType string `json:"exception_type"`
				Message       string `json:"message"`
				Method        string `json:"method"`
				Status        string `json:"status"`
			}
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil || len(want) != 1 {
				t.Fatalf("invalid native row: %v", err)
			}
			got := result.Suites[0].Cases[0].Problem
			if got.Type != want[0].ExceptionType || got.Message != want[0].Message {
				t.Errorf("got %s: %s; want %s: %s", got.Type, got.Message, want[0].ExceptionType, want[0].Message)
			}
		})
	}
}
