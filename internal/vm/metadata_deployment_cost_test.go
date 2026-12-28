package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func deploymentWorkload(tb testing.TB, org storage.OrgState, components int) func() {
	tb.Helper()
	items := make([]Value, components)
	for i := range items {
		items[i] = metadataDeployItem("Metadata.CustomObject", map[string]string{"fullName": fmt.Sprintf("Added%d__c", i)})
	}
	batch := metadataDeployItem("Metadata.DeployContainer", nil)
	batch.Fields["components"] = List(items...)
	return func() {
		candidate := org
		machine := New(nil)
		machine.SetOrg(&candidate)
		if _, err := machine.metadataEnqueueDeployment([]Value{batch, Null}, &Result{}); err != nil {
			tb.Fatal(err)
		}
		if len(candidate.Objects) != len(org.Objects)+components {
			tb.Fatal("deployment did not create every type")
		}
	}
}

func TestMetadataDeploymentInventoryCost(t *testing.T) {
	// Compare the extra work of a populated schema for one and many additions.
	empty, populated := storage.NewOrgState(), storage.NewOrgState()
	for i := 0; i < 128; i++ {
		name := fmt.Sprintf("Existing%d__c", i)
		prefix := fmt.Sprintf("x%02x", i)
		state := storage.NewObjectState(storage.ObjectDefinition{APIName: name, KeyPrefix: prefix})
		id := storage.ID(prefix + "000000000001")
		state.PutRecord(id, storage.Record{ID: id, Object: name})
		populated.Objects[name] = state
	}
	extra := func(n int) float64 {
		return testing.AllocsPerRun(3, deploymentWorkload(t, populated, n)) - testing.AllocsPerRun(3, deploymentWorkload(t, empty, n))
	}
	one, many := extra(1), extra(32)
	t.Logf("extra allocations for the populated schema: one %.0f, batch %.0f", one, many)
	if many > 3*one+256 {
		t.Errorf("deployment repeated inventory work: one %.0f, batch %.0f", one, many)
	}
}

func BenchmarkMetadataDeploymentInventory(b *testing.B) {
	org := storage.NewOrgState()
	accounts := storage.NewObjectState(storage.ObjectDefinition{APIName: "Account", KeyPrefix: "001"})
	for i := range 100_000 {
		id := storage.ID(fmt.Sprintf("001%012d", i+1))
		accounts.PutRecord(id, storage.Record{ID: id, Object: "Account"})
	}
	org.Objects["Account"] = accounts
	run := deploymentWorkload(b, org, 100)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		run()
	}
}
