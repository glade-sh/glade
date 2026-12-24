package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	outboundStaticDir = "testdata/conformance/outbound_template_stock_view_static"
	outboundInlineDir = "testdata/conformance/outbound_template_stock_view_inline"
)

// outboundStaticClass is the captured test class of a probe of probes.tsv.
func outboundStaticClass(id, seeAllData, statements string) (name, source string) {
	name = "ObT" + strings.ToUpper(id[:1]) + id[1:] + strings.ToUpper(seeAllData[:1])
	return name, "@IsTest(SeeAllData=" + seeAllData + ") private class " + name + " {\n    @IsTest static void probe() { " +
		"String out;try{" + statements + "}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();} System.assert(false,'OB|'+out); }\n}\n"
}

// Below API 63.0 the type is unknown on every route. Glade kept its answers
// there: it rejects the source, mostly with other words, except for these
// tokens, which it lets pass, and it words the runtime error of a dynamic query
// in full.
var outboundStaticOlderAccepted = map[string]bool{
	"tokenid": true, "tokenname": true, "tokenfield": true, "listclass": true, "schemadescribe": true,
	"schemadecl": true, "token": true, "schematoken": true,
}

func outboundStaticOlder(api string) bool { return api == "50.0" || api == "62.0" }

// outboundStaticProbe is the probe of a row id such as t_order_true.
func outboundStaticProbe(id string) string {
	return strings.TrimSuffix(strings.TrimSuffix(id[strings.Index(id, "_")+1:], "_true"), "_false")
}

// outboundStaticAgrees compares an answer that is not a compile error.
func outboundStaticAgrees(api, got, want string) bool {
	return got == want || outboundStaticOlder(api) && strings.HasSuffix(want, "is not supported.") && strings.HasPrefix(got, want)
}

type outboundStaticRow struct{ id, class, outcome string }

// outboundStaticProblems loads the classes, and the other files by their path
// in the package, at api and returns the problem of every test method.
func outboundStaticProblems(t *testing.T, api string, classes, files map[string]string, selected []string) map[string]string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer"}`)
	source := filepath.Join(root, "force-app", "main", "default")
	for name, text := range classes {
		writeFile(t, filepath.Join(source, "classes", name+".cls"), text)
		writeFile(t, filepath.Join(source, "classes", name+".cls-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	}
	for path, text := range files {
		writeFile(t, filepath.Join(source, path), text)
	}
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: selected, NoDiskCache: true, Parallelism: 1})
	problems := make(map[string]string)
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			if c.Problem != nil {
				problems[suite.Name+"."+c.MethodName] = c.Problem.Message
			}
		}
	}
	return problems
}

