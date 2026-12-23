package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	communityLeadCountSharingBase  = "testdata/conformance/community_lead_count_sharing_origin"
	communityLeadCountSharingRelay = "testdata/conformance/community_lead_count_sharing_relay"
)

// communityLeadCountSharingProject writes the probe project captured in base
// at api, with every class at that API. extra adds test classes that were not
// part of the capture.
func communityLeadCountSharingProject(t *testing.T, base, api string, extra map[string]string) string {
	t.Helper()
	const namespace = "http://soap.sforce.com/2006/04/metadata"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	copyTreePlain(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"))
	meta := filepath.Join(root, "force-app/main/default")
	for _, object := range []string{"Lead", "Case"} {
		copyTreePlain(t, filepath.Join(base, "project/objects", object, object+".object-meta.xml"), filepath.Join(meta, "objects", object, object+".object-meta.xml"))
	}
	classes := map[string]string{}
	entries, err := os.ReadDir(filepath.Join(base, "project/classes"))
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name, ok := strings.CutSuffix(entry.Name(), ".cls")
		if !ok {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(base, "project/classes", entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		classes[name] = string(raw)
	}
	for name, body := range extra {
		classes[name] = body
	}
	for name, body := range classes {
		writeFile(t, filepath.Join(meta, "classes", name+".cls"), body)
		writeFile(t, filepath.Join(meta, "classes", name+".cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns=%q><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, namespace, api))
	}
	return root
}

// NATIVE community-lead-count-sharing: Database.countQuery on Lead by
// Customer Community Login and Customer Community Plus users under
// System.runAs in a test, with Lead and Case on the Read model and one or
// three administrator-owned Leads, before API 67:
//   - a with sharing or inherited sharing class, and a class with no keyword
//     called from the test, count 0, unfiltered, Id-filtered by literal or by
//     bind (WxShareProbe, WxRowsProbe);
//   - a without sharing class counts 1 (WxShareProbe), also with a bound Id,
//     when a with sharing class calls it, and as the caller of an inherited
//     sharing class; a with sharing class called by a without sharing class
//     counts 0 (WyRelayProbe);
//   - a Queueable or @future job with no keyword, enqueued inside runAs and run
//     at Test.stopTest, counts 1 (WxOriginProbe), and 1 through an inherited
//     sharing class but 0 through a with sharing class (WyAsyncProbe);
//   - a statement of the runAs block itself counts 0 even in a without
//     sharing test class, at 50.0-61.0 (WyHelperProbe) and 62.0-66.0
//     (WyHelperLateProbe).
//
// Each probe asserts a fixed value, so Pass means native equals it and the
// Fail text carries the native value.
func TestCommunityLeadCountSharingOriginNative(t *testing.T) {
	communityLeadCountSharingReplay(t, communityLeadCountSharingBase, 12)
	communityLeadCountSharingReplay(t, communityLeadCountSharingRelay, 13)
}

func communityLeadCountSharingReplay(t *testing.T, base string, rowCount int) {
	t.Helper()
	path := base + "/org.tsv"
	rows := readNativeTSV(t, path)
	if len(rows) != rowCount {
		t.Fatalf("%s: expected %d capture rows, got %d", path, rowCount, len(rows))
	}
	for i, row := range rows {
		id, api := row["id"], row["api"]
		citation := fmt.Sprintf("NATIVE community-lead-count-sharing internal/apextest/%s:%d istest %s", path, i+2, api)
		t.Run(filepath.Base(base)+"/"+id+"/"+api, func(t *testing.T) {
			t.Log(citation)
			if row["compiled"] != "true" || row["route"] != "istest" || row["class_api"] != api {
				t.Fatalf("%s: unexpected capture row %+v", citation, row)
			}
			want := map[string]string{}
			for _, part := range strings.Split(row["outcome"], "; ") {
				method, outcome, ok := strings.Cut(part, "=")
				if !ok {
					t.Fatalf("%s: bad outcome part %q", citation, part)
				}
				want[method] = outcome
			}
			got := communityLeadCountProfilesMessages(t, communityLeadCountSharingProject(t, base, api, nil), id+"Test")
			if len(got) != len(want) {
				t.Errorf("%s: Glade methods %v, native methods %v", citation, got, want)
			}
			for method, outcome := range want {
				if got[method] != outcome {
					t.Errorf("%s %s: Glade=%q native=%q", citation, method, got[method], outcome)
				}
			}
		})
	}
}

// Shapes the sharing capture does not show keep merge-base behavior: the
// Customer Community User profile in a without sharing class or an async
// job at API 66, and every profile on those routes at API 67.
func TestCommunityLeadCountSharingOriginMergeBasePins(t *testing.T) {
	const probe = `@isTest private class WxPinProbeTest {
    static String share(String profileName) {
        User u = WxSeed.portalUser(profileName, 1);
        Id lid = WxSeed.leadIds[0];
        String m;
        System.runAs(u) { m = WxWithoutCounter.run(lid); }
        return m;
    }
    static String async(String profileName, Boolean future) {
        User u = WxSeed.portalUser(profileName, 1);
        Id lid = WxSeed.leadIds[0];
        String m;
        System.runAs(u) {
            Test.startTest();
            if (future) WxCountJob.later(lid); else System.enqueueJob(new WxCountJob(lid));
            try { Test.stopTest(); m = 'none'; } catch (WxSignalException e) { m = e.getMessage(); } catch (Exception e) { m = 'X:' + e.getTypeName(); }
        }
        return m;
    }
    @isTest static void withoutBase() { System.assert(false, share('Customer Community User')); }
    @isTest static void queueBase() { System.assert(false, async('Customer Community User', false)); }
    @isTest static void futureBase() { System.assert(false, async('Customer Community User', true)); }
    @isTest static void withoutLogin() { System.assert(false, share('Customer Community Login User')); }
    @isTest static void queuePlus() { System.assert(false, async('Customer Community Plus User', false)); }
}`
	const failPrefix = "Fail System.AssertException: Assertion Failed: "
	for _, tc := range []struct {
		api  string
		want map[string]string
	}{
		{
			// Before API 67 the Customer Community User keeps the empty count
			// in every sharing context; only Login and Plus were captured.
			// The Login and Plus methods at 66.0 are native rows, checked by
			// TestCommunityLeadCountSharingOriginNative.
			api: "66.0",
			want: map[string]string{
				"withoutBase": failPrefix + "q=0|all=0",
				"queueBase":   failPrefix + "q=0|all=0",
				"futureBase":  failPrefix + "q=0|all=0",
			},
		},
		{
			// API 67 was not captured on these routes: the license denies Lead
			// for every profile.
			api: "67.0",
			want: map[string]string{
				"withoutBase":  failPrefix + "q=E|all=E",
				"queueBase":    failPrefix + "q=E|all=E",
				"futureBase":   failPrefix + "q=E|all=E",
				"withoutLogin": failPrefix + "q=E|all=E",
				"queuePlus":    failPrefix + "q=E|all=E",
			},
		},
	} {
		t.Run(tc.api, func(t *testing.T) {
			got := communityLeadCountProfilesMessages(t, communityLeadCountSharingProject(t, communityLeadCountSharingBase, tc.api, map[string]string{"WxPinProbeTest": probe}), "WxPinProbeTest")
			for method, outcome := range tc.want {
				if got[method] != outcome {
					t.Errorf("%s: Glade=%q, want %q", method, got[method], outcome)
				}
			}
		})
	}
}
