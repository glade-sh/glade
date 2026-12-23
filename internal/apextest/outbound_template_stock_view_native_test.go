package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// outboundStockCaptureScratchDef is the Developer org shape of the
// nulls_order_outbound_resource capture (see its RUN-FACTS.txt).
const outboundStockCaptureScratchDef = `{"edition":"Developer","features":["LiveAgent","LiveMessage"],"settings":{"liveAgentSettings":{"enableLiveAgent":true},"liveMessageSettings":{"enableLiveMessage":true}}}`

// runOutboundStockProbe deploys classes at api, plus other project files by
// relative path, into a fresh project and returns the failure message of
// class.probe.
func runOutboundStockProbe(t *testing.T, api, scratchDef string, classes, files map[string]string, class string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	if scratchDef != "" {
		writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), scratchDef)
	}
	for name, source := range classes {
		classAPI := api
		if versioned, body, ok := strings.Cut(source, "\n"); ok && strings.HasPrefix(versioned, "//api=") {
			classAPI, source = strings.TrimPrefix(versioned, "//api="), body
		}
		path := filepath.Join(root, "force-app/main/default/classes", name+".cls")
		writeFile(t, path, source)
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+classAPI+"</apiVersion><status>Active</status></ApexClass>")
	}
	for path, content := range files {
		writeFile(t, filepath.Join(root, path), content)
	}
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
		t.Fatalf("missing probe observation: %+v", run)
	}
	return run.Suites[0].Cases[0].Problem.Message
}

// The committed probes are the captured ones. Each API runs in the captured
// Developer shape and in an undeclared project shape.
//
// NATIVE stock template view absent probe nulls_order_outbound_resource/org.tsv:2 saved-test 62.0
// NATIVE stock template view rows nulls_order_outbound_resource/org.tsv:3 saved-test 67.0
// NATIVE stock template view absent probe nulls_order_outbound_resource/org.tsv:4 saved-test 50.0
// NATIVE stock template view absent probe nulls_order_outbound_resource/org.tsv:15 saved-test 61.0
// NATIVE stock template view rows nulls_order_outbound_resource/org.tsv:16 saved-test 63.0
// NATIVE stock template view rows nulls_order_outbound_resource/org.tsv:19 saved-test 66.0
// NATIVE stock template view rows nulls_order_outbound_resource/org.tsv:20 saved-test 68.0
func TestOutboundTemplateStockViewNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/nulls_order_outbound_resource"
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != 20 {
		t.Fatalf("native rows: %d, %v", len(rows), err)
	}
	classes := make(map[string]string)
	for _, name := range []string{"OutboundProbe62", "OutboundProbe67"} {
		source, err := os.ReadFile(filepath.Join(dir, "classes", name+".cls"))
		if err != nil {
			t.Fatal(err)
		}
		classes[name] = string(source)
	}
	shapes := []struct{ name, scratchDef string }{{"captured", outboundStockCaptureScratchDef}, {"undeclared", ""}}
	for _, row := range rows[1:] {
		api := row[0]
		var want map[string]any
		if err := json.Unmarshal([]byte(row[1]), &want); err != nil {
			t.Fatalf("API %s: %v", api, err)
		}
		for _, shape := range shapes {
			for _, class := range []string{"OutboundProbe62", "OutboundProbe67"} {
				t.Run(api+"/"+shape.name+"/"+class, func(t *testing.T) {
					message := runOutboundStockProbe(t, api, shape.scratchDef, map[string]string{class: classes[class]}, nil, class)
					_, capture, ok := strings.Cut(message, "CAPTURE|Outbound|")
					if !ok {
						t.Fatalf("missing capture in %q", message)
					}
					var got struct {
						Rows map[string]any `json:"rows"`
					}
					if err := json.Unmarshal([]byte(capture), &got); err != nil {
						t.Fatalf("%v in %q", err, capture)
					}
					if !reflect.DeepEqual(got.Rows, want) {
						t.Fatalf("Glade %v, native %v", got.Rows, want)
					}
				})
			}
		}
	}
}

const outboundStockDir = "testdata/conformance/outbound_template_stock_view"

