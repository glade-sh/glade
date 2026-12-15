package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// All three captures have the same scratch settings and the same full outcome
// at every API. See docs/native-evidence/seed_country_defaults/capture.md for the source rows.
func TestSeedCountryDefaultsNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance")
	raw, err := os.ReadFile(filepath.Join(dir, "seed_country_defaults", "native.json"))
	if err != nil {
		t.Fatal(err)
	}
	var outcomes []vmCoreNativeObservation
	if err := json.Unmarshal(raw, &outcomes); err != nil {
		t.Fatal(err)
	}
	if len(outcomes) != 1 || len(outcomes[0].Debug) != 1 {
		t.Fatal("expected one saved test and one native debug line")
	}
	want := outcomes[0]
	// The VM sink receives messages before the Apex log escapes pipes.
	payload, ok := strings.CutPrefix(want.Debug[0], "OBS&#124;")
	if !ok {
		t.Fatal("missing native observation marker")
	}
	want.Debug = []string{"OBS|" + payload}
	dependency := filepath.Join(dir, "scratch_country_locale_no", "project", "force-app", "main", "default", "classes", "CountryLocaleProbe.cls")
	const definition = `{"edition":"Developer","features":["EnableSetPasswordInApi"],"settings":{"lightningExperienceSettings":{"enableS1DesktopEnabled":true}}}`
	const testClass = `@IsTest private class SeedCountryTest {
		@IsTest static void probe() {
			User userWithoutCountry = new User();
			System.assertEquals(null, userWithoutCountry.Country);
			User userWithCountry = new User(Country = 'GB');
			System.assertEquals('GB', userWithCountry.Country);
			System.debug('OBS|' + JSON.serialize(CountryLocaleProbe.observe()));
		}
	}`
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			runVMCoreSavedTest(t, "SeedCountryTest.cls", []byte(testClass), []byte(definition), api, want, dependency)
		})
	}
}
