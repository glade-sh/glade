package vm

import (
	"fmt"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Only anonymous rows and the three fields in the direct @IsTest probes
// authorize these values. Uncaptured routes retain the pre-change catalog.
func TestKnowledgePicklistRouteScopeAndCache(t *testing.T) {
	org := testDataOrg()
	for _, object := range []string{"ListView", "Macro", "ObjectPermissions"} {
		d := storage.ObjectDefinition{APIName: object}
		storage.EnsureStandardObjectFieldsForFeatures(&d, []string{"Knowledge", "KnowledgeEnabled"})
		org.Objects[object] = storage.ObjectState{Definition: d}
	}
	machine := New(nil)
	machine.SetOrg(&org)
	if err := machine.RegisterClass(Class{Name: "RouteTest", IsTest: true}); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{Name: "RouteHelper"}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		route, api, object, field, value string
		want                             int
	}{
		{"anonymous", "67.0", "ListView", "SobjectType", "Knowledge__ka", 1},
		{"test", "49.0", "ListView", "SobjectType", "Knowledge__ka", 0},
		{"test", "63.0", "ListView", "SobjectType", "Knowledge__ka", 1},
		{"test", "67.0", "Macro", "StartingContext", "Knowledge__kav", 0},
		{"test", "67.0", "ObjectPermissions", "SobjectType", "Knowledge__ka", 0},
		{"named", "67.0", "ListView", "SobjectType", "Knowledge__ka", 0},
		{"test", "67.0", "ListView", "SobjectType", "Knowledge__ka", 1},
		{"anonymous", "67.0", "ListView", "SobjectType", "Knowledge__ka", 1},
	} {
		t.Run(fmt.Sprintf("%s/%s/%s/%s", tc.route, tc.api, tc.object, tc.value), func(t *testing.T) {
			source := fmt.Sprintf(`Integer seen=0; for (Schema.PicklistEntry e : Schema.SObjectType.%s.fields.getMap().get('%s').getDescribe().getPicklistValues()) if(e.getValue()=='%s') seen++; System.assertEquals(%d,seen);`, tc.object, tc.field, tc.value, tc.want)
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: tc.api})
			if err != nil {
				t.Fatal(err)
			}
			machine.testContext = nil
			switch tc.route {
			case "test":
				machine.EnableTestContext()
				_, err = machine.ExecuteTestInClass(program, "RouteTest")
			case "named":
				_, err = machine.ExecuteInClass(program, "RouteHelper")
			default:
				_, err = machine.Execute(program)
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
