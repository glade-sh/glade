package apextest

import (
	"reflect"
	"testing"
)

// runas_unsaved_user: System.runAs with an unsaved User inserts the user and
// runs as it, with the composed Name visible to SOQL and UserInfo.
func TestRunAsUnsavedUserNativeConformance(t *testing.T) {
	runInnerTypeNativeRoutes(t, "runas_unsaved_user", "RunAsUnsavedProbeTest", []string{"isTest"}, nil, "62.0", "67.0")
}

// apex_class_modified_dates: ApexClass rows carry non-null audit dates that are
// not after now.
func TestApexClassModifiedDatesNativeConformance(t *testing.T) {
	runInnerTypeNativeConformance(t, "apex_class_modified_dates", "ClassDatesProbeTest", "62.0", "67.0")
}

// entity_definition_sosl: search matches labels in a Quotes-enabled Developer
// org. The fixture sorts each returned group's names after applying LIMIT.
func TestEntityDefinitionSoslNativeConformanceAPI62(t *testing.T) {
	checkEntityDefinitionSOSL(t, "62.0")
}

func TestEntityDefinitionSoslNativeConformanceAPI67(t *testing.T) {
	checkEntityDefinitionSOSL(t, "67.0")
}

func checkEntityDefinitionSOSL(t *testing.T, api string) {
	t.Helper()
	runInnerTypeNativeMatrix(t, (*testing.T).Run, "entity_definition_sosl", "EntitySoslProbeTest", false,
		[]string{"anonymous", "isTest"}, nil, []string{"62.0", "67.0"}, []string{api})
}

// event_subscriber_object_access: an Apex platform event trigger runs as the
// Automated Process user; describe flags and WITH USER_MODE reads succeed there
// at API 62.0 as well as 67.0. The API 62.0 USER_MODE insert refusal on a custom
// field is covered by automated_process_user_mode (compared here in full).
func TestEventSubscriberObjectAccessNativeConformance(t *testing.T) {
	const family = "event_subscriber_object_access"
	const class = "EvtSubProbeTest"
	apis := conformanceAPIs50Through68()
	runInnerTypeNativeRoutes(t, family, class, []string{"anonymous"}, nil, apis...)
	runInnerTypeNativeRoutes(t, family, class, []string{"isTest"}, func(t *testing.T, got, want any) {
		gotMap, _ := got.(map[string]any)
		wantMap, _ := want.(map[string]any)
		gotSub, _ := gotMap["subscriber"].(map[string]any)
		wantSub, _ := wantMap["subscriber"].(map[string]any)
		if gotSub == nil || wantSub == nil {
			t.Fatalf("native=%v; Glade=%v", want, got)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("native=%v; Glade=%v", want, got)
		}
	}, apis...)
}
