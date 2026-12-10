package apextest

import (
	"path/filepath"
	"testing"
)

func TestSavedTestKeepsScratchCountryAfterSourceSeal(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	definition := filepath.Join(root, "config", "project-scratch-def.json")
	writeFile(t, definition, `{"edition":"Developer","country":"GB"}`)
	writeFile(t, filepath.Join(root, "force-app", "classes", "CountrySnapshotTest.cls"), `
@IsTest private class CountrySnapshotTest {
    @IsTest static void keepsCountry() {
        System.assertEquals('GB', [SELECT Country FROM Organization LIMIT 1].Country);
        System.assertEquals('en_GB', UserInfo.getLocale());
    }
}`)
	replaced := false
	run := Run(loadTestIndex(t, root), Options{
		NoDiskCache: true,
		Parallelism: 1,
		Progress: func(event TestProgress) {
			if event.Event == "compile_done" && event.Status == "pass" && !replaced {
				writeFile(t, definition, `{"edition":"Developer","country":"DE"}`)
				replaced = true
			}
		},
	})
	if !replaced {
		t.Fatal("test run did not reach the sealed generation")
	}
	if run.Summary().Passed != 1 {
		t.Fatalf("sealed scratch defaults changed: %s", testreportRunDetails(run))
	}
}
