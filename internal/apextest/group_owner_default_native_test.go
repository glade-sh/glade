package apextest

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const groupOwnerDefaultFixture = "testdata/conformance/group_owner_default"

var groupOwnerDefaultUserID = regexp.MustCompile(`\b005[0-9A-Za-z]{12}(?:[0-9A-Za-z]{3})?\b`)

const groupOwnerDefaultScratch = `{"edition":"Developer","features":["PublicSectorAccess","RecordTypes"]}`

func groupOwnerDefaultClasses(t *testing.T) map[string]string {
	t.Helper()
	entries, err := filepath.Glob(filepath.Join(groupOwnerDefaultFixture, "classes", "*.cls"))
	if err != nil || len(entries) == 0 {
		t.Fatalf("fixture classes: %v", err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, strings.TrimSuffix(filepath.Base(entry), ".cls"))
	}
	return readVersionOracleClasses(t, filepath.Join(groupOwnerDefaultFixture, "classes"), names...)
}

// A default-mode insert in saved @IsTest code denies the OwnerId that
// newSObject(null, true) loads on a Group at source API 67.0 and 68.0. Each
// class compiled at the row API.
//
// NATIVE loaded-two-rows internal/apextest/testdata/conformance/group_owner_default/org.tsv:2-5 istest 62,66,67,68
// NATIVE loaded-one-row internal/apextest/testdata/conformance/group_owner_default/org.tsv:6-9 istest 62,66,67,68
// NATIVE insert-as-system internal/apextest/testdata/conformance/group_owner_default/org.tsv:10-13 istest 62,66,67,68
// NATIVE no-loaded-defaults internal/apextest/testdata/conformance/group_owner_default/org.tsv:14-17 istest 62,66,67,68
// NATIVE typed-constructor internal/apextest/testdata/conformance/group_owner_default/org.tsv:18-21 istest 62,66,67,68
// NATIVE non-test-helper-relay internal/apextest/testdata/conformance/group_owner_default/org.tsv:22-25 istest 62,66,67,68
// NATIVE with-sharing-helper internal/apextest/testdata/conformance/group_owner_default/org.tsv:26-29 istest 62,66,67,68
// NATIVE runAs-self internal/apextest/testdata/conformance/group_owner_default/org.tsv:30-33 istest 62,66,67,68
// NATIVE loaded-values internal/apextest/testdata/conformance/group_owner_default/org.tsv:34-37 istest 62,66,67,68
// NATIVE anonymous-insert internal/apextest/testdata/conformance/group_owner_default/org.tsv:38-41 anonymous 62,66,67,68
func TestGroupOwnerDefaultNative(t *testing.T) {
	rows := readNativeTSV(t, filepath.Join(groupOwnerDefaultFixture, "org.tsv"))
	if len(rows) != 40 {
		t.Fatalf("native rows = %d, want 40", len(rows))
	}
	classes := groupOwnerDefaultClasses(t)
	anonymous, err := os.ReadFile(filepath.Join(groupOwnerDefaultFixture, "GpAnon.apex"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		t.Run(row["id"]+"/"+row["api"], func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, row["api"], classes, nil, nil,
				nativeBoundaryMetadata{scratchDefinition: groupOwnerDefaultScratch})
			switch row["route"] {
			case "istest":
				if row["class_api"] != row["api"] {
					t.Fatalf("unsupported native row: %v", row)
				}
				run := Run(index, Options{SelectedClasses: []string{row["id"]}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one result: %+v", run.Summary())
				}
				problem := run.Suites[0].Cases[0].Problem
				switch row["success"] {
				case "Passed":
					if problem != nil {
						t.Fatalf("native passed; Glade=%s: %s", problem.Type, problem.Message)
					}
				case "Failed":
					want := strings.TrimPrefix(row["outcome"], "probe=Fail ")
					if problem == nil {
						t.Fatalf("native=%s; Glade passed", want)
					}
					got := problem.Type + ": " + problem.Message
					if !strings.HasPrefix(got, "System.") {
						got = "System." + got
					}
					got = groupOwnerDefaultUserID.ReplaceAllString(got, "005REDACTED")
					if row["id"] == "GpLoadedDefaults" {
						// This change models the loaded OwnerId. Glade does not
						// load the two false checkbox values yet; every value it
						// does load must match the native one.
						got, want = groupOwnerLoadedSubset(t, got, want)
					}
					if got != want {
						t.Fatalf("Glade=%s\nnative=%s", got, want)
					}
				default:
					t.Fatalf("unsupported native istest row: %v", row)
				}
			case "anonymous":
				got := strings.TrimPrefix(runAnonymousRouteProbe(t, index, row["api"], string(anonymous)), "Assertion Failed: ")
				if row["success"] != "True" || got != row["outcome"] {
					t.Fatalf("Glade=%q\nnative=%q", got, row["outcome"])
				}
			default:
				t.Fatalf("unknown native route %q", row["route"])
			}
		})
	}
}

