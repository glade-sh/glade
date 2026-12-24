package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/sema"
)

const outboundQueryDir = "testdata/conformance/outbound_template_queries"

// These are saved-source rejections. None reached Database.query.
// NATIVE template_list internal/apextest/testdata/conformance/outbound_template_queries/org.tsv:2 istest 68.0
// NATIVE template_relay internal/apextest/testdata/conformance/outbound_template_queries/org.tsv:3 istest 68.0
// NATIVE template_count internal/apextest/testdata/conformance/outbound_template_queries/org.tsv:4 istest 68.0
// NATIVE template_lock internal/apextest/testdata/conformance/outbound_template_queries/org.tsv:5 istest 68.0
// NATIVE template_shared internal/apextest/testdata/conformance/outbound_template_queries/org.tsv:6 istest 68.0
// NATIVE template_filter internal/apextest/testdata/conformance/outbound_template_queries/org.tsv:7 istest 68.0
// NATIVE stock template isolated relay order outbound_template_stock_view/org.tsv:23 istest 68.0
// NATIVE stock template isolated with sharing outbound_template_stock_view/org.tsv:26 istest 68.0
func TestSavedOutboundQueryBoundaries(t *testing.T) {
	cases := readNativeTSV(t, filepath.Join(outboundQueryDir, "cases.tsv"))
	rows := readRouteRows(t, outboundQueryDir)
	if len(cases) != 6 || len(rows) != len(cases) {
		t.Fatalf("got %d cases and %d native rows", len(cases), len(rows))
	}
	var observer strings.Builder
	observer.WriteString("@IsTest private class TemplateObserver {\n")
	for _, c := range cases {
		id := c["id"]
		row := routeRowFor(t, rows, id, c["api"])
		native := row.fields
		source := c["statement"] + "\n" + c["assertion"]
		parsed := apexast.ParseSource(id+".cls", source)
		want := fmt.Sprintf("%s: Unexpected token '%s'.", id, strings.Fields(source)[0])
		if len(parsed.Declarations) != 0 || native["compiled"] != "false" || native["success"] != "false" ||
			native["outcome"] != want || native["route"] != "istest" || native["class_api"] != "68.0" {
			t.Fatalf("%s: expected a rejected statement fragment, got %v", row.cite(id, outboundQueryDir), native)
		}

		// Local controls make the same call inside a valid isolated test
		// method. The Id reads see no stock rows through either sharing
		// helper. The relay runs at 67.0 under a 68.0 caller, and mixed-API
		// relays, the aggregate and FOR UPDATE have no native row: they keep
		// the unsupported-object result.
		fmt.Fprintf(&observer, "@IsTest static void %s() {\n", id)
		switch id {
		case "template_list":
			observer.WriteString(c["statement"] + "\nSystem.assertEquals('rows 0', outcome);\n")
		case "template_shared", "template_filter":
			observer.WriteString(c["statement"] + "\nSystem.assertEquals(0, seen);\n")
		default:
			observer.WriteString("try {\n" + c["statement"] + "\nSystem.assert(false, 'query succeeded');\n" +
				"} catch (QueryException e) { System.assert(e.getMessage().contains('not supported'), e.getMessage()); }\n")
		}
		observer.WriteString("}\n")
	}
	observer.WriteString("}")
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
	classes := filepath.Join(root, "force-app/main/default/classes")
	if err := os.CopyFS(classes, os.DirFS(filepath.Join(outboundQueryDir, "classes"))); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(classes, "TemplateObserver.cls"), observer.String())
	writeFile(t, filepath.Join(classes, "TemplateObserver.cls-meta.xml"), "<ApexClass><apiVersion>68.0</apiVersion></ApexClass>")
	fixture := routeRowsFixture{t: t, root: root, index: loadTestIndex(t, root), api: "68.0"}
	if errs := fixture.projectErrors(); len(errs) != 0 {
		t.Fatal(errs)
	}
	results := fixture.istest("TemplateObserver")
	for _, c := range cases {
		t.Run(c["id"], func(t *testing.T) {
			if got := results[c["id"]]; got != "Pass" {
				t.Fatalf("expected unsupported object, got %q", got)
			}
		})
	}
}

// NATIVE outbound internal/apextest/testdata/conformance/historical_lookup_debug/outbound-template-parent/org.tsv:3-4,6-7 istest 67.0,68.0
func TestSavedOutboundOrderedIteration(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"app","default":true},{"path":"support"}]}`)
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), plainLookupOrg)
	writeFile(t, filepath.Join(root, "config/other.json"), "{}")
	writeClass := func(pkg, name, source string) {
		path := filepath.Join(root, pkg, "main/default/classes", name+".cls")
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>68.0</apiVersion><status>Active</status></ApexClass>")
	}
	writeClass("app", "LookupObserver", `
