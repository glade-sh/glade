package apextest

import "testing"

// The Communities scratch exposes Network and NetworkMember. Both fixtures
// probe the generated share object, custom metadata, and RecordAccessEvent__e.
func TestSchemaFeatureObjectsNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "schema_feature_objects", "SchemaProbeTest", nativeAPIs50Through68()...)
}

func TestSchemaFeatureObjectsBaselineNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "schema_feature_objects_baseline", "SchemaProbeTest", "62.0", "67.0")
}
