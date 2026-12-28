package apextest

import "testing"

// A partial upsert of one record answers a throwing trigger with a failed
// result, as insert, update and a list upsert do (upsert_order thrown rows).
func TestPartialUpsertOfOneRecord(t *testing.T) {
	const root = "force-app/main/default/"
	files := map[string]string{
		"classes/SrLog.cls": `public class SrLog { public static List<String> events = new List<String>(); public static String boom = ''; }`,
		"triggers/SrAccount.trigger": `trigger SrAccount on Account (before insert, after insert, before update, after update) {
			SrLog.events.add('A' + (Trigger.isBefore ? 'B' : 'A') + Trigger.size);
			for (Account a : Trigger.new) {
				if (SrLog.boom == (Trigger.isBefore ? 'before' : 'after') && a.Name == 'x') { Integer z = 1 / 0; }
			}
		}`,
		"classes/SrTest.cls": `@IsTest private class SrTest {
			static void one(String phase, Boolean stored, Boolean byList) {
				Account a = new Account(Name = 'x');
				if (stored) insert a;
				SrLog.boom = phase;
				Database.UpsertResult r = byList ? Database.upsert(new List<Account>{ a }, false)[0] : Database.upsert(a, false);
				SrLog.boom = '';
				System.assertEquals(false, r.isSuccess());
				System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY', String.valueOf(r.getErrors()[0].getStatusCode()));
				System.assertEquals(stored ? 1 : 0, [SELECT COUNT() FROM Account]);
				if (!stored) System.assertEquals(null, a.Id);
				delete [SELECT Id FROM Account];
			}
			@IsTest static void partialUpsert() {
				for (String phase : new List<String>{ 'before', 'after' })
					for (Boolean stored : new List<Boolean>{ false, true })
						for (Boolean byList : new List<Boolean>{ false, true }) one(phase, stored, byList);
			}
			@IsTest static void allOrNoneUpsertThrows() {
				SrLog.boom = 'before';
				try { upsert new Account(Name = 'x'); System.assert(false); } catch (DmlException e) { System.assertEquals(0, e.getDmlIndex(0)); }
			}
		}`,
	}
	src := map[string]string{}
	for name, text := range files {
		src[root+name] = text
		kind := "ApexClass"
		if name[len(name)-1] == 'r' {
			kind = "ApexTrigger"
		}
		src[root+name+"-meta.xml"] = `<` + kind + ` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>62.0</apiVersion><status>Active</status></` + kind + `>`
	}
	inBothTiers(t, func(t *testing.T) {
		run := Run(newConformanceProjectCache(t).index(t, "62.0", src), Options{NoDiskCache: true})
		for _, suite := range run.Suites {
			for _, result := range suite.Cases {
				if result.Status != "pass" {
					t.Errorf("%s: %+v", result.MethodName, result.Problem)
				}
			}
		}
		if run.Summary().Total != 2 {
			t.Fatalf("expected two methods, got %v", run.Summary())
		}
	})
}
