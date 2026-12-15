package sema

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestSObjectTypeRoundTripNativeConformance(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/whatid_targets_tiebreak/inventory-token-round-trip/"
	file, err := os.Open(fixture + "org.tsv")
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
	if len(rows) < 2 || strings.Join(rows[0], ",") != "api,route,object,shape,outcome" {
		t.Fatal("missing SObjectType capture")
	}
	for _, row := range rows[1:] {
		api, route, objectName, shape, outcome := row[0], row[1], row[2], row[3], row[4]
		t.Run(api+"/"+route+"/"+shape, func(t *testing.T) {
			files := make(map[string]string)
			body := "Schema.SObjectType token = Schema.getGlobalDescribe().get('" + objectName + "');\n"
			switch shape {
			case "describe-token-round-trip":
				body += "String name = token.getDescribe().getSObjectType().getDescribe().getName();"
			case "describe-result-get-type":
				body = "Schema.SObjectType token = Account.SObjectType;\n" +
					"Schema.SObjectType roundTrip = token.getDescribe().getSObjectType();"
			case "sobjecttype-direct-forward":
				body += "Schema.SObjectType roundTrip = token.getSObjectType();"
			case "project-token":
				declaration, err := os.ReadFile(fixture + "Schema.cls")
				if err != nil {
					t.Fatal(err)
				}
				files["Schema.cls"] = string(declaration)
				body = "Schema.SObjectType token = new Schema.SObjectType(); System.assertEquals('owned', token.getSObjectType());"
			default:
				t.Fatalf("unknown capture shape %q", shape)
			}
			var result Result
			switch route {
			case "anonymous":
				var index typesys.Index
				if declaration := files["Schema.cls"]; declaration != "" {
					root := t.TempDir()
					path := filepath.Join(root, "Schema.cls")
					writeSemaFile(t, path, declaration)
					index = typesys.Build(project.Project{Root: root, SourceAPIVersion: api, ApexFiles: []string{path}}, schema.Schema{})
				}
				result = AnalyzeAnonymous(index, body, api)
			case "saved":
				files["TokenProbe.cls"] = "@IsTest private class TokenProbe { @IsTest static void observe() {\n" + body + "\n} }"
				result = analyzeDeclarationProjectWithAPIVersion(t, files, api)
			default:
				t.Fatalf("unknown capture route %q", route)
			}
			if outcome != "COMPILE_ERROR_MISSING_METHOD" {
				if result.HasErrors() {
					t.Fatalf("accepted describe call was rejected: %+v", result.Diagnostics)
				}
				return
			}
			const missing = "Method does not exist or incorrect signature: void getSObjectType() from the type Schema.SObjectType"
			if len(result.Diagnostics) != 1 || result.Diagnostics[0].NativeMessage != missing {
				t.Fatalf("expected direct token call to report %q, got %+v", missing, result.Diagnostics)
			}
		})
	}
}
