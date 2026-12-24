package sema

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

// A project shape adds the standard objects of its features to the index. The
// definition of one that no project source touches is shared by every org with
// the same features (storage.SharedStandardDefinition), so what an analysis
// reads from it is the same as well: the field list, the field provider and
// the members. They are built once and only read afterwards.
type semaSharedStandardObject struct {
	definition storage.ObjectDefinition // keeps the field map alive, whose address is the key
	fields     []schema.Field
	views      sync.Map // project namespace -> *semaSharedStandardObjectView
}

type semaSharedStandardObjectView struct {
	provider semaSObjectFieldProvider
	members  map[string]typesys.MemberSymbol
}

// semaSharedStandardObjects finds an entry by the storage field map and by the
// first field of its list. Old entries go all at once when there are too many.
var semaSharedStandardObjects struct {
	mu           sync.RWMutex
	byDefinition map[uintptr]*semaSharedStandardObject
	byFields     map[*schema.Field]*semaSharedStandardObject
}

const semaSharedStandardObjectLimit = 2048

// semaPrivateStandardObjects makes every analysis build its own copies. The
// answers must be the same; tests flip this to compare the two.
var semaPrivateStandardObjects atomic.Bool

// semaSharedStandardFields returns the fields of a shared definition as the
// analysis reads them. Callers do not change the list.
func semaSharedStandardFields(definition storage.ObjectDefinition) []schema.Field {
	key := reflect.ValueOf(definition.Fields).Pointer()
	shared := &semaSharedStandardObjects
	shared.mu.RLock()
	entry := shared.byDefinition[key]
	shared.mu.RUnlock()
	if entry != nil {
		return entry.fields
	}
	fields := semaAppendStandardFields(nil, definition)
	if len(fields) == 0 {
		return fields
	}
	entry = &semaSharedStandardObject{definition: definition, fields: slices.Clip(fields)}
	shared.mu.Lock()
	defer shared.mu.Unlock()
	if other := shared.byDefinition[key]; other != nil {
		return other.fields
	}
	if shared.byDefinition == nil || len(shared.byDefinition) >= semaSharedStandardObjectLimit {
		shared.byDefinition = make(map[uintptr]*semaSharedStandardObject)
		shared.byFields = make(map[*schema.Field]*semaSharedStandardObject)
	}
	shared.byDefinition[key] = entry
	shared.byFields[&entry.fields[0]] = entry
	return entry.fields
}

// semaSharedStandardViewFor returns the shared view of an object the project
// shape added, or nil for an object that carries anything else.
func semaSharedStandardViewFor(namespace string, object schema.Object) *semaSharedStandardObjectView {
	if !object.Partial || len(object.Fields) == 0 {
		return nil
	}
	shared := &semaSharedStandardObjects
	shared.mu.RLock()
	entry := shared.byFields[&object.Fields[0]]
	shared.mu.RUnlock()
	if entry == nil || len(entry.fields) != len(object.Fields) || entry.definition.APIName != object.Name {
		return nil
	}
	rest := object
	rest.Fields = nil
	if !reflect.DeepEqual(rest, schema.Object{Name: object.Name, Partial: true}) {
		return nil
	}
	if view, ok := entry.views.Load(namespace); ok {
		return view.(*semaSharedStandardObjectView)
	}
	view := &semaSharedStandardObjectView{provider: buildSemaSObjectFieldProvider(namespace, object)}
	// A summary field takes its type from the other objects of the project.
	if !slices.ContainsFunc(object.Fields, func(field schema.Field) bool { return strings.EqualFold(field.Type, "summary") }) {
		members := typeMembers{name: object.Name}
		semaAddSObjectProviderMembers(&members, view.provider, namespace, nil)
		for key, member := range members.fields {
			member.Modifiers = slices.Clip(member.Modifiers)
			members.fields[key] = member
		}
		view.members = members.fields
	}
	actual, _ := entry.views.LoadOrStore(namespace, view)
	return actual.(*semaSharedStandardObjectView)
}

// semaAddObjectFieldMembers adds the members of an object's fields. A new
// entry of an unchanged standard object starts from the shared members.
func semaAddObjectFieldMembers(members *typeMembers, created bool, namespace string, object schema.Object, objects []schema.Object) {
	if created && len(members.fields) == 0 && members.name == object.Name {
		if view := semaSharedStandardViewFor(namespace, object); view != nil && view.members != nil {
			members.fields = maps.Clone(view.members)
			return
		}
	}
	semaAddSObjectProviderMembers(members, newSemaSObjectFieldProvider(namespace, object), namespace, objects)
	// A feed type's fields are all read-only to Apex. So are the fields of the
	// stock template view, except the Id.
	if view := isOutboundTemplateView(object.Name) && !object.Partial; view || object.GeneratedFeedParent != "" {
		for _, field := range object.Fields {
			key := normalizeName(field.Name)
			if view && key == "id" {
				continue
			}
			if member, ok := members.fields[key]; ok {
				member.Modifiers = append(slices.Clip(member.Modifiers), semaCalculatedFieldModifier)
				members.fields[key] = member
			}
		}
	}
}
