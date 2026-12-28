package apextest

import (
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The next ordinary update reads the stored total in Trigger.old. A query
// alone can mask a stale total by evaluating the summary again.
func TestSummaryParentEditsReachGrandparent(t *testing.T) {
	for _, alsoTotal := range []bool{false, true} {
		t.Run(map[bool]string{true: "already queued", false: "score only"}[alsoTotal], func(t *testing.T) {
			files := summaryRepairFiles()
			const root = "force-app/main/default/"
			const total = root + "objects/SrtopG__c/fields/R__c.field-meta.xml"
			files[root+"objects/SrtopP__c/fields/Score__c.field-meta.xml"] = strings.ReplaceAll(files[root+"objects/SrtopC__c/fields/Amount__c.field-meta.xml"], "Amount__c", "Score__c")
			files[root+"objects/SrtopG__c/fields/Scores__c.field-meta.xml"] = strings.NewReplacer("SrtopP__c.R__c", "SrtopP__c.Score__c", "R__c", "Scores__c", ">max<", ">sum<").Replace(files[total])
			if !alsoTotal {
				delete(files, total)
			}
			const parent = root + "triggers/SrtopParent.trigger"
			const top = root + "triggers/SrtopTop.trigger"
			files[parent+"-meta.xml"] = files[top+"-meta.xml"]
			files[parent] = `trigger SrtopParent on SrtopP__c (before update) {
    if (Sr.active) for (SrtopP__c p : Trigger.new) p.Score__c = p.R__c + 7;
}`
			files[top] = `trigger SrtopTop on SrtopG__c (before update) {
    if (Sr.active) {
        Sr.runs++;
        Trigger.new[0].Note__c = Trigger.old[0].Scores__c + '>' + Trigger.new[0].Scores__c;
        if (Sr.refuse) Trigger.new[0].addError('too high');
    }
}`
			files[root+"classes/SrTest.cls"] = `@IsTest private class SrTest {
    static void check(Decimal amount, Boolean refuse) {
        SrtopG__c g = new SrtopG__c(Name='g'); insert g;
        SrtopP__c p = new SrtopP__c(Name='p', P__c=g.Id, Score__c=1); insert p;
        Sr.active = true; Sr.refuse = refuse;
        SrtopC__c c = new SrtopC__c(Name='c', P__c=p.Id, Amount__c=amount);
        Database.SaveResult res = Database.insert(c, false);
        System.assertEquals(!refuse, res.isSuccess());
        System.assertEquals(1, Sr.runs);
        Decimal expected = refuse ? 1 : amount + 7;
        if (!refuse) System.assertEquals('1>' + expected, [SELECT Note__c FROM SrtopG__c].Note__c);
        System.assertEquals(expected, [SELECT Score__c FROM SrtopP__c].Score__c);
        Sr.refuse = false;
        update new SrtopG__c(Id=g.Id);
        System.assertEquals(expected + '>' + expected, [SELECT Note__c FROM SrtopG__c].Note__c);
    }
    @IsTest static void changed() { check(5, false); }
    @IsTest static void equalTotal() { check(0, false); }
    @IsTest static void rejected() { check(5, true); }
}`
			// The anonymous caller needs access to the custom fields.
			files[root+"permissionsets/SummaryAccess.permissionset-meta.xml"] = `<PermissionSet xmlns="http://soap.sforce.com/2006/04/metadata">
    <label>Summary access</label>
    <fieldPermissions><editable>true</editable><field>SrtopC__c.Amount__c</field><readable>true</readable></fieldPermissions>
    <fieldPermissions><editable>true</editable><field>SrtopP__c.Score__c</field><readable>true</readable></fieldPermissions>
    <fieldPermissions><editable>true</editable><field>SrtopG__c.Note__c</field><readable>true</readable></fieldPermissions>
</PermissionSet>`
			// Two edited parents share one update above them.
			const anonymous = `
SrtopG__c g = new SrtopG__c(Name='g'); insert g;
SrtopP__c p = new SrtopP__c(Name='p', P__c=g.Id, Score__c=1);
SrtopP__c q = new SrtopP__c(Name='q', P__c=g.Id, Score__c=2);
insert new List<SrtopP__c>{p,q};
Sr.active = true;
SObject c = new SrtopC__c(Name='c', P__c=p.Id);
c.put('Amount__c', 4);
insert new List<SObject>{new SrtopC__c(Name='d', P__c=q.Id, Amount__c=6), c};
System.assertEquals(1, Sr.runs);
System.assertEquals('3>24', [SELECT Note__c FROM SrtopG__c].Note__c);
update new SrtopG__c(Id=g.Id);
System.assertEquals('24>24', [SELECT Note__c FROM SrtopG__c].Note__c);`
			checkSummaryCases(t, files, 3, anonymous)
		})
	}
}

func checkSummaryCases(t *testing.T, files map[string]string, want int, anonymous ...string) {
	t.Helper()
	checkSummaryResults(t, files, want, nil, anonymous...)
}

func checkSummaryResults(t *testing.T, files map[string]string, want int, inspect func(*testing.T, vm.Result), anonymous ...string) {
	t.Helper()
	inBothTiers(t, func(t *testing.T) {
		const api = "62.0"
		index := newConformanceProjectCache(t).index(t, api, files)
		run := Run(index, Options{NoDiskCache: true})
		for _, suite := range run.Suites {
			for _, row := range suite.Cases {
				if row.Problem != nil {
					t.Errorf("%s: %s", row.MethodName, row.Problem.Message)
				}
			}
		}
		if run.Summary().Passed != want {
			t.Errorf("passed %d of %d", run.Summary().Passed, want)
		}
		for _, body := range anonymous {
			program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			runtime, err := CompileProjectRuntimeForRequestWithSourceDigests(index, nil)
			if err != nil {
				t.Fatal(err)
			}
			org := orgFromIndex(index)
			org.APIVersion = api
			assignCapturedPermissionSets(t, &org, "SummaryAccess")
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{RequestRuntime: &runtime, Org: &org})
			result, err := runner.execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if inspect != nil {
				inspect(t, result)
			}
		}
	})
}
