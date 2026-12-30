package storage

import (
	"reflect"
	"slices"
	"testing"
)

func metadataTypeOrg(rows map[ID]string) OrgState {
	org := NewOrgState()
	object := NewObjectState(ObjectDefinition{APIName: "Conf__mdt", KeyPrefix: "m00", Fields: map[string]Field{
		"DeveloperName": {APIName: "DeveloperName", Type: FieldString},
		"Next__c":       {APIName: "Next__c", Type: FieldReference, ReferenceTo: []string{"Conf__mdt"}},
	}})
	for id, name := range rows {
		object.PutRecord(id, Record{ID: id, Object: "Conf__mdt", MetadataSourceUnit: ProjectMetadataSource, Fields: map[string]Value{
			"DeveloperName": StringValue(name), "NamespacePrefix": NullValue(),
		}})
	}
	org.Objects["Conf__mdt"] = object
	return org
}

// A new file shifts the IDs that a fresh project gives its records. The org
// keeps the ones it has, and a reference follows its record.
func TestSyncProjectMetadataRowsKeepsIDs(t *testing.T) {
	org := metadataTypeOrg(map[ID]string{"m00000000000001": "A", "m00000000000002": "C", "m00000000000003": "Gone"})
	own := Record{ID: "m00000000000009", Object: "Conf__mdt", Fields: map[string]Value{"DeveloperName": StringValue("Mine")}}
	object := org.Objects["Conf__mdt"]
	object.PutRecord(own.ID, own)
	org.Objects["Conf__mdt"] = object

	project := metadataTypeOrg(map[ID]string{"m00000000000001": "A", "m00000000000002": "B", "m00000000000003": "C"})
	project.Objects["Conf__mdt"].Records["m00000000000001"].Fields["Next__c"] = IDValue("m00000000000003")
	project.Objects["Conf__mdt"].Records["m00000000000002"].Fields["Next__c"] = IDValue("m00000000000002")
	for range 2 {
		if err := SyncProjectMetadataRows(&org, project); err != nil {
			t.Fatal(err)
		}
		ids := map[string]ID{}
		for id, row := range org.Objects["Conf__mdt"].Records {
			ids[row.Fields["DeveloperName"].String] = id
		}
		if len(ids) != 4 || ids["A"] != "m00000000000001" || ids["C"] != "m00000000000002" || ids["Mine"] != own.ID || ids["Gone"] != "" {
			t.Fatalf("IDs = %v", ids)
		}
		rows := org.Objects["Conf__mdt"].Records
		if got := rows[ids["A"]].Fields["Next__c"].ID; got != ids["C"] {
			t.Errorf("A names %s, want C at %s", got, ids["C"])
		}
		if got := rows[ids["B"]].Fields["Next__c"].ID; got != ids["B"] {
			t.Errorf("B names %s, want itself at %s", got, ids["B"])
		}
	}
}

func TestDropRemovedMetadataTypes(t *testing.T) {
	org := metadataTypeOrg(map[ID]string{"m00000000000001": "A"})
	DropRemovedMetadataTypes(&org, org)
	if _, ok := org.Objects["Conf__mdt"]; !ok {
		t.Fatal("dropped a type of the project")
	}
	own := metadataTypeOrg(nil)
	object := own.Objects["Conf__mdt"]
	object.PutRecord("m00000000000001", Record{ID: "m00000000000001", Object: "Conf__mdt"})
	own.Objects["Conf__mdt"] = object
	DropRemovedMetadataTypes(&own, NewOrgState())
	if _, ok := own.Objects["Conf__mdt"]; !ok {
		t.Error("dropped a record that no project file supplied")
	}
	DropRemovedMetadataTypes(&org, NewOrgState())
	if _, ok := org.Objects["Conf__mdt"]; ok {
		t.Error("kept a type that the project gave up")
	}
}

