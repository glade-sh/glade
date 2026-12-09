package apextest

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"text/template"
)

func TestG2PDescribeNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/g2p_describe"
	const evidence = dir + "/org.tsv"
	f, err := os.Open(evidence)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	r.LazyQuotes = true
	header, err := r.Read()
	if err != nil || !slices.Equal(header, []string{"api", "route", "class", "method", "outcome"}) {
		t.Fatalf("invalid native capture header %v: %v", header, err)
	}
	type observation struct {
		route, outcome string
		line           int
	}
	byRun := map[string]map[string]observation{}
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		line, _ := r.FieldPos(0)
		phase := "standard"
		if strings.HasPrefix(row[2], "G2DCustom") {
			phase = "custom"
		}
		run := row[0] + "/" + phase
		if byRun[run] == nil {
			byRun[run] = map[string]observation{}
		}
		key := row[2] + "." + row[3]
		if _, duplicate := byRun[run][key]; duplicate {
			t.Fatalf("duplicate %s/%s at line %d", run, key, line)
		}
		byRun[run][key] = observation{route: row[1], outcome: row[4], line: line}
	}
	t.Run("coverage", func(t *testing.T) {
		if len(byRun) != 38 {
			t.Fatalf("expected both org shapes at each API 50–68, got %d groups", len(byRun))
		}
	})
	templates := template.Must(template.ParseGlob(filepath.Join(dir, "*.cls.tmpl")))
	for major := 50; major <= 68; major++ {
		version := strconv.Itoa(major)
		api := version + ".0"
		for _, phase := range []string{"standard", "custom"} {
			group := api + "/" + phase
			t.Run(group, func(t *testing.T) {
				rows := byRun[group]
				expected := 36
				if major == 50 || major == 68 {
					expected = 32
				}
				if phase == "custom" {
					expected = 6
				}
				if len(rows) != expected {
					t.Fatalf("have %d native rows, want %d", len(rows), expected)
				}
				root := t.TempDir()
				writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
				writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer","settings":{"orderSettings":{"enableOrders":true}}}`)
				writeFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: []\n")
				dest := filepath.Join(root, "force-app/main/default")
				if err := os.CopyFS(dest, os.DirFS(filepath.Join(dir, phase))); err != nil {
					t.Fatal(err)
				}
				var selected []string
				for _, obj := range []string{"Lead", "Order"} {
					writeClass := func(role, prefix, v string) {
						t.Helper()
						var src strings.Builder
						if err := templates.ExecuteTemplate(&src, role+".cls.tmpl", struct{ Object, Version string }{obj, v}); err != nil {
							t.Fatal(err)
						}
						name := "G2D" + prefix + obj + v
						path := filepath.Join(dest, "classes", name+".cls")
						writeFile(t, path, src.String())
						writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+v+".0</apiVersion><status>Active</status></ApexClass>")
						if role != "Frame" {
							selected = append(selected, name)
						}
					}
					if phase == "custom" {
						writeClass("Custom", "Custom", version)
					} else {
						writeClass("Saved", "", version)
						writeClass("Setup", "Setup", version)
						for _, helperVersion := range []string{"50", "68"} {
							if helperVersion != version {
								writeClass("Frame", "Frame", helperVersion)
							}
						}
					}
				}
				report := Run(loadTestIndex(t, root), Options{SelectedClasses: selected, NoDiskCache: true, Parallelism: 1})
				seen := map[string]bool{}
				for _, suite := range report.Suites {
					for _, test := range suite.Cases {
						key := test.ClassName + "." + test.MethodName
						row, ok := rows[key]
						if !ok || seen[key] {
							t.Errorf("unexpected result %s", key)
							continue
						}
						seen[key] = true
						t.Run(key, func(t *testing.T) {
							t.Logf("NATIVE %s internal/apextest/%s:%d %s %s", key, evidence, row.line, row.route, api)
							if test.Problem == nil {
								t.Fatalf("expected capture message %q; got %v", row.outcome, test.Status)
							}
							got := test.Problem.Type + ": " + test.Problem.NativeResultMessage()
							got = strings.TrimPrefix(got, "System.AssertException: Assertion Failed: ")
							if got != row.outcome {
								t.Errorf("Glade %q\nnative %q", got, row.outcome)
							}
						})
					}
				}
				for key := range rows {
					if !seen[key] {
						t.Errorf("missing Glade observation for %s", key)
					}
				}
			})
		}
	}
}

func TestG2PDescribeConfiguredRecordType(t *testing.T) {
	for _, object := range []string{"Lead", "Order"} {
		t.Run(object, func(t *testing.T) {
			project := newSalesforceSurfaceProject(t, `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			writeFile(t, filepath.Join(project.root, "glade.yml"), "org:\n  features: []\n")
			writeFile(t, filepath.Join(project.root, "config/project-scratch-def.json"), `{"edition":"Developer","settings":{"orderSettings":{"enableOrders":true}}}`)
			project.writeRecordType(object, "Owned", `<RecordType><fullName>Owned</fullName><label>Owned</label><active>true</active></RecordType>`)
			writeFile(t, filepath.Join(project.root, "force-app/main/classes/DescribeRecordTypeTest.cls-meta.xml"), "<ApexClass><apiVersion>67.0</apiVersion></ApexClass>")
			project.writeClass("DescribeRecordTypeTest", fmt.Sprintf(`@IsTest private class DescribeRecordTypeTest {
	@IsTest static void fieldMaps() {
		Schema.DescribeSObjectResult d = %[1]s.SObjectType.getDescribe();
		Id rt = d.getRecordTypeInfosByDeveloperName().get('Owned').getRecordTypeId();
		%[1]s row = new %[1]s(RecordTypeId=rt);
		System.assertNotEquals(null, rt);
		System.assertEquals(rt, row.RecordTypeId);
		List<Boolean> membership = new List<Boolean>();
		for (Schema.DescribeSObjectResult described : new List<Schema.DescribeSObjectResult>{
			d, Schema.getGlobalDescribe().get('%[1]s').getDescribe(), row.getSObjectType().getDescribe(),
			Schema.describeSObjects(new List<String>{'%[1]s'})[0]}) {
			membership.add(described.fields.getMap().containsKey('RecordTypeId'));
		}
		System.assertEquals(new List<Boolean>{true, true, true, true}, membership, '%[1]s.RecordTypeId');
	}
}`, object))
			project.assertSinglePassingRun()
		})
	}
}
