package dwgo

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

// The helper compiles the resource before reading input or choosing a branch.
func TestResourceReferencesBeforeExecution(t *testing.T) {
	const dir = "testdata/resource_references/"
	raw, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for i, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		f := strings.Split(line, "\t")
		if len(f) != 4 || f[2] != "deploy" || f[3] == "" {
			t.Fatal(line)
		}
		if f[3] == "ok" {
			continue
		}
		t.Run(f[0]+"/"+f[1], func(t *testing.T) {
			src, err := os.ReadFile(dir + f[0] + ".txt")
			if err != nil {
				t.Fatal(err)
			}
			got, err := Execute(t.Context(), dataweave.Request{Source: string(src), APIVersion: f[1]})
			var diag *dataweave.EngineError
			if !errors.As(err, &diag) || diag.Unsupported || diag.Phase != "compile" || diag.Message != strings.ReplaceAll(f[3], `\n`, "\n") || len(got.Data) != 0 {
				t.Fatalf("NATIVE resource_references/org.tsv:%d: got %q, %v, want %q", i+2, got.Data, err, f[3])
			}
		})
	}
}

func TestModuleReferenceScope(t *testing.T) {
	const header = "import * from dw::util::Math\noutput application/json indent=false\n"
	for _, body := range []string{
		"fun exp(x) = x\n---\nexp(2)",
		"---\ndo { fun exp(x) = x --- exp(2) }",
		"---\n((exp) -> exp(2))((n) -> n)",
		"---\nif (true) 2 else fail(\"exp(1)\")",
	} {
		got, err := Execute(t.Context(), dataweave.Request{Source: header + body, APIVersion: "63.0"})
		if err != nil || string(got.Data) != "2" {
			t.Errorf("%s: %s %v", body, got.Data, err)
		}
	}
	const module = "import * from dw::module::Mime\nfun parse(x) = if (x == null) 0 else fromString(x)"
	for _, versions := range []struct {
		main, lib string
		legacy    bool
	}{{"68.0", "61.0", true}, {"50.0", "62.0", false}} {
		got, err := Execute(t.Context(), dataweave.Request{
			Source:     "import parse from Codec\noutput application/json\n---\nparse(null)",
			APIVersion: versions.main, Modules: map[string]dataweave.Module{"Codec": {Source: module, APIVersion: versions.lib}},
		})
		if versions.legacy {
			assertInfixCompileError(t, got, err, "requires runtime version")
		} else if err != nil || string(got.Data) != "0" {
			t.Errorf("modern imported resource: got %s %v", got.Data, err)
		}
	}
}

// Salesforce reports an undeclared payload even in the valid-function
// control. Keep the existing implicit host input until its scope is known.
func TestImplicitPayloadReferenceGaps(t *testing.T) {
	const dir = "testdata/resource_references/"
	read := func(name string) []string {
		t.Helper()
		data, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Split(strings.TrimSpace(string(data)), "\n")[1:]
	}
	rows, gaps := read("implicit.tsv"), read("gaps.tsv")
	if len(rows) != 12 || len(gaps) != len(rows) {
		t.Fatalf("native=%d gaps=%d", len(rows), len(gaps))
	}
	for i, row := range rows {
		f, g := strings.Split(row, "\t"), strings.Split(gaps[i], "\t")
		if len(f) != 4 || len(g) != 4 || f[0] != g[0] || f[1] != g[1] || f[2] != g[2] || f[3] == g[3] {
			t.Fatal(row)
		}
		src, err := os.ReadFile(dir + f[0] + ".txt")
		if err != nil {
			t.Fatal(err)
		}
		got := "ok"
		if err := CheckResourceReferences(string(src), f[1]); err != nil {
			got = err.Error()
		}
		if got != g[3] {
			t.Errorf("%s %s: got %s, recorded gap %s, native %s", f[0], f[1], got, g[3], f[3])
		}
	}
}

