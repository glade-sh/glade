package apextest

import "testing"

// What a refused attempt of a delete leaves behind, and a parent that is deleted
// with its children, in a typed and in an untyped list.
// NATIVE flow_refused_delete_effects, flow_delete_parent_and_children and
// delete_untyped_list, org.tsv,
// istest 50.0 62.0 67.0 68.0.
func TestRefusedDeleteAnswersNativeConformance(t *testing.T) {
	for _, name := range []string{"flow_refused_delete_effects", "flow_delete_parent_and_children", "delete_untyped_list"} {
		t.Run(name, func(t *testing.T) { compareCapturedAnswers(t, name, "62.0") })
	}
}
