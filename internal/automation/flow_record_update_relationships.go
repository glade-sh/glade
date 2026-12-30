package automation

import (
	"strings"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/storage"
)

// This marker is local to automation compilation; it is not a persisted schema field.
const processBuilderPersonAccountsFeature = "__glade_process_person_accounts"

// A related-record update can name a triggering-record relationship without
// repeating its target object. Resolve standard relationships from describe
// metadata before lowering the update; relationship names need not be object
// names, and polymorphic relationships do not identify a single target.
func flowResolveStandardRelationshipUpdates(raw *flowXML, definitions ...storage.ObjectDefinition) {
	trigger := strings.TrimSpace(raw.Start.TriggerType)
	if len(raw.RecordUpdates) == 0 || !strings.EqualFold(trigger, "RecordAfterSave") && !strings.EqualFold(trigger, "RecordBeforeDelete") {
		return
	}
	definition, ok := storage.StandardObjectDefinition(strings.TrimSpace(raw.Start.Object))
	if len(definitions) > 0 {
		definition, ok = definitions[0], true
	}
	if !ok {
		return
	}
	for i := range raw.RecordUpdates {
		update := &raw.RecordUpdates[i]
		if strings.TrimSpace(update.Object) != "" {
			continue
		}
		reference := strings.TrimSpace(update.InputReference)
		relationship := ""
		for _, prefix := range []string{"$Record.", "Record."} {
			if strings.HasPrefix(reference, prefix) {
				relationship = strings.TrimPrefix(reference, prefix)
				break
			}
		}
		if relationship == "" || strings.Contains(relationship, ".") {
			continue
		}
		for _, field := range definition.Fields {
			if field.Type != storage.FieldReference || len(field.ReferenceTo) != 1 || !strings.EqualFold(storage.ParentRelationshipName(field), relationship) {
				continue
			}
			update.Object = field.ReferenceTo[0]
			break
		}
	}
}

// flowResolveRelatedChildren names the object of an Update Records element that updates
// the children of the record, or those of its parent. A relationship that neither the
// project nor the standard objects have stays unresolved, and the element is named as left
// out.
func flowResolveRelatedChildren(raw *flowXML, definitions ...map[string]storage.ObjectDefinition) {
	project := map[string]storage.ObjectDefinition{}
	if len(definitions) > 0 && definitions[0] != nil {
		project = definitions[0]
	}
	find := func(name string) (storage.ObjectDefinition, bool) {
		for known, definition := range project {
			if strings.EqualFold(known, name) {
				return definition, true
			}
		}
		return storage.StandardObjectDefinition(name)
	}
	for i := range raw.RecordUpdates {
		update := &raw.RecordUpdates[i]
		path := storage.FlowRelatedPath(update.InputReference)
		current, ok := find(strings.TrimSpace(raw.Start.Object))
		if strings.TrimSpace(update.Object) != "" || len(path) == 0 || !ok {
			continue
		}
		for _, relationship := range path[:len(path)-1] {
			var lookup storage.Field
			if lookup, ok = storage.ParentLookup(current, relationship); ok {
				current, ok = find(lookup.ReferenceTo[0])
			}
			if !ok {
				break
			}
		}
		if !ok {
			continue
		}
		relationship := path[len(path)-1]
		if _, parent := storage.ParentLookup(current, relationship); parent {
			continue // The element updates one parent; the other reader has it.
		}
		update.Object = flowRelatedChildObject(project, current.APIName, relationship)
	}
}

func flowRelatedChildObject(project map[string]storage.ObjectDefinition, parent, relationship string) string {
	for _, child := range project {
		if _, ok := storage.ChildLookup(child, parent, relationship); ok {
			return child.APIName
		}
	}
	for _, name := range storage.KnownStandardObjectNames() {
		if child, ok := storage.StandardObjectDefinition(name); ok {
			if _, ok := storage.ChildLookup(child, parent, relationship); ok {
				return child.APIName
			}
		}
	}
	return ""
}

// flowResolveOwnDeletes names the object of a Delete Records element that deletes the
// record which started the flow.
func flowResolveOwnDeletes(raw *flowXML) {
	for i := range raw.RecordDeletes {
		del := &raw.RecordDeletes[i]
		if strings.TrimSpace(del.Object) == "" && strings.EqualFold(strings.TrimSpace(del.InputReference), "$Record") && strings.EqualFold(strings.TrimSpace(raw.Start.TriggerType), "RecordAfterSave") {
			del.Object = strings.TrimSpace(raw.Start.Object)
		}
	}
}

func flowProjectRelationshipDefinitions(p project.Project, schemas *projectSchemaLoader) map[string]storage.ObjectDefinition {
	if len(p.FlowFiles) == 0 || len(p.ObjectFiles) == 0 && len(p.FieldFiles) == 0 {
		return nil
	}
	s, err := schemas.load()
	if err != nil {
		return nil
	}
	org := newProjectOrg(p)
	definitions := make(map[string]storage.ObjectDefinition)
	personAccounts := false
	for _, feature := range project.EffectiveOrgShapeFeatures(p) {
		if strings.EqualFold(feature, "PersonAccounts") {
			personAccounts = true
			break
		}
	}
	for name, describe := range sobject.BuildDescribeRegistry(s).Objects {
		definition := org.WithDeclaredPrefixes(sobject.ToObjectDefinition(describe))
		if personAccounts && strings.EqualFold(name, "Account") {
			if definition.Metadata == nil {
				definition.Metadata = make(map[string]string)
			}
			definition.Metadata[processBuilderPersonAccountsFeature] = "true"
		}
		definitions[name] = definition
	}
	return definitions
}

// newProjectOrg is an empty org that knows the namespaces the project declares.
func newProjectOrg(p project.Project) storage.OrgState {
	org := storage.NewOrgState()
	org.Namespace = p.Namespace
	org.SetSourceNamespaces(p.SourceNamespaces)
	org.Metadata.DeclaredPackages = p.DeclaredPackageNamespaces()
	return org
}
