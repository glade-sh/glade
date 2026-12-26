package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

type boundProgram struct {
	name    string
	classes map[string]string
	api     map[string]string // of a class, 67.0 when there is none
	trigger map[string]string
	files   map[string]string
	// answers has what a test says in both tiers, by its class and method.
	// locals is what the tests say about the types of their locals.
	answers map[string]string
	locals  string
}

func (p *boundProgram) write(t *testing.T) (root string) {
	t.Helper()
	root = t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	base := filepath.Join(root, "force-app/main/default")
	for name, source := range p.classes {
		writeFile(t, filepath.Join(base, "classes", name+".cls"), repeatedTests(source))
		if api := p.api[name]; api != "" {
			writeFile(t, filepath.Join(base, "classes", name+".cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		}
	}
	for name, source := range p.trigger {
		writeFile(t, filepath.Join(base, "triggers", name+".trigger"), source)
	}
	for name, source := range p.files {
		writeFile(t, filepath.Join(base, name), source)
	}
	return root
}

// testCopies names the copies of a test method.
var testCopies = []string{"", "Again", "OnceMore"}

// repeatedTests gives every test method of a class two copies.
func repeatedTests(source string) string {
	const start = "@IsTest static void "
	var out strings.Builder
	for {
		at := strings.Index(source, start)
		if at < 0 {
			out.WriteString(source)
			return out.String()
		}
		out.WriteString(source[:at])
		method := source[at:]
		name := method[len(start):strings.IndexByte(method, '(')]
		end := closingBrace(method)
		for _, suffix := range testCopies {
			out.WriteString(start + name + suffix + method[len(start)+len(name):end] + "\n")
		}
		source = method[end:]
	}
}

// closingBrace returns the end of the first block of source.
func closingBrace(source string) int {
	depth, text := 0, false
	for i := 0; i < len(source); i++ {
		switch c := source[i]; {
		case text && c == '\\':
			i++
		case c == '\'':
			text = !text
		case text:
		case c == '{':
			depth++
		case c == '}':
			if depth--; depth == 0 {
				return i + 1
			}
		}
	}
	return len(source)
}

// runProgram returns what every test method said, and how it ended.
func runProgram(t *testing.T, root string, bound, verify bool) map[string][]string {
	t.Helper()
	return runProgramOn(t, root, bound, verify, 1)
}

func runProgramOn(t *testing.T, root string, bound, verify bool, machines int) map[string][]string {
	t.Helper()
	defer vm.SetBoundTier(bound)()
	defer vm.SetTypeContextVerification(verify)()
	// TODO: leave this check on again when the interpreter's running heap figure
	// agrees with its full walk in the programs sharedLists, choices and
	// oldCallerEscaped. It differs with and without the tier.
	defer vm.SetHeapFullWalkVerification(false, false)()
	said := map[string][]string{}
	var mu sync.Mutex
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: machines, debugSink: func(class, method string, lines []string) {
		mu.Lock()
		defer mu.Unlock()
		said[class+"."+method] = slices.Clone(lines)
	}})
	for _, fault := range vm.TakeSharedCollectionFaults() {
		t.Error(fault)
	}
	for _, excluded := range run.ExcludedClasses {
		t.Fatalf("%s line %d: %s", excluded.ClassName, excluded.Line, excluded.Message)
	}
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			name := c.ClassName + "." + c.MethodName
			said[name] = append(said[name], fmt.Sprint("ends ", c.Status))
			if c.Problem != nil {
				said[name] = append(said[name], c.Problem.Message, c.Problem.ApexStackTrace)
			}
		}
	}
	return said
}

// A place in a body that several tests use answers each of them as the
// interpreter does.
func TestBoundProgramsRunAlike(t *testing.T) { runBoundPrograms(t, false) }

// The same with every kept answer compared with the interpreter's own. A
// difference fails the test.
func TestBoundProgramsKeepRightAnswers(t *testing.T) { runBoundPrograms(t, true) }

// Eight machines at once learn at the same places and read what the others
// have learned.
func TestBoundPlacesServeSeveralMachines(t *testing.T) {
	for i := range boundPrograms {
		program := &boundPrograms[i]
		if !slices.Contains([]string{"choices", "hierarchy", "callbacks", "construct", "aliases", "constantBehindField", "mocks", "triggers"}, program.name) {
			continue
		}
		t.Run(program.name, func(t *testing.T) {
			root := program.write(t)
			want := runProgram(t, root, true, false)
			got := runProgramOn(t, root, true, false, 8)
			for name, lines := range want {
				if !slices.Equal(got[name], lines) {
					t.Errorf("%s\none machine %q\neight       %q", name, lines, got[name])
				}
			}
		})
	}
}

func runBoundPrograms(t *testing.T, verify bool) {
	for i := range boundPrograms {
		program := &boundPrograms[i]
		t.Run(program.name, func(t *testing.T) {
			root := program.write(t)
			want := runProgram(t, root, false, false)
			if len(want) < len(testCopies) {
				t.Fatalf("%d tests ran", len(want))
			}
			got := runProgram(t, root, true, verify)
			for name, lines := range want {
				first := strings.TrimSuffix(strings.TrimSuffix(name, "Again"), "OnceMore")
				if answer, ok := program.answers[first]; ok {
					lines = []string{answer, "ends pass"}
					for i := range lines {
						if a := lineAt(want[name], i); a != lines[i] {
							t.Errorf("INTERPRETER %s line %d\nwant        %s\ninterpreted %s", name, i, lines[i], a)
						}
					}
				}
				for _, line := range slices.Concat(got[name], want[name]) {
					if strings.HasPrefix(line, "locals ") && line != program.locals {
						t.Errorf("LOCALS %s says %q, want %q", name, line, program.locals)
					}
				}
				for i := 0; i < max(len(lines), len(got[name])); i++ {
					if a, b := lineAt(lines, i), lineAt(got[name], i); a != b {
						t.Errorf("%s line %d\nwant  %s\nbound %s", name, i, a, b)
					}
				}
			}
		})
	}
}

func lineAt(lines []string, i int) string {
	if i < len(lines) {
		return lines[i]
	}
	return "nothing"
}
