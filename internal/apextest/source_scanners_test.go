package apextest

import (
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

var sourceScannerPairs = []struct {
	name          string
	scan, pattern func(string) any
}{
	{"typed variables", func(s string) any { return typedVariableOffsets(s) }, func(s string) any { return apexTypedVariablePattern.FindAllStringSubmatchIndex(s, -1) }},
	{"literals", func(s string) any { return sObjectLiteralMatches(s) }, func(s string) any { return apexSObjectLiteralPattern.FindAllStringSubmatchIndex(s, -1) }},
	{"new literals", func(s string) any { return newSObjectLiteralMatches(s) }, func(s string) any { return apexNewSObjectLiteralPattern.FindAllStringSubmatchIndex(s, -1) }},
	{"parent relationships", func(s string) any { return explicitParentRelationshipMatches(s) }, func(s string) any {
		return apexExplicitParentChildRelationshipFromPattern.FindAllStringSubmatchIndex(s, -1)
	}},
	{"getAll", func(s string) any { return getAllMatches(s) }, func(s string) any { return apexCustomSettingGetAllPattern.FindAllStringSubmatchIndex(s, -1) }},
	{"boolean right", func(s string) any { return booleanRightMatches(s) }, func(s string) any {
		return apexVariableFieldBooleanRightLiteralPattern.FindAllStringSubmatchIndex(s, -1)
	}},
	{"boolean left", func(s string) any { return booleanLeftMatches(s) }, func(s string) any {
		return apexVariableFieldBooleanLeftLiteralPattern.FindAllStringSubmatchIndex(s, -1)
	}},
	{"negation", func(s string) any { return booleanNegationMatches(s) }, func(s string) any { return apexVariableFieldBooleanNegationPattern.FindAllStringSubmatchIndex(s, -1) }},
	{"numeric right", func(s string) any { return numericRightMatches(s) }, func(s string) any {
		return apexVariableFieldNumericRightLiteralPattern.FindAllStringSubmatchIndex(s, -1)
	}},
	{"numeric left", func(s string) any { return numericLeftMatches(s) }, func(s string) any {
		return apexVariableFieldNumericLeftLiteralPattern.FindAllStringSubmatchIndex(s, -1)
	}},
	{"field sets", func(s string) any { return fieldSetConstantMatches(s) }, func(s string) any { return apexFieldSetConstantPattern.FindAllStringSubmatch(s, -1) }},
	{"record types", func(s string) any { return recordTypeInfoCallMatches(s) }, func(s string) any { return apexRecordTypeInfoCallRE.FindAllStringSubmatch(s, -1) }},
	{"getSObjectType", func(s string) any { return getSObjectTypeReturnMatch(s) }, func(s string) any { return apexGetSObjectTypeReturnRE.FindStringSubmatch(s) }},
}

func compareSourceScanners(t *testing.T, source string) (matched int) {
	t.Helper()
	for _, pair := range sourceScannerPairs {
		got, want := pair.scan(source), pair.pattern(source)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s on %q:\n got %v\nwant %v", pair.name, source, got, want)
		}
		if reflect.ValueOf(want).Len() != 0 {
			matched++
		}
	}
	return matched
}

func TestSourceScannersMatchPatterns(t *testing.T) {
	tokens := []string{
		"public", "PRIVATE", "static", "final", "with", "sharing", "testVisible", "statics", "Integer", "String", "acc", "Name", "_x", "f_", "x1", "1x", "__c", "Foo__c", "a.b", "a._b", "a.b.c", "a.1b",
		"new", "NEW", "news", "getAll", "GETALL", "getAllx", "Schema", "SObjectType", "fields", "getDescribe", "getRecordTypeInfosByName", "getSObjectType", "return", "MY_FIELD_SET", "myFieldSet",
		"FROM", "from", "from", "fromX", "Kids__r", "_a__r", "__r", "a__rx", "Account.Kids__r",
		"true", "FALSE", "false", "truex", "0", "1", "10", "1.5", ".5", "1.5x", "10L", "-", "-3", "==", "!=", "===", "!==", "=", "<=", ">=", "<", ">", "!", "!!",
		"(", ")", "()", "(a)", ".", ",", ";", "{", "}", "'", "\"", "'text'", "+", "\n", "\t", "\r\n", "\v", "\f", "é", "\u00a0", "\u017f", "\u212a", "fal\u017fe", "\xff",
	}
	random := rand.New(rand.NewSource(1221))
	matched := 0
	for range 60000 {
		var b strings.Builder
		for range 1 + random.Intn(14) {
			b.WriteString(tokens[random.Intn(len(tokens))])
			if random.Intn(3) != 0 {
				b.WriteByte(' ')
			}
		}
		matched += compareSourceScanners(t, b.String())
	}
	if matched < 30000 {
		t.Errorf("only %d of the comparisons had a match", matched)
	}
	files, err := filepath.Glob("testdata/conformance/*/classes/*.cls")
	if err != nil || len(files) < 20 {
		t.Fatalf("%d class files, error %v", len(files), err)
	}
	for _, file := range files {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		compareSourceScanners(t, string(source))
		compareSourceScanners(t, apexReferenceScanSource(string(source)))
	}
}

func BenchmarkStandardFieldMatches(b *testing.B) {
	files, _ := filepath.Glob("testdata/conformance/*/classes/*.cls")
	var sources []string
	size := 0
	for _, file := range files {
		if source, err := os.ReadFile(file); err == nil {
			sources = append(sources, string(source))
			size += len(source)
		}
	}
	b.SetBytes(int64(size))
	for b.Loop() {
		for _, source := range sources {
			standardFieldMatchesFromSource(source)
			scanRecordTypesFromApexSource(source)
		}
	}
}
