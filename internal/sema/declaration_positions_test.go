package sema

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/namespaceremap"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestDeclarationDiagnosticPositionParseBudget(t *testing.T) {
	const declarations = 40
	var base, overrides, nested, fields, aura strings.Builder
	base.WriteString("public virtual class Base {\n")
	overrides.WriteString("public class Probe extends Base {\n")
	nested.WriteString("class Probe {\n")
	fields.WriteString("public class Probe {\n")
	aura.WriteString("public class Probe {\n")
	for i := range declarations {
		fmt.Fprintf(&base, "    public virtual void run%02d() {}\n", i)
		fmt.Fprintf(&overrides, "    override void run%02d() {}\n", i)
		fmt.Fprintf(&nested, "    class /* comment between keyword and name */ Local%02d {}\n", i)
		fmt.Fprintf(&aura, "    @AuraEnabled public static String ping%02d(String s) { return s; }\n", i)
		fmt.Fprintf(&aura, "    @AuraEnabled public static String ping%02d(Integer i) { return ''; }\n", i)
	}
	for i := range declarations / 2 {
		fmt.Fprintf(&fields, "    private PositionAbsent__c field%02da, field%02db;\n", i, i)
	}
	base.WriteString("}\n")
	overrides.WriteString("}\n")
	nested.WriteString("}\n")
	fields.WriteString("}\n")
	aura.WriteString("}\n")

	cases := []struct {
		name, source, native, token string
		count                       int
	}{
		{"overrides", overrides.String(), "Cannot reduce the visibility of method:", "run", declarations},
		{"anonymous", nested.String(), "Inner types are not allowed to have inner types", "class", declarations},
		// Native reports the shared type token once per declaration
		// (absent_type_uses/rows.tsv DnFields).
		{"fields", fields.String(), "Invalid type: PositionAbsent__c", "PositionAbsent__c", declarations / 2},
		{"aura", aura.String(), "Overload of AuraEnabled method:", "ping", 2 * declarations},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int64
			var previous func(string)
			previous = apexast.SetSourceObserver(func(source string) {
				if source == tc.source {
					calls.Add(1)
				}
				if previous != nil {
					previous(source)
				}
			})
			defer apexast.SetSourceObserver(previous)

			files := map[string]string{"Probe.cls": tc.source}
			var result Result
			switch tc.name {
			case "overrides":
				files["Base.cls"] = base.String()
				result = analyzeDeclarationProjectWithAPIVersion(t, files, "64.0")
			case "anonymous":
				result = analyzeCapturedAnonymousDeclarations(t, "64.0", typesys.Index{}, files)
			default:
				result = analyzeDeclarationProjectWithAPIVersion(t, files, "64.0")
			}

			// The type index parses the file once. Diagnostic positioning may
			// use one additional parse, independent of the number of declarations.
			if got := calls.Load(); got < 1 || got > 2 {
				t.Errorf("whole-file parser calls = %d, want at most 2", got)
			}
			count := 0
			for _, d := range result.Diagnostics {
				if !strings.HasPrefix(d.NativeMessage, tc.native) && !strings.HasPrefix(d.Message, tc.native) {
					continue
				}
				count++
				if d.Range == nil || d.Range.Start.Offset < 0 || d.Range.End.Offset > len(tc.source) ||
					!strings.HasPrefix(tc.source[d.Range.Start.Offset:d.Range.End.Offset], tc.token) {
					t.Fatalf("diagnostic does not point to %q: %+v", tc.token, d)
				}
			}
			if count != tc.count {
				t.Fatalf("matched %d diagnostics, want %d: %v", count, tc.count, result.Diagnostics)
			}
		})
	}
}

func TestDeclarationDiagnosticPositionRequiresCapturedOccurrence(t *testing.T) {
	const source = "public class Probe { public void run() {} String value = 'Base'; }"
	root := t.TempDir()
	file := filepath.Join(root, "Probe.cls")
	writeSemaFile(t, file, source)
	first := namespaceremap.Rule{From: "Base", To: "first"}
	second := namespaceremap.Rule{From: "base", To: "second"}
	dependency := project.Project{
		Root: root, ApexFiles: []string{file}, NamespaceRemaps: []namespaceremap.Rule{first, second},
	}
	index, artifacts := typesys.BuildWithArtifacts(project.Project{
		Root: t.TempDir(),
		ManagedPackageDependencies: []project.ManagedPackageDependency{
			{Namespace: "pkg", SourceRoot: root, Status: "loaded", Project: &dependency},
		},
	}, schema.Schema{})
	if len(index.Types) != 1 || len(index.Types[0].Members) == 0 || index.Types[0].Members[0].Name != "run" {
		t.Fatal("expected the Probe.run declaration")
	}
	typ := index.Types[0]
	member := typ.Members[0]
	sources := newSemaSources(&artifacts, nil)
	start := strings.Index(source, "run")
	if got := methodDeclarationNameRange(sources, typ, member); got.Start.Offset != start || got.End.Offset != start+len("run") {
		t.Fatalf("captured method range = %+v, want token at offsets %d–%d", got, start, start+len("run"))
	}

	reordered := typ
	reordered.SourceNamespaceRemaps = []namespaceremap.Rule{second, first}
	otherRoot := typ
	otherRoot.SourceRoot = t.TempDir()
	otherVersion := typ
	otherVersion.Version = "1.2.3"
	otherDependency := typ
	otherDependency.Dependency = !typ.Dependency
	for _, tc := range []struct {
		name string
		typ  typesys.TypeSymbol
	}{
		{"source root", otherRoot},
		{"package version", otherVersion},
		{"dependency", otherDependency},
		{"remap order", reordered},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := artifacts.SourceForType(tc.typ); ok {
				t.Fatal("test requires an uncaptured source occurrence")
			}
			if got := methodDeclarationNameRange(sources, tc.typ, member); got != member.Range {
				t.Fatalf("uncaptured method range = %+v, want declaration range %+v", got, member.Range)
			}
		})
	}
}

func TestDeclarationDiagnosticPositionPreservesRemapOrder(t *testing.T) {
	const source = "public class Probe { String value = 'Base'; void run() {} }"
	first := namespaceremap.Rule{From: "Base", To: "short"}
	second := namespaceremap.Rule{From: "base", To: "longer"}
	file := filepath.Join(t.TempDir(), "Probe.cls")
	writeSemaFile(t, file, source)
	for _, mode := range []string{"disk", "captured"} {
		t.Run(mode, func(t *testing.T) {
			var capture func(string) (string, bool)
			if mode == "captured" {
				capture = func(path string) (string, bool) { return source, path == file }
			}
			sources := newSemaSourcesWithCaptured(nil, capture, nil)
			for _, tc := range []struct {
				remaps []namespaceremap.Rule
				want   string
			}{
				{[]namespaceremap.Rule{first, second}, "short"},
				{[]namespaceremap.Rule{second, first}, "longer"},
				{[]namespaceremap.Rule{first, second}, "short"},
			} {
				positions, ok := sources.declarationPositionsForType(typesys.TypeSymbol{File: file, SourceNamespaceRemaps: tc.remaps})
				want := strings.Replace(source, "'Base'", "'"+tc.want+"'", 1)
				if !ok {
					t.Fatalf("remap %q: missing declaration positions", tc.want)
				}
				if positions.source != want {
					t.Fatalf("remap %q: positions source = %q, want %q", tc.want, positions.source, want)
				}
			}
		})
	}
}
