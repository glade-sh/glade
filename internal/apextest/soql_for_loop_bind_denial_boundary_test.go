package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Shapes outside the soql_for_loop_bind_denial capture keep their existing
// exception. No native row covers a SOQL for-loop whose only bind is in
// LIMIT, or a user-mode loop at an API below 50.0, so these pin the
// merge-base result. At 49.0 Glade does not enforce WITH USER_MODE on this
// query at all; that is merge-base behavior, not a modeled rule.
func TestSOQLForLoopBindFieldDenialUncapturedShapesKeepMergeBase(t *testing.T) {
	const missing = "System.QueryException|No such column 'Phase__c' on entity 'TvLog__c'. If you are attempting to use a custom field, be sure to append the '__c' after the custom field name. Please reference your WSDL or the describe call for the appropriate names.|{TvLog__c={Phase__c}}"
	const probe = `@IsTest
private class TvLoopEdgeTest {
    static String describe(Exception e) {
        String s = e.getTypeName() + '|' + e.getMessage();
        if (e instanceof QueryException) {
            s += '|' + ((QueryException) e).getInaccessibleFields();
        }
        return s;
    }
    @IsTest static void loopLimitBind() {
        Integer lim = 5;
        String s;
        try {
            Integer n = 0;
            for (TvLog__c r : [SELECT Name, Phase__c FROM TvLog__c LIMIT :lim]) { n++; }
            s = 'OK|' + n;
        } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopLimitBind|' + s);
    }
    @IsTest static void loopUserMode() {
        String s;
        try { s = 'OK|' + TvLoop.loopUserMode('k%'); } catch (Exception e) { s = describe(e); }
        System.assert(false, 'TV|loopUserMode|' + s);
    }
}
`
	const meta = `<?xml version="1.0" encoding="UTF-8"?>
<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata">
    <apiVersion>API</apiVersion>
    <status>Active</status>
</ApexClass>
`
	assertion := "System.AssertException: Assertion Failed: TV|"
	cases := []struct {
		api    string
		method string
		want   string
	}{
		{"67.0", "loopLimitBind", assertion + "loopLimitBind|" + missing},
		{"68.0", "loopLimitBind", assertion + "loopLimitBind|" + missing},
		// Saved at 49.0, it runs at 50.0 (docs/RELEASE_POLICY.md): org.tsv:2.
		{"49.0", "loopUserMode", assertion + "loopUserMode|System.QueryException|Variable does not exist: tmpVar1|{}"},
	}
	for _, tc := range cases {
		t.Run(tc.api+"/"+tc.method, func(t *testing.T) {
			root := flowObserverProject(t, filepath.Join(soqlForLoopBindFixture, "project"), tc.api)
			classes := filepath.Join(root, "force-app", "main", "default", "classes")
			writeFile(t, filepath.Join(classes, "TvLoopEdgeTest.cls"), probe)
			writeFile(t, filepath.Join(classes, "TvLoopEdgeTest.cls-meta.xml"), strings.ReplaceAll(meta, "API", tc.api))
			report := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"TvLoopEdgeTest"}, SelectedMethod: tc.method, NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("expected one result, got %+v", report.Summary())
			}
			result := report.Suites[0].Cases[0]
			got := "Pass"
			if result.Problem != nil {
				got = result.Problem.Type + ": " + result.Problem.Message
			}
			if got != tc.want {
				t.Fatalf("got  %q\nwant %q", got, tc.want)
			}
		})
	}
}

