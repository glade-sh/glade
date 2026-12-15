package apextest

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

const calendarFixture = "testdata/conformance/configured_user_clock"

func calendarSettingsFixture(t *testing.T, api string) string {
	t.Helper()
	root := t.TempDir()
	err := filepath.WalkDir(filepath.Join(calendarFixture, "project"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(filepath.Join(calendarFixture, "project"), path)
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		data := string(raw)
		if strings.HasSuffix(path, ".cls-meta.xml") {
			data = strings.ReplaceAll(data, "67.0", api)
		}
		writeFile(t, filepath.Join(root, rel), data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"sourceApiVersion":%q,"packageDirectories":[{"path":"force-app","default":true}]}`, api))
	return root
}

func TestConfiguredUserClockNativeConformance(t *testing.T) {
	f, err := os.Open(filepath.Join(calendarFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 9 || strings.Join(rows[0], ",") != "api,case,value" {
		t.Fatalf("incomplete native clock matrix: %d rows", len(rows)-1)
	}
	methods := []string{"adminDefaults", "berlin", "german", "utc"}
	seen := make(map[string]map[string]bool)
	for _, r := range rows[1:] {
		if seen[r[0]] == nil {
			seen[r[0]] = make(map[string]bool)
		}
		if seen[r[0]][r[1]] {
			t.Fatalf("duplicate native clock cell: %s/%s", r[0], r[1])
		}
		seen[r[0]][r[1]] = true
	}
	for _, api := range []string{"62.0", "67.0"} {
		if seen[api] == nil {
			t.Fatalf("missing baseline clock API %s", api)
		}
	}
	for api, cases := range seen {
		for _, method := range methods {
			if !cases[method] {
				t.Fatalf("missing native clock cell: %s/%s", api, method)
			}
		}
	}
	for _, r := range rows[1:] {
		var values []string
		if err := json.Unmarshal([]byte(r[2]), &values); err != nil {
			t.Fatal(err)
		}
		modes := []string{"configured", "runAs"}
		if r[1] == "adminDefaults" {
			modes = []string{"unset"}
		}
		for _, mode := range modes {
			t.Run(r[0]+"/"+r[1]+"/"+mode, func(t *testing.T) {
				root := calendarSettingsFixture(t, r[0])
				clock := strings.Replace(values[0], " ", "T", 1) + "Z"
				settings := fmt.Sprintf("test:\n  clock:\n    start: '%s'\n", clock)
				if mode == "configured" {
					settings += fmt.Sprintf("  user:\n    timeZone: %s\n    locale: %s\n    language: %s\n    defaultCurrencyIsoCode: %s\n", values[1], values[2], values[3], values[4])
				} else {
					settings += "  user:\n    timeZone: America/Los_Angeles\n    locale: en_US\n"
				}
				if mode == "unset" {
					settings = ""
				}
				writeFile(t, filepath.Join(root, "glade.yml"), settings)
				path := filepath.Join(root, "force-app/main/default/classes/CalendarSettingsObservation.cls")
				raw, _ := os.ReadFile(path)
				source := string(raw)
				if mode == "configured" {
					source = strings.ReplaceAll(source, "System.runAs(user('Europe/Berlin'))", "")
					source = strings.ReplaceAll(source, "System.runAs(user('GMT'))", "")
					source = strings.ReplaceAll(source, "System.runAs(u)", "")
				}
				source = strings.ReplaceAll(source, "System.assert(false,'CALENDAR_ROW|'+", "System.assertEquals('"+r[2]+"',")
				writeFile(t, path, source)
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"CalendarSettingsObservation"}, SelectedMethod: r[1], NoDiskCache: true})
				if s := run.Summary(); s.Total != 1 || s.Passed != 1 {
					data, _ := json.Marshal(run)
					t.Fatalf("native %s: %s", r[2], data)
				}
			})
		}
	}
}

// Replay each named test at its captured UTC instant. The fixture signals its
// observation with an assertion, so compare the original failure verbatim.
func TestConfiguredUserClockCaptureReplay(t *testing.T) {
	rows, err := readTSV(filepath.Join(calendarFixture, "native-calendar.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	const methodCount = 3
	const versionCount = 68 - 50 + 1
	if len(rows) != 1+methodCount*versionCount {
		t.Fatalf("got %d native rows, want %d", len(rows)-1, methodCount*versionCount)
	}
	payloads := make(map[[2]string]string)
	for _, row := range rows[1:] {
		if len(row) != 3 {
			t.Fatalf("malformed native row %q", row)
		}
		payloads[[2]string{row[0], row[1]}] = row[2]
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		for _, method := range []string{"berlin", "german", "utc"} {
			t.Run(api+"/"+method, func(t *testing.T) {
				payload, ok := payloads[[2]string{api, method}]
				if !ok {
					t.Fatal("missing native observation")
				}
				var values []string
				if err := json.Unmarshal([]byte(payload), &values); err != nil || len(values) != 20 {
					t.Fatalf("invalid native calendar row %s", payload)
				}
				root := calendarSettingsFixture(t, api)
				start := strings.Replace(values[0], " ", "T", 1) + "Z"
				writeFile(t, filepath.Join(root, "glade.yml"), "test:\n  clock:\n    start: '"+start+"'\n")
				const class = "CalendarSettingsObservation"
				run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, SelectedMethod: method, NoDiskCache: true})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one named result, got %+v", run.Summary())
				}
				got := run.Suites[0].Cases[0]
				if got.ClassName != class || got.MethodName != method || got.Status != testreport.StatusFail || got.Problem == nil || got.Problem.Type != "System.AssertException" {
					t.Fatalf("unexpected calendar observation %+v", got)
				}
				if want := "Assertion Failed: CALENDAR_ROW|" + payload; got.Problem.Message != want {
					t.Fatalf("got %q, want %q", got.Problem.Message, want)
				}
			})
		}
	}
}

func TestConfiguredUserClockIsolation(t *testing.T) {
	root := calendarSettingsFixture(t, "67.0")
	// Source stays identical across settings changes so compiled runtime reuse is exercised.
	// Like the native observation (ORG-RUN.txt), DML and queries use system mode
	// so field permissions do not mask the calendar behavior.
	source := `@IsTest private class CalendarSettingsObservation {
  static String initialized=String.valueOf(Date.today());
  @TestSetup static void setup(){System.assertEquals(String.valueOf(Date.today()),initialized);}
  @IsTest static void defaultsFirst(){check(false);}
  @IsTest static void defaultsSecond(){check(false);}
  @IsTest static void configuredFirst(){check(true);}
  @IsTest static void configuredSecond(){check(true);}
  static void check(Boolean configured){
   System.assertEquals(configured?'Europe/Berlin':'America/Los_Angeles',UserInfo.getTimeZone().getID());
   System.assertEquals(configured?'2026-05-05':'2026-05-13',String.valueOf(Date.today()));
   System.assertEquals(configured?'2026-05-05':'2026-05-13',initialized);
   System.assertEquals(configured?'2026-05-04 22:30:00':'2026-05-13 12:00:00',Datetime.now().formatGmt('yyyy-MM-dd HH:mm:ss'));
   System.assertEquals(configured?'EUR':'USD',UserInfo.getDefaultCurrency());
   System.assertEquals(configured?'de_DE':'en_US',UserInfo.getLocale());
   System.assertEquals(configured?'de':'en_US',UserInfo.getLanguage());
   User current=[SELECT TimeZoneSidKey,LocaleSidKey,LanguageLocaleKey,DefaultCurrencyIsoCode FROM User WHERE Id=:UserInfo.getUserId()];
   System.assertEquals(UserInfo.getTimeZone().getID(),current.TimeZoneSidKey);
   System.assertEquals(UserInfo.getLocale(),current.LocaleSidKey);
   System.assertEquals(UserInfo.getLanguage(),current.LanguageLocaleKey);
   if(configured)System.assertEquals('EUR',current.DefaultCurrencyIsoCode);
   insert as system new List<CalendarObservation__c>{new CalendarObservation__c(Name='Current',Day__c=Date.today()),new CalendarObservation__c(Name='Tomorrow',Day__c=Date.today().addDays(1)),new CalendarObservation__c(Name='Following',Day__c=Date.today().addDays(7))};
   System.assertEquals(2,[SELECT COUNT() FROM CalendarObservation__c WHERE Day__c=THIS_WEEK WITH SYSTEM_MODE]);
   System.assertEquals(1,[SELECT COUNT() FROM CalendarObservation__c WHERE Day__c=NEXT_WEEK WITH SYSTEM_MODE]);
  }
 }`
	writeFile(t, filepath.Join(root, "force-app/main/default/classes/CalendarSettingsObservation.cls"), source)
	for _, tc := range []struct{ settings, filter string }{
		{"", "defaults"},
		{"test:\n  user:\n    timeZone: Europe/Berlin\n    locale: de_DE\n    language: de\n    defaultCurrencyIsoCode: EUR\n  clock:\n    start: '2026-05-05T00:30:00+02:00'\n", "configured"},
		{"", "defaults"},
	} {
		writeFile(t, filepath.Join(root, "glade.yml"), tc.settings)
		index := loadTestIndex(t, root)
		for i := 0; i < 2; i++ {
			run := Run(index, Options{Filter: tc.filter})
			if summary := run.Summary(); summary.Total != 2 || summary.Passed != 2 {
				data, _ := json.Marshal(run)
				t.Fatalf("settings %q run %d: %s", tc.settings, i, data)
			}
		}
	}
}
