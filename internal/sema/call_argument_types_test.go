package sema

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func init() {
	// Every check of a call repeats the inference in the tests of this
	// package and must find the types of the first one.
	semaRepeatCallArgTypes = true
}

// About ten checks of an instance call ask for its argument types. A call must
// not cost more than itself and one inference of its arguments.
func TestCallArgumentTypesAreInferredOncePerCall(t *testing.T) {
	semaRepeatCallArgTypes, semaRepeatNameAnswers, semaRepeatInferences = false, false, false
	defer func() { semaRepeatCallArgTypes, semaRepeatNameAnswers, semaRepeatInferences = true, true, true }()
	root := t.TempDir()
	path := filepath.Join(root, "PathProbe.cls")
	if err := os.WriteFile(path, []byte(`public class PathProbe {
	public PathProbe part() { return this; }
	public String name() { return 'n'; }
	public void take(String value) { }
}`), 0o600); err != nil {
		t.Fatal(err)
	}
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: []string{path}}, schema.Schema{})
	allocations := func(statement string) float64 {
		source := "PathProbe p = new PathProbe();\nString s;\n" + strings.Repeat(statement+"\n", 40)
		if result := AnalyzeAnonymous(index, source, "67.0"); result.HasErrors() {
			t.Fatal(result.Diagnostics)
		}
		return testing.AllocsPerRun(5, func() { AnalyzeAnonymous(index, source, "67.0") }) / 40
	}
	argument := "p.part().part().part().name()"
	plain, alone, passed := allocations("p.take(s);"), allocations("s = "+argument+";"), allocations("p.take("+argument+");")
	semaRepeatCallArgTypes = true
	repeated := allocations("p.take(" + argument + ");")
	t.Logf("per statement: call %.0f, argument in an assignment %.0f, call with the argument %.0f, inferred again %.0f", plain, alone, passed, repeated)
	// Inferring the argument again costs about as much as the argument alone.
	// The bound lies halfway: what one lookup allocates depends on the tests
	// that ran before in this process.
	limit := plain + alone*5/4
	if passed > limit {
		t.Fatalf("a call allocates %.0f times with an argument that takes %.0f alone, want at most %.0f", passed, alone, limit)
	}
	if repeated <= limit {
		t.Fatalf("inferring the argument again allocates %.0f times, within the bound of %.0f, so this test cannot notice it", repeated, limit)
	}
}

func TestSOQLCountLiteralForms(t *testing.T) {
	for text, want := range map[string]bool{
		"SELECT COUNT() FROM Account":               true,
		"[ select count ( ) from Account ]":         true,
		"\tSELECT\nCOUNT()FROM Account WHERE Id=:x": true,
		"SELECT COUNT() FROM Account LIMIT 1":       true,
		"SELECT COUNT(Id) FROM Account":             false,
		"SELECT Id FROM Account":                    false,
		"SELECTCOUNT() FROM Account":                false,
		"SELECT (COUNT()) FROM Account":             false,
		"SELECT":                                    false,
		"":                                          false,
		"COUNT() FROM Account":                      false,
	} {
		if got := semaLooksLikeSOQLCountLiteral(text); got != want {
			t.Errorf("%q: %t, want %t", text, got, want)
		}
	}
}
