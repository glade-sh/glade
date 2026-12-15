package gladecli

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
)

type savedCompileCase struct {
	TestDependency               bool
	Route, Source, DependencyAPI string
	Classes, PriorClasses        map[string]string
}

func TestSavedCompilationNative(t *testing.T) {
	checkSavedCompilationRows(t, "internal/apextest/testdata/conformance/g2p_saved_compilation", 260)
}

func TestSavedEnumMapPutControlsNative(t *testing.T) {
	checkSavedCompilationRows(t, "internal/apextest/testdata/conformance/g2p_enum_map_put", 76)
}

func checkSavedCompilationRows(t *testing.T, dir string, count int) {
	t.Helper()
	fixture := filepath.Join("../..", dir)
	raw, err := os.ReadFile(filepath.Join(fixture, "cases.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string]savedCompileCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != count+1 {
		t.Fatalf("native row count %d, error %v", len(rows)-1, err)
	}
	seen := make(map[[2]string]bool)
	for i, row := range rows[1:] {
		key := [2]string{row[0], row[1]}
		if seen[key] {
			t.Fatalf("duplicate native row %v", key)
		}
		seen[key] = true
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			tc, ok := cases[row[0]]
			if !ok || tc.Route != row[2] {
				t.Fatalf("missing source for %v", row)
			}
			t.Logf("NATIVE %s %s/org.tsv:%d %s %s", row[0], dir, i+2, row[2], row[1])
			got := replaySavedCompilation(t, tc, row[1], row[3])
			if got != row[3] {
				t.Errorf("Glade %q, native %q", got, row[3])
			}
			if row[0] == "12-comma-named" {
				t.Run("TestCompileGate", func(t *testing.T) {
					tc.TestDependency = true
					if got := replaySavedCompilation(t, tc, row[1], row[3]); got != row[3] {
						t.Errorf("Glade %q, native %q", got, row[3])
					}
				})
			}
		})
	}
}

var savedExecCode = regexp.MustCompile("^GLADE[A-Z_0-9]+: ")
var savedExecLocation = regexp.MustCompile("^line ([0-9]+), column ([0-9]+): ")

func replaySavedCompilation(t *testing.T, tc savedCompileCase, api, want string) string {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	save := func(name, source, version string) {
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeTestFile(t, path, source)
		writeTestFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+version+"</apiVersion></ApexClass>")
	}
	for name, source := range tc.Classes {
		save(name, source, tc.DependencyAPI)
	}
	if tc.Route == "anonymous" {
		org := storage.NewOrgState()
		var svc *server.Server
		if len(tc.PriorClasses) != 0 {
			for name, source := range tc.PriorClasses {
				save(name, source, tc.DependencyAPI)
			}
			prior, before, err := loadProjectIndex(root)
			if err != nil {
				t.Fatal(err)
			}
			metadata, err := server.NewSourceMetadataFromProject(prior)
			if err != nil {
				t.Fatal(err)
			}
			svc = server.NewWithSource(&org, metadata)
			defer svc.Close()
			svc.SetProjectIndex(before)
			for name := range tc.PriorClasses {
				save(name, tc.Classes[name], tc.DependencyAPI)
			}
		}
		project, index, err := loadProjectIndex(root)
		if err != nil {
			t.Fatal(err)
		}
		if svc == nil {
			svc = server.New(&org)
			defer svc.Close()
			svc.SetProjectIndex(index)
		} else {
			metadata, err := server.NewSourceMetadataFromProject(project)
			if err != nil {
				t.Fatal(err)
			}
			svc.ReloadProjectState(metadata, index, nil, nil)
		}
		tooling := savedToolingOutcome(t, svc, tc.Source, api)
		if tooling != want {
			t.Errorf("Tooling Glade %q, native %q", tooling, want)
		}
		if len(tc.PriorClasses) != 0 {
			// A fresh CLI invocation sees the rejected operation without the
			// earlier save. Check its local compiler diagnostic as well.
			err := runExec(context.Background(), []string{"--project", root, tc.Source}, io.Discard)
			_, nativeProblem, ok := strings.Cut(want, " : ")
			if !ok || err == nil || !strings.Contains(err.Error(), nativeProblem) ||
				strings.Contains(err.Error(), "Dependent class is invalid") {
				t.Fatalf("stateless exec returned %v, want ordinary diagnostic %q", err, nativeProblem)
			}
			return tooling
		}
		err = runExec(context.Background(), []string{"--project", root, tc.Source}, io.Discard)
		if err == nil {
			return "success"
		}
		// CLI prefixes (local diagnostic code and location format) are outside the native payload.
		msg := strings.Join(strings.Fields(err.Error()), " ")
		msg = savedExecCode.ReplaceAllString(msg, "")
		return "compile " + savedExecLocation.ReplaceAllString(msg, "${1}:${2} ")
	}
	save("SourceProbe", tc.Source, api)
	_, idx, err := loadProjectIndex(root)
	if err != nil {
		t.Fatal(err)
	}
	if tc.TestDependency {
		run := apextest.Run(idx, apextest.Options{NoDiskCache: true})
		for _, x := range run.ExcludedClasses {
			if x.ClassName != "SourceProbe" {
				continue
			}
			if len(x.Problems) == 0 {
				return fmt.Sprintf("compile %d:%d %s", x.Line, x.Column, strings.Join(strings.Fields(x.Message), " "))
			}
			var reports []string
			for _, problem := range x.Problems {
				reports = append(reports, fmt.Sprintf("compile %d:%d %s", problem.Line, problem.Column, strings.Join(strings.Fields(problem.Message), " ")))
			}
			return strings.Join(reports, " | ")
		}
		t.Fatalf("test compilation did not exclude SourceProbe: %v", run.ExcludedClasses)
	}
	analysis := sema.Analyze(idx)
	var reports []string
	for _, d := range checkDiagnostics(analysis.Diagnostics) {
		if d.Severity != diagnostic.Error {
			continue
		}
		if filepath.Base(d.File) != "SourceProbe.cls" || d.Range == nil {
			t.Fatalf("unexpected diagnostic %+v", d)
		}
		at := d.Range.Start
		if d.NativePosition != nil {
			at = *d.NativePosition
		}
		reports = append(reports, fmt.Sprintf("compile %d:%d %s", at.Line, at.Column, d.Message))
	}
	if len(reports) > 0 {
		return strings.Join(reports, " | ")
	}
	return "success"
}

func savedToolingOutcome(t *testing.T, svc *server.Server, source, api string) string {
	t.Helper()
	path := "/services/data/v" + api + "/tooling/executeAnonymous?" + url.Values{"anonymousBody": {source}}.Encode()
	result := httptest.NewRecorder()
	svc.ServeHTTP(result, httptest.NewRequest(http.MethodGet, path, nil))
	if result.Code != http.StatusOK {
		t.Fatalf("Tooling HTTP %d: %s", result.Code, result.Body)
	}
	var observation struct {
		Compiled, Success *bool
		CompileProblem    string
		Line, Column      int
	}
	if err := json.Unmarshal(result.Body.Bytes(), &observation); err != nil {
		t.Fatal(err)
	}
	if observation.Compiled == nil || observation.Success == nil || *observation.Compiled != *observation.Success {
		t.Fatalf("unexpected execution response: %s", result.Body)
	}
	if *observation.Compiled {
		return "success"
	}
	return fmt.Sprintf("compile %d:%d %s", observation.Line, observation.Column, strings.Join(strings.Fields(observation.CompileProblem), " "))
}
