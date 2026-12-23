package vm

import (
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// A lazy org can only say that a child relationship does not exist once it
// holds every standard object. The generated filter (child_relationship_filter.go)
// knows the answer for most org shapes, but not for a namespace or a feature it
// was not built with. Reading any unset field asks, so in such a project each
// test method installed some 5,000 objects for itself. The objects without a
// shared template also changed its schema, which cost it the describe and query
// caches the run shares.
//
// The orgs of one run start from the same frozen schema. The first method that
// asks completes a private copy of it, and the run's caches keep the copy for
// the others.
type completeChildRelationships struct {
	mu      sync.Mutex
	machine *VM
	names   map[string]map[string]struct{} // parent key -> relationship keys
}

func newCompleteChildRelationships(org *storage.OrgState) *completeChildRelationships {
	complete := org.CloneObjectsShallow(0)
	storage.MaterializeStandardObjectSpread(&complete)
	for name, state := range complete.Objects {
		// Only reference fields name relationships, and no record does.
		definition := state.Definition
		definition.Fields = make(map[string]storage.Field)
		for key, field := range state.Definition.Fields {
			if field.Type == storage.FieldReference {
				definition.Fields[key] = field
			}
		}
		complete.Objects[name] = storage.ObjectState{Definition: definition}
	}
	machine := New(nil)
	machine.SetOrg(&complete)
	return &completeChildRelationships{machine: machine, names: make(map[string]map[string]struct{})}
}

func (c *completeChildRelationships) has(parentObject, relationshipKey string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	parentKey := strings.ToLower(strings.TrimSpace(parentObject))
	names, ok := c.names[parentKey]
	if !ok {
		index := c.machine.buildJSONSObjectChildRelationshipTypeIndex(parentObject)
		names = make(map[string]struct{}, len(index))
		for key := range index {
			names[key] = struct{}{}
		}
		c.names[parentKey] = names
	}
	_, ok = names[relationshipKey]
	return ok
}

// completeSpreadLacks reports that parentObject has no child relationship
// relationshipKey even with every standard object installed. It is false when
// the run's shared schema cannot tell: this org's schema changed, or its shape
// takes objects away as they arrive.
func (vm *VM) completeSpreadLacks(parentObject, relationshipKey string) bool {
	org := vm.Org
	if org == nil || org.RuntimeSchemaStamp == "" || org.StandardSpread != "shaped" || org.StandardSpreadCapturedPlain ||
		org.HasFeatureReadOnly(project.PlainDeveloperObjectShape) {
		return false
	}
	vm.ensureMetadataCacheGeneration()
	cache := vm.jsonChildRelTypeCache
	if cache == nil {
		return false
	}
	cache.completeOnce.Do(func() { cache.complete = newCompleteChildRelationships(org) })
	return !cache.complete.has(parentObject, relationshipKey)
}
