package apextest

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// filterCriteriaKnownGap names the captured lines Glade does not model: the
// checked IsActive of criteria below API 52, the refused write of a custom
// field without a grant from API 67,
// picklist sizes and values, and the action, type and bundle field rules of an
// aggregation policy with the uniqueness of its name and order.
func filterCriteriaKnownGap(method, name, want string) bool {
	switch {
	case strings.HasPrefix(want, "Operation failed due to fields being inaccessible"):
		return true
	case method == "combos", method == "picks", method == "rfc" && name == "stored IsActive":
		return true
	case method == "aggregate" || method == "toAggr":
		return !strings.HasPrefix(name, "linked ") && name != "parent" && name != "crit" || strings.Contains(want, "AggregationFieldType")
	}
	return false
}

// filterCriteriaMixedUpserts are the captured lines of upserts that mix new and
// stored rows and still differ: partial upserts, upserts in a trigger and values
// taken from a refused row.
var filterCriteriaMixedUpserts = map[string][]string{
	"L2Bo.updatesTwoValues": {"newAndStoredBoth", "newAndStoredBoth all", "newAndStoredName", "newAndStoredName all", "newAndStoredTwo", "newTakesNameUsed"},
	"L2Bu.groups":           {"newTakesOldOfRefused", "refusedNewPairThenStored", "refusedNewThenChain"},
	"L2Bv.triggerUpsert":    {"upsert", "upsertRows"},
	"L2Bv.triggerUpsertNew": {"upsertNew", "upsertNewRows"},
	"L2Bw.afterTrigger":     {"newTakesRefused", "refusedChain ups", "refusedNewThenStored", "refusedSwap ups"},
	"L2Bw.upsertNew":        {"failedGiveUpThenNew", "givenUpThenNew", "newTakesFailedGiveUp", "newTakesGivenUp", "updateThenNewSame"},
	"L2By.events":           {"mixed", "mixedTwo", "refusedAfterStoredNewFree", "refusedNewStoredBad", "refusedNewStoredLoses", "storedLosesToRefusedNew"},
}

// filterCriteriaFields keeps the field names of a described object. Types and
// flags of the captured describe are not compared.
func filterCriteriaFields(value string) string {
	var names []string
	for _, field := range strings.Split(value, ",") {
		name, _, _ := strings.Cut(field, ":")
		if name != "CurrencyIsoCode" { // needs multiple currencies natively
			names = append(names, name)
		}
	}
	return strings.Join(names, ",")
}