// outboundStockNotModeled names captured probe methods whose native value
// the model does not cover yet. Type.forName of the view stays null.
var outboundStockNotModeled = map[string]bool{"OtvRowProbe.typeForName": true}

// The captured probe classes and the Account trigger replay at each captured
// API in the captured org shape. Each method must pass where Salesforce
// passed, and otherwise fail with the native value after "Actual:".
//
// NATIVE stock template insert routes outbound_template_stock_view/org.tsv:2 istest 63.0
// NATIVE stock template insert routes outbound_template_stock_view/org.tsv:3 istest 68.0
// NATIVE stock template rows as SObjects outbound_template_stock_view/org.tsv:4 istest 63.0
// NATIVE stock template rows as SObjects outbound_template_stock_view/org.tsv:5 istest 68.0
// NATIVE stock template query shapes relay runAs outbound_template_stock_view/org.tsv:6 istest 63.0
// NATIVE stock template query shapes relay runAs outbound_template_stock_view/org.tsv:7 istest 68.0
// NATIVE stock template isolated test outbound_template_stock_view/org.tsv:8 istest 63.0
// NATIVE stock template isolated test outbound_template_stock_view/org.tsv:9 istest 68.0
// NATIVE stock template with sharing outbound_template_stock_view/org.tsv:10 istest 63.0
// NATIVE stock template with sharing outbound_template_stock_view/org.tsv:11 istest 68.0
// NATIVE stock template order access offset count trigger outbound_template_stock_view/org.tsv:12 istest 62.0
// NATIVE stock template order access offset count trigger outbound_template_stock_view/org.tsv:13 istest 63.0
// NATIVE stock template order access offset count trigger outbound_template_stock_view/org.tsv:14 istest 68.0
// NATIVE stock template without sharing outbound_template_stock_view/org.tsv:15 istest 62.0
// NATIVE stock template without sharing outbound_template_stock_view/org.tsv:16 istest 63.0
// NATIVE stock template without sharing outbound_template_stock_view/org.tsv:17 istest 68.0
// NATIVE stock template inherited sharing outbound_template_stock_view/org.tsv:18 istest 62.0
// NATIVE stock template inherited sharing outbound_template_stock_view/org.tsv:19 istest 63.0
// NATIVE stock template inherited sharing outbound_template_stock_view/org.tsv:20 istest 68.0
// NATIVE stock template isolated axes outbound_template_stock_view/org.tsv:21 istest 62.0
// NATIVE stock template isolated axes outbound_template_stock_view/org.tsv:22 istest 63.0
// NATIVE stock template isolated axes outbound_template_stock_view/org.tsv:23 istest 68.0
// NATIVE stock template isolated with sharing outbound_template_stock_view/org.tsv:24 istest 62.0
// NATIVE stock template isolated with sharing outbound_template_stock_view/org.tsv:25 istest 63.0
// NATIVE stock template isolated with sharing outbound_template_stock_view/org.tsv:26 istest 68.0
func TestOutboundTemplateStockViewCapturedProbes(t *testing.T) {
	replayOutboundStockProbes(t, outboundStockDir, 28, []string{"62.0", "63.0", "68.0"})
}

const outboundStockPlainDir = "testdata/conformance/outbound_template_stock_view_plain"

// The plain Developer capture replays the same way. It adds the stock Id
// shape (type, key prefix and length), WHERE Id with bound values, COUNT()
// variants and two-row inserts.
//
// NATIVE stock template plain shape id where count inserts outbound_template_stock_view_plain/org.tsv:2 istest 63.0
// NATIVE stock template plain shape id where count inserts outbound_template_stock_view_plain/org.tsv:3 istest 68.0
// NATIVE stock template plain isolated count outbound_template_stock_view_plain/org.tsv:4 istest 63.0
// NATIVE stock template plain isolated count outbound_template_stock_view_plain/org.tsv:5 istest 68.0
func TestOutboundTemplateStockViewPlainProbes(t *testing.T) {
	replayOutboundStockProbes(t, outboundStockPlainDir, 8, []string{"63.0", "68.0"})
}

