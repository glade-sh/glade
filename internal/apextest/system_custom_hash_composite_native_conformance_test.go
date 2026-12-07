package apextest

import "testing"

func TestSystemCustomHashCompositeNativeConformance(t *testing.T) {
	replayVMCoreNativeTests(t, "system_custom_hash_composite", 4, "json-aad193492fcec366a0f7abc2")
}
