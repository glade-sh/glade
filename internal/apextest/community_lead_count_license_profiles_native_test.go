package apextest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const communityLeadCountProfilesBase = "testdata/conformance/community_lead_count_license_profiles"

// communityLeadCountProfilesProject writes the captured probe project at api.
// leadModel and caseModel replace the captured Read sharing models when set.
// extra adds test classes that were not part of the capture.
func communityLeadCountProfilesProject(t *testing.T, api, leadModel, caseModel string, extra map[string]string) string {
	t.Helper()
	const namespace = "http://soap.sforce.com/2006/04/metadata"
	base := communityLeadCountProfilesBase
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	copyTreePlain(t, filepath.Join(base, "project-scratch-def.json"), filepath.Join(root, "config/project-scratch-def.json"))
	meta := filepath.Join(root, "force-app/main/default")
	for object, model := range map[string]string{"Lead": leadModel, "Case": caseModel} {
		dst := filepath.Join(meta, "objects", object, object+".object-meta.xml")
		if model == "" {
			copyTreePlain(t, filepath.Join(base, "project/objects", object, object+".object-meta.xml"), dst)
			continue
		}
		writeFile(t, dst, fmt.Sprintf(`<CustomObject xmlns=%q><sharingModel>%s</sharingModel></CustomObject>`, namespace, model))
	}
	classes := map[string]string{}
	for _, name := range []string{"QsCountSupport", "QsCountProbeTest"} {
		raw, err := os.ReadFile(filepath.Join(base, "project/classes", name+".cls"))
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

func communityLeadCountProfilesMessages(t *testing.T, root, class string) map[string]string {
	t.Helper()
	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 {
		t.Fatalf("expected test class %s, got %+v", class, run.Summary())
	}
	got := map[string]string{}
	for _, c := range run.Suites[0].Cases {
		if c.Problem == nil {
			got[c.MethodName] = "Pass"
			continue
		}
		got[c.MethodName] = "Fail " + c.Problem.Type + ": " + c.Problem.Message
	}
	return got
}

// NATIVE community Lead count by Customer Community, Customer Community Login
// and Customer Community Plus users with Lead and Case on the Read model:
// Database.countQuery on Lead returns 0 under System.runAs in a test before
// API 67, Id-filtered or not, and throws at 67 and 68. Case counts return 0.
func TestCommunityLeadCountLicenseProfilesNative(t *testing.T) {
	path := communityLeadCountProfilesBase + "/org.tsv"
	rows := readNativeTSV(t, path)
	if len(rows) != 7 {
		t.Fatalf("expected 7 API rows, got %d", len(rows))
	}
	for i, row := range rows {
		api := row["api"]
		citation := fmt.Sprintf("NATIVE community-lead-count internal/apextest/%s:%d istest %s", path, i+2, api)
		t.Run(api, func(t *testing.T) {
			t.Log(citation)
			if row["compiled"] != "true" || row["route"] != "istest" {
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
			got := communityLeadCountProfilesMessages(t, communityLeadCountProfilesProject(t, api, "", "", nil), "QsCountProbeTest")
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

// Shapes the capture does not show keep merge-base behavior.
func TestCommunityLeadCountLicenseProfilesMergeBasePins(t *testing.T) {
	const plusLogin = `@isTest private class QsPlusLoginProbeTest {
    @isTest static void plusLogin() { QsCountSupport.observe('plusLogin', 'Customer Community Plus Login User'); }
}`
	const typed = `@isTest private class QsTypedCountTest {
    @isTest static void run() {
        UserRole r = new UserRole(Name = 'Qs Typed Role');
        insert r;
        Profile admin = [SELECT Id FROM Profile WHERE Name = 'System Administrator' LIMIT 1];
        User owner = new User(Alias = 'qstown', Email = 'qstown@example.com', EmailEncodingKey = 'UTF-8', LastName = 'qstown',
            LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', TimeZoneSidKey = 'America/Los_Angeles',
            ProfileId = admin.Id, UserRoleId = r.Id, UserName = 'qstown.typed@example.com');
        insert owner;
        Contact con; Lead ld;
        System.runAs(owner) {
            Account acct = new Account(Name = 'QsTypedAcct'); insert acct;
            con = new Contact(LastName = 'QsTypedCon', AccountId = acct.Id); insert con;
            ld = new Lead(LastName = 'QsTypedLead', Company = 'QsTypedCo'); insert ld;
        }
        Profile p = [SELECT Id FROM Profile WHERE Name = 'Customer Community Login User' LIMIT 1];
        User u = new User(Alias = 'qstprt', Email = 'qstprt@example.com', EmailEncodingKey = 'UTF-8', LastName = 'qstprt',
            LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', TimeZoneSidKey = 'America/Los_Angeles',
            ProfileId = p.Id, ContactId = con.Id, UserName = 'qstprt.typed@example.com');
        insert u;
        String m = 'typed';
        System.runAs(u) {
            Id leadId = ld.Id;
            try { m += '|q=' + [SELECT count() FROM Lead WHERE Id = :leadId]; } catch (Exception e) { m += '|q=E'; }
            try { m += '|all=' + [SELECT count() FROM Lead]; } catch (Exception e) { m += '|all=E'; }
        }
        System.assert(false, m);
    }
}`
	const failPrefix = "Fail System.AssertException: Assertion Failed: "
	for _, tc := range []struct {
		name, api, leadModel, caseModel, class string
		extra                                  map[string]string
		want                                   map[string]string
	}{
		{
			// A namesake profile with a different community license. Merge base
			// lets this profile count the Lead; no native row covers it.
			name: "plus-login-profile", api: "66.0", class: "QsPlusLoginProbeTest",
			extra: map[string]string{"QsPlusLoginProbeTest": plusLogin},
			want:  map[string]string{"plusLogin": failPrefix + "plusLogin|q=0,0,1|all=1"},
		},
		{
			// Lead on ReadWriteTransfer keeps the older Customer Community and Login rule.
			name: "lead-read-write-transfer", api: "66.0", leadModel: "ReadWriteTransfer", class: "QsCountProbeTest",
			want: map[string]string{
				"base":  failPrefix + "base|q=0,0,0|all=0",
				"login": failPrefix + "login|q=0,0,0|all=E",
				"plus":  failPrefix + "plus|q=0,0,E|all=E",
			},
		},
		{
			// Case on ReadWrite with Lead on Read.
			name: "case-read-write", api: "66.0", caseModel: "ReadWrite", class: "QsCountProbeTest",
			want: map[string]string{
				"base":  failPrefix + "base|q=0,0,E|all=0",
				"login": failPrefix + "login|q=0,0,E|all=E",
				"plus":  failPrefix + "plus|q=0,0,E|all=E",
			},
		},
		{
			// Typed static SOQL count is a different route from Database.countQuery.
			name: "typed-static-count", api: "66.0", class: "QsTypedCountTest",
			extra: map[string]string{"QsTypedCountTest": typed},
			want:  map[string]string{"run": failPrefix + "typed|q=E|all=E"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := communityLeadCountProfilesMessages(t, communityLeadCountProfilesProject(t, tc.api, tc.leadModel, tc.caseModel, tc.extra), tc.class)
			if len(got) != len(tc.want) {
				t.Errorf("Glade methods %v, want %v", got, tc.want)
			}
			for method, outcome := range tc.want {
				if got[method] != outcome {
					t.Errorf("%s: Glade=%q, merge base=%q", method, got[method], outcome)
				}
			}
		})
	}
}
