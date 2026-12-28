package apextest

import (
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// NATIVE sharing_grants/org.tsv:2-7,9-10 istest 50.0,62.0,67.0,68.0.
// The team and group checks name the same user. A rejected grant must
// leave no team row, even between two valid members in a partial save.
func TestAccountTeamMembership(t *testing.T) {
	const source = `@IsTest private class TeamMembership {
    @IsTest static void community() { check('Customer Community User', false); }
    @IsTest static void plus() { check('Customer Community Plus User', true); }
    @IsTest static void partner() { check('Partner Community User', true); }
    static void check(String profile, Boolean allowed) {
        JgKit.people(profile);
        Account a = new Account(Name='Team');
        insert as system a;
        Id member = JgKit.us.get('portal').Id;
        List<AccountTeamMember> team = new List<AccountTeamMember>();
        for (String key : new List<String>{'plain','portal','src'}) {
            team.add(new AccountTeamMember(AccountId=a.Id, UserId=JgKit.us.get(key).Id,
                TeamMemberRole='Account Manager'));
        }
        team[1].put('AccountAccessLevel','Edit');
        List<Database.SaveResult> saved = Database.insert(team,false,AccessLevel.SYSTEM_MODE);
        System.assertEquals(3,saved.size());
        System.assert(saved[0].isSuccess() && saved[2].isSuccess());
        System.assertEquals(allowed,saved[1].isSuccess());
        if (!allowed) {
            System.assertEquals('OP_WITH_INVALID_USER_TYPE_EXCEPTION',String.valueOf(saved[1].getErrors()[0].getStatusCode()));
            System.assertEquals(null,team[1].Id);
            try {
                insert as system new AccountTeamMember(AccountId=a.Id,UserId=member,TeamMemberRole='Account Manager');
                System.assert(false);
            } catch (DmlException e) {
                System.assertEquals('OP_WITH_INVALID_USER_TYPE_EXCEPTION',String.valueOf(e.getDmlStatusCode(0)));
            }
        }
        System.assertEquals(allowed ? 3 : 2,[SELECT COUNT() FROM AccountTeamMember WHERE AccountId=:a.Id WITH SYSTEM_MODE]);
    }
}`
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		project := sharingProbeProject(t, filepath.Join("testdata", "conformance", "sharing_grants"), api)
		class := filepath.Join(project, "force-app", "main", "default", "classes", "TeamMembership.cls")
		writeFile(t, class, source)
		writeFile(t, class+"-meta.xml", `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		index := loadTestIndex(t, project)
		for _, tier := range []string{"interpreter", "bound"} {
			t.Run(api+"/"+tier, func(t *testing.T) {
				defer vm.SetBoundTier(tier == "bound")()
				report := Run(index, Options{NoDiskCache: true, Parallelism: 1, SelectedClasses: []string{"TeamMembership"}})
				for _, suite := range report.Suites {
					for _, c := range suite.Cases {
						if c.Problem != nil {
							t.Errorf("%s: %s", c.MethodName, c.Problem.Message)
						}
					}
				}
				if summary := report.Summary(); summary.Total != 3 || summary.Passed != 3 {
					t.Fatalf("account teams: %+v", summary)
				}
			})
		}
	}
}
