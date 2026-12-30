package vm_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/startupcache"
	savedclass "github.com/glade-sh/glade/internal/startupcache/savedclass"
	"github.com/glade-sh/glade/internal/vm"
)

func TestValuePersistedCacheMatchesParent(t *testing.T) {
	if os.Getenv("GLADE_VALUE_CACHE_ORACLE") != "1" {
		command := exec.Command(os.Args[0], "-test.run=^TestValuePersistedCacheMatchesParent$", "-test.v")
		command.Env = append(os.Environ(), "GLADE_VALUE_CACHE_ORACLE=1")
		out, err := command.CombinedOutput()
		if err != nil {
			t.Fatalf("cache byte oracle: %s: %v", out, err)
		}
		t.Logf("%s", out)
		return
	}
	values := []vm.Value{
		{},
		{Kind: vm.ValueObject, Type: "Record", Fields: map[string]vm.Value{"Name": {Kind: vm.ValueString, Text: "text"}}},
		{Kind: vm.ValueList, Coll: vm.NewColl(vm.Coll{List: []vm.Value{{Kind: vm.ValueInt, Int: 42}, {Kind: vm.ValueMap, Coll: vm.NewColl(vm.Coll{Map: map[string]vm.Value{"key": {Kind: vm.ValueBool, Bool: true}}})}}})},
	}
	// The cache writes a value in its saved form, which does not follow vm.Value.
	saved := make([]savedclass.Value, len(values))
	for i := range values {
		saved[i] = savedclass.SaveValue(values[i])
	}
	var buffer bytes.Buffer
	if err := gob.NewEncoder(&buffer).Encode(saved); err != nil {
		t.Fatal(err)
	}
	program, err := vm.CompileAnonymous(`List<Object> values = new List<Object>{'text', 42, null}; System.debug(JSON.serialize(values));`)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	entry := startupcache.Entry{ProjectRoot: root, Runtime: startupcache.CompiledRuntime{Methods: map[string]vm.Method{"exercise": {Name: "exercise", Program: program}}}}
	if _, err := startupcache.WriteWithStats(&entry, startupcache.SubdirTest); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(root, startupcache.SubdirTest, "startup.payload.*.gob"))
	if err != nil || len(files) != 1 {
		t.Fatalf("payload files %v: %v", files, err)
	}
	data, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	// The payload includes the org schema's gob descriptors, including
	// FlowRule.ProcessRegistrationOrder (version 24),
	// MetadataRegistry.OrdersOutsideProject (version 25), and Param.Final,
	// the source positions of compiled programs, the removal of
	// Record.ReadOnlyChildLookup and SystemFields.KnowledgeSchedule (version 26),
	// and MetadataRegistry.SharingSets and SharingRules (version 27, their levels
	// and owners since version 28), and MetadataRegistry.DeclaredPackages (0.5.5),
	// without which a restored run reads a declared package prefix as local. The type
	// of OrgState.SummaryHolds is described too, although no hold is stored. Since
	// 0.5.6 WorkflowFieldUpdate.FlowUpdateNumber, without which a restored flow writes
	// a literal 10 as 10 and not as 10.0, and WorkflowRule.BooleanFilter. The filters,
	// the written values and the variables of flows have an UnreadReference, and variables
	// a DefaultUnknown (0.5.5), without which a restored flow takes a value that Glade
	// cannot read for empty. A filter has Related and Certain (0.5.5):
	// a restored flow knows a filter on a field of a parent and a value of certain
	// origin by them. MetadataRegistry.CaseClosedStatuses (0.5.5) holds the closed values
	// of the project's case status. Version 32 also stores its StatusValues, the Fixed kind
	// of a filter's value and the CriteriaLogic of Delete Records, and no CriteriaNumbered.
	// Version 32 also stores flow formula types, variable scales, decision
	// criteria logic and collection sort options. FlowRule.PassedOver names
	// the first omission. HasUpdateOrDelete tells a restored interview
	// when Get Records must check for empty filters.
	valueHash, cacheHash := fmt.Sprintf("%x", sha256.Sum256(buffer.Bytes())), fmt.Sprintf("%x", sha256.Sum256(data))
	if valueHash != "44685425f08834dc2b3ef8c9d9d72ba9f4001df0747dd9af05711a0efe0b4f95" || cacheHash != "494f2653ec11373a0cfaca6d5eddd1c5da582cda86e2a95b2e14bd5683c6ca24" {
		t.Fatalf("parent byte digests: gob=%s cache=%s", valueHash, cacheHash)
	}
}
