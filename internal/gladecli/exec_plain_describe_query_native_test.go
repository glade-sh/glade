package gladecli

import (
	"bytes"
	"context"
	_ "embed"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// The lookups and query rows in plain_describe_query/org.tsv cover source APIs 50.0 through 68.0.
func TestRunExecPlainDescribeQueryNativeConformance(t *testing.T) {
	data, err := os.ReadFile("testdata/plain_describe_query/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		t.Run(api, func(t *testing.T) {
			root := execStandardOrgProject(t, "")
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer","features":[],"settings":{}}`)
			var checks strings.Builder
			for _, line := range strings.Split(string(data), "\n") {
				cols := strings.Split(line, "\t")
				if len(cols) != 5 || cols[0] != api || cols[1] != "anonymous" {
					continue
				}
				switch cols[2] {
				case "initial", "warm", "standard":
					checks.WriteString("System.assertEquals(false, Schema.getGlobalDescribe().containsKey('" + cols[3] + "')); System.assertEquals(null, Schema.getGlobalDescribe().get('" + cols[3] + "'));\n")
				case "control":
					checks.WriteString("System.assertNotEquals(null, Account.SObjectType);\n")
				case "type":
					checks.WriteString("System.assertEquals(null, Type.forName('" + cols[3] + "'));\n")
				case "describe":
					// The unqualified name must throw the native message. The
					// qualified name follows a query that completed the spread
					// and still describes on this route, as on origin/main.
					checks.WriteString(plainDescribeProbe(cols[3], cols[4], strings.Count(cols[3], "__") > 1))
				case "query":
					msg := strings.TrimPrefix(cols[4], "EXCEPTION|")
					checks.WriteString("try { Database.query('SELECT Id FROM " + cols[3] + " LIMIT 1'); System.assert(false, 'query succeeded'); } catch (QueryException e) { System.assertEquals('" + strings.ReplaceAll(msg, "'", "\\'") + "', e.getMessage()); }\n")
				}
			}
			if checks.Len() == 0 {
				t.Fatal("empty native row selection")
			}
			if err := runExec(context.Background(), []string{"--project", root, "--json", checks.String()}, io.Discard); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// The captured test route retains the pre-existing qualified-name error for
// the unqualified query; both names must still reject instead of returning rows.
func TestPlainDescribeQueryTestRunnerNativeConformance(t *testing.T) {
	data, err := os.ReadFile("testdata/plain_describe_query/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		t.Run(api, func(t *testing.T) {
			root := execStandardOrgProject(t, "")
			writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+api+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeTestFile(t, filepath.Join(root, "config", "project-scratch-def.json"), `{"edition":"Developer","features":[],"settings":{}}`)
			var body strings.Builder
			qualifiedMessage := ""
			for _, line := range strings.Split(string(data), "\n") {
				cols := strings.Split(line, "\t")
				if len(cols) == 5 && cols[0] == api && cols[1] == "istest" && cols[2] == "query" && strings.Count(cols[3], "__") > 1 {
					qualifiedMessage = strings.TrimPrefix(cols[4], "EXCEPTION|")
				}
			}
			if qualifiedMessage == "" {
				t.Fatal("missing qualified query row")
			}
			for _, line := range strings.Split(string(data), "\n") {
				cols := strings.Split(line, "\t")
				if len(cols) != 5 || cols[0] != api || cols[1] != "istest" {
					continue
				}
				switch cols[2] {
				case "initial", "warm", "standard":
					body.WriteString("System.assertEquals(false, Schema.getGlobalDescribe().containsKey('" + cols[3] + "')); System.assertEquals(null, Schema.getGlobalDescribe().get('" + cols[3] + "'));\n")
				case "control":
					body.WriteString("System.assertNotEquals(null, Account.SObjectType);\n")
				case "type":
					body.WriteString("System.assertEquals(null, Type.forName('" + cols[3] + "'));\n")
				case "describe":
					// The test route still describes both names, as on origin/main.
					body.WriteString(plainDescribeProbe(cols[3], cols[4], true))
				case "query":
					native := strings.ReplaceAll(strings.TrimPrefix(cols[4], "EXCEPTION|"), "'", "\\'")
					match := "e.getMessage() == '" + native + "'"
					if strings.Count(cols[3], "__") == 1 {
						match += " || e.getMessage() == '" + strings.ReplaceAll(qualifiedMessage, "'", "\\'") + "'"
					}
					body.WriteString("try { Database.query('SELECT Id FROM " + cols[3] + " LIMIT 1'); System.assert(false, 'query succeeded'); } catch (QueryException e) { System.assert(" + match + ", e.getMessage()); }\n")
				}
			}
			if body.Len() == 0 {
				t.Fatal("empty native row selection")
			}
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/DescribeQueryProbe.cls"), "@IsTest private class DescribeQueryProbe { @IsTest static void runProbe() {\n"+body.String()+"\n} }")
			writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/DescribeQueryProbe.cls-meta.xml"), `<?xml version="1.0" encoding="UTF-8"?><ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			var out, errs bytes.Buffer
			if code := Run(context.Background(), []string{"test", "--project", root, "--no-cache", "--no-serve", "--no-progress", "--json"}, &out, &errs); code != 0 {
				t.Fatalf("test exit %d: %s %s", code, out.String(), errs.String())
			}
			run, err := decodeTestRunJSON(out.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			count := 0
			for _, suite := range run.Suites {
				count += len(suite.Cases)
			}
			if count != 1 {
				t.Fatalf("selected %d tests, want 1: %s", count, out.String())
			}
		})
	}
}

// plainDescribeProbe asserts the captured describe row. The call must throw
// the native message; with baseline set it may instead return the single
// result origin/main returns, a recorded gap. Any other outcome fails.
func plainDescribeProbe(name, outcome string, baseline bool) string {
	msg := strings.ReplaceAll(strings.TrimPrefix(outcome, "EXCEPTION|"), "'", "\\'")
	call := "Schema.describeSObjects(new List<String>{'" + name + "'})"
	success := call + "; System.assert(false, 'describe succeeded');"
	if baseline {
		success = "System.assertEquals(1, " + call + ".size());"
	}
	return "try { " + success + " } catch (InvalidParameterValueException e) { System.assertEquals('" + msg + "', e.getMessage()); }\n"
}

//go:embed testdata/plain_describe_query/probe.apex
var plainDescribeAnonymousProbe string

//go:embed testdata/plain_describe_query/Probe62.cls
var plainDescribeTestProbe string

// TestPlainDescribeQueryCapturedRoutes runs the original anonymous probe and
// the same body in its @IsTest frame. TestGlobalInventory checks key sets and sizes.
func TestPlainDescribeQueryCapturedRoutes(t *testing.T) {
	dir := "testdata/plain_describe_query"
	expected := make(map[string][]string)
	for _, cols := range readSemaNativeTSV(t, dir, "org.tsv")[1:] {
		if cols[2] == "size" {
			continue // Replayed by TestGlobalInventory.
		}
		cell := cols[0] + "/" + cols[1]
		expected[cell] = append(expected[cell], "RESULT|"+strings.Join(cols[2:], "|"))
	}
	const nativeAssertion = "System.assert(false, 'BEGIN_RESULTS~' + String.join(results, '~') + '~END_RESULTS');"
	if strings.Count(plainDescribeTestProbe, nativeAssertion) != 1 {
		t.Fatal("missing native test assertion")
	}
	run := func(t *testing.T, major int, route, definition string) {
		t.Helper()
		api := strconv.Itoa(major) + ".0"
		rows := expected[api+"/"+route]
		if len(rows) != 16 {
			t.Fatalf("native case count %d, want 16", len(rows))
		}
		var quoted []string
		for _, row := range rows {
			quoted = append(quoted, "'"+strings.NewReplacer("\\", "\\\\", "'", "\\'").Replace(row)+"'")
		}
		assertion := `List<String> actual = new List<String>();
        for (String row : results) {
            if (!row.startsWith('RESULT|size|')) actual.add(row);
        }
        System.assertEquals(new List<String>{` + strings.Join(quoted, ",") + `}, actual);`
		if major == 60 {
			assertion += `
                Map<String, Schema.SObjectType> globals = Schema.getGlobalDescribe();
                String eventName = 'AnalyticsTaskStatusEvent';
                System.assertEquals(null, globals.get(eventName));
                System.assertEquals(false, globals.containsKey(eventName));
                for (Schema.SObjectType member : globals.values()) {
                    System.assertNotEquals(eventName, String.valueOf(member));
                }
            `
		}

		saved := strings.Replace(plainDescribeTestProbe, nativeAssertion, assertion, 1)
		runPlainDescribeSources(t, api, route, definition, plainDescribeAnonymousProbe+"\n"+assertion, saved)
	}
	for major := 50; major <= 68; major++ {
		api := strconv.Itoa(major) + ".0"
		for _, route := range []string{"anonymous", "istest"} {
			t.Run(api+"/"+route, func(t *testing.T) { run(t, major, route, `{"edition":"Developer","features":[],"settings":{}}`) })
		}
	}
	for _, route := range []string{"anonymous", "istest"} {
		t.Run("minimal/default/"+route, func(t *testing.T) { run(t, 50, route, `{"edition":"Developer"}`) })
	}
}

func runPlainDescribeSources(t *testing.T, api, route, definition, anonymous, saved string) {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), "{\"sourceApiVersion\":\""+api+"\",\"packageDirectories\":[{\"path\":\"force-app\",\"default\":true}]}")
	writeTestFile(t, filepath.Join(root, "config/project-scratch-def.json"), definition)
	if route == "anonymous" {
		if err := runExec(context.Background(), []string{"--project", root, "--json", anonymous}, io.Discard); err != nil {
			t.Fatal(err)
		}
		return
	}
	cls := filepath.Join(root, "force-app/main/default/classes/Probe62.cls")
	writeTestFile(t, cls, saved)
	writeTestFile(t, cls+"-meta.xml", "<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
	run := runSelectionTestInRoot(t, root, "--no-serve", "--class", "Probe62", "--method", "runProbe")
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Status != "pass" {
		t.Fatalf("expected one passing test: %v", run.Summary())
	}
}

//go:embed testdata/plain_describe_query/analytics-task-status-event.apex
var analyticsTaskStatusEventProbe string

func TestGlobalInventory(t *testing.T) {
	const dir = "testdata/plain_describe_query"
	intervals := readSemaNativeTSV(t, "../vm", "plain_developer_global_keys.tsv")[1:]
	sizes := map[string]string{}
	for _, row := range readSemaNativeTSV(t, dir, "org.tsv")[1:] {
		if row[2] != "size" {
			continue
		}
		cell := row[0] + "/" + row[1]
		if sizes[cell] != "" {
			t.Fatalf("duplicate size for %s", cell)
		}
		sizes[cell] = row[4]
	}
	for major := 50; major <= 68; major++ {
		api := strconv.Itoa(major) + ".0"
		for i, route := range []string{"anonymous", "istest"} {
			t.Run(api+"/"+route, func(t *testing.T) {
				size := sizes[api+"/"+route]
				var keys []string
				for _, cells := range intervals {
					for _, span := range strings.Split(cells[i+1], ",") {
						if span == "-" {
							continue
						}
						bounds := strings.Split(span, "-")
						first, err1 := strconv.Atoi(bounds[0])
						last, err2 := strconv.Atoi(bounds[len(bounds)-1])
						if len(bounds) > 2 || err1 != nil || err2 != nil || first > last {
							t.Fatalf("invalid interval %q", span)
						}
						if first <= major && major <= last {
							keys = append(keys, strings.ToLower(cells[0]))
						}
					}
				}
				if strconv.Itoa(len(keys)) != size {
					t.Fatalf("inventory has %d keys, native size is %s", len(keys), size)
				}
				run := func(t *testing.T, body string) {
					t.Helper()
					saved := "@IsTest private class Probe62 { @IsTest static void runProbe() {" + body + "} }"
					runPlainDescribeSources(t, api, route, `{"edition":"Developer","features":[],"settings":{}}`, body, saved)
				}
				t.Run("keys", func(t *testing.T) {
					run(t, `System.assert(Schema.getGlobalDescribe().keySet() == new Set<String>{'`+strings.Join(keys, "','")+`'}, 'global key set differs');`)
				})
				t.Run("size", func(t *testing.T) { run(t, "System.assertEquals("+size+", Schema.getGlobalDescribe().size());") })
				if api == "62.0" {
					t.Run("event", func(t *testing.T) { run(t, analyticsTaskStatusEventProbe) })
				}
			})
		}
	}
}
