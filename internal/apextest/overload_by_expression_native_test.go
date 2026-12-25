package apextest

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// TestOverloadByExpressionNativeConformance gives many kinds of expression to
// four sets of overloads and compares which one runs: the declared type of the
// expression decides, never the value in it.
//
// NATIVE overload by expression testdata/conformance/overload_by_expression/org.tsv istest, anonymous 50.0, 62.0, 67.0, 68.0
func TestOverloadByExpressionNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/overload_by_expression"
	type row struct{ id, route, outcome string }
	rows, refused := map[string][]row{}, map[string]bool{}
	for _, line := range strings.Split(strings.TrimSpace(readFixtureFile(t, filepath.Join(fixture, "org.tsv"))), "\n")[1:] {
		cells := strings.Split(line, "\t")
		if cells[2] == "deploy" {
			refused[cells[0]] = true // Classes that Salesforce does not save, for reasons of their own.
			continue
		}
		rows[cells[1]] = append(rows[cells[1]], row{cells[0], cells[2], strings.ReplaceAll(cells[5], `\n`, "\n")})
	}
	compared := 0
	for api, rows := range rows {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			source := filepath.Join(fixture, "force-app")
			if err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
				if err != nil || entry.IsDir() {
					return err
				}
				name, kind, _ := strings.Cut(entry.Name(), ".")
				if refused[name] || kind != "cls" && kind != "trigger" {
					return nil
				}
				relative, err := filepath.Rel(fixture, path)
				if err != nil {
					return err
				}
				element := map[string]string{"cls": "ApexClass", "trigger": "ApexTrigger"}[kind]
				writeFile(t, filepath.Join(root, relative), readFixtureFile(t, path))
				writeFile(t, filepath.Join(root, relative+"-meta.xml"), `<`+element+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></`+element+`>`)
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			index := loadTestIndex(t, root)
			answers := map[string]string{}
			for _, suite := range Run(index, Options{NoDiskCache: true}).Suites {
				for _, c := range suite.Cases {
					if c.Problem != nil {
						answers[c.ClassName+"."+c.MethodName] = c.Problem.Message
					}
				}
			}
			for _, row := range rows {
				got := answers[row.id]
				if row.route == "anonymous" {
					got = overloadAnonymousMessage(t, root, readFixtureFile(t, filepath.Join(fixture, "anonymous", row.id+".apex")), api)
				}
				local := overloadRowLines(got)
				for label, native := range overloadRowLines(row.outcome) {
					compared++
					if local[label] != native {
						t.Errorf("%s, %s: %q, native %q (%.200s)", row.id, label, local[label], native, got)
					}
				}
			}
		})
	}
	if compared < 3000 {
		t.Errorf("compared only %d expressions", compared)
	}
}

var overloadRows = regexp.MustCompile(`(?s)ROWS\n(.*)$`)

// overloadRowLines reads "all, acc.clone(): Account" and so on, one per line.
func overloadRowLines(message string) map[string]string {
	lines := map[string]string{}
	match := overloadRows.FindStringSubmatch(message)
	if match == nil {
		return lines
	}
	for _, line := range strings.Split(strings.TrimSpace(match[1]), "\n") {
		label, answer, _ := strings.Cut(line, ": ")
		lines[label] = strings.TrimSpace(answer)
	}
	return lines
}

func overloadAnonymousMessage(t *testing.T, root, source, api string) string {
	t.Helper()
	index := loadTestIndex(t, root)
	program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	org, err := OrgFromIndexWithConfiguredPermissions(index)
	if err != nil {
		t.Fatal(err)
	}
	org.APIVersion = api
	if _, err := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org, LinkProject: true}).execute(program); err != nil {
		return err.Error()
	}
	return ""
}
