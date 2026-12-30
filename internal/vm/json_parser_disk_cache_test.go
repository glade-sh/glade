package vm_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/vm"
)

func TestJSONParserDiskCachePayloadIdentity(t *testing.T) {
	// Gob assigns type IDs process-wide. Isolate this byte oracle from other tests.
	if os.Getenv("GLADE_PARSER_CACHE_ORACLE") != "1" {
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		command := exec.Command(executable, "-test.run=^TestJSONParserDiskCachePayloadIdentity$")
		command.Env = append(os.Environ(), "GLADE_PARSER_CACHE_ORACLE=1")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("cache byte oracle: %s: %v", output, err)
		}
		return
	}
	program, err := vm.CompileAnonymous(`JSONParser p=JSON.createParser('{"a":[1,true,null]}'); while(p.nextToken()!=null) { p.getText(); }`)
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
	jsonData, err := json.Marshal(entry.Runtime)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(jsonData)); got != "1d2ea948b35bf7c842ebfc80ff7b884941f2f961ba77d832a4815efde0b0d237" {
		t.Fatalf("debug runtime digest %s", got)
	}
	// Even an empty org contributes its gob schema descriptors, including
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
	got := fmt.Sprintf("%x", sha256.Sum256(data))
	if got != "fbccb0322179b29854fe87e95ac73d8d1f5ce6c70272d022862464501b67e167" {
		t.Fatalf("disk payload digest %s", got)
	}
}