func TestProjectDefinitionFingerprint(t *testing.T) {
	build := func(change func(*OrgState, *ObjectDefinition)) string {
		t.Helper()
		org := NewOrgState()
		definition := ObjectDefinition{APIName: "Item__c", Label: "Item", Fields: map[string]Field{
			"Note__c": {APIName: "Note__c", Type: FieldString, Length: 20},
		}, ValidationRules: []ValidationRule{{Name: "One"}, {Name: "Two"}}}
		org.Metadata.Labels = []LabelMetadata{{Name: "Greeting", Value: "hello"}}
		change(&org, &definition)
		org.Objects["Item__c"] = NewObjectState(definition)
		got, err := ProjectDefinitionFingerprint(org, []string{"item__C"})
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	base := build(func(*OrgState, *ObjectDefinition) {})
	for name, change := range map[string]func(*OrgState, *ObjectDefinition){
		"rule order":     func(_ *OrgState, d *ObjectDefinition) { slices.Reverse(d.ValidationRules) },
		"flow":           func(_ *OrgState, d *ObjectDefinition) { d.FlowRules = []FlowRule{{Name: "F"}} },
		"tooling record": func(o *OrgState, _ *ObjectDefinition) { o.Metadata.ToolingRecords = []SavedToolingRecord{{Name: "X"}} },
		"other object": func(o *OrgState, _ *ObjectDefinition) {
			o.Objects["Local__c"] = NewObjectState(ObjectDefinition{APIName: "Local__c"})
		},
	} {
		if build(change) != base {
			t.Errorf("%s changes the fingerprint", name)
		}
	}
	for name, change := range map[string]func(*OrgState, *ObjectDefinition){
		"length": func(_ *OrgState, d *ObjectDefinition) {
			d.Fields["Note__c"] = Field{APIName: "Note__c", Type: FieldString, Length: 5}
		},
		"object label": func(_ *OrgState, d *ObjectDefinition) { d.Label = "Thing" },
		"rule":         func(_ *OrgState, d *ObjectDefinition) { d.ValidationRules[1].Name = "Three" },
		"custom label": func(o *OrgState, _ *ObjectDefinition) { o.Metadata.Labels[0].Value = "good day" },
	} {
		if build(change) == base {
			t.Errorf("%s does not change the fingerprint", name)
		}
	}
}

// Two source units can have a record of the same name. Each keeps its ID and
// its values.
func TestSyncProjectMetadataRowsKeepsSourceUnitsApart(t *testing.T) {
	build := func(values map[ID][2]string) OrgState {
		org := metadataTypeOrg(nil)
		object := org.Objects["Conf__mdt"]
		for id, value := range values {
			object.PutRecord(id, Record{ID: id, Object: "Conf__mdt", MetadataSourceUnit: value[0], Fields: map[string]Value{
				"DeveloperName": StringValue("shared"), "NamespacePrefix": NullValue(), "Value__c": StringValue(value[1]),
			}})
		}
		org.Objects["Conf__mdt"] = object
		return org
	}
	// The project numbers its records the other way round now.
	for name, units := range map[string][2]string{"known units": {"sfdx:a", "sfdx:b"}, "no units": {"", ""}} {
		marked := func(unit string) string {
			if unit == "" {
				return ProjectMetadataSource
			}
			return unit
		}
		org := build(map[ID][2]string{"m00000000000001": {marked(units[0]), "from a"}, "m00000000000002": {marked(units[1]), "from b"}})
		project := build(map[ID][2]string{"m00000000000001": {units[1], "from b"}, "m00000000000002": {units[0], "from a, new"}})
		if err := SyncProjectMetadataRows(&org, project); err != nil {
			t.Fatal(err)
		}
		rows := org.Objects["Conf__mdt"].Records
		if len(rows) != 2 || rows["m00000000000001"].Fields["Value__c"].String != "from a, new" || rows["m00000000000002"].Fields["Value__c"].String != "from b" {
			t.Errorf("%s: rows = %+v", name, rows)
		}
	}
}

// A new class does not take over what still names a removed one.
func TestSyncProjectApexRowsNeverReusesANamedID(t *testing.T) {
	build := func(classes map[ID]string) OrgState {
		org := NewOrgState()
		object := NewObjectState(ObjectDefinition{APIName: "ApexClass", KeyPrefix: "01p"})
		for id, name := range classes {
			object.PutRecord(id, Record{ID: id, Object: "ApexClass", Fields: map[string]Value{"Name": StringValue(name)}})
		}
		org.Objects["ApexClass"] = object
		org.Objects["SetupEntityAccess"] = NewObjectState(ObjectDefinition{APIName: "SetupEntityAccess", KeyPrefix: "0J0"})
		org.Objects["Note__c"] = NewObjectState(ObjectDefinition{APIName: "Note__c", KeyPrefix: "a00"})
		return org
	}
	org := build(map[ID]string{"01p000000000001": "A", "01p000000000002": "Z"})
	supplied := ProjectApexRows(build(map[ID]string{"1": "A", "2": "Z", "3": "B"}))
	for object, field := range map[string]string{"SetupEntityAccess": "SetupEntityId", "Note__c": "ClassId__c"} {
		state := org.Objects[object]
		state.PutRecord(ID(state.Definition.KeyPrefix+"000000000001"), Record{Object: object, Fields: map[string]Value{field: IDValue("01p000000000001")}})
		org.Objects[object] = state
	}
	if err := SyncProjectApexRows(&org, build(map[ID]string{"01p000000000001": "Z"}), supplied, false); err != nil {
		t.Fatal(err)
	}
	if len(org.Objects["ApexClass"].Records) != 2 {
		t.Fatal("a class was removed while the project has an error")
	}
	if err := SyncProjectApexRows(&org, build(map[ID]string{"01p000000000001": "Z"}), supplied, true); err != nil {
		t.Fatal(err)
	}
	if len(org.Objects["SetupEntityAccess"].Records) != 0 {
		t.Error("the grant for the removed class stays")
	}
	if err := SyncProjectApexRows(&org, build(map[ID]string{"01p000000000001": "B", "01p000000000002": "Z"}), supplied, true); err != nil {
		t.Fatal(err)
	}
	rows := org.Objects["ApexClass"].Records
	if len(rows) != 2 || rows["01p000000000002"].Fields["Name"].String != "Z" {
		t.Fatalf("classes = %+v", rows)
	}
	if _, reused := rows["01p000000000001"]; reused {
		t.Error("B has the ID that a record still names for A")
	}
}

func TestSyncProjectMetadataRowsRemovesTheLastResource(t *testing.T) {
	org := NewOrgState()
	org.Metadata.ToolingRecords = []SavedToolingRecord{{Object: "StaticResource", Name: "Saved"}}
	object := NewObjectState(ObjectDefinition{APIName: "StaticResource", KeyPrefix: "081"})
	for id, name := range map[ID]string{"081000000000001": "Banner", "081000000000002": "Saved"} {
		object.PutRecord(id, Record{ID: id, Object: "StaticResource", MetadataSourceUnit: ProjectMetadataSource, Fields: map[string]Value{"Name": StringValue(name)}})
	}
	org.Objects["StaticResource"] = object
	if err := SyncProjectMetadataRows(&org, NewOrgState()); err != nil {
		t.Fatal(err)
	}
	rows := org.Objects["StaticResource"].Records
	if _, kept := rows["081000000000002"]; !kept || len(rows) != 1 {
		t.Errorf("rows = %+v, want the one saved through the API", rows)
	}
}

// Only what the org did not have before brings its grants, under the saved IDs
// of the permission sets.
func TestAddNewFieldGrants(t *testing.T) {
	build := func(set ID, fields ...string) OrgState {
		org := NewOrgState()
		definition := ObjectDefinition{APIName: "Item__c", Fields: map[string]Field{}}
		grants := NewObjectState(ObjectDefinition{APIName: "FieldPermissions", KeyPrefix: "01k"})
		for i, field := range fields {
			definition.Fields[field] = Field{APIName: field, Type: FieldString}
			id := ID("01k00000000000" + string(rune('1'+i)))
			grants.PutRecord(id, Record{ID: id, Object: "FieldPermissions", Fields: map[string]Value{
				"ParentId": IDValue(set), "SobjectType": StringValue("Item__c"), "Field": StringValue("Item__c." + field), "PermissionsRead": BooleanValue(true),
			}})
		}
		sets := NewObjectState(ObjectDefinition{APIName: "PermissionSet", KeyPrefix: "0PS"})
		sets.PutRecord(set, Record{ID: set, Object: "PermissionSet", Fields: map[string]Value{"Name": StringValue("Reader")}})
		org.Objects["Item__c"], org.Objects["FieldPermissions"], org.Objects["PermissionSet"] = NewObjectState(definition), grants, sets
		return org
	}
	before := build("0PS000000000007", "Old__c", "Hidden__c")
	saved := before.Objects["FieldPermissions"]
	saved.DeleteRecord("01k000000000002") // taken out in the org
	before.Objects["FieldPermissions"] = saved
	org := before.Clone()
	project := build("0PS000000000001", "Old__c", "Hidden__c", "New__c")
	for range 2 {
		if err := AddNewFieldGrants(&org, before, project); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, row := range org.Objects["FieldPermissions"].Records {
			if row.Fields["ParentId"].ID != "0PS000000000007" {
				t.Errorf("a grant names the set %s", row.Fields["ParentId"].ID)
			}
			got = append(got, row.Fields["Field"].String)
		}
		slices.Sort(got)
		if !slices.Equal(got, []string{"Item__c.New__c", "Item__c.Old__c"}) {
			t.Fatalf("grants = %v", got)
		}
	}
}

// A class that a fixture brought is none of the project's.
func TestSyncProjectApexRowsKeepsOtherClasses(t *testing.T) {
	org := NewOrgState()
	object := NewObjectState(ObjectDefinition{APIName: "ApexClass", KeyPrefix: "01p"})
	object.PutRecord("01p000000000001", Record{ID: "01p000000000001", Object: "ApexClass", Fields: map[string]Value{"Name": StringValue("FixtureOnly")}})
	org.Objects["ApexClass"] = object
	if err := SyncProjectApexRows(&org, NewOrgState(), map[string]bool{}, true); err != nil {
		t.Fatal(err)
	}
	if len(org.Objects["ApexClass"].Records) != 1 {
		t.Error("the class of the fixture is gone")
	}
}

// The guard must see every list of the registry, also one added later.
func TestProjectWouldRemoveSeesEveryRegistryList(t *testing.T) {
	own := map[string]bool{"ToolingRecords": true, "FixtureFeatures": true}
	registry := reflect.TypeFor[MetadataRegistry]()
	for i := range registry.NumField() {
		field := registry.Field(i)
		if field.Type.Kind() != reflect.Slice || own[field.Name] {
			continue
		}
		org := NewOrgState()
		entry := reflect.New(field.Type.Elem()).Elem()
		if entry.Kind() == reflect.Struct {
			for name, value := range map[string]any{"Name": "Held", "ProjectSourceOwned": true} {
				if part := entry.FieldByName(name); part.IsValid() {
					part.Set(reflect.ValueOf(value).Convert(part.Type()))
				}
			}
		}
		list := reflect.ValueOf(&org.Metadata).Elem().Field(i)
		list.Set(reflect.Append(list, entry))
		if ProjectWouldRemove(org, NewOrgState()) == "" {
			t.Errorf("%s: a missing entry is not seen", field.Name)
		}
		if removed := ProjectWouldRemove(org, org); removed != "" {
			t.Errorf("%s: %s is missing in the same project", field.Name, removed)
		}
	}
}
