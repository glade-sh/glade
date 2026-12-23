package sema

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

// The query check runs its sources side by side. The report keeps their order,
// and a panic is the one a serial run would have raised.
func TestQueryJobsReportLikeASerialRun(t *testing.T) {
	checker := newQuerySemanticsChecker(typesys.Index{Objects: []schema.Object{{Name: "Account", Fields: []schema.Field{{Name: "Name", Type: "String"}}}}})
	checker.apiVersion = 62
	var jobs []semaQueryJob
	for i := range 200 {
		source := fmt.Sprintf("public class Q%d { void run() { List<Account> a = [SELECT Missing%d__c FROM Account]; } }", i, i)
		jobs = append(jobs, semaQueryJob{checker, fmt.Sprintf("Q%d.cls", i), newSourceFacts(source)})
	}
	want := runSemaQueryJobs(jobs, 1)
	if len(want) != len(jobs) {
		t.Fatalf("%d diagnostics for %d sources", len(want), len(jobs))
	}
	for i, item := range want {
		if item.File != jobs[i].file {
			t.Fatalf("diagnostic %d is for %s, want %s", i, item.File, jobs[i].file)
		}
	}
	for range 20 {
		if got := runSemaQueryJobs(jobs, 8); !reflect.DeepEqual(got, want) {
			t.Fatal("eight workers report something else than one")
		}
	}
	if got := runSemaQueryJobs(nil, 8); got != nil {
		t.Fatalf("no jobs reported %v", got)
	}

	// Facts without their tables make a job panic, with the missing word.
	broken := append([]semaQueryJob(nil), jobs...)
	broken[7].facts = &sourceFacts{source: "[", length: 1}
	broken[150].facts = &sourceFacts{source: strings.Repeat(" ", 70) + "[", length: 71}
	panicked := func(workers int) (value any) {
		defer func() { value = recover() }()
		runSemaQueryJobs(broken, workers)
		return nil
	}
	if one, eight := fmt.Sprint(panicked(1)), fmt.Sprint(panicked(8)); one != eight || !strings.Contains(one, "[0]") {
		t.Fatalf("panic with one worker %q, with eight %q", one, eight)
	}
}

// A check adds objects the project does not declare to what it knows. Standard
// objects stay with the source that named them. The share object of a parent is
// known to every later source, as when one source is checked after the other.
func TestQueryJobsAddObjectsInSourceOrder(t *testing.T) {
	standard := []string{"Contact", "Case", "Lead", "Opportunity", "Task", "Event", "Campaign", "Contract", "Product2", "Asset", "Order", "Solution"}
	queries := func(i int) string {
		name := standard[i%len(standard)]
		return fmt.Sprintf("SELECT Id, Owner.Name, Missing%d__c FROM %s", i, name)
	}
	const parent, early, late = 90, 30, 150
	source := map[int]string{
		early:  "SELECT Id FROM Thing__Share",
		parent: "SELECT Id, (SELECT Id FROM Shares) FROM Thing__c",
		late:   "SELECT Id FROM Thing__Share",
	}
	build := func() []semaQueryJob {
		checker := newQuerySemanticsChecker(typesys.Index{Objects: []schema.Object{
			{Name: "Account", Fields: []schema.Field{{Name: "Name", Type: "String"}}},
			{Name: "Thing__c", SharingModel: "Private", Fields: []schema.Field{{Name: "Size__c", Type: "Number"}}},
		}})
		checker.apiVersion = 62
		var jobs []semaQueryJob
		for i := range 200 {
			query, special := source[i]
			if !special {
				query = queries(i)
			}
			jobs = append(jobs, semaQueryJob{checker, fmt.Sprintf("Q%d.cls", i), newSourceFacts(fmt.Sprintf("public class Q%d { void run() { List<SObject> found = [%s]; } }", i, query))})
		}
		return jobs
	}
	var want []diagnostic.Diagnostic
	for _, job := range build() {
		want = append(want, job.checker.checkFileWithFacts(job.file, job.facts)...)
	}
	reported := map[string]bool{}
	for _, item := range want {
		reported[item.File] = true
	}
	if !reported["Q30.cls"] || reported["Q90.cls"] || reported["Q150.cls"] || !reported["Q31.cls"] || !reported["Q151.cls"] {
		t.Fatalf("the share object is not what later sources see: %v", reported)
	}
	for _, workers := range []int{1, 2, 8} {
		for range 10 {
			if got := runSemaQueryJobs(build(), workers); !reflect.DeepEqual(got, want) {
				t.Fatalf("%d workers report %d problems, one source after the other %d", workers, len(got), len(want))
			}
		}
	}
}

// Names are looked up again once an object was added, because the new object
// can be the better match.
func TestKnownSchemaObjectIndexFollowsNewObjects(t *testing.T) {
	names := []string{"Account", "account", " Account ", "Thing__c", "pkg__Thing__c", "other__Thing__c", "Part__c", "pkg__Part__c", "PART__C", "Setting__mdt", "ext__Setting__mdt", "Note__c", "public", "String", ""}
	for _, namespace := range []string{"", "pkg"} {
		random := rand.New(rand.NewPCG(3, 4))
		ctx := newSemaProjectReferencedSchemaContext([]schema.Object{{Name: "Account"}, {Name: "other__Thing__c"}}, namespace)
		plain := newSemaProjectReferencedSchemaContext([]schema.Object{{Name: "Account"}, {Name: "other__Thing__c"}}, namespace)
		added := len(ctx.objects)
		for range 3000 {
			name := names[random.IntN(len(names))]
			if random.IntN(40) == 0 {
				ctx.schemaObjectIndex(name, true)
				plain.schemaObjectIndex(name, true)
			}
			got, gotFound := ctx.knownSchemaObjectIndex(name)
			want, wantFound := plain.schemaObjectIndex(name, false)
			if got != want || gotFound != wantFound {
				t.Fatalf("namespace %q: %q = %d %v, want %d %v", namespace, name, got, gotFound, want, wantFound)
			}
		}
		if len(ctx.objects) < added+3 {
			t.Fatalf("namespace %q: only %d objects were added", namespace, len(ctx.objects)-added)
		}
	}
}