// replayOutboundStockProbes deploys the probe classes and triggers of dir at
// each api in the captured org shape and checks every istest row: each method
// must pass where Salesforce passed, and otherwise fail with the native value
// after "Actual:".
func replayOutboundStockProbes(t *testing.T, dir string, rowCount int, apis []string) {
	t.Helper()
	cases := readNativeTSV(t, filepath.Join(dir, "cases.tsv"))
	files := make(map[string]string)
	for _, c := range cases {
		files[c["id"]] = c["file"]
	}
	rows := readNativeTSV(t, filepath.Join(dir, "org.tsv"))
	if len(rows) != rowCount {
		t.Fatalf("native rows: %d", len(rows))
	}
	byAPI := make(map[string][]map[string]string)
	for _, row := range rows {
		if row["route"] == "istest" {
			byAPI[row["api"]] = append(byAPI[row["api"]], row)
		}
	}
	scratchDef, err := os.ReadFile(filepath.Join(dir, "project-scratch-def.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, api := range apis {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(scratchDef))
			for _, kind := range []string{"classes", "triggers"} {
				entries, err := os.ReadDir(filepath.Join(dir, kind))
				if os.IsNotExist(err) {
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				for _, entry := range entries {
					source, err := os.ReadFile(filepath.Join(dir, kind, entry.Name()))
					if err != nil {
						t.Fatal(err)
					}
					text := strings.Replace(string(source), "<apiVersion>68.0</apiVersion>", "<apiVersion>"+api+"</apiVersion>", 1)
					writeFile(t, filepath.Join(root, "force-app/main/default", kind, entry.Name()), text)
				}
			}
			index := loadTestIndex(t, root)
			if len(byAPI[api]) == 0 {
				t.Fatalf("no istest rows at %s", api)
			}
			for _, row := range byAPI[api] {
				class := files[row["id"]]
				run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
				got := make(map[string]testreport.Case)
				for _, suite := range run.Suites {
					for _, c := range suite.Cases {
						got[c.MethodName] = c
					}
				}
				for _, part := range strings.Split(row["outcome"], "; ") {
					method, outcome, _ := strings.Cut(part, "=")
					if outboundStockNotModeled[row["id"]+"."+method] {
						continue
					}
					c, ok := got[method]
					if !ok {
						t.Errorf("%s %s.%s: not run", api, class, method)
						continue
					}
					if outcome == "Pass" {
						if c.Status != testreport.StatusPass {
							t.Errorf("%s %s.%s: Glade %s %+v, native Pass", api, class, method, c.Status, c.Problem)
						}
						continue
					}
					_, native, _ := strings.Cut(outcome, "Actual: ")
					if c.Problem == nil || !strings.HasSuffix(c.Problem.Message, "Actual: "+native) {
						t.Errorf("%s %s.%s: Glade %s %+v, native Actual: %s", api, class, method, c.Status, c.Problem, native)
					}
				}
			}
		})
	}
}

// The range capture replays at every API from 63.0 to 68.0: the stock Id
// shape, and an Id with the view's key prefix that the view did not return.
//
// NATIVE stock template id shape literal prefix outbound_template_stock_view_range/org.tsv:8 istest 63.0
// NATIVE stock template id shape literal prefix outbound_template_stock_view_range/org.tsv:9 istest 64.0
// NATIVE stock template id shape literal prefix outbound_template_stock_view_range/org.tsv:10 istest 65.0
// NATIVE stock template id shape literal prefix outbound_template_stock_view_range/org.tsv:11 istest 66.0
// NATIVE stock template id shape literal prefix outbound_template_stock_view_range/org.tsv:12 istest 67.0
// NATIVE stock template id shape literal prefix outbound_template_stock_view_range/org.tsv:13 istest 68.0
func TestOutboundTemplateStockViewRangeProbes(t *testing.T) {
	replayOutboundStockProbes(t, outboundStockRangeDir, 12, []string{"63.0", "64.0", "65.0", "66.0", "67.0", "68.0"})
}

const outboundStockRangeDir = "testdata/conformance/outbound_template_stock_view_range"

