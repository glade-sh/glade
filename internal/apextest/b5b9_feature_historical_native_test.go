package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/sema"
)

func TestB5B9FeatureHistoricalDescribeNativeRoutes(t *testing.T) {
	const dir = "testdata/conformance/standard_describe_profiles/b5b9_feature_objects/"
	file, err := os.Open(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma, reader.LazyQuotes = '\t', true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	for _, profile := range []struct {
		definition string
		controls   string
		count      int
	}{
		{"docgen.json", "docgen", 2},
		{"docgen-minimal.json", "docgen-isolated", 5},
		{"npc-enabled.json", "fundraising-enabled", 3},
		{"npc-minimal.json", "fundraising-isolated npc-reference-enabled", 6},
		{"npc.json", "fundraising-license-only npc-reference-license-only", 7},
		{"publicsector.json", "publicsector-isolated reg-shapes", 2},
	} {
		t.Run(profile.definition, func(t *testing.T) {
			const api = "50.0"
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"50.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			definition, err := os.ReadFile(dir + profile.definition)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(definition))

			bodies := map[string]string{
				"anonymous": "Map<String,Schema.SObjectType> m=Schema.getGlobalDescribe();",
				"istest":    "Map<String,Schema.SObjectType> m=Schema.getGlobalDescribe();",
			}
			counts := map[string]int{}
			for _, row := range rows[1:] {
				if row[0] != api || strings.HasSuffix(row[2], "-compile") || !strings.Contains(" "+profile.controls+" ", " "+row[1]+" ") {
					continue
				}
				route, name, result := row[2], row[3], row[4]
				if _, ok := bodies[route]; !ok {
					t.Fatalf("unexpected native route %q", route)
				}
				counts[route]++
				switch {
				case name == "RegulatoryCode.fields":
					bodies[route] += b5b9ShapeBody("RegulatoryCode", strings.Split(result, ","))
				case name == "RegulatoryCode.IsActive" && result == "present":
					bodies[route] += "System.assert(m.get('RegulatoryCode').getDescribe().fields.getMap().containsKey('IsActive'));"
				case result == "present" || result == "object-absent":
					bodies[route] += "System.assertEquals(" + strconv.FormatBool(result == "present") + ",m.containsKey('" + name + "'),'" + name + "');"
				default:
					t.Fatalf("unexpected native case or result %q %q", name, result)
				}
			}
			for route, body := range bodies {
				if counts[route] != profile.count || body == "" {
					t.Fatalf("incomplete %s native rows: %d", route, counts[route])
				}
			}
			b5b9RunShapeRoutes(t, root, api, bodies["anonymous"], bodies["istest"])
		})
	}
}

func TestB5B9FeatureHistoricalStaticNativeRoutes(t *testing.T) {
	const dir = "testdata/conformance/standard_describe_profiles/b5b9_feature_objects/"
	file, err := os.Open(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma, reader.LazyQuotes = '\t', true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string]struct{ definition, source string }{
		"DocumentGenerationProcess":  {"docgen-minimal.json", "DocumentGenerationProcess rec=new DocumentGenerationProcess();"},
		"GiftTransaction":            {"npc-minimal.json", "GiftTransaction rec=new GiftTransaction();"},
		"RegulatoryCode.ExternalUrl": {"publicsector.json", "RegulatoryCode rec=new RegulatoryCode(); Object result=rec.ExternalUrl;"},
	}
	count := 0
	for _, row := range rows[1:] {
		if row[0] != "50.0" || !strings.HasSuffix(row[2], "-compile") {
			continue
		}
		count++
		t.Run(row[3]+"/"+row[2], func(t *testing.T) {
			tc, ok := sources[row[3]]
			if !ok {
				t.Fatalf("unknown native compile case %q", row[3])
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"50.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			definition, err := os.ReadFile(dir + tc.definition)
			if err != nil {
				t.Fatal(err)
			}
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), string(definition))
			if row[2] == "saved-compile" {
				path := filepath.Join(root, "force-app/main/default/classes/OwnedFeatureStatic50.cls")
				writeFile(t, path, "@IsTest private class OwnedFeatureStatic50 { @IsTest static void probe() { "+tc.source+" } }")
				writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>50.0</apiVersion></ApexClass>")
			}
			index := loadTestIndex(t, root)
			result := sema.Analyze(index)
			if row[2] == "anonymous-compile" {
				result = sema.AnalyzeAnonymous(index, tc.source, "50.0")
			}
			for _, diagnostic := range result.Diagnostics {
				if diagnostic.NativeMessage == row[4] || diagnostic.Message == row[4] {
					return
				}
			}
			t.Fatalf("expected native diagnostic %q, got %v", row[4], result.Diagnostics)
		})
	}
	if count != 6 {
		t.Fatalf("native compile rows=%d, want 6", count)
	}
}
