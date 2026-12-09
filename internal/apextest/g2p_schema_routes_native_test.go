package apextest

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestG2PSchemaRoutesNative(t *testing.T) {
	replayG2PSchemaMatrix(t, "g2p_schema_routes", 2146)
}

func TestG2PSchemaQuotesNative(t *testing.T) {
	replayG2PSchemaMatrix(t, "g2p_schema_quotes", 913)
}

func TestG2PSchemaOrdinalTextNative(t *testing.T) {
	replayG2PSchemaMatrix(t, "g2p_schema_ordinals", 48)
}

func replayG2PSchemaMatrix(t *testing.T, family string, expectedRows int) {
	t.Helper()
	const dir = "testdata/conformance/g2p_schema_routes"
	oracle := filepath.Join("testdata/conformance", family, "org.tsv")
	rows := readReleaseGateTSV(t, oracle, "ledger,api,class,method,case,native")
	if len(rows) != expectedRows {
		t.Fatalf("expected %d native observations, got %d", expectedRows, len(rows))
	}
	operations := make(map[string]string)
	sources := []string{dir + "/operations.tsv"}
	if family == "g2p_schema_quotes" || family == "g2p_schema_ordinals" {
		sources = append(sources, "testdata/conformance/g2p_schema_ordinals/operations.tsv")
	}
	for _, path := range sources {
		for _, row := range readReleaseGateTSV(t, path, "ledger,case,apex") {
			operations[row[0]+"/"+row[1]] = row[2]
		}
	}
	template := func(name string) string {
		t.Helper()
		source, err := os.ReadFile(filepath.Join(dir, name+".cls.in"))
		if err != nil {
			t.Fatal(err)
		}
		return string(source)
	}
	classSource := template("class")
	plainMethod := template("method")
	runAsMethod := template("runas-method")

	type observation struct {
		line               int
		route, api, native string
	}
	type method struct {
		template   string
		operations strings.Builder
		expected   []observation
	}
	type probeClass struct {
		api     string
		methods map[string]*method
	}
	classes := make(map[string]*probeClass)
	expectedMethods := make(map[string][]observation)
	for i, row := range rows {
		ledger, api, className, methodName, route := row[0], row[1], row[2], row[3], row[4]
		body, ok := operations[ledger+"/"+route]
		if !ok {
			t.Fatalf("missing Apex operation for %s:%d", oracle, i+2)
		}
		class := classes[className]
		if class == nil {
			class = &probeClass{api: api, methods: make(map[string]*method)}
			classes[className] = class
		}
		if class.api != api {
			t.Fatalf("conflicting source APIs for %s at %s:%d", className, oracle, i+2)
		}
		m := class.methods[methodName]
		if m == nil {
			m = &method{template: plainMethod}
			if ledger == "427" {
				m.template = runAsMethod
			}
			class.methods[methodName] = m
		}
		fmt.Fprintf(&m.operations, "        try {\n            %s\n        } catch (Exception caught) {\n            outcomes.add(errorKind(caught));\n        }\n", body)
		m.expected = append(m.expected, observation{i + 2, route, api, row[5]})
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), `{"edition":"Developer"}`)
	if family == "g2p_schema_quotes" {
		writeFile(t, filepath.Join(root, "force-app/main/default/settings/Quote.settings-meta.xml"),
			`<QuoteSettings xmlns="http://soap.sforce.com/2006/04/metadata"><enableQuote>true</enableQuote></QuoteSettings>`)
	}
	writeFile(t, filepath.Join(root, "glade.yml"), "org:\n  features: []\n")
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"68.0"}`)
	for className, class := range classes {
		var methods strings.Builder
		for _, methodName := range slices.Sorted(maps.Keys(class.methods)) {
			m := class.methods[methodName]
			methods.WriteString(strings.NewReplacer("METHOD_NAME", methodName, "OPERATIONS", m.operations.String()).Replace(m.template))
			expectedMethods[className+"."+methodName] = m.expected
		}
		path := filepath.Join(root, "force-app/main/default/classes", className+".cls")
		writeFile(t, path, strings.NewReplacer("CLASS_NAME", className, "METHODS", methods.String()).Replace(classSource))
		writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+class.api+"</apiVersion><status>Active</status></ApexClass>")
	}
	index := loadTestIndex(t, root)
	if family == "g2p_schema_quotes" {
		if !slices.Contains(index.OrgShapeFeatures, project.StandardFieldEditionDeveloper) || !slices.Contains(index.OrgShapeFeatures, "Quotes") {
			t.Fatalf("expected Developer with Quotes, got %v", index.OrgShapeFeatures)
		}
	} else if !slices.Contains(index.OrgShapeFeatures, project.PlainDeveloperObjectShape) {
		t.Fatalf("expected default Developer shape, got %v", index.OrgShapeFeatures)
	}
	report := Run(index, Options{RuntimeRESTAPIVersion: "68.0", SelectedClasses: slices.Sorted(maps.Keys(classes)), Parallelism: 1, NoDiskCache: true})
	for _, suite := range report.Suites {
		for _, result := range suite.Cases {
			name := result.ClassName + "." + result.MethodName
			expect, ok := expectedMethods[name]
			if !ok {
				t.Fatalf("unexpected or duplicate method %s", name)
			}
			delete(expectedMethods, name)
			if result.Problem == nil {
				t.Errorf("missing observation from %s", name)
				continue
			}
			message := result.Problem.Message
			_, payload, started := strings.Cut(message, "G4TAIL:")
			payload, ended := strings.CutSuffix(payload, ":END")
			got := strings.Split(payload, "|")
			if !started || !ended || len(got) != len(expect) {
				t.Errorf("incomplete capture from %s: %q", name, message)
				continue
			}
			for i, row := range expect {
				if got[i] != row.native {
					t.Errorf("NATIVE %s %s:%d %s %s: got %q", row.native, oracle, row.line, row.route, row.api, got[i])
				}
			}
		}
	}
	if len(expectedMethods) > 0 {
		t.Errorf("missing saved-test methods: %v", slices.Sorted(maps.Keys(expectedMethods)))
	}
}