// A stock row's Id carries the captured key prefix, and Id.getSObjectType()
// names the view. So does an Id with that prefix that the view did not
// return, in a SeeAllData test method at APIs 63.0-68.0. An isolated test,
// API 62.0, a helper class, runAs and a trigger have no row for that Id and
// keep merge-base behavior.
//
// NATIVE stock template id shape outbound_template_stock_view_plain/org.tsv:2 istest 63.0
// NATIVE stock template id shape outbound_template_stock_view_plain/org.tsv:3 istest 68.0
// NATIVE stock template literal prefix outbound_template_stock_view_range/org.tsv:8 istest 63.0
// NATIVE stock template literal prefix outbound_template_stock_view_range/org.tsv:13 istest 68.0
func TestOutboundTemplateStockViewIdPrefix(t *testing.T) {
	idShape := func(read string) string {
		return `@IsTest(SeeAllData=true) private class StockViewProbe {
    @IsTest static void probe() {
        String out;
        try {
            Id i = ` + read + `;
            out = String.valueOf(i.getSObjectType()) + '|' + String.valueOf(i).left(3) + '|' + String.valueOf(i).length();
        } catch (Exception e) { out = e.getTypeName(); }
        System.assert(false, 'AXIS|' + out);
    }
}`
	}
	const stockRow = "(Id) " + outboundStockQuery + "[0].get('Id')"
	for _, tc := range []struct{ name, api, read, want string }{
		{"api63", "63.0", stockRow, "AXIS|OutboundEngagementTmplView|1z9|18"},
		{"api68", "68.0", stockRow, "AXIS|OutboundEngagementTmplView|1z9|18"},
		{"api62", "62.0", stockRow, "AXIS|System.QueryException"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			message := runOutboundStockProbe(t, tc.api, "", map[string]string{"StockViewProbe": idShape(tc.read)}, nil, "StockViewProbe")
			if !strings.HasSuffix(message, tc.want) {
				t.Fatalf("got %q, want suffix %q", message, tc.want)
			}
		})
	}
	const literal = "String.valueOf(Id.valueOf('1z9000000000001').getSObjectType())"
	const view = "AXIS|OutboundEngagementTmplView"
	const mergeBase = "AXIS|System.SObjectException"
	probe := func(seeAllData bool, read string) map[string]string {
		return map[string]string{"StockViewProbe": fmt.Sprintf(`@IsTest(SeeAllData=%t) private class StockViewProbe {
    @IsTest static void probe() {
        String out;
        try { out = %s; } catch (Exception e) { out = e.getTypeName(); }
        System.assert(false, 'AXIS|' + out);
    }
}`, seeAllData, read)}
	}
	relay := probe(true, "StockViewRelay.read()")
	relay["StockViewRelay"] = "public class StockViewRelay { public static String read() { return " + literal + "; } }"
	runAs := probe(true, "readAs()")
	runAs["StockViewProbe"] = strings.Replace(runAs["StockViewProbe"], "    @IsTest static void probe()",
		"    static String readAs() { String out; System.runAs(new User(Id = UserInfo.getUserId())) { out = "+literal+"; } return out; }\n    @IsTest static void probe()", 1)
	trigger := map[string]string{
		"StockViewState": "public class StockViewState { public static String out; }",
		"StockViewProbe": `@IsTest(SeeAllData=true) private class StockViewProbe {
    @IsTest static void probe() {
        insert new Account(Name = 'Synthetic');
        System.assert(false, 'AXIS|' + StockViewState.out);
    }
}`,
	}
	triggerFiles := map[string]string{
		"force-app/main/default/triggers/StockViewTrigger.trigger":          "trigger StockViewTrigger on Account (after insert) { try { StockViewState.out = " + literal + "; } catch (Exception e) { StockViewState.out = e.getTypeName(); } }",
		"force-app/main/default/triggers/StockViewTrigger.trigger-meta.xml": "<ApexTrigger><apiVersion>68.0</apiVersion><status>Active</status></ApexTrigger>",
	}
	for _, tc := range []struct {
		name, api, scratchDef string
		classes, files        map[string]string
		want                  string
	}{
		// Conditions: SeeAllData test method, API 63.0-68.0, the view's org shape.
		{name: "literal-prefix-63", api: "63.0", classes: probe(true, literal), want: view},
		{name: "literal-prefix-68", api: "68.0", classes: probe(true, literal), want: view},
		{name: "literal-prefix-developer-shape", api: "68.0", scratchDef: `{"edition":"Developer"}`, classes: probe(true, literal), want: view},
		// No native row: merge-base behavior.
		{name: "literal-prefix-62", api: "62.0", classes: probe(true, literal), want: mergeBase},
		{name: "literal-prefix-isolated", api: "68.0", classes: probe(false, literal), want: mergeBase},
		{name: "literal-prefix-loyalty-shape", api: "68.0", scratchDef: `{"edition":"Developer","features":["B2CLoyaltyManagement"]}`, classes: probe(true, literal), want: mergeBase},
		{name: "literal-prefix-relay", api: "68.0", classes: relay, want: mergeBase},
		{name: "literal-prefix-run-as", api: "68.0", classes: runAs, want: mergeBase},
		{name: "literal-prefix-trigger", api: "68.0", classes: trigger, files: triggerFiles, want: mergeBase},
		{name: "literal-other-prefix", api: "68.0", classes: probe(true, strings.Replace(literal, "1z9", "1z8", 1)), want: mergeBase},
	} {
		t.Run(tc.name, func(t *testing.T) {
			message := runOutboundStockProbe(t, tc.api, tc.scratchDef, tc.classes, tc.files, "StockViewProbe")
			if !strings.HasSuffix(message, tc.want) {
				t.Fatalf("got %q, want suffix %q", message, tc.want)
			}
		})
	}
}

