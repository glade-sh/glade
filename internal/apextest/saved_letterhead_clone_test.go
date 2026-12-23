package apextest

import "testing"

func TestSavedLetterheadPairOutsideLoadedConstructor(t *testing.T) {
	checkLookupBoundary(t, "68.0", plainLookupOrg, "", `
		SObject letterhead = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject();
		letterhead.put('Name', 'Synthetic letterhead');
		SObject second = letterhead.clone(false, false, false, false);
		second.put('Name', 'Second letterhead');
		insert new List<SObject>{letterhead, second};
		SObject loaded = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
		loaded.put('Name', 'Loaded letterhead');
		SObject copy = loaded.clone(false, false, false, false);
		copy.put('Name', 'Copied letterhead');
		insert new List<SObject>{loaded.clone(false, false, false, false), copy};
	`)
}
