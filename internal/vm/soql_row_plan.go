package vm

import (
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

// soqlRowPlan is what a query says about the view of its rows of one object:
// the names it selects and what they mean. It does not depend on the row.
//
// A heap reading counts a text once for all that share its bytes. The rows
// therefore share the meaning of the names and not the texts that each row had
// for itself: its marker makes them from the names again.
type soqlRowPlan struct {
	paths []string // the selected fields, functions replaced by their fields
	// fields has every selected name in lower case, lookups included, with the
	// name as it was written.
	fields      map[string]string
	markerOrder []string // the order of the queried fields marker

	addresses  []storage.Field
	locations  []storage.Field
	loaded     []loadedReferenceField
	parents    [][]string // the selected paths through a parent
	jsonPaths  []string
	unselected map[string]bool // lookups of the record that the query did not select
}

type loadedReferenceField struct {
	field   string
	targets []string
}

// soqlRowPlans keeps the plans of one running query for its next rows.
type soqlRowPlans struct {
	heapRoute heapQueryRoute
	byObject  map[string]*soqlRowPlan
	children  map[int]*soqlRowPlans
	parents   map[soqlParentKey]Value
}

// Rows of a query share parents reached along the same path. A subquery
// has its own plans, so a child cannot alias the outer record.
type soqlParentKey struct {
	path, object string
	id           storage.ID
	selection    int
}

func (p *soqlRowPlans) shareParents(row Value, path string, parts []string) {
	if len(parts) < 2 {
		return
	}
	name, parent, ok := objectFieldValue(row, parts[0])
	if !ok || !isParentProjectionSObject(parent) {
		return
	}
	path += "." + name
	key := soqlParentKey{path: path, object: parent.Type, id: sObjectIDFromFields(parent.Fields)}
	if key.id == "" {
		return
	}
	if p.parents == nil {
		p.parents = make(map[soqlParentKey]Value)
	}
	for {
		previous, found := p.parents[key]
		if !found {
			p.parents[key] = parent
			break
		}
		if sameParentSelection(previous, parent) {
			row.Fields[name] = previous
			parent = previous
			break
		}
		key.selection++
	}
	p.shareParents(parent, path, parts[1:])
}

// A TYPEOF branch can select different fields along the same path.
// Compare the selection, including null fields, before sharing a parent.
func sameParentSelection(a, b Value) bool {
	if a.Ref != 0 && a.Ref == b.Ref {
		return true
	}
	left := a.Fields[sobjectQueriedFieldsField].Coll.GetMap()
	right := b.Fields[sobjectQueriedFieldsField].Coll.GetMap()
	if len(left) != len(right) {
		return false
	}
	for key := range left {
		if _, ok := right[key]; !ok {
			return false
		}
	}
	// The immediate fields can agree while the next hop differs.
	for name, child := range a.Fields {
		if isParentProjectionSObject(child) {
			other := b.Fields[name]
			if !isParentProjectionSObject(other) || other.Type != child.Type || !sameParentSelection(child, other) {
				return false
			}
		}
	}
	return true
}

func (p *soqlRowPlans) child(index int) *soqlRowPlans {
	if p.children == nil {
		p.children = make(map[int]*soqlRowPlans)
	}
	if p.children[index] == nil {
		p.children[index] = &soqlRowPlans{}
	}
	return p.children[index]
}

func (p *soqlRowPlans) forRow(vm *VM, value *Value, record storage.Record, query soql.Query, queryOrg *storage.OrgState) *soqlRowPlan {
	if plan := p.byObject[record.Object]; plan != nil {
		if recordPathVerify {
			fresh, _ := vm.newSOQLRowPlan(value, record, query, queryOrg)
			plan.verify(vm, fresh, *value, record.Object)
		}
		return plan
	}
	plan, reusable := vm.newSOQLRowPlan(value, record, query, queryOrg)
	if reusable && !recordPathOff {
		if p.byObject == nil {
			p.byObject = make(map[string]*soqlRowPlan)
		}
		p.byObject[record.Object] = plan
	}
	return plan
}

// newSOQLRowPlan reports false if another row can need another plan. It gives
// the parents of a TYPEOF their runtime type.
func (vm *VM) newSOQLRowPlan(value *Value, record storage.Record, query soql.Query, queryOrg *storage.OrgState) (*soqlRowPlan, bool) {
	reusable := len(query.Typeofs) == 0
	fields := map[string]string{"id": "id"}
	add := func(name string) { fields[strings.ToLower(name)] = name }
	var paths []string
	for _, field := range query.Fields {
		if strings.EqualFold(strings.TrimSpace(field), "FIELDS(STANDARD)") {
			if queryOrg != nil {
				if object, known := queryOrg.Objects[record.Object]; known {
					if selected, err := query.ExpandFieldsFunctions(object.Definition, []string{field}); err == nil {
						paths = storage.AppendOrderedStandardFields(paths, record.Object, selected)
						continue
					}
				}
			}
			reusable = false
			for selected := range record.Fields {
				paths = append(paths, selected)
			}
		} else if strings.Contains(field, "(") {
			if strings.Contains(field, ".") {
				reusable = false // The alias of a label on a parent makes a new text.
			}
			paths = append(paths, selectedSOQLFunctionFields(field)...)
		} else {
			paths = append(paths, field)
		}
	}
	for _, spec := range query.Typeofs {
		add(spec.Relationship)
		if lookup, ok := vm.parentRelationshipField(record.Object, spec.Relationship); ok {
			add(lookup)
		}
		actual, parent, ok := objectFieldValue(*value, spec.Relationship)
		if !ok || parent.Kind != ValueObject {
			continue
		}
		vm.resolveSOQLParentRuntimeType(&parent, record.Object, spec.Relationship)
		value.Fields[actual] = parent
		selected := spec.Else
		for name, branch := range spec.When {
			if strings.EqualFold(name, parent.Type) {
				selected = branch
				break
			}
		}
		paths = append(paths, spec.Relationship+".Id")
		for _, field := range selected {
			paths = append(paths, spec.Relationship+"."+field)
		}
	}
	for _, field := range paths {
		if strings.Contains(field, "(") {
			for _, selected := range selectedSOQLFunctionFields(field) {
				vm.visitQueriedSObjectField(record.Object, selected, add)
			}
			continue
		}
		vm.visitQueriedSObjectField(record.Object, field, add)
	}
	for _, child := range query.ChildQueries {
		add(child.Relationship)
	}
	plan := &soqlRowPlan{paths: paths, fields: fields, unselected: make(map[string]bool)}
	for field := range fields {
		// Compound getters synthesize values from their components. Materialize
		// selected addresses so serialization and populated maps see that same view.
		if _, definition, ok := vm.sObjectFieldDefinition(record.Object, field); ok {
			switch definition.Type {
			case storage.FieldAddress:
				plan.addresses = append(plan.addresses, definition)
			case storage.FieldLocation:
				plan.locations = append(plan.locations, definition)
			}
		}
	}
	plan.markerOrder = vm.queriedFieldOrder(record.Object, paths, query.ChildQueries)
	plan.loaded = vm.loadedReferenceFields(record.Object, plan)
	for _, field := range paths {
		if strings.Contains(field, "(") {
			continue
		}
		parts := splitSOQLRelationshipFieldPath(field)
		if len(parts) > 1 && !vm.soqlFieldQualifierMatchesObject(record.Object, parts[0]) {
			plan.parents = append(plan.parents, parts)
		}
	}
	plan.jsonPaths = soqlJSONPaths(paths, query.Fields)
	return plan, reusable
}

// queriedFieldOrder is the projection order of a record's Apex text, including
// the identity implicitly returned when it was not selected explicitly.
func (vm *VM) queriedFieldOrder(object string, paths []string, children []soql.ChildQuery) []string {
	var order []string
	add := func(name string) {
		if key := mapKey(String(name)); !containsString(order, key) {
			order = append(order, key)
		}
	}
	for _, path := range paths {
		parts := splitSOQLRelationshipFieldPath(path)
		if len(parts) == 0 {
			continue
		}
		if len(parts) > 1 && vm.soqlFieldQualifierMatchesObject(object, parts[0]) {
			parts = parts[1:]
		}
		add(strings.ToLower(parts[0]))
		if len(parts) > 1 {
			// The lookup behind a parent path prints in the path's place
			// (class-object-display UyDirect, UyCont).
			lookup := strings.ToLower(parts[0])
			if custom, ok := strings.CutSuffix(lookup, "__r"); ok {
				lookup = custom + "__c"
			} else {
				lookup += "id"
			}
			add(lookup)
		}
	}
	for _, child := range children {
		order = append(order, mapKey(String(strings.ToLower(child.Relationship))))
	}
	add("id")
	return order
}

func soqlJSONPaths(paths, selected []string) []string {
	jsonPaths := append([]string(nil), paths...)
	// Expression aliases have slots after the implicit identity.
	var aliases []string
	for _, field := range selected {
		if alias, ok := parseSelectedFunctionAlias(field); ok {
			aliases = append(aliases, alias.Alias)
		}
	}
	if len(aliases) > 0 {
		filtered := jsonPaths[:0]
		for _, path := range jsonPaths {
			isAlias := false
			for _, alias := range aliases {
				if strings.EqualFold(path, alias) {
					isAlias = true
					break
				}
			}
			if !isAlias {
				filtered = append(filtered, path)
			}
		}
		jsonPaths = append(filtered, "Id")
		jsonPaths = append(jsonPaths, aliases...)
	}
	return jsonPaths
}

// marker returns a new queried fields marker for a row of the object.
func (p *soqlRowPlan) marker(object string) Value {
	value := Map()
	value.Type = "Map<String,Boolean>"
	value.Coll.GetMap()[mapKey(String("object"))] = String(object)
	value.Coll.GetMapKeys()[mapKey(String("object"))] = String("object")
	value.Coll.GetMap()[mapKey(String("id"))] = Bool(true)
	value.Coll.GetMapKeys()[mapKey(String("id"))] = String("id")
	for _, name := range p.fields {
		name = strings.ToLower(name)
		value.Coll.GetMap()[mapKey(String(name))] = Bool(true)
		value.Coll.GetMapKeys()[mapKey(String(name))] = String(name)
	}
	value.SetMapOrder(make([]string, len(p.markerOrder)))
	for i, key := range p.markerOrder {
		value.Coll.GetMapOrder()[i] = strings.Clone(key)
	}
	return value
}

// leavesOut reports a lookup that only the hydration put on the row. Ordinary
// fields come from the executor's projection, FIELDS and aliases included.
func (p *soqlRowPlan) leavesOut(vm *VM, value Value, object, field string) bool {
	out, known := p.unselected[field]
	if !known {
		if !vm.queriedSObjectFieldsIncludes(value, field) {
			_, definition, ok := vm.sObjectFieldDefinition(object, field)
			out = ok && definition.Type == storage.FieldReference
		}
		p.unselected[field] = out
	}
	return out
}

func (p *soqlRowPlan) verify(vm *VM, fresh *soqlRowPlan, value Value, object string) {
	sorted := func(names []string) []string { return slices.Sorted(slices.Values(names)) }
	names := func(fields []storage.Field) []string {
		out := make([]string, 0, len(fields))
		for _, field := range fields {
			out = append(out, field.APIName)
		}
		return sorted(out)
	}
	if !slices.Equal(p.paths, fresh.paths) || !maps.Equal(p.fields, fresh.fields) || !slices.Equal(p.markerOrder, fresh.markerOrder) ||
		!slices.Equal(names(p.addresses), names(fresh.addresses)) ||
		!slices.Equal(names(p.locations), names(fresh.locations)) || !reflect.DeepEqual(p.loaded, fresh.loaded) ||
		!reflect.DeepEqual(p.parents, fresh.parents) || !slices.Equal(p.jsonPaths, fresh.jsonPaths) {
		panic("the plan for the rows of a query changed between two rows")
	}
	value.Fields = map[string]Value{sobjectQueriedFieldsField: p.marker(object)}
	for field, out := range p.unselected {
		if out != fresh.leavesOut(vm, value, object, field) {
			panic("a lookup is selected in one row of a query and not in another")
		}
	}
}