// Every captured test class that names the stock template view replays at its
// API: declarations, constructors, tokens, inline queries of each shape, DML
// and the errors of the compiler. A class the compiler rejects is loaded
// alone.
//
// NATIVE stock template view static uses outbound_template_stock_view_static/org.tsv istest 50.0,62.0-68.0
// NATIVE stock template view static uses outbound_template_stock_view_inline/org.tsv istest 62.0,63.0,67.0,68.0
func TestOutboundTemplateStaticUsesMatchNative(t *testing.T) {
	sources := make(map[string]string)
	classOf := make(map[string]string)
	for _, probe := range readNativeTSV(t, filepath.Join(outboundStaticDir, "probes.tsv")) {
		for _, seeAllData := range []string{"true", "false"} {
			name, source := outboundStaticClass(probe["id"], seeAllData, probe["statements"])
			sources[name], classOf["t_"+probe["id"]+"_"+seeAllData] = source, name
		}
	}
	read := func(path string) string {
		text, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	for _, line := range strings.Split(strings.TrimSpace(read(filepath.Join(outboundInlineDir, "cases.tsv"))), "\n") {
		if c := strings.Split(line, "\t"); c[1] == "istest" {
			sources[c[2]] = read(filepath.Join(outboundInlineDir, "classes", c[2]+".cls"))
			classOf["inline/"+c[0]] = c[2]
		}
	}
	classOf["t_surface_true"], classOf["t_surface_false"] = "ObSurfaceTestT", "ObSurfaceTestF"
	helpers := make(map[string]string)
	for _, name := range []string{"ObSurface", "ObState", "ObSurfaceTestT", "ObSurfaceTestF"} {
		helpers[name] = read(filepath.Join(outboundStaticDir, "classes", name+".cls"))
	}
	trigger := read(filepath.Join(outboundStaticDir, "triggers", "ObAccount.trigger"))
	rows := make(map[string][]outboundStaticRow)
	add := func(dir, prefix string) {
		for _, row := range readNativeTSV(t, filepath.Join(dir, "org.tsv")) {
			if row["route"] != "istest" {
				continue
			}
			class := classOf[prefix+row["id"]]
			if row["id"] == "t_globaldescribe_true" && !outboundStaticOlder(row["api"]) {
				continue // Glade's global describe in a SeeAllData test lists the org's own objects
			}
			if class == "" {
				t.Fatalf("%s: no class for %s", dir, row["id"])
			}
			rows[row["api"]] = append(rows[row["api"]], outboundStaticRow{prefix + row["id"], class, row["outcome"]})
		}
	}
	add(outboundStaticDir, "")
	add(outboundInlineDir, "inline/")
	if len(rows) != 7 {
		t.Fatalf("captured APIs = %d, want 7", len(rows))
	}
	for api, captured := range rows {
		t.Run(api, func(t *testing.T) {
			compiled := make(map[string]string)
			var selected []string
			var rejected []outboundStaticRow
			for _, row := range captured {
				if !strings.Contains(row.outcome, "=Fail ") {
					rejected = append(rejected, row)
					continue
				}
				selected = append(selected, row.class)
				if source, ok := sources[row.class]; ok {
					compiled[row.class] = source
				}
			}
			files := map[string]string{}
			if len(selected) != 0 && outboundStaticHasSurface(captured) {
				for name, source := range helpers {
					compiled[name] = source
				}
				files["triggers/ObAccount.trigger"] = trigger
				files["triggers/ObAccount.trigger-meta.xml"] = "<ApexTrigger><apiVersion>" + api + "</apiVersion><status>Active</status></ApexTrigger>"
			}
			problems := map[string]string{}
			if len(selected) != 0 {
				problems = outboundStaticProblems(t, api, compiled, files, selected)
			}
			for _, row := range captured {
				if !strings.Contains(row.outcome, "=Fail ") {
					continue
				}
				for _, part := range strings.Split(row.outcome, "; ") {
					method, outcome, _ := strings.Cut(part, "=Fail ")
					_, want, _ := strings.Cut(outcome, "Assertion Failed: ")
					message := problems[row.class+"."+method]
					if _, got, _ := strings.Cut(message, "Assertion Failed: "); want == "" || !outboundStaticAgrees(api, got, want) {
						t.Errorf("%s %s\n got  %s\n want %s", row.id, method, message, want)
					}
				}
			}
			for _, row := range rejected {
				_, want, _ := strings.Cut(row.outcome, row.class+": ")
				want = strings.ReplaceAll(want, `\n`, "\n")
				files := map[string]string{"classes/" + row.class + ".cls": sources[row.class]}
				if sources[row.class] == "" {
					files["classes/"+row.class+".cls"] = helpers[row.class]
				}
				got := "compiles"
				if errs := newOutboundStaticFixture(t, api, files).projectErrors(); len(errs) != 0 {
					got = routeRowsDiagnosticText(errs[0])
				}
				if outboundStaticOlder(api) {
					if accepted := got == "compiles"; accepted != outboundStaticOlderAccepted[outboundStaticProbe(row.id)] {
						t.Errorf("%s\n got  %s\n want %s", row.id, got, want)
					}
				} else if got != want {
					t.Errorf("%s\n got  %s\n want %s", row.id, got, want)
				}
			}
		})
	}
}

// newOutboundStaticFixture is a Developer project of the files at api.
func newOutboundStaticFixture(t *testing.T, api string, files map[string]string) *routeRowsFixture {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	writeFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer"}`)
	for path, text := range files {
		writeFile(t, filepath.Join(root, "force-app", "main", "default", path), text)
		if strings.HasSuffix(path, ".cls") {
			writeFile(t, filepath.Join(root, "force-app", "main", "default", path+"-meta.xml"), "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
		}
	}
	return &routeRowsFixture{t: t, dir: root, api: api, root: root, index: loadTestIndex(t, root)}
}

// The anonymous rows of the same probes, and a saved class that anonymous
// code calls.
//
// NATIVE stock template view static uses outbound_template_stock_view_static/org.tsv anonymous 50.0,62.0-68.0
// NATIVE stock template view describe and rows outbound_template_stock_view_static/describe/org.tsv anonymous 63.0,68.0
// NATIVE stock template view static uses outbound_template_stock_view_inline/org.tsv anonymous,saved 62.0,63.0,67.0,68.0
func TestOutboundTemplateStaticUsesAnonymousMatchNative(t *testing.T) {
	read := func(path ...string) string {
		text, err := os.ReadFile(filepath.Join(path...))
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	probes := make(map[string]string)
	for _, probe := range readNativeTSV(t, filepath.Join(outboundStaticDir, "probes.tsv")) {
		probes["a_"+probe["id"]] = "String out;try{" + probe["statements"] + "}catch(Exception e){out=e.getTypeName()+'|'+e.getMessage();}System.assert(false,'OB|'+out);\n"
	}
	check := func(row map[string]string, source string, files map[string]string) {
		t.Run(row["id"]+"/"+row["api"], func(t *testing.T) {
			f := newOutboundStaticFixture(t, row["api"], files)
			writeFile(t, filepath.Join(f.root, "anonymous", "probe.apex"), source)
			want := strings.ReplaceAll(row["outcome"], `\n`, "\n")
			if row["route"] == "saved" && row["compiled"] == "false" {
				_, want, _ = strings.Cut(want, ": ")
				got := "compiles"
				if errs := f.projectErrors(); len(errs) != 0 {
					got = routeRowsDiagnosticText(errs[0])
				}
				if !strings.Contains(row["id"], "absent") && (got == "compiles") != outboundStaticOlderAccepted[outboundStaticProbe(row["id"])] || got != want && !outboundStaticOlder(row["api"]) {
					t.Errorf("got  %s\nwant %s", got, want)
				}
				return
			}
			compiled, got := f.anonymous("probe.apex")
			if outboundStaticOlder(row["api"]) && !strings.EqualFold(row["compiled"], "true") {
				if compiled && !outboundStaticOlderAccepted[outboundStaticProbe(row["id"])] {
					t.Errorf("got  %s\nwant %s", got, want)
				}
				return
			}
			if outboundStaticAgrees(row["api"], got, want) || !compiled && strings.Contains(row["id"], "absent") {
				got = want
			}
			if compiled != strings.EqualFold(row["compiled"], "true") || got != want {
				t.Errorf("compiled %v\ngot  %s\nwant %s", compiled, got, want)
			}
		})
	}
	for _, row := range readNativeTSV(t, filepath.Join(outboundStaticDir, "org.tsv")) {
		if row["route"] == "anonymous" {
			check(row, probes[row["id"]], nil)
		}
	}
	for _, row := range readNativeTSV(t, filepath.Join(outboundStaticDir, "describe", "org.tsv")) {
		check(row, read(outboundStaticDir, "describe", row["id"]+".apex"), nil)
	}
	files := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(read(outboundInlineDir, "cases.tsv")), "\n") {
		if c := strings.Split(line, "\t"); c[1] != "istest" {
			files[c[0]] = c[2]
		}
	}
	for _, row := range readNativeTSV(t, filepath.Join(outboundInlineDir, "org.tsv")) {
		switch row["route"] {
		case "anonymous":
			check(row, read(outboundInlineDir, "anonymous", files[row["id"]]), nil)
		case "saved":
			source := read(outboundInlineDir, "anonymous", files[row["id"]])
			name := "R2Ov" + strings.ToUpper(row["id"][2:3]) + row["id"][3:]
			check(row, source, map[string]string{"classes/" + name + ".cls": read(outboundInlineDir, "classes", name+".cls")})
		}
	}
}

// One analysis knows the view or does not: source of an older API that names
// it keeps the type unknown in the whole project, a string does not. Other org
// shapes and other forms keep the refusal of v0.4.3.
func TestOutboundTemplateViewSourceBoundaries(t *testing.T) {
	const query = "public class ReadsView { public static Integer n() { return [SELECT Id FROM OutboundEngagementTmplView].size(); } }"
	const unknown = "Invalid type: Schema.OutboundEngagementTmplView"
	for _, tc := range []struct {
		name  string
		shape string
		files map[string]string // a source that starts with "//62" is saved at 62.0
		want  string
	}{
		{"known", "", map[string]string{"classes/ReadsView.cls": query}, ""},
		{"older source names it", "", map[string]string{"classes/ReadsView.cls": query, "classes/OldView.cls": "//62\npublic class OldView { public OutboundEngagementTmplView v; }"}, unknown},
		{"older source has it in a string", "", map[string]string{"classes/ReadsView.cls": query, "classes/OldView.cls": "//62\npublic class OldView { /* OutboundEngagementTmplView */ String q = 'SELECT Id FROM OutboundEngagementTmplView'; }"}, ""},
		{"class of that name", "", map[string]string{"classes/ReadsView.cls": query, "classes/OutboundEngagementTmplView.cls": "public class OutboundEngagementTmplView { }"}, `SOQL query references unknown SObject "OutboundEngagementTmplView"`},
		{"loyalty shape", `{"edition":"Developer","features":["B2CLoyaltyManagement"]}`, map[string]string{"classes/ReadsView.cls": query}, unknown},
		{"upsert", "", map[string]string{"classes/ReadsView.cls": "public class ReadsView { public static void n() { upsert new OutboundEngagementTmplView(); } }"}, "DML operation Upsert not allowed on OutboundEngagementTmplView"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newOutboundStaticFixture(t, "68.0", tc.files)
			for path, text := range tc.files {
				if strings.HasPrefix(text, "//62") {
					writeFile(t, filepath.Join(f.root, "force-app", "main", "default", path+"-meta.xml"), "<ApexClass><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>")
				}
			}
			if tc.shape != "" {
				writeFile(t, filepath.Join(f.root, "config", "project-scratch-def.json"), tc.shape)
			}
			f.index = loadTestIndex(t, f.root)
			got := ""
			for _, d := range f.projectErrors() {
				if got == "" && strings.HasSuffix(d.File, "ReadsView.cls") {
					got = routeRowsDiagnosticText(d)
				}
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func outboundStaticHasSurface(rows []outboundStaticRow) bool {
	for _, row := range rows {
		if strings.HasPrefix(row.id, "t_surface_") && strings.Contains(row.outcome, "=Fail ") {
			return true
		}
	}
	return false
}
