package apextest

import "testing"

func TestSystemCustomHashThrowNativeConformance(t *testing.T) {
	replayVMCoreNativeTests(t, "system_custom_hash_throw", 4, "json-296949981c028cd40ead92f7")
}
