package apextest

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStandardFieldSupplementInlineNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/standard_field_supplement_routes"
	file, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	nativeRowCount := len(rows)
	// Exercise the version boundary and the system-mode escape for both
	// clauses alongside the captured implicit-mode rejections.
	for _, clause := range []string{"order", "where"} {
		rows = append(rows, []string{"66.0", "istest-inline-" + clause, "query=ok"})
		for _, version := range []string{"67.0", "68.0"} {
			rows = append(rows, []string{version, "istest-inline-system-" + clause, "query=ok"})
		}
	}
	for i, row := range rows[1:] {
		clause, ok := strings.CutPrefix(row[1], "istest-inline-")
		if !ok {
			continue
		}
		version := row[0]
		t.Run(clause+"/"+version, func(t *testing.T) {
			if i+1 < nativeRowCount {
				t.Logf("NATIVE %s %s/org.tsv:%d %s %s", row[2], dir, i+2, row[1], version)
			}
			source, systemMode := strings.CutPrefix(clause, "system-")
			body, err := os.ReadFile(filepath.Join(dir, "inline-"+source+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			text := string(body)
			if systemMode {
				if source == "order" {
					text = strings.Replace(text, " ORDER BY ", " WITH SYSTEM_MODE ORDER BY ", 1)
				} else {
					text = strings.Replace(text, " LIMIT ", " WITH SYSTEM_MODE LIMIT ", 1)
				}
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, version))
			class := filepath.Join(root, "force-app/main/default/classes/LeadInlineQueryTest.cls")
			writeFile(t, class, "@IsTest private class LeadInlineQueryTest { @IsTest static void observe() {\n"+text+"\n} }\n")
			writeFile(t, class+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, version))
			run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"LeadInlineQueryTest"}, SelectedMethod: "observe", NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
				t.Fatalf("missing query observation: %+v", run)
			}
			message := run.Suites[0].Cases[0].Problem.Message
			_, got, captured := strings.Cut(message, "G4OBS ")
			want := row[2]
			// The original API 67–68 observations stopped after the entity name.
			if version == "67.0" || version == "68.0" {
				got, _, _ = strings.Cut(got, " If you are attempting")
			}
			if !captured || got != want {
				t.Fatalf("Glade %q, native %q", message, want)
			}
		})
	}
}

func TestStandardFieldSupplementBindHelperNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/standard_field_supplement_routes"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	reader := csv.NewReader(strings.NewReader(read("org.tsv")))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	helper := read("G4LeadBindHelper.cls")
	inline := read("inline-bind-helper.apex")
	direct := read("direct-bind-helper.apex")
	count := 0
	for _, row := range rows[1:] {
		api, route, want := row[0], row[1], row[2]
		var body string
		switch route {
		case "anonymous-bind-helper", "istest-bind-helper":
			body = inline
		case "anonymous-direct-helper", "istest-direct-helper":
			body = direct
		default:
			continue
		}
		count++
		t.Run(route+"/"+api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			classes := filepath.Join(root, "force-app/main/default/classes")
			writeClass := func(name, source string) {
				class := filepath.Join(classes, name+".cls")
				writeFile(t, class, source)
				writeFile(t, class+"-meta.xml", fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
			}
			writeClass("G4LeadBindHelper", helper)
			var message string
			if strings.HasPrefix(route, "anonymous-") {
				message = runAnonymousRouteProbe(t, loadTestIndex(t, root), api, body)
			} else {
				writeClass("G4LeadBindTest", "@IsTest private class G4LeadBindTest { @IsTest static void observe() {\n"+routeProbeBody(body)+"\n} }\n")
				message = runIsTestRouteProbe(t, loadTestIndex(t, root), "G4LeadBindTest", "observe")
			}
			_, got, found := strings.Cut(message, "G4BIND ")
			if !found || got != want {
				t.Fatalf("Glade %q, native %q", message, want)
			}
		})
	}
	if count != 68 {
		t.Fatalf("expected 68 native Lead helper routes, got %d", count)
	}
}
