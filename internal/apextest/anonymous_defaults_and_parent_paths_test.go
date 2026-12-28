package apextest

import "testing"

// NATIVE anonymous_insert_defaults/org.tsv:2-13 anonymous 50.0,62.0,67.0,68.0
func TestAnonymousLocalDefaultsNative(t *testing.T) {
	compareSchemaPaths(t, "testdata/conformance/anonymous_insert_defaults", 12)
}

// NATIVE dynamic_parent_paths/org.tsv:2-12 istest and anonymous 50.0,62.0,67.0,68.0
func TestDynamicParentPathsNative(t *testing.T) {
	checkCapturedAnswers(t, "dynamic_parent_paths", 11)
}

// NATIVE event_parent_paths/org.tsv:2-8 anonymous 50.0,62.0,67.0,68.0
func TestEventParentPathsNative(t *testing.T) {
	compareSchemaPaths(t, "testdata/conformance/event_parent_paths", 7)
}