func TestNestedProjectWildcardReferences(t *testing.T) {
	const lib = "import * from Helpers\nimport * from dw::module::Mime\nfun decode(x) = if (x == null) 0 else fromString(x)"
	req := dataweave.Request{
		Source:     "import decode from Decoder\noutput application/json\n---\ndecode(null)",
		APIVersion: "68.0",
		Modules: map[string]dataweave.Module{
			"Decoder": {Source: lib, APIVersion: "61.0"},
			"Helpers": {Source: "fun identity(x) = x", APIVersion: "68.0"},
		},
	}
	got, err := Execute(t.Context(), req)
	assertInfixCompileError(t, got, err, "requires runtime version")
	req.Modules["Helpers"] = dataweave.Module{Source: "fun fromString(x) = x", APIVersion: "68.0"}
	got, err = Execute(t.Context(), req)
	if err != nil || string(got.Data) != "0" {
		t.Errorf("project export: %s %v", got.Data, err)
	}
	req.Modules["Decoder"] = dataweave.Module{Source: lib, APIVersion: "62.0"}
	req.Modules["Helpers"] = dataweave.Module{Source: "fun identity(x) = x", APIVersion: "50.0"}
	got, err = Execute(t.Context(), req)
	if err != nil || string(got.Data) != "0" {
		t.Errorf("current language level: %s %v", got.Data, err)
	}
}

// The same name can come from a project declaration or the standard library.
func TestProjectImportOrder(t *testing.T) {
	for _, tc := range []struct{ first, second, want string }{
		{"* from Codec", "* from dw::module::Mime", "true"},
		{"* from dw::module::Mime", "* from Codec", "false"},
		{"* from Codec", "fromString from dw::module::Mime", "true"},
		{"* from dw::module::Mime", "fromString from Codec", "false"},
	} {
		got, err := Execute(t.Context(), dataweave.Request{
			APIVersion: "63.0",
			Source:     "import " + tc.first + "\nimport " + tc.second + "\noutput application/json\n---\n" + `fromString("text/plain") is String`,
			Modules:    map[string]dataweave.Module{"Codec": {Source: "fun fromString(x) = x", APIVersion: "61.0"}},
		})
		if err != nil || string(got.Data) != tc.want {
			t.Errorf("%s then %s: %s %v, want %s", tc.first, tc.second, got.Data, err, tc.want)
		}
	}
}

func TestResourceSetWildcardVisibility(t *testing.T) {
	const src = "import * from Helpers\nimport * from dw::module::Mime\noutput application/json\n---\n" + `fromString("text/plain")`
	var resources ResourceSet
	resources.Add("owner", "Main", src, "61.0")
	resources.Add("other", "Helpers", "fun fromString(x) = x", "61.0")
	for _, body := range []string{"fun fromString(x) = x", "fun unknown(", "type A = Number"} {
		resources.Add("OWNER", "Helpers", body, "62.0")
		if err := resources.Check("owner", "Main"); err != nil {
			t.Errorf("possible project export %q: %v", body, err)
		}
	}
	resources.Add("owner", "Helpers", "fun identity(x) = x", "62.0")
	if err := resources.Check("owner", "Main"); err == nil || !strings.Contains(err.Error(), "requires runtime version") {
		t.Fatalf("foreign export masked a deployment error: %v", err)
	}
}

// NATIVE wildcard_imports/selection.tsv. A project function returns a string.
// The Mime parser returns a structured value for the same argument.
func TestProjectImportSelection(t *testing.T) {
	const dir = "testdata/wildcard_imports/"
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(dir + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	rows := strings.Split(strings.TrimSpace(read("selection.tsv")), "\n")[1:]
	if len(rows) != 28 {
		t.Fatalf("observations = %d", len(rows))
	}
	for i, line := range rows {
		f := strings.Split(line, "\t")
		if len(f) != 4 || f[2] != "anonymous" {
			t.Fatal(line)
		}
		t.Run(f[0]+"/"+f[1], func(t *testing.T) {
			got, err := Execute(t.Context(), dataweave.Request{
				APIVersion: f[1], Source: read(f[0] + ".dwl"),
				Modules: map[string]dataweave.Module{"Exports": {Source: read("Exports.dwl"), APIVersion: f[1]}},
			})
			if err != nil || strconv.Quote(string(got.Data)) != f[3] {
				t.Errorf("NATIVE wildcard_imports/selection.tsv:%d: got %q %v, want %s", i+2, got.Data, err, f[3])
			}
		})
	}
}
