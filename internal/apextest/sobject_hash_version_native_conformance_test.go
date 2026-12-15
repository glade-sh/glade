package apextest

import "testing"

func TestSObjectHashVersionNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "sobject_hash_version", "HashVersion62Test", nativeAPIs50Through68()...)
}
