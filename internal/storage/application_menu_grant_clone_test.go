package storage

import (
	"reflect"
	"testing"
)

// Applying a permission set to one org copy must not change the Lightning
// application grants seen by the source, the template, or sibling copies.
func TestApplicationMenuGrantCloneRoutesIsolation(t *testing.T) {
	routes := []string{"Clone", "CloneRuntime", "CloneRuntimeFrozenDefinition", "CloneRuntimeFrozenShared", "CloneRuntimeForApexTest", "RuntimeTemplate.CloneRuntimeOrg"}
	for _, route := range routes {
		t.Run(route, func(t *testing.T) {
			granted, ungranted := ID("02u000000000001"), ID("02u000000000002")
			const existingSet, addedSet = ID("0PS000000000001"), ID("0PS000000000009")
			source := NewOrgState()
			// Spare capacity lets an unisolated append write into the shared array.
			existing := make([]ID, 1, 4)
			existing[0] = existingSet
			source.Metadata.ApplicationMenuGrants = map[ID][]ID{granted: existing, ungranted: nil}
			want := map[ID][]ID{granted: {existingSet}, ungranted: nil}
			template := NewRuntimeTemplate(source)
			clone := func() OrgState {
				switch route {
				case "Clone":
					return source.Clone()
				case "CloneRuntime":
					return source.CloneRuntime()
				case "CloneRuntimeFrozenDefinition":
					return source.CloneRuntimeFrozenDefinition()
				case "CloneRuntimeFrozenShared":
					return source.CloneRuntimeFrozenShared()
				case "CloneRuntimeForApexTest":
					return source.CloneRuntimeForApexTest()
				default:
					return template.CloneRuntimeOrg()
				}
			}
			first, sibling := clone(), clone()
			grants := first.Metadata.ApplicationMenuGrants
			grants[ungranted] = append(grants[ungranted], addedSet)
			grants[granted] = append(grants[granted], addedSet)
			later := clone()
			for name, org := range map[string]OrgState{"source": source, "template": template.Org, "sibling": sibling, "later": later} {
				got := org.Metadata.ApplicationMenuGrants
				if !reflect.DeepEqual(got, want) {
					t.Errorf("clone grant escaped isolation: %s=%v, want %v", name, got, want)
				}
				if parents := got[granted]; cap(parents) > 1 && parents[:2][1] == addedSet {
					t.Errorf("clone grant wrote into the %s backing array", name)
				}
			}
		})
	}
}
