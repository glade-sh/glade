package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

func TestR4G2ChildQueryNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/r4g2_child_query"
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
		t.Fatal(err)
	}
	classes := filepath.Join(root, "force-app", "main", "default", "classes")
	metadata, err := os.ReadFile(filepath.Join(classes, "QuillFixture.cls-meta.xml"))
	if err != nil {
		t.Fatal(err)
	}
	templates := make(map[string]string)
	for _, name := range []string{"Mode", "Cursor", "Direct"} {
		source, err := os.ReadFile(filepath.Join(fixture, name+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		templates[name] = string(source)
	}
	rows := readNativeTSV(t, filepath.Join(fixture, "org.tsv"))
	if len(rows) != 52 {
		t.Fatalf("expected 52 native rows, got %d", len(rows))
	}
	type observation struct {
		name, class, marker, want string
	}
	observations := make([]observation, 0, len(rows))
	var anonymousRows []map[string]string
	for _, row := range rows {
		var name, marker string
		switch row["id"] {
		case "R4G2-3":
			name, marker = "Mode", "R4G2|03|"
		case "R4G2-4":
			name, marker = "Cursor", "R4G2|04|"
		case "R4G2-4-bare":
			name, marker = "Direct", "R4G2|04-bare|"
		case "R4G2-anonymous":
			anonymousRows = append(anonymousRows, row)
			continue
		default:
			t.Fatalf("unexpected native probe %q", row["id"])
		}
		api := row["api"]
		major := strings.TrimSuffix(api, ".0")
		class := "Quill" + name + major
		writeFile(t, filepath.Join(classes, class+".cls"), strings.ReplaceAll(templates[name], "VERSION", major))
		writeFile(t, filepath.Join(classes, class+".cls-meta.xml"), strings.ReplaceAll(string(metadata), ">62.0<", ">"+api+"<"))
		observations = append(observations, observation{row["id"] + "/" + api, class, marker, row["outcome"]})
	}

	index := loadTestIndex(t, root)
	run := Run(index, Options{NoDiskCache: true, Parallelism: 1})
	byClass := make(map[string]testreport.Case)
	for _, suite := range run.Suites {
		for _, result := range suite.Cases {
			byClass[result.ClassName] = result
		}
	}
	for _, row := range observations {
		t.Run(row.name, func(t *testing.T) {
			result, ok := byClass[row.class]
			if !ok || result.Problem == nil {
				t.Fatalf("missing captured observation for %s: %+v", row.class, run.Summary())
			}
			_, got, ok := strings.Cut(result.Problem.Message, row.marker)
			if !ok || strings.TrimSpace(got) != row.want {
				t.Fatalf("native %q; Glade %q", row.want, result.Problem.Message)
			}
		})
	}
	anonymousSource, err := os.ReadFile(filepath.Join(fixture, "anonymous.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range anonymousRows {
		api := row["api"]
		t.Run("anonymous/"+api, func(t *testing.T) {
			program, err := vm.CompileAnonymousWithOptions(string(anonymousSource), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := vm.New(nil)
			org := orgFromIndex(index)
			machine.SetOrg(&org)
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(result.Debug, " / "); got != row["outcome"] {
				t.Fatalf("native %q; Glade %q", row["outcome"], got)
			}
		})
	}
}
