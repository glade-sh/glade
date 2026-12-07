package apextest

import "testing"

func TestSystemCustomHashDirectNativeConformance(t *testing.T) {
	replayVMCoreNativeTests(t, "system_custom_hash_direct", 4, "json-6dcfb3fd4d498067b6564ce2")
}