@IsTest private class LookupObserver {
    @IsTest static void read() {
        System.assertEquals(0, ParentReader.read('OutboundEngagementTmplView'));
    }
}`)
	writeClass("support", "ParentReader", `
@IsTest public without sharing class ParentReader {
    public static Integer read(String name) {
        String statement = 'select ID from ' + name + ' order by id asc limit 1';
        Integer seen = 0;
        for (SObject row : /* ordered parent */ Database.query(statement)) seen++;
        return seen;
    }
}`)
	index := loadTestIndex(t, root)
	fixture := routeRowsFixture{t: t, root: root, index: index, api: "68.0"}
	if got := fixture.istest("LookupObserver")["read"]; got != "Pass" {
		t.Errorf("ordered iteration: %q", got)
	}
	// NATIVE stock template anonymous outbound_template_stock_view/org.tsv:29 anonymous 68.0
	const query = "SELECT Id FROM OutboundEngagementTmplView ORDER BY Id LIMIT 1"
	if got := runAnonymousRouteProbe(t, index, "68.0", `
Integer seen = 0;
try { for (SObject row : Database.query('`+query+`')) { seen++; } }
catch (QueryException e) { System.debug(e.getTypeName()); }
System.debug('seen ' + seen);`); !strings.Contains(got, "seen 15") {
		t.Fatalf("anonymous iteration: %q", got)
	}
	// NATIVE stock template view static uses outbound_template_stock_view_static/org.tsv a_loop anonymous 62.0,68.0
	inline := "Integer seen = 0; for (OutboundEngagementTmplView row : [" + query + "]) { seen++; } System.debug('seen ' + seen);"
	if analysis := sema.AnalyzeAnonymous(index, inline, "62.0"); !analysis.HasErrors() {
		t.Fatal("typed inline query compiled at 62.0")
	}
	if got := runAnonymousRouteProbe(t, index, "68.0", inline); !strings.Contains(got, "seen 15") {
		t.Fatalf("anonymous typed iteration: %q", got)
	}
}

// An isolated test reads no stock rows through a without-sharing helper,
// whatever its LIMIT, OFFSET, ORDER BY or access level. The aggregate and
// unknown-object reads have no native row and stay unsupported, as does every
// read at 62.0.
//
// NATIVE stock template isolated axes outbound_template_stock_view/org.tsv:21 istest 62.0
// NATIVE stock template isolated axes outbound_template_stock_view/org.tsv:23 istest 68.0
// NATIVE stock template offset and descending order outbound_template_stock_view/org.tsv:14 istest 68.0
func TestSavedOutboundIterationScope(t *testing.T) {
	const reader = `
@IsTest public without sharing class TemplateReader {
    public static void unsupported(String statement) {
        try {
            for (SObject row : Database.query(statement)) {}
            System.assert(false, statement);
        } catch (QueryException e) {
            System.assert(e.getMessage().contains('not supported'), e.getMessage());
        }
    }
    static List<SObject> rows(String statement) {
        return Database.query(statement);
    }
    public static void empty(String statement) {
        Integer seen = 0;
        for (SObject row : Database.query(statement)) { seen++; }
        System.assertEquals(0, seen, statement);
    }
    public static void otherUses(String statement) {
        Integer seen = 0;
        for (SObject row : rows(statement)) { seen++; }
        for (SObject row : Database.query(statement, AccessLevel.SYSTEM_MODE)) { seen++; }
        System.assertEquals(0, seen, 'returned list and explicit access');
    }
}`
	for _, api := range []string{"62.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			body := `TemplateReader.unsupported(q);`
			if api == "68.0" {
				body = `
                TemplateReader.unsupported('SELECT COUNT(Id) tally FROM OutboundEngagementTmplView');
                TemplateReader.empty(base + ' LIMIT 1');
                TemplateReader.empty(base + ' ORDER BY Id DESC LIMIT 1');
                TemplateReader.empty(base + ' ORDER BY Id LIMIT 2');
                TemplateReader.empty(q + ' OFFSET 1');
                TemplateReader.unsupported('SELECT Id FROM OtherOutboundEngagementTmplView ORDER BY Id LIMIT 1');
                TemplateReader.otherUses(q);`
			}
			observer := `@IsTest private class ReaderControl {
                @IsTest static void probe() {
                    String base = 'SELECT Id FROM OutboundEngagementTmplView';
                    String q = base + ' ORDER BY Id LIMIT 1';
                    ` + body + `
                }
            }`
			_, problem := runTier2SavedProbe(t, api, map[string]string{"TemplateReader": reader, "ReaderControl": observer}, "ReaderControl", "probe")
			if problem != nil {
				t.Fatalf("%+v", problem)
			}
		})
	}
}