const outboundStockQuery = "Database.query('SELECT Id FROM OutboundEngagementTmplView LIMIT 1')"

// outboundStockAxisClass builds a probe whose message names the row count or
// the exception type of read.
func outboundStockAxisClass(seeAllData bool, sharing, read string) string {
	return fmt.Sprintf(`@IsTest(SeeAllData=%t) private %s class StockViewProbe {
    @IsTest static void probe() {
        String out;
        try { List<SObject> rows = %s; out = 'rows:' + rows.size(); }
        catch (Exception e) { out = e.getTypeName(); }
        System.assert(false, 'AXIS|' + out);
    }
}`, seeAllData, sharing, read)
}

// Each condition of the model has one cell, in the undeclared and plain
// Developer shapes as well as the captured one. Cells without a native row
// keep merge-base behavior: the view is not a supported object there.
//
// NATIVE stock template rows outbound_template_stock_view/org.tsv:7 istest 68.0
// NATIVE stock template isolated test outbound_template_stock_view/org.tsv:9 istest 68.0
// NATIVE stock template with sharing outbound_template_stock_view/org.tsv:11 istest 68.0
// NATIVE stock template order access offset count trigger outbound_template_stock_view/org.tsv:12 istest 62.0
// NATIVE stock template order access offset count trigger outbound_template_stock_view/org.tsv:14 istest 68.0
// NATIVE stock template without sharing outbound_template_stock_view/org.tsv:17 istest 68.0
// NATIVE stock template inherited sharing outbound_template_stock_view/org.tsv:20 istest 68.0
// NATIVE stock template isolated axes outbound_template_stock_view/org.tsv:23 istest 68.0
func TestOutboundTemplateStockViewAxisMatrix(t *testing.T) {
	const notSupported = "AXIS|System.QueryException"
	const stock = "AXIS|rows:15"
	const isolated = "AXIS|rows:0"
	plain := func(read string) map[string]string {
		return map[string]string{"StockViewProbe": outboundStockAxisClass(true, "", read)}
	}
	query := func(soql string) string { return "Database.query('" + soql + "')" }
	relay := func(testAPI, helperAPI string) map[string]string {
		return map[string]string{
			"StockViewRelay": "//api=" + helperAPI + "\npublic class StockViewRelay { public static List<SObject> read() { return " + outboundStockQuery + "; } }",
			"StockViewProbe": "//api=" + testAPI + "\n" + outboundStockAxisClass(true, "", "StockViewRelay.read()"),
		}
	}
	runAs := func(seeAllData bool) map[string]string {
		return map[string]string{"StockViewProbe": strings.Replace(outboundStockAxisClass(seeAllData, "", "readAs()"), "    @IsTest static void probe()",
			"    static List<SObject> readAs() { List<SObject> rows; System.runAs(new User(Id = UserInfo.getUserId())) { rows = "+outboundStockQuery+"; } return rows; }\n    @IsTest static void probe()", 1)}
	}
	trigger := func(seeAllData bool) (map[string]string, map[string]string) {
		return map[string]string{
			"StockViewState": "public class StockViewState { public static String out; }",
			"StockViewProbe": fmt.Sprintf(`@IsTest(SeeAllData=%t) private class StockViewProbe {
    @IsTest static void probe() {
        insert new Account(Name = 'Synthetic');
        System.assert(false, 'AXIS|' + StockViewState.out);
    }
}`, seeAllData),
		}, map[string]string{
			"force-app/main/default/triggers/StockViewTrigger.trigger":          "trigger StockViewTrigger on Account (after insert) { try { StockViewState.out = 'rows:' + " + outboundStockQuery + ".size(); } catch (Exception e) { StockViewState.out = e.getTypeName(); } }",
			"force-app/main/default/triggers/StockViewTrigger.trigger-meta.xml": "<ApexTrigger><apiVersion>68.0</apiVersion><status>Active</status></ApexTrigger>",
		}
	}
	triggerClasses, triggerFiles := trigger(true)
	isolatedTriggerClasses, isolatedTriggerFiles := trigger(false)
	cases := []struct {
		name, api, scratchDef string
		classes               map[string]string
		files                 map[string]string
		want                  string
		gap                   string // Glade's answer where it is known to differ from want
	}{
		// Condition: API 63.0 through 68.0.
		{name: "api63", api: "63.0", classes: plain(outboundStockQuery), want: stock},
		{name: "api68", api: "68.0", classes: plain(outboundStockQuery), want: stock},
		{name: "api62", api: "62.0", classes: plain(outboundStockQuery), want: notSupported},
		// Condition: a captured Developer org shape.
		{name: "api68-captured-shape", api: "68.0", scratchDef: outboundStockCaptureScratchDef, classes: plain(outboundStockQuery), want: stock},
		{name: "api68-developer-shape", api: "68.0", scratchDef: `{"edition":"Developer"}`, classes: plain(outboundStockQuery), want: stock},
		{name: "loyalty-shape", api: "68.0", scratchDef: `{"edition":"Developer","features":["B2CLoyaltyManagement"]}`, classes: plain(outboundStockQuery), want: notSupported},
		// Condition: the project does not define the view.
		{name: "project-view", api: "68.0", classes: plain(outboundStockQuery),
			files: map[string]string{"force-app/main/default/objects/OutboundEngagementTmplView/OutboundEngagementTmplView.object-meta.xml": `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>View</label></CustomObject>`},
			want:  "AXIS|System.TypeException"},
		// Rows: SeeAllData sees the stock rows, an isolated test sees none.
		{name: "isolated", api: "68.0", classes: map[string]string{"StockViewProbe": outboundStockAxisClass(false, "", outboundStockQuery)}, want: isolated},
		{name: "isolated-run-as", api: "68.0", classes: runAs(false), want: isolated},
		// Sharing keywords and runAs do not matter.
		{name: "with-sharing", api: "68.0", classes: map[string]string{"StockViewProbe": outboundStockAxisClass(true, "with sharing", outboundStockQuery)}, want: stock},
		{name: "without-sharing", api: "68.0", classes: map[string]string{"StockViewProbe": outboundStockAxisClass(true, "without sharing", outboundStockQuery)}, want: stock},
		{name: "inherited-sharing", api: "68.0", classes: map[string]string{"StockViewProbe": outboundStockAxisClass(true, "inherited sharing", outboundStockQuery)}, want: stock},
		{name: "run-as", api: "68.0", classes: runAs(true), want: stock},
		// Condition: every frame has one API. Mixed relays have no row.
		{name: "relay-same-api", api: "68.0", classes: relay("68.0", "68.0"), want: stock},
		{name: "relay-helper-62", api: "68.0", classes: relay("68.0", "62.0"), want: notSupported},
		{name: "relay-test-62", api: "68.0", classes: relay("62.0", "68.0"), want: notSupported},
		{name: "relay-mixed-in-range", api: "68.0", classes: relay("68.0", "63.0"), want: notSupported},
		// Trigger origin follows the test's data visibility.
		{name: "trigger", api: "68.0", classes: triggerClasses, files: triggerFiles, want: stock},
		{name: "isolated-trigger", api: "68.0", classes: isolatedTriggerClasses, files: isolatedTriggerFiles, want: isolated},
		// Query shape: LIMIT and OFFSET do not cut, WHERE and ORDER BY on Id apply.
		{name: "limit-2", api: "68.0", classes: plain(query("SELECT Id FROM OutboundEngagementTmplView LIMIT 2")), want: stock},
		{name: "no-limit", api: "68.0", classes: plain(query("SELECT Id FROM OutboundEngagementTmplView")), want: stock},
		{name: "offset", api: "68.0", classes: plain(query("SELECT Id FROM OutboundEngagementTmplView LIMIT 1 OFFSET 1")), want: stock},
		{name: "where", api: "68.0", classes: plain(query("SELECT Id FROM OutboundEngagementTmplView WHERE Id != null LIMIT 1")), want: stock},
		{name: "where-null", api: "68.0", classes: plain(query("SELECT Id FROM OutboundEngagementTmplView WHERE Id = null")), want: isolated},
		{name: "order-by", api: "68.0", classes: plain(query("SELECT Id FROM OutboundEngagementTmplView ORDER BY Id LIMIT 1")), want: stock},
		{name: "with-user-mode", api: "68.0", classes: plain(query("SELECT Id FROM OutboundEngagementTmplView WITH USER_MODE LIMIT 1")), want: stock},
		{name: "access-level", api: "68.0", classes: plain("Database.query('SELECT Id FROM OutboundEngagementTmplView LIMIT 1', AccessLevel.SYSTEM_MODE)"), want: stock},
		// Query shapes without a row keep merge-base behavior.
		{name: "other-field", api: "68.0", classes: plain(query("SELECT Id, Name FROM OutboundEngagementTmplView LIMIT 1")), want: notSupported},
		{name: "other-where-field", api: "68.0", classes: plain(query("SELECT Id FROM OutboundEngagementTmplView WHERE Name != null")), want: notSupported},
		{name: "aggregate", api: "68.0", classes: plain(query("SELECT COUNT(Id) tally FROM OutboundEngagementTmplView")), want: notSupported},
		{name: "for-update", api: "68.0", classes: plain(query("SELECT Id FROM OutboundEngagementTmplView LIMIT 1 FOR UPDATE")), want: notSupported},
		{name: "security-enforced", api: "68.0", classes: plain(query("SELECT Id FROM OutboundEngagementTmplView WITH SECURITY_ENFORCED LIMIT 1")), want: notSupported},
		// The type exists to the compiler from API 63.0 and an inline query
		// returns the same rows. Glade rejects the type, a declared gap until the
		// static routes know the view.
		// NATIVE outbound_template_stock_view_inline/org.tsv t_inline_true istest 63.0,67.0,68.0
		{name: "inline-soql", api: "68.0", classes: plain("[SELECT Id FROM OutboundEngagementTmplView LIMIT 1]"), want: stock, gap: "GLADESEMA006: Invalid type: Schema.OutboundEngagementTmplView"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			message := runOutboundStockProbe(t, tc.api, tc.scratchDef, tc.classes, tc.files, "StockViewProbe")
			switch matches := strings.HasSuffix(message, tc.want); {
			case matches && tc.gap != "":
				t.Fatalf("matches %q: remove the gap here and in docs/KNOWN-ISSUES.md", tc.want)
			case !matches && (tc.gap == "" || !strings.HasSuffix(message, tc.gap)):
				t.Fatalf("got %q, want suffix %q, declared gap %q", message, tc.want, tc.gap)
			}
		})
	}
}

