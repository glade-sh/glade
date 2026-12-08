package apextest

import (
	"os"
	"path/filepath"
	"testing"
)

func runG2pVisibilityRegression(t *testing.T, name, source string) {
	t.Helper()
	fixture := filepath.Join("testdata", "conformance", "g2p_runas_filtered_query_visibility", "project")
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(fixture)); err != nil {
		t.Fatal(err)
	}
	class := filepath.Join(root, "force-app", "main", "default", "classes", name+".cls")
	writeFile(t, class, source)
	writeFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></ApexClass>`)
	index := loadTestIndex(t, root)
	if index.HasErrors() {
		t.Fatalf("index diagnostics: %v", index.Diagnostics)
	}
	run := Run(index, Options{SelectedClasses: []string{name}, NoDiskCache: true, Parallelism: 1})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one test: %+v", run.Summary())
	}
	if problem := run.Suites[0].Cases[0].Problem; problem != nil {
		t.Fatalf("%s: %s", problem.Type, problem.Message)
	}
}

func TestContactAccessRevokedWhenGroupMembershipIsDeleted(t *testing.T) {
	runG2pVisibilityRegression(t, "ContactGroupRevocationTest", `
@IsTest
private with sharing class ContactGroupRevocationTest {
    @TestSetup static void seed() {
        G2pFix.seedUsers();
    }

    @IsTest static void membershipRevocation() {
        G2pFix.Seed rows = new G2pFix.Seed();
        User member = G2pFix.user('G2p Member');
        Id groupId = G2pFix.groupId();
        AccountShare share = G2pFix.grant(rows.parent, groupId, 'Read');
        GroupMember membership = [SELECT Id FROM GroupMember WHERE GroupId = :groupId AND UserOrGroupId = :member.Id];
        System.runAs(member) {
            verifyAccess(rows, true);
        }
        System.runAs(new User(Id = UserInfo.getUserId())) {
            delete membership;
        }
        System.assertEquals(1, [SELECT COUNT() FROM AccountShare WHERE Id = :share.Id]);
        System.runAs(member) {
            verifyAccess(rows, false);
        }
    }

    static void verifyAccess(G2pFix.Seed rows, Boolean shared) {
        Integer expected = shared ? 1 : 0;
        System.assertEquals(expected, [SELECT COUNT() FROM Account WHERE Id = :rows.parent], 'Account access');
        System.assertEquals(expected, [SELECT COUNT() FROM Contact WHERE Id = :rows.child], 'Contact access');
        Flow.Interview flow = Flow.Interview.createInterview('G2pGetWithSharing',
            new Map<String, Object>{'contactId' => (String) rows.child});
        flow.start();
        System.assertEquals(shared ? (String) rows.child : null, flow.getVariableValue('foundId'), 'Flow Get Records');
        Contact probe = new Contact(FirstName = 'Selected', LastName = 'Probe Match',
            Email = 'selected.match@example.invalid', AccountId = rows.parent);
        Integer matches = 0;
        for (Datacloud.FindDuplicatesResult result : Datacloud.FindDuplicates.findDuplicates(new List<Contact>{probe})) {
            for (Datacloud.DuplicateResult duplicate : result.getDuplicateResults()) {
                for (Datacloud.MatchResult match : duplicate.getMatchResults()) {
                    matches += match.getMatchRecords().size();
                }
            }
        }
        System.assertEquals(expected, matches, 'Duplicate matches');
    }
}
`)
}