// No native row covers a call chain whose classes run at different API
// versions: every capture ran the caller and the loop class at one API. A
// mixed chain therefore keeps the merge-base missing-column exception, even
// when the loop class itself runs at 67.0 or 68.0. Same-API chains are the
// loop_probe and anon_helper_loop_bind rows.
func TestSOQLForLoopBindFieldDenialMixedAPIRelayKeepsMergeBase(t *testing.T) {
	const missing = "System.QueryException|No such column 'Phase__c' on entity 'TvLog__c'. If you are attempting to use a custom field, be sure to append the '__c' after the custom field name. Please reference your WSDL or the describe call for the appropriate names."
	const relay = `public class TvRelayHop {
    public static Integer hop(String p) { return TvLoop.loopBind(p); }
}
`
	const probe = `@IsTest
private class TvRelayProbeTest {
    @IsTest static void direct() {
        String s;
        try { s = 'OK|' + TvLoop.loopBind('k%'); } catch (QueryException e) {
            s = e.getTypeName() + '|' + e.getMessage() + '|' + e.getInaccessibleFields();
        }
        System.assert(false, 'TV|direct|' + s);
    }
    @IsTest static void viaHop() {
        String s;
        try { s = 'OK|' + TvRelayHop.hop('k%'); } catch (QueryException e) {
            s = e.getTypeName() + '|' + e.getMessage() + '|' + e.getInaccessibleFields();
        }
        System.assert(false, 'TV|viaHop|' + s);
    }
}
`
	const meta = `<?xml version="1.0" encoding="UTF-8"?>
<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata">
    <apiVersion>API</apiVersion>
    <status>Active</status>
</ApexClass>
`
	assertion := "System.AssertException: Assertion Failed: TV|"
	cases := []struct {
		name            string
		testAPI, hopAPI string
		loopAPI         string
		method          string
	}{
		{"test60_loop68", "60.0", "60.0", "68.0", "direct"},
		{"test60_loop67", "60.0", "60.0", "67.0", "direct"},
		{"test68_hop60_loop68", "68.0", "60.0", "68.0", "viaHop"},
		{"test67_hop66_loop67", "67.0", "66.0", "67.0", "viaHop"},
		{"test68_hop67_loop68", "68.0", "67.0", "68.0", "viaHop"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := flowObserverProject(t, filepath.Join(soqlForLoopBindFixture, "project"), tc.loopAPI)
			classes := filepath.Join(root, "force-app", "main", "default", "classes")
			writeFile(t, filepath.Join(classes, "TvRelayHop.cls"), relay)
			writeFile(t, filepath.Join(classes, "TvRelayHop.cls-meta.xml"), strings.ReplaceAll(meta, "API", tc.hopAPI))
			writeFile(t, filepath.Join(classes, "TvRelayProbeTest.cls"), probe)
			writeFile(t, filepath.Join(classes, "TvRelayProbeTest.cls-meta.xml"), strings.ReplaceAll(meta, "API", tc.testAPI))
			report := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"TvRelayProbeTest"}, SelectedMethod: tc.method, NoDiskCache: true, Parallelism: 1})
			if len(report.Suites) != 1 || len(report.Suites[0].Cases) != 1 {
				t.Fatalf("expected one result, got %+v", report.Summary())
			}
			result := report.Suites[0].Cases[0]
			got := "Pass"
			if result.Problem != nil {
				got = result.Problem.Type + ": " + result.Problem.Message
			}
			if want := assertion + tc.method + "|" + missing + "|{TvLog__c={Phase__c}}"; got != want {
				t.Fatalf("got  %q\nwant %q", got, want)
			}
		})
	}
	// An anonymous caller at another API than the loop class.
	t.Run("anonymous60_loop68", func(t *testing.T) {
		root := flowObserverProject(t, filepath.Join(soqlForLoopBindFixture, "project"), "68.0")
		source, err := os.ReadFile(filepath.Join(soqlForLoopBindFixture, "anon_helper_loop_bind.apex"))
		if err != nil {
			t.Fatal(err)
		}
		got := runAnonymousRouteProbe(t, loadTestIndex(t, root), "60.0", string(source))
		if want := "Assertion Failed: OBS " + missing; got != want {
			t.Fatalf("got  %q\nwant %q", got, want)
		}
	})
}
