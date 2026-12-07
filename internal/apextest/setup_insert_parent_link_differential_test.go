package apextest

import "testing"

func TestMixedPartialInsertWithRefusalRejectsNonIndexedParentKey(t *testing.T) {
	const probe = `
	@IsTest static void parentLink() {
		PartialInsertProbeState.renameAccounts = true;
		Account parent = new Account(Name = 'Original');
		SObject refused = blank('ChatterExtension');
		Contact child = new Contact(LastName = 'Child', Account = new Account(Name = parent.Name));
		List<Database.SaveResult> saves = Database.insert(new List<SObject>{parent, refused, child}, false, AccessLevel.SYSTEM_MODE);
		Id parentId = saves[0].getId();
		Account savedParent = [SELECT Name FROM Account WHERE Id = :parentId];
		Integer childCount = [SELECT COUNT() FROM Contact WHERE LastName = 'Child'];
		String childStatus = saves[2].isSuccess() ? 'saved' : String.valueOf(saves[2].getErrors()[0].getStatusCode());
		System.assert(false, 'OBS|parent=' + saves[0].isSuccess()
			+ '|refusal=' + saves[1].getErrors()[0].getStatusCode()
			+ '|child=' + childStatus + '|childCount=' + childCount
			+ '|renamed=' + (savedParent.Name == 'Renamed'));
	}
`
	const want = "parent=true|refusal=CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|child=INVALID_FIELD|childCount=0|renamed=true"
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			if got := runPartialInsertProbe(t, api, probe, "parentLink"); got != want {
				t.Fatalf("want %s, got %s", want, got)
			}
		})
	}
}
