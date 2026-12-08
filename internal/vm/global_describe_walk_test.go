package vm

import (
	"crypto/sha256"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const globalDescribeWalkSource = `
Map<String, Schema.SObjectType> g = Schema.getGlobalDescribe();
List<String> names = new List<String>(g.keySet());
names.sort();
List<String> result = new List<String>();
for (String name : names) {
    Schema.DescribeSObjectResult d = g.get(name).getDescribe();
    result.add(name + ':' + d.getName() + ':' + d.getKeyPrefix());
}
return String.join(result, '|');`

func globalDescribeWalk(tb testing.TB, eager bool) string {
	tb.Helper()
	org := namesOnlyDescribeOrg("source", []string{"Communities"}, "")
	program, err := CompileAnonymousWithOptions(globalDescribeWalkSource, CompileOptions{APIVersion: "67.0"})
	if err != nil {
		tb.Fatal(err)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	machine.eagerGlobalDescribe = eager
	machine.SetCurrentUser(org.Objects["User"].Records[storage.ID(storage.DefaultUserID)])
	got, err := machine.callMethod(Method{Name: "Anonymous.run", APIVersion: "67.0", SourceContextBound: true, Program: program}, nil, &Result{})
	if err != nil {
		tb.Fatal(err)
	}
	return got.Text
}

func TestGlobalDescribeFullWalkBudgetAndParity(t *testing.T) {
	want := globalDescribeWalk(t, true)
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	got := globalDescribeWalk(t, false)
	runtime.ReadMemStats(&after)
	if got != want {
		t.Fatalf("full walk differs from completed spread: %s", probeDifference(want, got))
	}
	if len(got) < 10000 {
		t.Fatalf("full walk output too short: %d bytes", len(got))
	}
	if used := after.TotalAlloc - before.TotalAlloc; used > 3_000_000_000 {
		t.Fatalf("full walk allocated %d bytes, budget 3000000000", used)
	}
}

func BenchmarkGlobalDescribeFullWalk(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		globalDescribeWalk(b, false)
	}
}

func TestLazyInstallCounterResetsWithOrg(t *testing.T) {
	machine := New(nil)
	first := namesOnlyDescribeOrg("source", nil, "")
	machine.SetOrg(&first)
	machine.lazySingleInstalls = lazySingleInstallLimit - 1
	second := namesOnlyDescribeOrg("source", nil, "")
	machine.SetOrg(&second)
	if machine.lazySingleInstalls != 0 {
		t.Fatal("SetOrg retained the previous org's install count")
	}
	machine.lazySingleInstalls = lazySingleInstallLimit - 1
	third := namesOnlyDescribeOrg("source", nil, "")
	machine.SetRuntimeTemplateOrg(&third)
	if machine.lazySingleInstalls != 0 {
		t.Fatal("SetRuntimeTemplateOrg retained the previous org's install count")
	}
	machine.lazySingleInstalls = lazySingleInstallLimit - 1
	clone := machine.CloneRuntime(nil)
	if clone.lazySingleInstalls != 0 {
		t.Fatal("runtime clone inherited an install count")
	}
}

// Both digests come from the API 67.0 catalog at 53253e67d, which includes
// OutboundEngmtContentRsrc. For the undeclared application, remove only
// BusinessLicenseApplication and its aliases from that historical inventory.
// NATIVE application visibility depends on provisioning internal/apextest/testdata/conformance/standard_industries_schema/org.tsv:22 anonymous 67.0
func TestGlobalDescribeNeighborMatchesBase(t *testing.T) {
	const application = "BusinessLicenseApplication"
	source, ok := strings.CutSuffix(namesOnlyProbeSource([]string{"Account", "Widget__c", "NoSuchObject"}), "return out;\n")
	if !ok {
		t.Fatal("global describe probe does not end with its result")
	}
	check := func(t *testing.T, org *storage.OrgState, visible bool, want string) {
		t.Helper()
		probe := source + fmt.Sprintf("System.assertEquals(%t, g.containsKey('BusinessLicenseApplication'));\nreturn out;", visible)
		out := runNamesOnlyProbe(t, org, false, "67.0", namesOnlyCaller{"owner", "nsx", "nsx"}, false, false, probe)
		if strings.HasPrefix(out, "error: ") {
			t.Fatal(out)
		}
		got := fmt.Sprintf("%x", sha256.Sum256([]byte(out)))
		if got != want {
			t.Fatalf("neighbor digest = %s, base = %s", got, want)
		}
	}

	t.Run("without application", func(t *testing.T) {
		org := namesOnlyDescribeOrg("source", []string{"Sites", "Quotes"}, "nsx")
		check(t, &org, false, "ecdbd1b54dfd64c97c320cb735f9c5333292dc3948f29e92fa13e5820e3933fd")
	})
	t.Run("project declaration", func(t *testing.T) {
		org := namesOnlyDescribeOrg("source", []string{"Sites", "Quotes"}, "nsx")
		storage.EnsureStandardObject(&org, application)
		org.Objects[application] = storage.ProjectObjectState(org.Objects[application].Definition)
		check(t, &org, true, "8fd7b0839fe4969b04489ab2d9958b8743b5c7672df222904f34d9a8fb3b3959")
	})
	t.Run("installed application", func(t *testing.T) {
		org := namesOnlyDescribeOrg("source", []string{"Sites", "Quotes"}, "nsx")
		org.Objects[application] = storage.ProjectObjectState(storage.ObjectDefinition{APIName: application})
		check(t, &org, true, "8fd7b0839fe4969b04489ab2d9958b8743b5c7672df222904f34d9a8fb3b3959")
	})
	t.Run("project supplies application", func(t *testing.T) {
		org := namesOnlyDescribeOrg("source", []string{"Sites", "Quotes"}, "nsx")
		catalog := storage.NewOrgState()
		storage.EnsureStandardObject(&catalog, application)
		org.Objects[application] = storage.ProjectObjectState(catalog.Objects[application].Definition)
		check(t, &org, true, "8fd7b0839fe4969b04489ab2d9958b8743b5c7672df222904f34d9a8fb3b3959")
	})
}

// A rollback past the bulk spread returns the org to its lazy state. The next
// single install must not complete the spread again.
func TestLazyInstallCountRestartsAfterBulkSpread(t *testing.T) {
	org := namesOnlyDescribeOrg("source", nil, "")
	machine := New(nil)
	machine.SetOrg(&org)
	owed := storage.SpreadOwedObjectNames(machine.Org)
	if len(owed) == 0 {
		t.Fatal("the lazy org owes no object")
	}
	name := owed[0]
	backup := snapshotRuntimeOrgState(machine.Org)
	machine.lazySingleInstalls = lazySingleInstallLimit - 1
	if _, ok := machine.resolveObjectName(name); !ok {
		t.Fatalf("%s did not resolve", name)
	}
	if machine.Org.LazyStandardSpreadEnabled() {
		t.Fatal("the install limit did not complete the spread")
	}
	if machine.lazySingleInstalls != 0 {
		t.Fatalf("install count after the bulk spread = %d, want 0", machine.lazySingleInstalls)
	}
	*machine.Org = backup
	if _, ok := machine.resolveObjectName(name); !ok {
		t.Fatalf("%s did not resolve after the rollback", name)
	}
	if !machine.Org.LazyStandardSpreadEnabled() {
		t.Fatal("one install after a rollback completed the spread again")
	}
	if machine.lazySingleInstalls != 1 {
		t.Fatalf("install count after the rollback = %d, want 1", machine.lazySingleInstalls)
	}
}
