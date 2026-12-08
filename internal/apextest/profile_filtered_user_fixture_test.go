package apextest

import (
	"encoding/json"
	"os"
	"testing"
)

func TestProfileFilteredUserFixture(t *testing.T) {
	const source = `@IsTest
private class ProfileFilteredUserTest {
    private static List<User> eligibleUsers(Set<String> eligible) {
        return [SELECT Id FROM User WHERE Profile.Name IN :eligible];
    }

    @IsTest static void absentProfileHasNoOwner() {
        List<User> users = eligibleUsers(new Set<String>{'SampleAbsentProfile'});
        System.assertEquals(0, users.size());
        try {
            Id owner = users[0].Id;
            System.assert(false, 'Expected index zero to throw on an empty result');
        } catch (ListException e) {
            System.assert(e.getMessage().contains('0'));
        }
    }

    @IsTest static void migrationFixtureAssignsEligibleOwner() {
        Account account = ProfileFilteredUserMigrationFixture.accountWithEligibleOwner();
        System.assertEquals(UserInfo.getUserId(), account.OwnerId);
    }
}`
	const fixturePath = "testdata/conformance/profile_filtered_user/project/" +
		"force-app/main/default/classes/ProfileFilteredUserMigrationFixture.cls"
	fixture, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatal(err)
	}
	run := runCompileGateRow(t, "67.0", map[string]string{
		"ProfileFilteredUserTest":             source,
		"ProfileFilteredUserMigrationFixture": string(fixture),
	}, nil)
	if summary := run.Summary(); summary.Total != 2 || summary.Passed != 2 {
		data, _ := json.Marshal(run)
		t.Fatalf("profile-filtered user fixture: %s", data)
	}
}
