package storage

import (
	"testing"
	"time"
)

// Every name lookup of every test worker asks for the generation id. It must
// not wait for a worker that builds one of the generation's indexes.
func TestRuntimeGenerationIDDoesNotWaitForABuild(t *testing.T) {
	org := NewOrgState()
	org.RuntimeSchemaStamp = "generation-id"
	want := org.RuntimeGenerationID()
	other := org.CloneRuntimeForApexTest()
	answered := make(chan uint64, 1)
	org.RuntimeGenerationCacheValue("slow index", func() any {
		go func() { answered <- other.RuntimeGenerationID() }()
		select {
		case got := <-answered:
			if got != want {
				t.Errorf("generation id %d, want %d", got, want)
			}
		case <-time.After(5 * time.Second):
			t.Error("the id waited for the index build")
		}
		return true
	})
}
