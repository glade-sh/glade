package sema

import (
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

func TestStringJoinSetNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/string-join-set"
	const literal = "String.join(new Set<String>{'b', 'a'}, '-')"
	wrapper, err := os.ReadFile("../apextest/testdata/conformance/surf_collections_strings/cs07.apex")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range reviewedCompilerTSV(t, dir+"/org.tsv", 6) {
		t.Run(row[2]+"/"+row[0]+"/"+row[1], func(t *testing.T) {
			if row[2] == "anonymous" {
				source := "System.debug(System." + literal + ");"
				if row[0] == "FieldControl" {
					source = "String joined = " + literal + "; System.debug(joined);"
				}
				wantReviewedCompilerResult(t, row, AnalyzeAnonymous(typesys.Index{}, source, row[1]).Diagnostics)
				return
			}
			const name = "Probe"
			var source string
			switch row[0] {
			case "Wrapper", "Qualified":
				body := string(wrapper)
				if row[0] == "Qualified" {
					body = strings.Replace(body, literal, "System."+literal, 1)
				}
				source = "public class " + name + " {\n    public static void probe() {\n" + body + "    }\n}\n"
			case "Field", "FieldQualified", "StaticBlock", "TestField", "TestFieldQualified":
				expr := literal
				if strings.HasSuffix(row[0], "Qualified") {
					expr = "System." + expr
				}
				switch row[0] {
				case "StaticBlock":
					source = "public class " + name + " {\n    static String joined;\n    static { joined = " + expr + "; }\n}\n"
				case "TestField", "TestFieldQualified":
					source = "@IsTest private class " + name + " {\n    private static String joined = " + expr + ";\n" +
						"    @IsTest static void probe() { System.assertNotEquals(null, joined); }\n}\n"
				default:
					source = "public class " + name + " {\n    static String joined = " + expr + ";\n}\n"
				}
			case "QualifiedTest":
				source = "@IsTest private class " + name + " {\n" +
					"    @IsTest static void probe() {\n" +
					"        System.assertEquals('b-a', System." + literal + ");\n    }\n}\n"
			default:
				t.Fatalf("unknown probe %q", row[0])
			}
			result := analyzeDeclarationProjectWithAPIVersion(t, map[string]string{name + ".cls": source}, row[1])
			wantReviewedCompilerResult(t, row, result.Diagnostics)
		})
	}
}