// The COUNT() form counts none in an isolated test,
// and a SeeAllData test throws ExternalObjectException.
//
// NATIVE stock template COUNT() outbound_template_stock_view/org.tsv:14 istest 68.0
// NATIVE stock template COUNT() outbound_template_stock_view/org.tsv:23 istest 68.0
func TestOutboundTemplateStockViewCount(t *testing.T) {
	count := func(seeAllData bool) string {
		return fmt.Sprintf(`@IsTest(SeeAllData=%t) private class StockViewProbe {
    @IsTest static void probe() {
        String out;
        try { out = 'count:' + Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView'); }
        catch (Exception e) { out = e.getTypeName(); }
        System.assert(false, 'AXIS|' + out);
    }
}`, seeAllData)
	}
	for _, tc := range []struct {
		name, api  string
		seeAllData bool
		want       string
	}{
		{"see-all-data", "68.0", true, "AXIS|System.ExternalObjectException"},
		{"isolated", "68.0", false, "AXIS|count:0"},
		{"api62", "62.0", true, "AXIS|System.QueryException"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			message := runOutboundStockProbe(t, tc.api, "", map[string]string{"StockViewProbe": count(tc.seeAllData)}, nil, "StockViewProbe")
			if !strings.HasSuffix(message, tc.want) {
				t.Fatalf("got %q, want suffix %q", message, tc.want)
			}
		})
	}
}

