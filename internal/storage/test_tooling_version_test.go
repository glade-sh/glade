package storage

import (
	"bytes"
	"encoding/gob"
	"testing"
)

func TestToolingRequestVersionStaysInMemory(t *testing.T) {
	var org OrgState
	org.SetTestToolingAPIVersion("50.0")

	clone := org.CloneRuntimeForApexTest()
	if clone.TestToolingAPIVersion() != "50.0" {
		t.Fatalf("test clone lost the Tooling request version")
	}
	if !org.PersistedFieldsIdentical(OrgState{}) {
		t.Error("Tooling request version changed persisted fields")
	}

	var encoded bytes.Buffer
	if err := gob.NewEncoder(&encoded).Encode(org); err != nil {
		t.Fatal(err)
	}
	var restored OrgState
	if err := gob.NewDecoder(&encoded).Decode(&restored); err != nil {
		t.Fatal(err)
	}
	if restored.TestToolingAPIVersion() != "" {
		t.Fatal("Tooling request version survived cache round trip")
	}
}
