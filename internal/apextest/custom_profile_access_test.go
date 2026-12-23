package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// profileAccessFacts splits a captured message into named facts: the flags of
// an object or field, the flags after a grant step, or the outcome of one
// operation. The last fact of a message the org cut is dropped.
func profileAccessFacts(message string) map[string]string {
	message = strings.TrimPrefix(message, "Assertion Failed: ")
	message = strings.TrimSpace(strings.ReplaceAll(message, "\n", "\\n"))
	facts := map[string]string{}
	kind, rest, ok := strings.Cut(message, "|")
	cut := len(message) > nativeOutcomeLimit
	var parts []string
	add := func(name, value string) {
		facts[name] = strings.TrimSpace(value)
		parts = append(parts, name)
	}
	switch {
	case ok && kind == "DESC":
		for _, line := range strings.Split(rest, `\n`)[1:] {
			cells := strings.SplitN(line, " ", 3)
			if len(cells) < 3 {
				continue
			}
			add(cells[0], cells[1])
			for _, field := range strings.Split(cells[2], ",") {
				name, flags, _ := strings.Cut(field, "=")
				add(cells[0]+"."+name, flags)
			}
		}
	case ok && kind == "STD":
		_, list, _ := strings.Cut(rest, " ")
		for _, object := range strings.Split(list, ",") {
			name, flags, _ := strings.Cut(object, "=")
			add(name, flags)
		}
	case ok && kind == "GRANT":
		_, list, _ := strings.Cut(rest, " self:")
		for _, step := range strings.Split("self:"+list, ";") {
			name, flags, _ := strings.Cut(step, ":")
			add(name, flags)
		}
	case ok && kind == "ENF":
		for _, line := range strings.Split(rest, `\n`)[1:] {
			if name, outcome, found := strings.Cut(line, ":"); found && strings.HasPrefix(name, "k") {
				add(name, outcome)
			}
		}
	case ok && kind == "SAME":
		for _, step := range strings.Split(rest, ";") {
			name, flags, _ := strings.Cut(step, ":")
			add(name, flags)
		}
	case ok && kind == "RO":
		for _, line := range strings.Split(rest, `\n`)[1:] {
			name, value, _ := strings.Cut(line, " ")
			if typed, found := strings.CutPrefix(value, "typed "); found {
				name, value = name+" typed", typed
			}
			add(name, value)
		}
	case ok && kind == "VAD":
		for _, line := range strings.Split(rest, `\n`)[1:] {
			if name, outcome, found := strings.Cut(line, ":"); found && len(name) == 2 && name[0] == 'k' {
				add(name, outcome)
				continue
			}
			if name, count, found := strings.Cut(line, "="); found && !strings.Contains(name, " ") {
				add(name, count)
				continue
			}
			cells := strings.SplitN(strings.TrimPrefix(line, "OP "), " ", 3)
			if len(cells) < 2 {
				continue
			}
			if strings.HasPrefix(line, "OP ") {
				add("rows."+cells[0], cells[1])
				continue
			}
			add(cells[0], cells[1])
			if len(cells) < 3 {
				continue
			}
			for _, field := range strings.Split(cells[2], ",") {
				if name, flags, found := strings.Cut(field, "="); found {
					add(cells[0]+"."+name, flags)
				}
			}
		}
	default:
		add("message", message)
	}
	if cut && len(parts) != 0 {
		delete(facts, parts[len(parts)-1])
	}
	return facts
}

// NATIVE custom_profile_access/org.tsv: what a user of a deployed or
// standard profile may read and write with no, partial and full grants, in
// describe, query, DML and stripInaccessible. gaps.tsv lists the facts Glade
// does not model, * for a method that fails as a whole; a listed fact that starts to match fails the test. A field
// or object that only one side lists is a schema difference, not checked here.
func TestCustomProfileAccessMatchesNative(t *testing.T) {
	base := filepath.Join("testdata", "conformance", "custom_profile_access")
	type key struct{ api, class, method string }
	native := map[key]string{}
	rows, err := os.ReadFile(filepath.Join(base, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(rows)), "\n")[1:] {
		cells := strings.SplitN(line, "\t", 4)
		native[key{cells[0], cells[1], cells[2]}] = cells[3]
	}
	gaps := map[string]bool{}
	if listed, err := os.ReadFile(filepath.Join(base, "gaps.tsv")); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(listed)), "\n")[1:] {
			cells := strings.Split(line, "\t")
			for _, api := range strings.Fields(cells[3]) {
				gaps[strings.Join(append(cells[:3:3], api), "\t")] = true
			}
		}
	}
	classes, err := filepath.Glob(filepath.Join(base, "*.cls"))
	if err != nil || len(classes) == 0 {
		t.Fatalf("no classes in %s: %v", base, err)
	}
	for _, api := range conformanceAPIVersions() {
		t.Run(api, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(filepath.Join(base, "force-app"))); err != nil {
				t.Fatal(err)
			}
			for _, path := range classes {
				source, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				target := filepath.Join(root, "force-app/main/default/classes", filepath.Base(path))
				writeFile(t, target, string(source))
				writeFile(t, target+"-meta.xml", fmt.Sprintf(nullOrderMeta, api))
			}
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			compared := 0
			for _, suite := range Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 4}).Suites {
				for _, result := range suite.Cases {
					message, ok := native[key{api, result.ClassName, result.MethodName}]
					if !ok {
						t.Errorf("%s %s.%s has no native row", api, result.ClassName, result.MethodName)
						continue
					}
					got := "Pass"
					if result.Problem != nil {
						got = result.Problem.Message
						if strings.HasPrefix(message, result.Problem.Type+": ") {
							got = result.Problem.Type + ": " + got
						}
					}
					want, have := profileAccessFacts(message), profileAccessFacts(got)
					names := make([]string, 0, len(want))
					for name := range want {
						names = append(names, name)
					}
					sort.Strings(names)
					matched := 0
					for _, name := range names {
						value, ok := have[name]
						if !ok {
							continue
						}
						matched++
						gap := strings.Join([]string{result.ClassName, result.MethodName, name, api}, "\t")
						switch {
						case value == want[name] && gaps[gap]:
							t.Errorf("GAPCLOSED\t%s", gap)
						case value != want[name] && !gaps[gap]:
							t.Errorf("GAP\t%s\tgot %.200s\twant %.200s", gap, value, want[name])
						}
					}
					if whole := strings.Join([]string{result.ClassName, result.MethodName, "*", api}, "\t"); gaps[whole] {
						if matched != 0 {
							t.Errorf("GAPCLOSED\t%s", whole)
						}
						continue
					}
					if matched == 0 {
						t.Errorf("%s %s.%s shares no fact with the native row: %.300s", api, result.ClassName, result.MethodName, got)
					}
					compared += matched
				}
			}
			if compared == 0 {
				t.Error("nothing compared")
			}
		})
	}
}
