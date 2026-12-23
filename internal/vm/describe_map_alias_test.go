package vm_test

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// Copying the global describe into a project's own map is a common way to
// cache it. A put into the copy searches the other locals for aliases of the
// copy. The describe map holds tokens, which cannot contain a map, so the
// search must not visit its thousands of entries on every put.
func TestGlobalDescribeMapIsNotSearchedForAliases(t *testing.T) {
	fixture := heapBoundFixture(t)
	machine := vm.New(nil)
	org := fixture.org.CloneRuntimeForApexTest()
	machine.SetOrg(&org)
	recorder := vm.NewPerfRecorder()
	machine.SetPerfRecorder(recorder)
	const puts = 50
	program, err := vm.CompileAnonymousWithOptions(fmt.Sprintf(`
Map<String, Schema.SObjectType> source = Schema.getGlobalDescribe();
Map<String, Schema.SObjectType> copy = new Map<String, Schema.SObjectType>();
Map<String, Object> holder = new Map<String, Object>{ 'copy' => copy };
System.assert(source.size() > 500);
for (String key : source.keySet()) {
    if (copy.size() == %d) { break; }
    copy.put(key, source.get(key));
}
System.assertEquals(%[1]d, ((Map<String, Schema.SObjectType>) holder.get('copy')).size());
`, puts), vm.CompileOptions{APIVersion: "67.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	if visits := recorder.Snapshot().ScopeAlias.RecursiveVisits; visits > puts*32 {
		t.Errorf("%d puts visited %d values", puts, visits)
	}
}
