package server

import (
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/storage"
)

// emptyToolingDefinitions are the Tooling objects of a server without project
// source. Each of them answers a query with no records.
var emptyToolingDefinitions = sync.OnceValue(func() storage.OrgState {
	meta := SourceMetadata{ToolingOrg: storage.NewOrgState()}
	meta.ToolingOrg.APIVersion = storage.DefaultRESTAPIVersion
	// An empty project has no files to read, so loading cannot fail.
	_ = meta.loadToolingObjects()
	return meta.ToolingOrg
})

// toolingQueryOrg finds the Tooling object a query reads. A data object the
// org holds is left to the data query.
func (s *Server) toolingQueryOrg(name string, dataObject bool) (storage.OrgState, string, bool) {
	org := s.Source.ToolingOrg
	if org.Objects == nil && !dataObject {
		org = emptyToolingDefinitions()
		org.Namespace = s.Org.Namespace
	}
	objectName, modeled := storage.ResolveVisibleObjectName(org, name)
	if !modeled {
		return org, "", false
	}
	switch objectName {
	case "CustomObject":
		org = withOrgCustomObjects(org, *s.Org)
	case "ApexClass", "ApexTrigger":
		org = withToolingAuthors(org, *s.Org, objectName)
	}
	return org, objectName, true
}

// rejectToolingCustomObject refuses a Tooling query of a custom object's
// records. Tooling has no type for them.
// NATIVE g2p_rest_query org.tsv tool-custom-noid rest 62.0-68.0
func (s *Server) rejectToolingCustomObject(w http.ResponseWriter, name string) bool {
	if !strings.HasSuffix(strings.ToLower(name), "__c") {
		return false
	}
	if canonical, ok := storage.ResolveObjectName(*s.Org, name); ok {
		name = canonical
	}
	writeJSON(w, http.StatusBadRequest, []salesforceError{{ErrorCode: "INVALID_TYPE", Message: "sObject type '" + name + "' is not supported."}})
	return true
}

// customDeveloperName splits an object's API name into its namespace and the
// DeveloperName Tooling reports, which has neither the namespace nor the suffix.
func customDeveloperName(apiName string) (namespace, name string) {
	parts := strings.Split(apiName, "__")
	switch len(parts) {
	case 1:
		return "", apiName
	case 2:
		return "", parts[0]
	default:
		return parts[0], strings.Join(parts[1:len(parts)-1], "__")
	}
}

// isCustomObjectName reports the kinds of object Tooling lists as CustomObject.
// The share, history, feed, tag and change event objects of one are not among
// them.
func isCustomObjectName(name string) bool {
	at := strings.LastIndex(name, "__")
	if at <= 0 {
		return false
	}
	switch strings.ToLower(name[at:]) {
	case "__c", "__mdt", "__e", "__x", "__b", "__kav":
		return true
	}
	return false
}

// withOrgCustomObjects adds the org's custom objects that no source file
// declares to the CustomObject table.
// NATIVE g2p_rest_query org.tsv tool-customobject-meta rest 62.0-68.0
func withOrgCustomObjects(tooling, data storage.OrgState) storage.OrgState {
	table := tooling.Objects["CustomObject"]
	declared := map[string]bool{}
	for _, record := range table.Records {
		name, _ := record.GetField("FullName")
		declared[strings.ToLower(name.String)] = true
	}
	var names []string
	for name := range data.Objects {
		if isCustomObjectName(name) && !declared[strings.ToLower(name)] {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return tooling
	}
	slices.Sort(names)
	records := table.CloneRecords()
	if records == nil {
		records = map[storage.ID]storage.Record{}
	}
	ordinal := len(records)
	for _, name := range names {
		ordinal++
		id := sequenceID("01I", ordinal)
		for _, taken := records[id]; taken; _, taken = records[id] {
			ordinal++
			id = sequenceID("01I", ordinal)
		}
		namespace, developerName := customDeveloperName(name)
		state := "unmanaged"
		if namespace != "" && !strings.EqualFold(namespace, data.Namespace) {
			state = "installed"
		}
		records[id] = storage.Record{ID: id, Object: "CustomObject", Fields: map[string]storage.Value{
			"DeveloperName":   storage.StringValue(developerName),
			"FullName":        storage.StringValue(name),
			"MasterLabel":     storage.StringValue(labelOrFallback(data.Objects[name].Definition.Label, developerName)),
			"NamespacePrefix": storage.StringValue(namespace),
			"ManageableState": storage.StringValue(state),
		}}
	}
	view := storage.ObjectState{Definition: table.Definition}
	view.SetRecords(records)
	tooling.Objects = maps.Clone(tooling.Objects)
	tooling.Objects["CustomObject"] = view
	return tooling
}

// withToolingAuthors lets an Apex class or trigger query read CreatedBy. The
// local user created the sources that record no author.
func withToolingAuthors(tooling, data storage.OrgState, objectName string) storage.OrgState {
	users, ok := data.Objects["User"]
	table := tooling.Objects[objectName]
	if _, present := table.Definition.Fields["CreatedById"]; !ok || present {
		return tooling
	}
	definition := table.Definition
	definition.Fields = maps.Clone(definition.Fields)
	definition.Fields["CreatedById"] = storage.Field{APIName: "CreatedById", Type: storage.FieldReference, ReferenceTo: []string{"User"}}
	definition.Relations = append(slices.Clone(definition.Relations),
		storage.Relationship{Field: "CreatedById", ParentObjects: []string{"User"}, ParentRelationship: "CreatedBy"})
	records := make(map[storage.ID]storage.Record, len(table.Records))
	for id, record := range table.Records {
		fields := maps.Clone(record.Fields)
		if fields == nil {
			fields = map[string]storage.Value{}
		}
		fields["CreatedById"] = storage.IDValue(storage.DefaultUserID)
		record.Fields = fields
		records[id] = record
	}
	view := storage.ObjectState{Definition: definition}
	view.SetRecords(records)
	tooling.Objects = maps.Clone(tooling.Objects)
	tooling.Objects[objectName] = view
	tooling.Objects["User"] = users
	return tooling
}
