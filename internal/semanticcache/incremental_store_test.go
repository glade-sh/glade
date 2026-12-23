package semanticcache

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// Each call stands for one process. After a body edit the second one checks
// the edited class and what names it, and still reports what a full check does.
func TestAnalyzeIncrementalContinuesAcrossProcesses(t *testing.T) {
	defer SetPersistedGateDirForTesting(filepath.Join(t.TempDir(), "gate"))()
	root := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const classes = "force-app/main/default/classes/"
	class := func(name, body string) {
		write(classes+name+".cls", body)
		write(classes+name+".cls-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	}
	write("sfdx-project.json", `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`)
	class("Edited", "public class Edited {\n    public static Integer one() { return 1; }\n}")
	class("Caller", "public class Caller {\n    public static Integer two() { return Edited.one() + 1; }\n}")
	class("Other", "public class Other {\n    public static String text() { return 'x'; }\n}")
	run := func(slot string) sema.Result {
		t.Helper()
		p, err := project.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		s, err := schema.LoadProject(p)
		if err != nil {
			t.Fatal(err)
		}
		index, artifacts := typesys.BuildWithArtifacts(p, s)
		options := sema.AnalyzeOptions{Diagnostics: true, ExportTypes: true, SuppressPerformanceDiagnostics: true, BuildArtifacts: &artifacts}
		got, leave := AnalyzeIncremental(root, slot, index, options)
		if want := sema.AnalyzeWithOptions(index, options); !reflect.DeepEqual(got, want) {
			t.Fatalf("result differs from a full check:\n %v\n %v", got.Diagnostics, want.Diagnostics)
		}
		leave()
		return got
	}
	if first := run(""); first.HasErrors() {
		t.Fatalf("clean project: %v", first.Diagnostics)
	}
	class("Edited", "public class Edited {\n    public static Integer one() { Integer n = 'text'; return n; }\n}")
	if broken := run(""); !broken.HasErrors() || !strings.HasSuffix(broken.Diagnostics[0].File, "Edited.cls") {
		t.Fatalf("the edit's error is missing: %v", broken.Diagnostics)
	}
	class("Edited", "public class Edited {\n    public static Integer one() { return 11; }\n}")
	if fixed := run(""); fixed.HasErrors() {
		t.Fatalf("the error stayed: %v", fixed.Diagnostics)
	}
	class("Edited", "public class Edited {\n    public static Integer uno() { return 11; }\n}")
	if renamed := run(""); !renamed.HasErrors() {
		t.Fatal("a renamed method left its caller valid")
	}
	if other := run("other-slot"); !other.HasErrors() {
		t.Fatal("another slot gives another result")
	}
}
