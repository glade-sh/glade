package sema

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestBareSObjectCallArgumentNative(t *testing.T) {
	const family = "g2p_dependent_sobject_argument"
	const path = "internal/apextest/testdata/conformance/" + family
	dir := filepath.Join("..", "..", path)
	read := func(name string, fields int) [][]string {
		t.Helper()
		raw := compileRuleFixture(t, filepath.Join(family, name))
		var rows [][]string
		for i, line := range strings.Split(strings.TrimSuffix(raw, "\n"), "\n") {
			cells := strings.Split(line, "\t")
			if len(cells) != fields {
				t.Fatalf("%s:%d: expected %d fields", name, i+1, fields)
			}
			rows = append(rows, cells)
		}
		return rows[1:]
	}
	type fixture struct {
		name, source, route string
		helpers             map[string]string
	}
	fixtures := map[string]fixture{}
	for _, row := range read("cases.tsv", 9) {
		if row[2] != "named-class" && row[2] != "named-trigger" {
			continue
		}
		c := fixture{name: row[5], route: row[2]}
		if err := json.Unmarshal([]byte(row[7]), &c.source); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(row[8]), &c.helpers); err != nil {
			t.Fatal(err)
		}
		fixtures[row[1]] = c
	}
	oracle := read("org.tsv", 6)
	objects, err := filepath.Glob(filepath.Join(dir, "objects", "*", "*.object-meta.xml"))
	if err != nil || len(objects) != 3 {
		t.Fatalf("fixture objects %v: %v", objects, err)
	}
	for major := 50; major <= 68; major++ {
		api := fmt.Sprintf("%d.0", major)
		managed := major == 62 || major == 67 || major == 68
		want := 40
		sch, err := schema.LoadProject(project.Project{Root: dir, SourceAPIVersion: api, ObjectFiles: objects})
		if err != nil {
			t.Fatal(err)
		}
		if managed {
			want += 2 // ManagedBare and ManagedToken.
			sch.Objects = append(sch.Objects, schema.Object{Name: "g2pkg__OppPayment__c"})
		}
		cases := map[string]bool{}
		for i, row := range oracle {
			if row[1] != api || (row[2] != "named-class" && row[2] != "named-trigger") {
				continue
			}
			key := row[3]
			c, ok := fixtures[key]
			if !ok || cases[key] || c.route != row[2] {
				t.Fatalf("duplicate or unmapped fixture %q", key)
			}
			cases[key] = true
			t.Run(api+"/"+key, func(t *testing.T) {
				p := project.Project{Root: t.TempDir(), SourceAPIVersion: api, ObjectFiles: objects}
				write := func(name, ext, kind, src string) {
					path := filepath.Join(p.Root, name+ext)
					writeSemaFile(t, path, src)
					writeSemaFile(t, path+"-meta.xml", fmt.Sprintf("<%s><apiVersion>%s</apiVersion><status>Active</status></%s>", kind, api, kind))
					p.ApexFiles = append(p.ApexFiles, path)
				}
				if c.route == "named-trigger" {
					write(c.name, ".trigger", "ApexTrigger", c.source)
				} else {
					write(c.name, ".cls", "ApexClass", c.source)
				}
				for name, src := range c.helpers {
					write(name, ".cls", "ApexClass", src)
				}
				index := typesys.Build(p, sch)
				if index.HasErrors() {
					t.Fatal(index.Diagnostics)
				}
				observed := [][]any{}
				for _, d := range Analyze(index).Diagnostics {
					if d.Severity != diagnostic.Error {
						continue
					}
					if d.Range == nil {
						t.Fatalf("diagnostic missing location: %+v", d)
					}
					pos := d.Range.Start
					if d.NativePosition != nil {
						pos = *d.NativePosition
					}
					if d.NativeLine != nil {
						pos.Line = *d.NativeLine
					}
					if d.File != p.ApexFiles[0] {
						t.Fatalf("helper diagnostic: %+v", d)
					}
					observed = append(observed, []any{pos.Line, pos.Column, semaNativeDiagnosticText(d)})
				}
				citation := fmt.Sprintf("NATIVE %s %s/org.tsv:%d %s %s", key, path, i+2, row[2], api)
				raw, err := json.Marshal(observed)
				if err != nil {
					t.Fatal(err)
				}
				if strconv.FormatBool(len(observed) == 0) != row[4] || string(raw) != row[5] {
					t.Errorf("%s: expected compiled=%s diagnostics=%s, got %s", citation, row[4], row[5], raw)
				}
			})
		}
		if len(cases) != want {
			t.Fatalf("API %s has %d named rows, want %d", api, len(cases), want)
		}
		if cases["ManagedBare"] != managed || cases["ManagedToken"] != managed {
			t.Fatal("unexpected managed-object coverage at API", api)
		}
	}
}

func TestBareSObjectCallArgumentCommentedBindings(t *testing.T) {
	const source = `public class Probe {
		void sample(List<String> values, SObject row) {
			{ String /* comment */ Contact = 'local'; System.debug(Contact); }
			{ String Contact /* comment */ = 'local'; System.debug(Contact); }
			for (String /* comment */ Contact : values) { System.debug(Contact); }
			for (String Contact /* comment */ : values) { System.debug(Contact); }
			for (String Contact : values) if (false) System.debug(1); else System.debug(Contact);
			{ List<String>Contact = values; System.debug(Contact); }
			{ String[]Contact = values; System.debug(Contact); }
			try {} catch (final Exception Contact) { System.debug(Contact); }
			switch on row { when Account Contact { System.debug(Contact); } when else { System.debug(Contact); } }
		}
	}`
	result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{"Probe.cls": source}, "67.0")
	var errors []diagnostic.Diagnostic
	for _, d := range result.Diagnostics {
		if d.Severity == diagnostic.Error {
			errors = append(errors, d)
		}
	}
	if len(errors) != 1 || errors[0].NativeMessage != "Variable does not exist: Contact" || errors[0].Range == nil || errors[0].Range.Start.Offset != strings.LastIndex(source, "Contact") {
		t.Fatal(result.Diagnostics)
	}
}