// TestRecordsetFilterCriteriaMatchesNative describes filter criteria and the
// objects that use them, and inserts each with and without criteria.
//
// NATIVE recordset_filter_criteria/org.tsv, @IsTest at 50.0-68.0.
func TestRecordsetFilterCriteriaMatchesNative(t *testing.T) {
	const dir = "testdata/conformance/recordset_filter_criteria/"
	data, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	native := map[string]map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n")[1:] {
		row := strings.SplitN(line, "\t", 4)
		for _, api := range strings.Fields(row[0]) {
			if native[api] == nil {
				native[api] = map[string]string{}
			}
			native[api][row[1]+"."+row[2]] = strings.ReplaceAll(row[3], `\n`, "\n")
		}
	}
	trigger := func(name, fixture string) map[string]string {
		return map[string]string{
			"triggers/" + name + ".trigger":          fixture + ".trigger",
			"triggers/" + name + ".trigger-meta.xml": fixture + ".trigger-meta.xml",
		}
	}
	bundleFlow := map[string]string{"flows/L2BundleFlow.flow-meta.xml": "L2BundleFlow.flow-meta.xml"}
	projects := []struct {
		classes  []string
		metadata map[string]string // nil for a project without bundle policies in its source
	}{
		{[]string{"L2Rf", "L2Bp", "L2Bq"}, nil},
		{[]string{"L2Br", "L2Bs", "L2Bt"}, map[string]string{"objects/ApptBundlePolicy/fields/Ext__c.field-meta.xml": "Ext__c.field-meta.xml"}},
		{[]string{"L2Bf"}, bundleFlow},
		{[]string{"L2Bv"}, trigger("L2BundleRefuse", "L2BundleRefuse")},
		{[]string{"L2Bw", "L2Bu"}, trigger("L2BundleAct", "L2BundleAct")},
		{[]string{"L2BundleLog", "L2By"}, trigger("L2BundleAct", "L2BundleActLog")},
		{[]string{"L2Bx"}, map[string]string{
			"flows/L2BundleFlow.flow-meta.xml":   "L2BundleFlow.flow-meta.xml",
			"flows/L2BundleBefore.flow-meta.xml": "L2BundleBefore.flow-meta.xml",
		}},
		{[]string{"L2Bz"}, map[string]string{"workflows/ApptBundlePolicy.workflow-meta.xml": "ApptBundlePolicy.workflow-meta.xml"}},
		{[]string{"L2Bo"}, map[string]string{}},
	}
	cache := newConformanceProjectCache(t)
	for _, api := range conformanceAPIVersions() {
		t.Run(api, func(t *testing.T) {
			var seen []string
			for _, project := range projects {
				if api == "50.0" && project.metadata != nil {
					continue // no ApptBundlePolicy type
				}
				files := map[string]string{
					"config/project-scratch-def.json": `{"edition":"Developer"}`,
				}
				for path, fixture := range project.metadata {
					files["force-app/main/default/"+path] = readSavedApexFixture(t, dir+fixture)
				}
				for _, class := range project.classes {
					path := "force-app/main/default/classes/" + class + ".cls"
					files[path] = readSavedApexFixture(t, dir+class+".cls")
					files[path+"-meta.xml"] = gapClassMeta(api)
				}
				for _, suite := range Run(cache.index(t, api, files), Options{NoDiskCache: true, Parallelism: 4}).Suites {
					for _, result := range suite.Cases {
						method := suite.Name + "." + result.MethodName
						want, ok := native[api][method]
						if !ok {
							continue
						}
						seen = append(seen, method)
						if result.Problem == nil {
							t.Errorf("%s passed", method)
							continue
						}
						got := strings.TrimPrefix(result.Problem.Message, "Assertion Failed: ")
						if !strings.Contains(want, "=") {
							if !filterCriteriaKnownGap(result.MethodName, "", want) && got != want {
								t.Errorf("%s = %q, want %q", method, got, want)
							}
							continue
						}
						if !strings.Contains(got, "=") {
							t.Errorf("%s = %q, want facts", method, got)
							continue
						}
						facts := map[string]string{}
						for _, line := range strings.Split(got, "\n") {
							name, value, _ := strings.Cut(line, "=")
							facts[name] = value
						}
						for _, line := range strings.Split(want, "\n") {
							name, value, _ := strings.Cut(line, "=")
							if filterCriteriaKnownGap(result.MethodName, name, value) {
								continue
							}
							seenValue := facts[name]
							if strings.Contains(value, ":") && strings.Contains(value, ",") && !strings.Contains(value, "_") && !strings.Contains(value, " | ") {
								value, seenValue = filterCriteriaFields(value), filterCriteriaFields(seenValue)
							}
							if slices.Contains(filterCriteriaMixedUpserts[method], name) {
								if seenValue == value {
									t.Errorf("%s %s matches now, remove it from filterCriteriaMixedUpserts", method, name)
								}
								continue
							}
							if seenValue != value {
								t.Errorf("%s %s\ngot  %s\nwant %s", method, name, seenValue, value)
							}
						}
					}
				}
			}
			slices.Sort(seen)
			if len(slices.Compact(seen)) != len(native[api]) {
				t.Errorf("compared %v, native has %d methods", seen, len(native[api]))
			}
		})
	}
}
