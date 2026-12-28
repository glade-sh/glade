package apextest

import (
	"slices"
	"testing"
)

// NATIVE platform_collection_getters/org.tsv:142-145,178-181,198-201.
func TestPlatformMapIdentityAndContents(t *testing.T) {
	interpreted, bound := bothTiers(t, map[string]string{
		"MapViews": `@IsTest private class MapViews {
	@IsTest static void pages() {
		PageReference p = new PageReference('/apex/test');
		Map<String,String> params = p.getParameters(), headers = p.getHeaders();
		params.put('p','one');
		headers.put('H','two');
		System.debug((params === p.getParameters()) + ',' + (headers === p.getHeaders()));
		System.debug(p.getParameters().get('p') + ',' + p.getHeaders().get('H'));
	}
	@IsTest static void globalMaps() {
		System.debug((Object) Schema.getGlobalDescribe() === (Object) Schema.getGlobalDescribe());
	}
	@IsTest static void recordTypes() {
		Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
		Integer n = d.getRecordTypeInfosByName().size();
		d.getRecordTypeInfosByName().clear();
		System.debug(d.getRecordTypeInfosByName().size() + ',' + (Account.SObjectType.getDescribe().getRecordTypeInfosByName().size() == n));
	}
}`,
	})
	for tier, got := range map[string]map[string][]string{"interpreted": interpreted, "bound": bound} {
		for method, want := range map[string][]string{
			"pages":       {"false,false", "one,two"},
			"globalMaps":  {"false"},
			"recordTypes": {"0,true"},
		} {
			if !slices.Equal(got[method], want) {
				t.Errorf("%s %s: got %q, want %q", tier, method, got[method], want)
			}
		}
	}
}
