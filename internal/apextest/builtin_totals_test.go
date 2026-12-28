package apextest

import (
	"strings"
	"testing"
)

// builtinTotalClass saves the products of an opportunity, whose Amount the
// platform keeps without a roll-up summary field.
// Stored amounts follow v0.5.3. The repeated trigger runs on partial saves
// follow parents_and_totals_rows/org.tsv TprBuiltinT.refusedLine.
const builtinTotalClass = `@IsTest
private class BuiltinTotalTest {
    static Opportunity o; static PricebookEntry e; static List<String> out = new List<String>();
    static void ready() {
        Id book = Test.getStandardPricebookId();
        Product2 p = new Product2(Name = 'p', IsActive = true); insert p;
        e = new PricebookEntry(Pricebook2Id = book, Product2Id = p.Id, UnitPrice = 1, IsActive = true); insert e;
        o = new Opportunity(Name = 'o', StageName = 'Prospecting', CloseDate = Date.newInstance(2030, 1, 1), Pricebook2Id = book); insert o;
    }
    static OpportunityLineItem line(Decimal price) { return new OpportunityLineItem(OpportunityId = o.Id, PricebookEntryId = e.Id, Quantity = 1, UnitPrice = price); }
    static void note(String step) {
        out.add(step + ': ' + String.join(BuiltinTotal.events, ' ') + ' | amount ' + [SELECT Amount FROM Opportunity WHERE Id = :o.Id].Amount + ' lines ' + [SELECT COUNT() FROM OpportunityLineItem WHERE OpportunityId = :o.Id]);
        BuiltinTotal.events.clear();
    }
    static String ok(Boolean success) { return success ? 'ok' : 'no'; }
    static void done() { System.assert(false, '\n' + String.join(out, '\n')); }
    @IsTest static void deleteAndUndelete() {
        ready(); BuiltinTotal.active = true;
        List<OpportunityLineItem> l = new List<OpportunityLineItem>{line(1), line(10)};
        insert l; note('insert'); delete l[1]; note('delete'); undelete l[1]; note('undelete');
        delete l; note('delete both'); undelete l; note('undelete both');
        delete o; undelete o; note('delete and undelete the opportunity');
        done();
    }
    @IsTest static void equalTotals() {
        ready(); BuiltinTotal.active = true;
        OpportunityLineItem five = line(5), zero = line(0);
        insert five; note('insert 5'); insert zero; note('insert 0'); update new OpportunityLineItem(Id = zero.Id, Description = 'd'); note('update another field');
        delete zero; note('delete 0'); undelete zero; note('undelete 0');
        update new OpportunityLineItem(Id = five.Id, UnitPrice = 5); note('update to the same price');
        done();
    }
    @IsTest static void refusedDelete() {
        ready(); List<OpportunityLineItem> l = new List<OpportunityLineItem>{line(1), line(10)}; insert l; BuiltinTotal.active = true; BuiltinTotal.refuse = true;
        Database.DeleteResult r = Database.delete(l[1], false); note('part ' + ok(r.isSuccess()));
        List<String> s = new List<String>(); for (Database.DeleteResult x : Database.delete(l, false)) s.add(ok(x.isSuccess())); note('part both ' + String.join(s, ' '));
        try { delete l[1]; note('all ok'); } catch (DmlException x) { note('all no'); }
        done();
    }
    @IsTest static void refusedUndelete() {
        ready(); List<OpportunityLineItem> l = new List<OpportunityLineItem>{line(1), line(10)}; insert l; delete l[1]; BuiltinTotal.active = true; BuiltinTotal.refuse = true;
        Database.UndeleteResult r = Database.undelete(l[1], false); note('part ' + ok(r.isSuccess()));
        try { undelete l[1]; note('all ok'); } catch (DmlException x) { note('all no'); }
        done();
    }
    @IsTest static void refusedLine() {
        ready(); OpportunityLineItem one = line(1); insert one; BuiltinTotal.active = true;
        OpportunityLineItem bad = line(10); bad.Description = 'bad';
        List<String> s = new List<String>(); for (Database.SaveResult x : Database.insert(new List<OpportunityLineItem>{line(3), bad}, false)) s.add(ok(x.isSuccess())); note('insert part ' + String.join(s, ' '));
        s.clear(); for (Database.SaveResult x : Database.update(new List<OpportunityLineItem>{new OpportunityLineItem(Id = one.Id, UnitPrice = 2), new OpportunityLineItem(Id = [SELECT Id FROM OpportunityLineItem WHERE UnitPrice = 3].Id, UnitPrice = 9, Description = 'bad')}, false)) s.add(ok(x.isSuccess())); note('update part ' + String.join(s, ' '));
        bad = line(10); bad.Description = 'bad';
        s.clear(); for (Database.UpsertResult x : Database.upsert(new List<OpportunityLineItem>{new OpportunityLineItem(Id = one.Id, UnitPrice = 4), bad}, false)) s.add(ok(x.isSuccess())); note('upsert part ' + String.join(s, ' '));
        done();
    }
    @IsTest static void savepoint() {
        ready(); insert line(1); BuiltinTotal.active = true;
        Savepoint start = Database.setSavepoint(); insert line(10); note('insert'); Database.rollback(start); note('rolled back'); insert line(2); note('insert again');
        done();
    }
}
`

