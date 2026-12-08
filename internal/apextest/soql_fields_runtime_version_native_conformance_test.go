package apextest

import "testing"

func TestSOQLFieldsRuntimeVersionNativeConformance(t *testing.T) {
	replayVMCoreNativeTests(t, "soql-fields-runtime-version", 19, "")
}