// outboundStockDMLClass reads one stock template and saves one resource row
// that references it through save.
func outboundStockDMLClass(save string) string {
	return `@IsTest(SeeAllData=true) private class StockViewProbe {
    @IsTest static void probe() {
        String out;
        try {
            List<SObject> templates = ` + outboundStockQuery + `;
            SObject r = Schema.getGlobalDescribe().get('OutboundEngmtContentRsrc').newSObject();
            r.put('Name', 'Synthetic');
            r.put('OutboundEngagementTmplViewId', templates[0].get('Id'));
            List<SObject> rs = new List<SObject>{ r };
            ` + save + `
        } catch (Exception e) { out = e.getTypeName(); }
        System.assert(false, 'AXIS|' + out);
    }
}`
}

// The stock template ids satisfy the lookup on the captured insert routes.
// Insert routes without a row keep merge-base validation.
//
// NATIVE stock template insert routes outbound_template_stock_view/org.tsv:3 istest 68.0
func TestOutboundTemplateStockViewInsertReference(t *testing.T) {
	const partial = "Database.SaveResult[] saves = %s; out = saves[0].isSuccess() ? 'OK' : String.valueOf(saves[0].getErrors()[0].getStatusCode());"
	cases := []struct{ name, save, want string }{
		{"partial-system-mode", fmt.Sprintf(partial, "Database.insert(rs, false, AccessLevel.SYSTEM_MODE)"), "AXIS|OK"},
		{"partial-default-mode", fmt.Sprintf(partial, "Database.insert(rs, false)"), "AXIS|OK"},
		{"all-or-none-system-mode", fmt.Sprintf(partial, "Database.insert(rs, true, AccessLevel.SYSTEM_MODE)"), "AXIS|OK"},
		{"statement", "insert rs; out = 'OK';", "AXIS|OK"},
		// No native row: merge-base validation.
		{"all-or-none-default", fmt.Sprintf(partial, "Database.insert(rs)"), "AXIS|System.DmlException"},
		{"partial-user-mode", fmt.Sprintf(partial, "Database.insert(rs, false, AccessLevel.USER_MODE)"), "AXIS|FIELD_INTEGRITY_EXCEPTION"},
		{"statement-as-user", "insert as user rs; out = 'OK';", "AXIS|System.DmlException"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			message := runOutboundStockProbe(t, "68.0", "", map[string]string{"StockViewProbe": outboundStockDMLClass(tc.save)}, nil, "StockViewProbe")
			if !strings.HasSuffix(message, tc.want) {
				t.Fatalf("got %q, want suffix %q", message, tc.want)
			}
		})
	}
}