// The six cases have the same answers at 50.0 and 68.0.
var builtinTotalWant = map[string]string{
	"deleteAndUndelete": `
insert: Bnull>11.00 Anull>11.00 | amount 11.00 lines 2
delete: B11.00>1.00 A11.00>1.00 | amount 1.00 lines 1
undelete: B1.00>11.00 A1.00>11.00 | amount 11.00 lines 2
delete both: B11.00>0.00 A11.00>0.00 | amount 0.00 lines 0
undelete both: B0.00>11.00 A0.00>11.00 | amount 11.00 lines 2
delete and undelete the opportunity:  | amount 11.00 lines 2`,
	"equalTotals": `
insert 5: Bnull>5.00 Anull>5.00 | amount 5.00 lines 1
insert 0:  | amount 5.00 lines 2
update another field:  | amount 5.00 lines 2
delete 0:  | amount 5.00 lines 1
undelete 0:  | amount 5.00 lines 2
update to the same price:  | amount 5.00 lines 2`,
	"refusedDelete": `
part no: B11.00>1.00 | amount 11.00 lines 2
part both no no: B11.00>0.00 | amount 11.00 lines 2
all no: B11.00>1.00 | amount 11.00 lines 2`,
	"refusedLine": `
insert part ok no: B1.00>4.00 A1.00>4.00 B1.00>4.00 A1.00>4.00 | amount 4.00 lines 2
update part ok no: B4.00>5.00 A4.00>5.00 B4.00>5.00 A4.00>5.00 | amount 5.00 lines 2
upsert part ok no: B5.00>7.00 A5.00>7.00 | amount 7.00 lines 2`,
	"refusedUndelete": `
part no: B1.00>11.00 | amount 1.00 lines 1
all no: B1.00>11.00 | amount 1.00 lines 1`,
	"savepoint": `
insert: B1.00>11.00 A1.00>11.00 | amount 11.00 lines 2
rolled back:  | amount 1.00 lines 1
insert again: B1.00>3.00 A1.00>3.00 | amount 3.00 lines 2`,
}

func TestBuiltinTotalsStayAsTheyWere(t *testing.T) {
	inBothTiers(t, checkBuiltinTotals)
}

func checkBuiltinTotals(t *testing.T) {
	const root = "force-app/main/default/"
	cache := newConformanceProjectCache(t)
	for _, api := range []string{"50.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			files := map[string]string{"config/project-scratch-def.json": `{"edition":"Developer"}`}
			add := func(path, kind, source string) {
				files[root+path] = source
				files[root+path+"-meta.xml"] = `<` + kind + ` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>` + api + `</apiVersion><status>Active</status></` + kind + `>`
			}
			add("classes/BuiltinTotalTest.cls", "ApexClass", builtinTotalClass)
			add("classes/BuiltinTotal.cls", "ApexClass", `public class BuiltinTotal {
    public static Boolean active = false, refuse = false;
    public static List<String> events = new List<String>();
}`)
			add("triggers/BuiltinTotalOpportunity.trigger", "ApexTrigger", `trigger BuiltinTotalOpportunity on Opportunity (before update, after update) {
    if (BuiltinTotal.active) for (Integer i = 0; i < Trigger.new.size(); i++) {
        BuiltinTotal.events.add((Trigger.isBefore ? 'B' : 'A') + Trigger.old[i].Amount + '>' + Trigger.new[i].Amount);
        if (BuiltinTotal.refuse && Trigger.isBefore) Trigger.new[i].addError('refused');
    }
}`)
			add("triggers/BuiltinTotalLine.trigger", "ApexTrigger", `trigger BuiltinTotalLine on OpportunityLineItem (after insert, after update) {
    if (BuiltinTotal.active) for (OpportunityLineItem l : Trigger.new) if (l.Description == 'bad') l.addError('bad');
}`)
			seen := 0
			for _, suite := range Run(cache.index(t, api, files), Options{NoDiskCache: true}).Suites {
				for _, result := range suite.Cases {
					seen++
					if result.Problem == nil {
						t.Errorf("%s passed", result.MethodName)
						continue
					}
					got := strings.TrimSpace(strings.TrimPrefix(result.Problem.Message, "Assertion Failed: "))
					if want := strings.TrimSpace(builtinTotalWant[result.MethodName]); got != want {
						t.Errorf("%s\ngot\n%s\nwant\n%s", result.MethodName, got, want)
					}
				}
			}
			if seen != 6 {
				t.Errorf("%d methods", seen)
			}
		})
	}
}
