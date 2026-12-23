package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

// Local contract: the heap verifier's incremental count equals its full walk.
// A record loaded with newSObject(null, true) in a helper frame keeps marks
// for its dynamic puts and for clear(); each mark change must be counted.
func TestLoadedRecordHelperWritesKeepHeapCount(t *testing.T) {
	util := `public class SyntheticLoadedHeapUtil {
    public static SObject twoPuts(Schema.SObjectType t) {
        SObject r = t.newSObject(null, true);
        r.put('Name', 'SyntheticA');
        r.put('Description', 'SyntheticB');
        return r;
    }
    public static SObject samePut(Schema.SObjectType t) {
        SObject r = t.newSObject(null, true);
        r.put('Name', 'SyntheticA');
        r.put('Name', 'SyntheticB');
        return r;
    }
    public static SObject putThenClear(Schema.SObjectType t) {
        SObject r = t.newSObject(null, true);
        r.put('Name', 'SyntheticA');
        r.clear();
        return r;
    }
    public static SObject groupPuts() {
        SObject g = PermissionSetGroup.SObjectType.newSObject(null, true);
        g.put('DeveloperName', 'SyntheticGroup');
        g.put('MasterLabel', 'SyntheticGroup');
        return g;
    }
}`
	test := `@IsTest private class SyntheticLoadedHeapTest {
    @IsTest static void twoPuts() { System.assertEquals('SyntheticB', SyntheticLoadedHeapUtil.twoPuts(Account.SObjectType).get('Description')); }
    @IsTest static void samePut() { System.assertEquals('SyntheticB', SyntheticLoadedHeapUtil.samePut(Account.SObjectType).get('Name')); }
    @IsTest static void putThenClear() { System.assertEquals(null, SyntheticLoadedHeapUtil.putThenClear(Account.SObjectType).get('Name')); }
    @IsTest static void groupPuts() { System.assertEquals('SyntheticGroup', new List<SObject>{SyntheticLoadedHeapUtil.groupPuts()}[0].get('MasterLabel')); }
}`
	files := map[string]string{
		"classes/SyntheticLoadedHeapUtil.cls": util,
		"classes/SyntheticLoadedHeapTest.cls": test,
	}
	for _, api := range []string{"50.0", "66.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			status, debug := runPermissionSetProject(t, api, files, nil, []string{"SyntheticLoadedHeapTest"})
			for _, method := range []string{"twoPuts", "samePut", "putThenClear", "groupPuts"} {
				key := "SyntheticLoadedHeapTest." + method
				if status[key] != testreport.StatusPass {
					t.Errorf("%s: status %s, debug %q", method, status[key], debug[key])
				}
			}
		})
	}
}
