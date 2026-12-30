package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
)

// ProjectDefinitionFingerprint covers what SchemaFingerprint leaves out of the
// named project objects and of the project's registries: lengths, formulas,
// picklists, rules, labels, static resources and custom metadata records. A
// database made with another fingerprint holds older definitions.
//
// Flows are compared rule by rule elsewhere, and grants follow the seeded
// identities, so neither counts here.
func ProjectDefinitionFingerprint(org OrgState, projectObjects []string) (string, error) {
	covered := make(map[string]bool, len(projectObjects))
	for _, name := range projectObjects {
		covered[strings.ToLower(CanonicalObjectKey(name))] = true
	}
	type entry struct {
		Name       string
		Definition map[string]any
		Rows       []json.RawMessage
	}
	var objects []entry
	for name, object := range org.Objects {
		definition := object.Definition
		automated := len(definition.WorkflowRules)+len(definition.ValidationRules)+len(definition.AssignmentRules)+len(definition.AutoResponseRules) != 0 ||
			slices.ContainsFunc(definition.DuplicateRules, func(rule DuplicateRule) bool { return !rule.Seeded })
		metadataRows := (IsCustomMetadataDefinition(definition) || hasSuffixFold(name, "__mdt")) && len(object.Records) != 0
		if !covered[strings.ToLower(name)] && !automated && !metadataRows {
			continue
		}
		item := entry{Name: name}
		if covered[strings.ToLower(name)] || automated {
			var err error
			if item.Definition, err = fingerprintDefinition(definition); err != nil {
				return "", err
			}
		}
		if metadataRows {
			for id, row := range object.Records {
				raw, err := json.Marshal(struct {
					ID     ID
					Fields map[string]Value
				}{id, row.Fields})
				if err != nil {
					return "", err
				}
				item.Rows = append(item.Rows, raw)
			}
			slices.SortFunc(item.Rows, compareRaw)
		}
		objects = append(objects, item)
	}
	slices.SortFunc(objects, func(a, b entry) int { return strings.Compare(a.Name, b.Name) })

	registry := org.Metadata
	registry.ToolingRecords = nil
	registry.ApplicationMenuGrants = nil
	registry.FixtureFeatures = nil
	registry.OrdersOutsideProject = nil
	registry.ProjectFlowOwnershipVersion = 0
	registry.ProjectFlowRootID = ""
	registry.Flows = nil
	registry.FlowDeclarations = nil

	hash := sha256.New()
	if err := json.NewEncoder(hash).Encode(struct {
		Objects  []entry
		Registry MetadataRegistry
	}{objects, registry}); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// fingerprintDefinition is the encoded definition without its flows. The lists
// that a loader can fill in any order are sorted.
func fingerprintDefinition(definition ObjectDefinition) (map[string]any, error) {
	definition.FlowRules = nil
	raw, err := json.Marshal(definition)
	if err != nil {
		return nil, err
	}
	var parts map[string]json.RawMessage
	if err := json.Unmarshal(raw, &parts); err != nil {
		return nil, err
	}
	out := make(map[string]any, len(parts))
	for name, part := range parts {
		var list []json.RawMessage
		if len(part) == 0 || part[0] != '[' {
			out[name] = part
			continue
		}
		if err := json.Unmarshal(part, &list); err != nil {
			return nil, err
		}
		slices.SortFunc(list, compareRaw)
		out[name] = list
	}
	return out, nil
}

func compareRaw(a, b json.RawMessage) int { return strings.Compare(string(a), string(b)) }

// projectRowKey returns how a row of an object whose rows are project files is
// named in the project, or nil for every other object. Two source units can
// have a record of the same name. An empty name matches nothing.
func projectRowKey(name string, object ObjectState) func(Record) string {
	field := "Name"
	switch {
	case IsCustomMetadataDefinition(object.Definition) || hasSuffixFold(name, "__mdt"):
		field = "DeveloperName"
	case name != "ApexClass" && name != "ApexTrigger" && name != "ApexPage" && name != "StaticResource":
		return nil
	}
	return func(row Record) string {
		own := row.Fields[field].String
		if own == "" {
			return ""
		}
		return strings.ToLower(row.Fields["NamespacePrefix"].String + "\x00" + own)
	}
}

// SyncProjectMetadataRows gives an org the custom metadata records, pages and
// static resources that its project holds now, and takes out those it gave up.
// A row keeps its ID as long as the project keeps its file, because other
// records can name it. Rows that the project did not supply stay. The project
// must have loaded without an error: a file that cannot be read is no removal.
func SyncProjectMetadataRows(org *OrgState, project OrgState) error {
	names := []string{"ApexPage", "StaticResource"}
	for name, object := range project.Objects {
		if IsCustomMetadataDefinition(object.Definition) || hasSuffixFold(name, "__mdt") {
			names = append(names, name)
		}
	}
	saved := make(map[string]bool)
	for _, record := range org.Metadata.ToolingRecords {
		if record.Object == "StaticResource" {
			saved[strings.ToLower(org.Namespace+"\x00"+record.Name)] = true
		}
	}
	return syncProjectRows(org, project, names, func(object string, row Record, key string) bool {
		return row.MetadataSourceUnit != "" && !(object == "StaticResource" && saved[key])
	}, true)
}

// SyncProjectApexRows does the same for the classes and triggers of an org
// that has a row for each of them. supplied has the rows of the project before,
// from ProjectApexRows: a fixture can bring others, and those stay. A class that
// does not parse has no row in the project, so remove is false while one of
// them has an error.
func SyncProjectApexRows(org *OrgState, project OrgState, supplied map[string]bool, remove bool) error {
	return syncProjectRows(org, project, apexRowObjects, func(object string, _ Record, key string) bool { return supplied[object+"|"+key] }, remove)
}

var apexRowObjects = []string{"ApexClass", "ApexTrigger"}

// ProjectApexRows names the classes and triggers that a project supplies.
func ProjectApexRows(project OrgState) map[string]bool {
	out := make(map[string]bool)
	for _, name := range apexRowObjects {
		object := project.Objects[name]
		key := projectRowKey(name, object)
		for _, row := range object.Records {
			if k := key(row); k != "" {
				out[name+"|"+k] = true
			}
		}
	}
	return out
}

func syncProjectRows(org *OrgState, project OrgState, names []string, owned func(string, Record, string) bool, remove bool) error {
	type addition struct {
		object  string
		from    ID
		row     Record
		matched bool
	}
	ids := make(map[ID]ID)
	var rows []addition
	touched := make(map[string]bool)
	var gone []ID
	remover := func(name string, id ID) {
		touched[name] = true
		gone = append(gone, id)
		removeProjectRow(org, name, id)
	}
	slices.Sort(names)
	for _, name := range slices.Compact(names) {
		target, exists := org.Objects[name]
		if !exists {
			continue
		}
		source := project.Objects[name]
		key := projectRowKey(name, target)
		if key == nil {
			continue
		}
		// Candidates by name, in the order of their IDs.
		mine, users := make(map[string][]ID), make(map[string]ID)
		for _, id := range sortedRecordIDs(target) {
			row := target.Records[id]
			switch k := key(row); {
			case k == "":
			case owned(name, row, k):
				mine[k] = append(mine[k], id)
			case users[k] == "":
				users[k] = id
			}
		}
		theirs := make(map[string][]ID)
		for _, id := range sortedRecordIDs(source) {
			if k := key(source.Records[id]); k != "" {
				theirs[k] = append(theirs[k], id)
			}
		}
		for _, k := range slices.Sorted(maps.Keys(theirs)) {
			if own := users[k]; own != "" && len(mine[k]) == 0 {
				for _, id := range theirs[k] {
					ids[id] = own // a record of the user
				}
				continue
			}
			pairs := pairProjectRows(theirs[k], mine[k], source, target)
			for _, id := range theirs[k] {
				row := source.Records[id].Clone()
				if row.MetadataSourceUnit == "" {
					row.MetadataSourceUnit = ProjectMetadataSource
				}
				to, matched := pairs[id]
				if matched {
					ids[id] = to
				}
				rows = append(rows, addition{name, id, row, matched})
			}
			for _, id := range mine[k] {
				if remove && !slices.Contains(slices.Collect(maps.Values(pairs)), id) {
					remover(name, id)
				}
			}
		}
		for k, left := range mine {
			if _, kept := theirs[k]; !kept && remove {
				for _, id := range left {
					remover(name, id)
				}
			}
		}
	}
	// A new row takes no ID that a row had until now, or that a record still
	// names: a grant for a removed class is none for the next one.
	generator := NewRuntimeIDGenerator(prefixesForOrg(*org))
	if org.IDSequences != nil {
		generator.Sequences = copySequences(org.IDSequences)
	}
	var named map[string]bool
	for _, added := range rows {
		if added.matched {
			continue
		}
		if named == nil {
			named = namedIDs(*org)
			for _, id := range gone {
				named[shortID(string(id))] = true
			}
		}
		occupied := org.Objects[added.object].Records
		// The fresh project numbers its types anew. The org keeps the prefixes
		// of its records, so the ID can belong to another type here.
		prefix := strings.TrimSpace(org.Objects[added.object].Definition.KeyPrefix)
		id := added.from
		for {
			_, _, taken := LookupRecordByID(occupied, id)
			if !taken && !named[shortID(string(id))] && (prefix == "" || strings.HasPrefix(string(id), prefix)) {
				break
			}
			next, err := generator.NextUnoccupied(added.object, occupied)
			if err != nil {
				return err
			}
			id = next
		}
		named[shortID(string(id))] = true
		ids[added.from] = id
	}
	for _, added := range rows {
		added.row.ID = ids[added.from]
		for field, value := range added.row.Fields {
			if to, moved := ids[value.ID]; moved && value.Kind == ValueID && to != value.ID {
				added.row.Fields[field] = IDValue(to)
			}
		}
		object, _ := EnsureMutableObjectRecords(org, added.object)
		object.PutRecord(added.row.ID, added.row)
		org.Objects[added.object] = *object
		touched[added.object] = true
	}
	if len(touched) == 0 {
		return nil
	}
	org.IDSequences = generator.Sequences
	for name := range touched {
		RebuildObjectIndexes(org, name)
	}
	org.ClearRuntimeSchemaStamp()
	return nil
}

// pairProjectRows finds the saved row of each project row of one name: the one
// of the same source unit, else the one with the same values, else the only
// one that can be meant.
func pairProjectRows(sources, targets []ID, project, saved ObjectState) map[ID]ID {
	pairs := make(map[ID]ID, len(sources))
	used := make(map[ID]bool, len(targets))
	loaded := make(map[string]bool, len(sources))
	for _, id := range sources {
		loaded[project.Records[id].MetadataSourceUnit] = true
	}
	unit := func(row Record) string {
		// A row of an earlier release has no unit. One whose file is gone can
		// be a record that moved to another file.
		if row.MetadataSourceUnit == ProjectMetadataSource || !loaded[row.MetadataSourceUnit] {
			return ""
		}
		return row.MetadataSourceUnit
	}
	free := func(want string) []ID {
		var out []ID
		for _, id := range targets {
			if !used[id] && unit(saved.Records[id]) == want {
				out = append(out, id)
			}
		}
		return out
	}
	pair := func(from, to ID) { pairs[from], used[to] = to, true }
	for _, from := range sources {
		if want := unit(project.Records[from]); want != "" {
			if same := slices.DeleteFunc(slices.Clone(targets), func(id ID) bool { return used[id] || unit(saved.Records[id]) != want }); len(same) == 1 {
				pair(from, same[0])
			}
		}
	}
	for _, from := range sources {
		if _, paired := pairs[from]; paired {
			continue
		}
		for _, to := range targets {
			// A row of another known unit is another record.
			if other := unit(saved.Records[to]); used[to] || other != "" && unit(project.Records[from]) != "" && other != unit(project.Records[from]) {
				continue
			}
			if reflect.DeepEqual(project.Records[from].Fields, saved.Records[to].Fields) {
				pair(from, to)
				break
			}
		}
	}
	for _, from := range sources {
		if _, paired := pairs[from]; paired {
			continue
		}
		want := unit(project.Records[from])
		candidates := free(want)
		if want != "" {
			candidates = append(candidates, free("")...)
		} else {
			for _, to := range targets {
				if !used[to] && unit(saved.Records[to]) != "" {
					candidates = append(candidates, to)
				}
			}
		}
		// Rows without a unit keep the order of their files.
		if len(candidates) != 0 {
			pair(from, candidates[0])
		}
	}
	return pairs
}

func sortedRecordIDs(object ObjectState) []ID {
	ids := make([]ID, 0, len(object.Records))
	for id := range object.Records {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func removeProjectRow(org *OrgState, name string, id ID) {
	object, _ := EnsureMutableObjectRecords(org, name)
	object.DeleteRecord(id)
	org.Objects[name] = *object
	if name != "ApexClass" && name != "ApexPage" {
		return
	}
	// A deleted class or page takes its grants with it.
	var grants []ID
	for grant, row := range org.Objects["SetupEntityAccess"].Records {
		if IDsEqual(row.Fields["SetupEntityId"].ID, id) || IDsEqual(ID(row.Fields["SetupEntityId"].String), id) {
			grants = append(grants, grant)
		}
	}
	if len(grants) == 0 {
		return
	}
	access, _ := EnsureMutableObjectRecords(org, "SetupEntityAccess")
	for _, grant := range grants {
		access.DeleteRecord(grant)
	}
	org.Objects["SetupEntityAccess"] = *access
	RebuildObjectIndexes(org, "SetupEntityAccess")
}

func shortID(id string) string {
	if len(id) == 18 {
		return id[:15]
	}
	return id
}

// namedIDs returns the ID of every record and every ID that a field holds.
func namedIDs(org OrgState) map[string]bool {
	named := make(map[string]bool)
	for _, object := range org.Objects {
		for id, row := range object.Records {
			named[shortID(string(id))] = true
			for _, value := range row.Fields {
				switch {
				case value.Kind == ValueID && value.ID != "":
					named[shortID(string(value.ID))] = true
				case value.Kind == ValueString && (len(value.String) == 15 || len(value.String) == 18):
					named[shortID(value.String)] = true
				}
			}
		}
	}
	return named
}

// ProjectWouldRemove names something of the project that org has and the newly
// loaded project lacks, or returns "". A project with a file that cannot be
// read must not replace the org then.
func ProjectWouldRemove(org, project OrgState) string {
	for _, name := range slices.Sorted(maps.Keys(org.Objects)) {
		object := org.Objects[name]
		definition := object.Definition
		next, declared := project.Objects[name]
		if !declared {
			if IsKnownStandardObject(name) || IsFixturePlaceholderDefinition(definition) {
				if rule := missingProjectFlow(definition.FlowRules, nil); rule != "" {
					return "flow " + rule
				}
				continue
			}
			return "object " + name
		}
		for _, field := range slices.Sorted(maps.Keys(definition.Fields)) {
			if _, kept := next.Definition.Fields[field]; !kept && hasSuffixFold(field, "__c") && !IsFixturePlaceholderDefinition(definition) {
				return "field " + name + "." + field
			}
		}
		for kind, lists := range map[string][2][]string{
			"validation rule":    {ruleNames(definition.ValidationRules, func(r ValidationRule) string { return r.Name }), ruleNames(next.Definition.ValidationRules, func(r ValidationRule) string { return r.Name })},
			"workflow rule":      {ruleNames(definition.WorkflowRules, func(r WorkflowRule) string { return r.Name }), ruleNames(next.Definition.WorkflowRules, func(r WorkflowRule) string { return r.Name })},
			"assignment rule":    {ruleNames(definition.AssignmentRules, func(r AssignmentRule) string { return r.Name }), ruleNames(next.Definition.AssignmentRules, func(r AssignmentRule) string { return r.Name })},
			"auto-response rule": {ruleNames(definition.AutoResponseRules, func(r AutoResponseRule) string { return r.Name }), ruleNames(next.Definition.AutoResponseRules, func(r AutoResponseRule) string { return r.Name })},
			"duplicate rule":     {ruleNames(definition.DuplicateRules, projectDuplicateRule), ruleNames(next.Definition.DuplicateRules, projectDuplicateRule)},
		} {
			for _, rule := range lists[0] {
				if !slices.Contains(lists[1], rule) {
					return kind + " " + name + "." + rule
				}
			}
		}
		if rule := missingProjectFlow(definition.FlowRules, next.Definition.FlowRules); rule != "" {
			return "flow " + rule
		}
		if key := projectRowKey(name, object); key != nil && IsCustomMetadataDefinition(definition) {
			count := make(map[string]int)
			for _, row := range next.Records {
				count[key(row)]++
			}
			for _, row := range object.Records {
				if row.MetadataSourceUnit == "" {
					continue
				}
				if k := key(row); k != "" {
					if count[k]--; count[k] < 0 {
						return "record " + name + "." + row.Fields["DeveloperName"].String
					}
				}
			}
		}
	}
	if rule := missingProjectFlow(org.Metadata.Flows, project.Metadata.Flows); rule != "" {
		return "flow " + rule
	}
	if rule := missingProjectFlow(org.Metadata.FlowDeclarations, project.Metadata.FlowDeclarations); rule != "" {
		return "flow " + rule
	}
	return registryWouldLose(org, project)
}

// registryWouldLose compares every list and map of the metadata registry, so
// that a new kind of metadata is covered without another case.
func registryWouldLose(org, project OrgState) string {
	saved, next := reflect.ValueOf(org.Metadata), reflect.ValueOf(project.Metadata)
	for i := range saved.NumField() {
		field := saved.Type().Field(i)
		if !field.IsExported() {
			continue
		}
		switch field.Name {
		case "ToolingRecords", "FixtureFeatures", "ApplicationMenuGrants", "Flows", "FlowDeclarations":
			continue // of the org itself, or compared by the caller
		}
		have, want := saved.Field(i), next.Field(i)
		switch have.Kind() {
		case reflect.Slice:
			left := make(map[string]int)
			for j := range want.Len() {
				left[registryEntryName(want.Index(j))]++
			}
			for j := range have.Len() {
				if resource, ok := have.Index(j).Interface().(StaticResourceMetadata); ok && slices.ContainsFunc(org.Metadata.ToolingRecords, func(saved SavedToolingRecord) bool {
					return saved.Object == "StaticResource" && strings.EqualFold(saved.Name, resource.Name)
				}) {
					continue // saved through the API
				}
				name := registryEntryName(have.Index(j))
				if left[name]--; left[name] < 0 {
					return field.Name + " " + strings.Trim(name, ".")
				}
			}
		case reflect.Map:
			// A profile or permission set that did not load is missing within
			// an entry.
			saved, savedErr := json.Marshal(have.Interface())
			loaded, loadedErr := json.Marshal(want.Interface())
			if have.Len() != 0 && (savedErr != nil || loadedErr != nil || string(saved) != string(loaded)) {
				return field.Name
			}
		}
	}
	// Record types of permission sets are kept with the definition.
	for key := range org.Objects["PermissionSet"].Definition.Metadata {
		if _, kept := project.Objects["PermissionSet"].Definition.Metadata[key]; !kept {
			return "settings of a permission set"
		}
	}
	return ""
}

func registryEntryName(entry reflect.Value) string {
	if entry.Kind() == reflect.String {
		return strings.ToLower(entry.String())
	}
	if entry.Kind() != reflect.Struct {
		return ""
	}
	var parts []string
	for i := range entry.NumField() {
		switch field := entry.Type().Field(i); field.Name {
		case "Name", "Namespace", "NamespacePrefix", "Language", "Kind", "Type", "Object", "ObjectName", "SObjectName", "SObject",
			"Profile", "ProfileName", "ValueSet", "MasterLabel", "FullName", "DeveloperName":
			if entry.Field(i).Kind() == reflect.String {
				parts = append(parts, strings.ToLower(entry.Field(i).String()))
			}
		}
	}
	return strings.Join(parts, ".")
}

func projectDuplicateRule(rule DuplicateRule) string {
	if rule.Seeded || !rule.ProjectSourceOwned {
		return ""
	}
	return rule.Name
}

func ruleNames[R any](rules []R, name func(R) string) []string {
	var out []string
	for _, rule := range rules {
		if n := name(rule); n != "" {
			out = append(out, strings.ToLower(n))
		}
	}
	return out
}

func missingProjectFlow(saved, project []FlowRule) string {
	for _, rule := range saved {
		if rule.ProjectSourceOwned && !slices.ContainsFunc(project, func(next FlowRule) bool { return strings.EqualFold(next.Name, rule.Name) }) {
			return rule.Name
		}
	}
	return ""
}

// DropRemovedMetadataTypes takes out custom metadata types that the project
// gave up together with their records. A type that still has a record of
// another origin stays.
func DropRemovedMetadataTypes(org *OrgState, project OrgState) {
	var removed []string
	for name, object := range org.Objects {
		if _, declared := project.Objects[name]; declared || !IsCustomMetadataDefinition(object.Definition) {
			continue
		}
		owned := true
		for _, row := range object.Records {
			owned = owned && row.MetadataSourceUnit != ""
		}
		if owned {
			removed = append(removed, name)
		}
	}
	if len(removed) == 0 {
		return
	}
	org.Objects = maps.Clone(org.Objects)
	for _, name := range removed {
		DeleteObject(org, name)
	}
}

// AddNewFieldGrants gives an org the object and field permissions that the
// project declares for objects and fields that the org did not have before.
// Without them a new field stays hidden from Apex. Grants for what it already
// had can have been changed in the org and stay.
func AddNewFieldGrants(org *OrgState, before, project OrgState) error {
	parents := permissionSetsByName(*org)
	projectParents := make(map[ID]ID)
	for name, id := range permissionSetsByName(project) {
		if own, exists := parents[name]; exists {
			projectParents[id] = own
		}
	}
	text := func(value Value) string {
		if value.Kind == ValueID {
			return string(value.ID)
		}
		return value.String
	}
	isNew := func(row Record) bool {
		objectName, _ := row.GetField("SobjectType")
		object, had := before.Objects[text(objectName)]
		field, _ := row.GetField("Field")
		if !had || text(field) == "" {
			return !had
		}
		_, name, _ := strings.Cut(text(field), ".")
		_, had = ResolveFieldName(object.Definition, "", name)
		return !had
	}
	for _, name := range []string{"ObjectPermissions", "FieldPermissions"} {
		source := project.Objects[name]
		if _, exists := org.Objects[name]; !exists {
			continue
		}
		key := func(parent ID, row Record) string {
			objectName, _ := row.GetField("SobjectType")
			field, _ := row.GetField("Field")
			return strings.ToLower(shortID(string(parent)) + "|" + text(objectName) + "|" + text(field))
		}
		var present map[string]bool
		var target *ObjectState
		generator := NewRuntimeIDGenerator(prefixesForOrg(*org))
		for _, id := range sortedRecordIDs(source) {
			row := source.Records[id]
			parent, _ := row.GetField("ParentId")
			own, exists := projectParents[ID(text(parent))]
			if !exists || !isNew(row) {
				continue
			}
			if target == nil {
				if org.IDSequences != nil {
					generator.Sequences = copySequences(org.IDSequences)
				}
				target, _ = EnsureMutableObjectRecords(org, name)
				present = make(map[string]bool, len(target.Records))
				for _, saved := range target.Records {
					savedParent, _ := saved.GetField("ParentId")
					present[key(ID(text(savedParent)), saved)] = true
				}
			}
			if present[key(own, row)] {
				continue
			}
			next, err := generator.NextUnoccupied(name, target.Records)
			if err != nil {
				return err
			}
			row = row.Clone()
			row.ID = next
			row.Fields["ParentId"] = IDValue(own)
			if _, held := row.Fields["Id"]; held {
				row.Fields["Id"] = IDValue(next)
			}
			target.PutRecord(next, row)
		}
		if target != nil {
			org.IDSequences = generator.Sequences
			org.Objects[name] = *target
			RebuildObjectIndexes(org, name)
		}
	}
	return nil
}

// permissionSetsByName names a set by its own name, or by the profile that
// owns it.
func permissionSetsByName(org OrgState) map[string]ID {
	out := make(map[string]ID)
	for id, row := range org.Objects["PermissionSet"].Records {
		name := "set|" + row.Fields["NamespacePrefix"].String + "|" + row.Fields["Name"].String
		if row.Fields["IsOwnedByProfile"].Boolean {
			profileID := row.Fields["ProfileId"].ID
			if profileID == "" {
				profileID = ID(row.Fields["ProfileId"].String)
			}
			_, profile, found := LookupRecordByID(org.Objects["Profile"].Records, profileID)
			if !found {
				continue
			}
			name = "profile|" + profile.Fields["Name"].String
		}
		out[strings.ToLower(name)] = id
	}
	return out
}
