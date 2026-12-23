package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

var (
	relatedRecordURL     = regexp.MustCompile(`services/data/v\d+\.0`)
	relatedRecordObserve = regexp.MustCompile(`(?s)^.*?BND\|`)
)

func relatedRecordLines(message string) []string {
	message = relatedRecordObserve.ReplaceAllString(message, "")
	message = relatedRecordURL.ReplaceAllString(message, "services/data/vN")
	message = nullOrderRecordID.ReplaceAllStringFunc(message, func(word string) string {
		if !nullOrderDigits.MatchString(word) {
			return word
		}
		return "<" + word[:3] + ">"
	})
	return strings.Split(message, "\n")
}

// TestInsertRelatedRecordsMatchNative runs the captured classes in a saved
// test and from Execute Anonymous. Each line is one insert or update.
// gaps.tsv lists the lines Glade does not model yet; it must stay exact.
//
// NATIVE insert_related_records/org.tsv
func TestInsertRelatedRecordsMatchNative(t *testing.T) {
	const dir = "testdata/conformance/insert_related_records"
	gaps := map[string]bool{}
	if listed, err := os.ReadFile(filepath.Join(dir, "gaps.tsv")); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(listed)), "\n")[1:] {
			gaps[line] = true
		}
	}
	captured, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	native := map[string]map[[3]string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(captured)), "\n")[1:] {
		row := strings.Split(line, "\t")
		if len(row) != 5 {
			t.Fatalf("%d columns in %.80q", len(row), line)
		}
		for _, api := range strings.Fields(row[0]) {
			if native[api] == nil {
				native[api] = map[[3]string]string{}
			}
			native[api][[3]string{row[1], row[2], row[3]}] = strings.ReplaceAll(row[4], `\n`, "\n")
		}
	}
	projects := newConformanceProjectCache(t)
	for api, observations := range native {
		t.Run(api, func(t *testing.T) {
			const source = "force-app/main/default/"
			files := map[string]string{"config/project-scratch-def.json": `{"edition":"Developer"}`}
			flows, err := filepath.Glob(filepath.Join(dir, "*.flow-meta.xml"))
			if err != nil || len(flows) != 3 {
				t.Fatalf("flows: %v %v", flows, err)
			}
			for _, path := range flows {
				files[source+"flows/"+filepath.Base(path)] = readSavedApexFixture(t, path)
			}
			class := func(name, body string) {
				files[source+"classes/"+name+".cls"] = body
				files[source+"classes/"+name+".cls-meta.xml"] = gapClassMeta(api)
			}
			tests := map[string]string{}
			for key := range observations {
				if files[source+"classes/"+key[1]+".cls"] == "" {
					class(key[1], readSavedApexFixture(t, filepath.Join(dir, key[1]+".cls")))
				}
				if key[0] == "istest" {
					tests[key[1]] += fmt.Sprintf("@IsTest static void b%s() { Assert.fail(%s.run(%s)); }\n", key[2], key[1], key[2])
				}
			}
			for name, methods := range tests {
				class(name+"Test", "@IsTest private class "+name+"Test {\n"+methods+"}")
			}
			index := projects.index(t, api, files)
			messages := map[[3]string]string{}
			for name := range tests {
				for _, suite := range Run(index, Options{SelectedClasses: []string{name + "Test"}, NoDiskCache: true, Parallelism: 4}).Suites {
					for _, result := range suite.Cases {
						if result.Problem != nil {
							messages[[3]string{"istest", name, strings.TrimPrefix(result.MethodName, "b")}] = result.Problem.Message
						}
					}
				}
			}
			for key, want := range observations {
				if key[0] == "anonymous" {
					body := fmt.Sprintf("throw new %s.OutException(%s.run(%s));", key[1], key[1], key[2])
					program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					org := orgFromIndex(index)
					org.APIVersion = api
					runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
					_, err = runner.execute(program, func(m *vm.VM) { m.SetToolingExecuteAnonymous(true) })
					if err != nil {
						messages[key] = err.Error()
					}
				}
				got, wanted := relatedRecordLines(messages[key]), strings.Split(want, "\n")
				for i, line := range wanted {
					label, _, _ := strings.Cut(line, "=")
					gap := strings.Join([]string{api, key[0], key[1], key[2], label}, "\t")
					if strings.HasPrefix(line, "  ") {
						gap += fmt.Sprint(i)
					}
					var have string
					if i < len(got) {
						have = got[i]
					}
					switch {
					case have == line && gaps[gap]:
						t.Errorf("GAPCLOSED\t%s", gap)
					case have != line && !gaps[gap]:
						t.Errorf("GAP\t%s\ngot  %.400s\nwant %.400s", gap, have, line)
					}
				}
				if len(got) > len(wanted) {
					t.Errorf("%v: %d extra lines, first %q", key, len(got)-len(wanted), got[len(wanted)])
				}
			}
		})
	}
}