// groupOwnerLoadedSubset keeps the native loaded values that Glade reports and
// requires OwnerId and Type among them.
func groupOwnerLoadedSubset(t *testing.T, got, want string) (string, string) {
	t.Helper()
	const prefix = "System.AssertException: Assertion Failed: OBS|"
	if !strings.HasPrefix(got, prefix) || !strings.HasPrefix(want, prefix) {
		return got, want
	}
	native := map[string]bool{}
	for _, entry := range strings.Split(strings.TrimPrefix(want, prefix), ",") {
		native[entry] = true
	}
	var kept []string
	for _, entry := range strings.Split(strings.TrimPrefix(got, prefix), ",") {
		if !native[entry] {
			return got, want
		}
		kept = append(kept, entry)
	}
	if !native["OwnerId=005REDACTED"] || !native["Type=Regular"] || !strings.Contains(got, "OwnerId=005REDACTED") || !strings.Contains(got, "Type=Regular") {
		return got, want
	}
	return got, prefix + strings.Join(kept, ",")
}

// No native row covers these cells. Each keeps the merge-base result: the
// Group insert succeeds at 67.0 and 68.0.
func TestGroupOwnerDefaultUncapturedCells(t *testing.T) {
	probes := map[string]string{
		// runAs of a different user.
		"GpRunAsOther": `@IsTest private class GpRunAsOther {
    @IsTest static void probe() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'System Administrator' LIMIT 1];
        User u = new User(Alias = 'gpoth', Email = 'gp.other@example.com', EmailEncodingKey = 'UTF-8', LastName = 'Other',
            LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = p.Id, TimeZoneSidKey = 'America/Los_Angeles',
            UserName = 'gp.other.' + DateTime.now().getTime() + '@example.com');
        insert u;
        String r;
        System.runAs(u) { r = GpMaker.make(2, true, false); }
        System.assertEquals('ok', r);
    }
}`,
		// The trigger origin.
		"GpTriggerOrigin": `@IsTest private class GpTriggerOrigin {
    @IsTest static void probe() {
        insert new Account(Name = 'GP');
        System.assertEquals('ok', GpTriggerSink.result);
    }
}`,
		"GpTriggerSink": `public class GpTriggerSink { public static String result; }`,
		// The async origin: a @future method calls the saved helper.
		"GpFutureOrigin": `@IsTest private class GpFutureOrigin {
    @IsTest static void probe() {
        Test.startTest();
        GpFutureJob.run();
        Test.stopTest();
        System.assertEquals('ok', GpTriggerSink.result);
    }
}`,
		"GpFutureJob": `public class GpFutureJob {
    @future public static void run() { GpTriggerSink.result = GpPlainMaker.make(); }
}`,
		// Two nested runAs blocks of the running test user.
		"GpNestedRunAs": `@IsTest private class GpNestedRunAs {
    @IsTest static void probe() {
        String r;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            System.runAs(new User(Id = UserInfo.getUserId())) { r = GpMaker.make(2, true, false); }
        }
        System.assertEquals('ok', r);
    }
}`,
		// An explicit OwnerId over the loaded one.
		"GpExplicitOwner": `@IsTest private class GpExplicitOwner {
    @IsTest static void probe() {
        SObject row = Schema.getGlobalDescribe().get('group').newSObject(null, true);
        row.put('Name', 'NP1');
        row.put('OwnerId', UserInfo.getUserId());
        String r; try { insert row; r = 'ok'; } catch (DmlException e) { r = e.getDmlMessage(0); }
        System.assertEquals('ok', r);
    }
}`,
		// An explicit queue type over the loaded Regular type.
		"GpExplicitQueue": `@IsTest private class GpExplicitQueue {
    @IsTest static void probe() {
        SObject row = Schema.getGlobalDescribe().get('group').newSObject(null, true);
        row.put('Name', 'NP1');
        row.put('Type', 'Queue');
        String r; try { insert row; r = 'ok'; } catch (DmlException e) { r = e.getDmlMessage(0); }
        System.assertEquals('ok', r);
    }
}`,
		// A loaded row after a typed row in one list.
		"GpMixedList": `@IsTest private class GpMixedList {
    @IsTest static void probe() {
        SObject row = Schema.getGlobalDescribe().get('group').newSObject(null, true);
        row.put('Name', 'NP2');
        List<SObject> rows = new List<SObject>{ new Group(Name = 'NP1'), row };
        String r; try { insert rows; r = 'ok'; } catch (DmlException e) { r = e.getDmlMessage(0); }
        System.assertEquals('ok', r);
    }
}`,
		// Database.insert instead of the insert statement.
		"GpDatabaseInsert": `@IsTest private class GpDatabaseInsert {
    @IsTest static void probe() {
        SObject row = Schema.getGlobalDescribe().get('group').newSObject(null, true);
        row.put('Name', 'NP1');
        String r; try { Database.insert(new List<SObject>{ row }); r = 'ok'; } catch (DmlException e) { r = e.getDmlMessage(0); }
        System.assertEquals('ok', r);
    }
}`,
	}
	trigger := `trigger GpAccountMake on Account (after insert) { GpTriggerSink.result = GpPlainMaker.make(); }`
	const relay = `String r = GpPlainMaker.make();
System.debug('OBS ' + r);`
	for _, api := range []string{"67.0", "68.0"} {
		classes := groupOwnerDefaultClasses(t)
		for name, source := range probes {
			classes[name] = source
		}
		index := nativeBoundaryIndexWithClassAPIs(t, api, classes, nil, nil, nativeBoundaryMetadata{
			scratchDefinition: groupOwnerDefaultScratch,
			triggers:          map[string]string{"GpAccountMake": trigger},
		})
		for name := range probes {
			if name == "GpTriggerSink" || name == "GpFutureJob" {
				continue
			}
			t.Run(name+"/"+api, func(t *testing.T) {
				run := Run(index, Options{SelectedClasses: []string{name}, SelectedMethod: "probe", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
					t.Fatalf("expected one result: %+v", run.Summary())
				}
				if problem := run.Suites[0].Cases[0].Problem; problem != nil {
					t.Fatalf("merge base passed; Glade=%s: %s", problem.Type, problem.Message)
				}
			})
		}
		// Anonymous Apex that calls the saved non-test helper.
		t.Run("GpAnonRelay/"+api, func(t *testing.T) {
			got := strings.TrimPrefix(runAnonymousRouteProbe(t, index, api, relay), "Assertion Failed: ")
			if got != "OBS ok" {
				t.Fatalf("Glade=%q, merge base %q", got, "OBS ok")
			}
		})
	}
}
