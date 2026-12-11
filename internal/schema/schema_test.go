package schema

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/namespaceremap"
	"github.com/glade-sh/glade/internal/project"
)

func TestLoadProject(t *testing.T) {
	root := t.TempDir()
	objectPath := filepath.Join(root, "force-app/main/objects/Thing__c/Thing__c.object-meta.xml")
	fieldPath := filepath.Join(root, "force-app/main/objects/Thing__c/fields/Parent__c.field-meta.xml")
	globalPicklistFieldPath := filepath.Join(root, "force-app/main/objects/Thing__c/fields/State__c.field-meta.xml")
	formulaFieldPath := filepath.Join(root, "force-app/main/objects/Thing__c/fields/Score__c.field-meta.xml")
	encryptedFieldPath := filepath.Join(root, "force-app/main/objects/Thing__c/fields/Secret__c.field-meta.xml")
	rootFieldPath := filepath.Join(root, "force-app/main/objects/Thing__c/Legacy__c.field-meta.xml")
	valueSetPath := filepath.Join(root, "force-app/main/globalValueSets/States.globalValueSet-meta.xml")
	recordTypePath := filepath.Join(root, "force-app/main/objects/Thing__c/recordTypes/Business.recordType-meta.xml")
	lowercaseRecordTypePath := filepath.Join(root, "force-app/main/objects/Thing__c/recordTypes/Consumer.recordtype-meta.xml")
	validationRulePath := filepath.Join(root, "force-app/main/objects/Thing__c/validationRules/Block.validationRule-meta.xml")
	writeFile(t, objectPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Thing</label><pluralLabel>Things</pluralLabel><sharingModel>ReadWrite</sharingModel><enableSharing>true</enableSharing></CustomObject>`)
	writeFile(t, fieldPath, `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Parent__c</fullName><label>Parent</label><type>Picklist</type><referenceTo>Thing__c</referenceTo><referenceTo>Account</referenceTo><relationshipName>Parent__r</relationshipName><childRelationshipName>Children__r</childRelationshipName><deleteConstraint>Cascade</deleteConstraint><lookupFilter><active>true</active><filterItems><field>Account.Name</field><operation>equals</operation><value>Acme</value></filterItems><isOptional>true</isOptional></lookupFilter><valueSet><valueSetDefinition><value><fullName>Hot</fullName><default>true</default><label>Hot Label</label></value><value><fullName>Cold</fullName><isActive>false</isActive></value></valueSetDefinition></valueSet></CustomField>`)
	writeFile(t, globalPicklistFieldPath, `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>State__c</fullName><label>State</label><type>Picklist</type><valueSet><restricted>true</restricted><valueSetName>States</valueSetName></valueSet></CustomField>`)
	writeFile(t, valueSetPath, `<GlobalValueSet xmlns="http://soap.sforce.com/2006/04/metadata"><customValue><fullName>AL</fullName><default>false</default><label>Alabama</label></customValue><customValue><fullName>PA</fullName><isActive>false</isActive><label>Pennsylvania</label></customValue></GlobalValueSet>`)
	writeFile(t, formulaFieldPath, `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Score__c</fullName><label>Score</label><type>Number</type><formula>1 + 1</formula></CustomField>`)
	writeFile(t, encryptedFieldPath, `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Secret__c</fullName><label>Secret</label><type>EncryptedText</type></CustomField>`)
	writeFile(t, rootFieldPath, `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Legacy__c</fullName><label>Legacy</label><type>Text</type></CustomField>`)
	writeFile(t, recordTypePath, `<RecordType xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Business</fullName><label>Business Thing</label><active>true</active><default>true</default><description>Business records</description><picklistValues><picklist>State__c</picklist><values><fullName>AL</fullName><default>true</default></values><values><fullName>PA</fullName><default>false</default></values></picklistValues></RecordType>`)
	writeFile(t, lowercaseRecordTypePath, `<RecordType xmlns="http://soap.sforce.com/2006/04/metadata"><label>Consumer Thing</label><active>false</active></RecordType>`)
	writeFile(t, validationRulePath, `<ValidationRule xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Block</fullName><active>true</active><errorConditionFormula>Parent__c = "Blocked"</errorConditionFormula><errorMessage>blocked by &quot;rule&quot; and &#39;apostrophe&#39;</errorMessage><errorDisplayField>Parent__c</errorDisplayField></ValidationRule>`)

	s, err := LoadProject(project.Project{ObjectFiles: []string{objectPath}, FieldFiles: []string{fieldPath, globalPicklistFieldPath, formulaFieldPath, encryptedFieldPath, rootFieldPath}, GlobalValueSetFiles: []string{valueSetPath}, RecordTypeFiles: []string{recordTypePath, lowercaseRecordTypePath}, ValidationRuleFiles: []string{validationRulePath}})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Objects) != 1 || s.Objects[0].Name != "Thing__c" {
		t.Fatalf("objects = %#v", s.Objects)
	}
	if s.Objects[0].Partial {
		t.Fatalf("object metadata-backed object marked partial: %#v", s.Objects[0])
	}
	if !s.Objects[0].EnableSharing {
		t.Fatalf("enable sharing was not preserved: %#v", s.Objects[0])
	}
	if len(s.Objects[0].Fields) != 5 {
		t.Fatalf("fields = %#v", s.Objects[0].Fields)
	}
	fields := fieldsByName(s.Objects[0].Fields)
	parent := fields["Parent__c"]
	if len(parent.ReferenceTo) != 2 || parent.ReferenceTo[0] != "Thing__c" || parent.ReferenceTo[1] != "Account" {
		t.Fatalf("parent field = %#v", parent)
	}
	if _, ok := fields["Legacy__c"]; !ok {
		t.Fatalf("missing root object field: %#v", s.Objects[0].Fields)
	}
	if got := fields["Score__c"].Formula; got != "1 + 1" {
		t.Fatalf("formula = %q", got)
	}
	if !fields["Secret__c"].Encrypted {
		t.Fatalf("encrypted field = %#v", fields["Secret__c"])
	}
	if got := parent.DeleteConstraint; got != "Cascade" {
		t.Fatalf("delete constraint = %q", got)
	}
	if got := parent.ChildRelationshipName; got != "Children__r" {
		t.Fatalf("child relationship name = %q", got)
	}
	if parent.ChildRelationshipNameInferred {
		t.Fatalf("explicit child relationship marked inferred: %#v", parent)
	}
	if !parent.FilteredLookupInfo.OptionalFilter || !parent.FilteredLookupInfo.Dependent || len(parent.FilteredLookupInfo.ControllingFields) != 1 || parent.FilteredLookupInfo.ControllingFields[0] != "Account.Name" {
		t.Fatalf("filtered lookup info = %#v", parent.FilteredLookupInfo)
	}
	if !parent.FilteredLookupInfo.Active || len(parent.FilteredLookupInfo.FilterItems) != 1 || parent.FilteredLookupInfo.FilterItems[0].Operation != "equals" || parent.FilteredLookupInfo.FilterItems[0].Value != "Acme" {
		t.Fatalf("executable lookup criteria = %#v", parent.FilteredLookupInfo)
	}
	values := parent.PicklistValues
	if len(values) != 2 || values[0].FullName != "Hot" || !values[0].Default || !values[0].Active || values[0].Label != "Hot Label" {
		t.Fatalf("picklist values = %#v", values)
	}
	if values[1].Active {
		t.Fatalf("inactive picklist value marked active: %#v", values[1])
	}
	state := fields["State__c"]
	if state.ValueSetName != "States" {
		t.Fatalf("value set name = %q", state.ValueSetName)
	}
	if !state.RestrictedPicklist {
		t.Fatalf("restricted picklist = %#v", state)
	}
	if len(state.PicklistValues) != 2 || state.PicklistValues[0].FullName != "AL" || state.PicklistValues[1].Active {
		t.Fatalf("global picklist values = %#v", state.PicklistValues)
	}
	recordTypes := s.Objects[0].RecordTypes
	if len(recordTypes) != 2 || recordTypes[0].DeveloperName != "Business" || recordTypes[0].Label != "Business Thing" || !recordTypes[0].Active || !recordTypes[0].Default {
		t.Fatalf("record types = %#v", recordTypes)
	}
	if got := recordTypes[0].PicklistDefaults["State__c"]; got != "AL" {
		t.Fatalf("record type picklist defaults = %#v", recordTypes[0].PicklistDefaults)
	}
	if recordTypes[1].DeveloperName != "Consumer" || recordTypes[1].Label != "Consumer Thing" || recordTypes[1].Active {
		t.Fatalf("record types = %#v", recordTypes)
	}
	rules := s.Objects[0].ValidationRules
	if len(rules) != 1 || rules[0].Name != "Block" || !rules[0].Active || rules[0].ErrorMessage != `blocked by "rule" and 'apostrophe'` || rules[0].ErrorDisplayField != "Parent__c" {
		t.Fatalf("validation rules = %#v", rules)
	}
}

func TestLoadObjectPreservesExplicitTextNameFieldLength(t *testing.T) {
	root := t.TempDir()
	objectPath := filepath.Join(root, "force-app/main/objects/ExplicitName__c/ExplicitName__c.object-meta.xml")
	writeFile(t, objectPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Explicit Name</label><pluralLabel>Explicit Names</pluralLabel><nameField><label>Explicit Text Name</label><type>Text</type><length>40</length></nameField></CustomObject>`)

	object, err := loadObject(objectPath, project.Project{})
	if err != nil {
		t.Fatal(err)
	}
	if got := object.NameField.Length; got != 40 {
		t.Fatalf("name field length = %d, want 40", got)
	}
}

func TestLoadProjectMarksFieldOnlyObjectPartial(t *testing.T) {
	root := t.TempDir()
	fieldPath := filepath.Join(root, "force-app/main/objects/Agreement__c/fields/StartDate__c.field-meta.xml")
	writeFile(t, fieldPath, `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>StartDate__c</fullName><label>Start Date</label><type>Date</type></CustomField>`)

	s, err := LoadProject(project.Project{FieldFiles: []string{fieldPath}})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Objects) != 1 || s.Objects[0].Name != "Agreement__c" {
		t.Fatalf("objects = %#v", s.Objects)
	}
	if !s.Objects[0].Partial {
		t.Fatalf("field-only object not marked partial: %#v", s.Objects[0])
	}
}

func TestLoadProjectAssociatesNestedFieldDirectoryWithObject(t *testing.T) {
	root := t.TempDir()
	fieldPath := filepath.Join(root, "force-app/main/objects/ErrorEvent__e/fields/fields/CorrelationId__c.field-meta.xml")
	writeFile(t, fieldPath, `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>CorrelationId__c</fullName><label>Correlation ID</label><type>Text</type></CustomField>`)

	s, err := LoadProject(project.Project{FieldFiles: []string{fieldPath}})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Objects) != 1 || s.Objects[0].Name != "ErrorEvent__e" || len(s.Objects[0].Fields) != 1 || s.Objects[0].Fields[0].Name != "CorrelationId__c" {
		t.Fatalf("nested field metadata = %#v", s.Objects)
	}
}

func TestLoadProjectRecordTypeDefaultIgnoresPicklistValueDefaults(t *testing.T) {
	root := t.TempDir()
	objectPath := filepath.Join(root, "force-app/main/objects/Thing__c/Thing__c.object-meta.xml")
	recordTypePath := filepath.Join(root, "force-app/main/objects/Thing__c/recordTypes/Internal.recordType-meta.xml")
	writeFile(t, objectPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Thing</label><pluralLabel>Things</pluralLabel></CustomObject>`)
	writeFile(t, recordTypePath, `<RecordType xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Internal</fullName><active>true</active><label>Internal</label><picklistValues><picklist>Status__c</picklist><values><fullName>New</fullName><default>true</default></values></picklistValues></RecordType>`)

	s, err := LoadProject(project.Project{ObjectFiles: []string{objectPath}, RecordTypeFiles: []string{recordTypePath}})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Objects) != 1 || len(s.Objects[0].RecordTypes) != 1 {
		t.Fatalf("objects = %#v", s.Objects)
	}
	if s.Objects[0].RecordTypes[0].Default {
		t.Fatalf("record type default leaked from picklist value: %#v", s.Objects[0].RecordTypes[0])
	}
}

func TestLoadProjectInfersMissingReferencedCustomObjects(t *testing.T) {
	root := t.TempDir()
	objectPath := filepath.Join(root, "force-app/main/objects/Line__c/Line__c.object-meta.xml")
	fieldPath := filepath.Join(root, "force-app/main/objects/Line__c/fields/ManagedCart__c.field-meta.xml")
	writeFile(t, objectPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Line</label></CustomObject>`)
	writeFile(t, fieldPath, `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>ManagedCart__c</fullName><label>Managed Cart</label><type>Lookup</type><referenceTo>pkg__BasketLine__c</referenceTo><referenceTo>Account</referenceTo><relationshipName>ManagedCart__r</relationshipName></CustomField>`)

	s, err := LoadProject(project.Project{ObjectFiles: []string{objectPath}, FieldFiles: []string{fieldPath}})
	if err != nil {
		t.Fatal(err)
	}

	objects := objectsByName(s.Objects)
	if _, ok := objects["Line__c"]; !ok {
		t.Fatalf("missing local object: %#v", s.Objects)
	}
	if inferred, ok := objects["pkg__BasketLine__c"]; !ok || len(inferred.Fields) != 0 {
		t.Fatalf("missing inferred managed package object: %#v", s.Objects)
	}
	if _, ok := objects["Account"]; ok {
		t.Fatalf("standard reference should not be inferred into project schema: %#v", s.Objects)
	}
}

func TestLoadProjectMergesDuplicateObjectMetadataFragments(t *testing.T) {
	root := t.TempDir()
	modernPath := filepath.Join(root, "force-app/main/objects/Thing__c/Thing__c.object-meta.xml")
	legacyPath := filepath.Join(root, "src/objects/Thing__c.object")
	writeFile(t, modernPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata">
<label>Thing</label>
<pluralLabel>Things</pluralLabel>
<fields><fullName>Alpha__c</fullName><label>Alpha</label><type>Text</type></fields>
<recordTypes><fullName>Retail</fullName><active>true</active></recordTypes>
<validationRules><fullName>Block</fullName><active>true</active><errorMessage>blocked</errorMessage></validationRules>
</CustomObject>`)
	writeFile(t, legacyPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata">
<fields><fullName>alpha__c</fullName><label>Duplicate alpha</label><type>Text</type></fields>
<fields><fullName>Beta__c</fullName><label>Beta</label><type>Text</type></fields>
<recordTypes><fullName>retail</fullName><active>false</active></recordTypes>
<recordTypes><fullName>Internal</fullName><active>true</active></recordTypes>
<validationRules><fullName>block</fullName><active>false</active><errorMessage>duplicate</errorMessage></validationRules>
<validationRules><fullName>Warn</fullName><active>true</active><errorMessage>warn</errorMessage></validationRules>
</CustomObject>`)

	s, err := LoadProject(project.Project{ObjectFiles: []string{modernPath, legacyPath}})
	if err != nil {
		t.Fatal(err)
	}
	object := objectsByName(s.Objects)["Thing__c"]
	fields := fieldsByName(object.Fields)
	if len(object.Fields) != 2 || fields["Alpha__c"].Label != "Alpha" || fields["Beta__c"].Label != "Beta" {
		t.Fatalf("fields = %#v", object.Fields)
	}
	recordTypes := recordTypesByName(object.RecordTypes)
	if len(object.RecordTypes) != 2 || !recordTypes["Retail"].Active || !recordTypes["Internal"].Active {
		t.Fatalf("record types = %#v", object.RecordTypes)
	}
	rules := validationRulesByName(object.ValidationRules)
	if len(object.ValidationRules) != 2 || !rules["Block"].Active || !rules["Warn"].Active {
		t.Fatalf("validation rules = %#v", object.ValidationRules)
	}
}

func TestLoadProjectNormalizesLookupParentAndChildRelationshipNames(t *testing.T) {
	root := t.TempDir()
	objectPath := filepath.Join(root, "force-app/main/objects/Order__c/Order__c.object-meta.xml")
	fieldPath := filepath.Join(root, "force-app/main/objects/Order__c/fields/Entity__c.field-meta.xml")
	writeFile(t, objectPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Order</label></CustomObject>`)
	writeFile(t, fieldPath, `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Entity__c</fullName><type>Lookup</type><referenceTo>Entity__c</referenceTo><relationshipName>Orders</relationshipName></CustomField>`)

	s, err := LoadProject(project.Project{ObjectFiles: []string{objectPath}, FieldFiles: []string{fieldPath}})
	if err != nil {
		t.Fatal(err)
	}
	field := objectsByName(s.Objects)["Order__c"].Fields[0]
	if field.RelationshipName != "Entity__r" || field.ChildRelationshipName != "Orders__r" {
		t.Fatalf("field = %#v", field)
	}
	if !field.ChildRelationshipNameInferred {
		t.Fatalf("derived child relationship not marked inferred: %#v", field)
	}
}

func TestLoadProjectNamespacesFieldsUnderNamespacedObject(t *testing.T) {
	root := t.TempDir()
	objectPath := filepath.Join(root, "force-app/main/objects/pkg__Order__c/pkg__Order__c.object-meta.xml")
	fieldPath := filepath.Join(root, "force-app/main/objects/pkg__Order__c/fields/Entity__c.field-meta.xml")
	writeFile(t, objectPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Order</label></CustomObject>`)
	writeFile(t, fieldPath, `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Entity__c</fullName><type>Lookup</type><referenceTo>Entity__c</referenceTo><relationshipName>Orders</relationshipName></CustomField>`)

	s, err := LoadProject(project.Project{ObjectFiles: []string{objectPath}, FieldFiles: []string{fieldPath}})
	if err != nil {
		t.Fatal(err)
	}
	field := objectsByName(s.Objects)["pkg__Order__c"].Fields[0]
	if field.Name != "pkg__Entity__c" || field.ReferenceTo[0] != "pkg__Entity__c" || field.RelationshipName != "pkg__Entity__r" || field.ChildRelationshipName != "pkg__Orders__r" {
		t.Fatalf("field = %#v", field)
	}
}

func TestLoadProjectUsesProjectNamespaceForExtensionFieldOnForeignNamespacedObject(t *testing.T) {
	root := t.TempDir()
	objectPath := filepath.Join(root, "force-app/main/objects/pkg__Order__c/pkg__Order__c.object-meta.xml")
	fieldPath := filepath.Join(root, "force-app/main/objects/pkg__Order__c/fields/State__c.field-meta.xml")
	validationRulePath := filepath.Join(root, "force-app/main/objects/pkg__Order__c/validationRules/Block.validationRule-meta.xml")
	writeFile(t, objectPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Order</label></CustomObject>`)
	writeFile(t, fieldPath, `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>State__c</fullName><type>Picklist</type></CustomField>`)
	writeFile(t, validationRulePath, `<ValidationRule xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Block</fullName><active>true</active><errorConditionFormula>State__c = "Blocked"</errorConditionFormula><errorMessage>blocked</errorMessage></ValidationRule>`)

	s, err := LoadProject(project.Project{Namespace: "otherpkg", ObjectFiles: []string{objectPath}, FieldFiles: []string{fieldPath}, ValidationRuleFiles: []string{validationRulePath}})
	if err != nil {
		t.Fatal(err)
	}
	object := objectsByName(s.Objects)["pkg__Order__c"]
	field := object.Fields[0]
	if field.Name != "otherpkg__State__c" {
		t.Fatalf("field = %#v", field)
	}
	if len(object.ValidationRules) != 1 || object.ValidationRules[0].Namespace != "otherpkg" {
		t.Fatalf("validation rules = %#v", object.ValidationRules)
	}
}

func TestLoadProjectUsesProjectNamespaceForOwnedUnqualifiedObjects(t *testing.T) {
	root := t.TempDir()
	objectPath := filepath.Join(root, "force-app/main/objects/PriceComponent__c/PriceComponent__c.object-meta.xml")
	fieldPath := filepath.Join(root, "force-app/main/objects/PriceComponent__c/fields/PriceExpression__c.field-meta.xml")
	recordTypePath := filepath.Join(root, "force-app/main/objects/PriceComponent__c/recordTypes/Default.recordType-meta.xml")
	validationRulePath := filepath.Join(root, "force-app/main/objects/PriceComponent__c/validationRules/Block.validationRule-meta.xml")
	writeFile(t, objectPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Price Component</label></CustomObject>`)
	writeFile(t, fieldPath, `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>PriceExpression__c</fullName><type>Text</type></CustomField>`)
	writeFile(t, recordTypePath, `<RecordType xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Default</fullName><active>true</active></RecordType>`)
	writeFile(t, validationRulePath, `<ValidationRule xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Block</fullName><active>true</active><errorConditionFormula>PriceExpression__c = ""</errorConditionFormula><errorMessage>blocked</errorMessage></ValidationRule>`)

	s, err := LoadProject(project.Project{Namespace: "otherpkg", ObjectFiles: []string{objectPath}, FieldFiles: []string{fieldPath}, RecordTypeFiles: []string{recordTypePath}, ValidationRuleFiles: []string{validationRulePath}})
	if err != nil {
		t.Fatal(err)
	}
	objects := objectsByName(s.Objects)
	if _, ok := objects["PriceComponent__c"]; ok {
		t.Fatalf("unqualified object should not be emitted: %#v", s.Objects)
	}
	object := objects["otherpkg__PriceComponent__c"]
	fields := fieldsByName(object.Fields)
	if _, ok := fields["otherpkg__PriceExpression__c"]; !ok {
		t.Fatalf("namespaced field missing: %#v", object.Fields)
	}
	if len(object.RecordTypes) != 1 || object.RecordTypes[0].DeveloperName != "Default" {
		t.Fatalf("record types = %#v", object.RecordTypes)
	}
	if len(object.ValidationRules) != 1 || object.ValidationRules[0].Namespace != "otherpkg" {
		t.Fatalf("validation rules = %#v", object.ValidationRules)
	}
}

func TestLoadProjectRemapsAlreadyNamespacedDependencySchema(t *testing.T) {
	root := t.TempDir()
	objectPath := filepath.Join(root, "force-app/main/objects/BasePkg__Billing__c/BasePkg__Billing__c.object-meta.xml")
	fieldPath := filepath.Join(root, "force-app/main/objects/BasePkg__Billing__c/fields/BasePkg__Code__c.field-meta.xml")
	writeFile(t, objectPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Billing</label><pluralLabel>Billings</pluralLabel><sharingModel>ReadWrite</sharingModel></CustomObject>`)
	writeFile(t, fieldPath, `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>BasePkg__Code__c</fullName><label>Code</label><type>Text</type><length>80</length></CustomField>`)

	s, err := LoadProject(project.Project{
		Root:      root,
		Namespace: "stagepkg",
		NamespaceRemaps: []namespaceremap.Rule{{
			From: "BasePkg",
			To:   "stagepkg",
		}},
		ObjectFiles: []string{objectPath},
		FieldFiles:  []string{fieldPath},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Objects) != 1 || s.Objects[0].Name != "stagepkg__Billing__c" {
		t.Fatalf("objects = %#v", s.Objects)
	}
	if len(s.Objects[0].Fields) != 1 || s.Objects[0].Fields[0].Name != "stagepkg__Code__c" {
		t.Fatalf("fields = %#v", s.Objects[0].Fields)
	}
}

func TestLoadProjectUsesObjectNamespaceForValidationRuleWhenProjectNamespaceEmpty(t *testing.T) {
	root := t.TempDir()
	objectPath := filepath.Join(root, "force-app/main/objects/pkg__Order__c/pkg__Order__c.object-meta.xml")
	validationRulePath := filepath.Join(root, "force-app/main/objects/pkg__Order__c/validationRules/Block.validationRule-meta.xml")
	writeFile(t, objectPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Order</label></CustomObject>`)
	writeFile(t, validationRulePath, `<ValidationRule xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Block</fullName><active>true</active><errorConditionFormula>Entity__c = "Blocked"</errorConditionFormula><errorMessage>blocked</errorMessage></ValidationRule>`)

	s, err := LoadProject(project.Project{ObjectFiles: []string{objectPath}, ValidationRuleFiles: []string{validationRulePath}})
	if err != nil {
		t.Fatal(err)
	}
	rules := objectsByName(s.Objects)["pkg__Order__c"].ValidationRules
	if len(rules) != 1 || rules[0].Namespace != "pkg" {
		t.Fatalf("validation rules = %#v", rules)
	}
}

func TestLoadProjectNormalizesLegacyObjectAndCustomMetadata(t *testing.T) {
	root := t.TempDir()
	objectPath := filepath.Join(root, "src/objects/Feature__mdt.object")
	targetPath := filepath.Join(root, "src/objects/Target__mdt.object")
	defaultPath := filepath.Join(root, "src/customMetadata/Feature.Default.md")
	modernPath := filepath.Join(root, "src/customMetadata/Feature.Modern.md-meta.xml")
	writeFile(t, objectPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata">
<label>Feature</label>
<fields><fullName>Enabled__c</fullName><label>Enabled</label><type>Checkbox</type><defaultValue>false</defaultValue></fields>
<fields><fullName>Target__c</fullName><label>Target</label><type>MetadataRelationship</type><referenceTo>Target__mdt</referenceTo><relationshipName>Target__r</relationshipName></fields>
<recordTypes><fullName>Internal</fullName><active>true</active></recordTypes>
<validationRules><fullName>HasTarget</fullName><active>true</active><errorMessage>target required</errorMessage></validationRules>
</CustomObject>`)
	writeFile(t, targetPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Target</label></CustomObject>`)
	writeFile(t, defaultPath, `<CustomMetadata xmlns="http://soap.sforce.com/2006/04/metadata"><label>Default Label</label><protected>true</protected><values><field>Enabled__c</field><value>true</value></values><values><field>Target__c</field><value>Target</value></values></CustomMetadata>`)
	writeFile(t, modernPath, `<CustomMetadata xmlns="http://soap.sforce.com/2006/04/metadata" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"><values><field>Enabled__c</field><value>false</value></values><values><field>Target__c</field><value xsi:nil="true"/></values></CustomMetadata>`)

	s, err := LoadProject(project.Project{ObjectFiles: []string{objectPath, targetPath}, CustomMetadataFiles: []string{modernPath, defaultPath}})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Objects) != 2 || s.Objects[0].Name != "Feature__mdt" {
		t.Fatalf("objects = %#v", s.Objects)
	}
	feature := s.Objects[0]
	if len(feature.Fields) != 2 || feature.Fields[1].Name != "Target__c" || feature.Fields[1].Type != "MetadataRelationship" || feature.Fields[1].RelationshipName != "Target__r" {
		t.Fatalf("legacy fields = %#v", feature.Fields)
	}
	if len(feature.RecordTypes) != 1 || feature.RecordTypes[0].DeveloperName != "Internal" || len(feature.ValidationRules) != 1 || feature.ValidationRules[0].Name != "HasTarget" {
		t.Fatalf("legacy children = %#v %#v", feature.RecordTypes, feature.ValidationRules)
	}
	if len(s.CustomMetadataRecords) != 2 || s.CustomMetadataRecords[0].FullName != "Feature.Default" || s.CustomMetadataRecords[0].ObjectName != "Feature__mdt" || s.CustomMetadataRecords[0].DeveloperName != "Default" || !s.CustomMetadataRecords[0].Protected {
		t.Fatalf("custom metadata records = %#v", s.CustomMetadataRecords)
	}
	if len(s.CustomMetadataRecords[1].Values) != 2 || !s.CustomMetadataRecords[1].Values[1].Nil {
		t.Fatalf("custom metadata nil value not preserved: %#v", s.CustomMetadataRecords[1].Values)
	}
}

func TestLoadProjectNamesNestedCustomMetadataRecordsFromTypeFolder(t *testing.T) {
	root := t.TempDir()
	objectPath := filepath.Join(root, "src/objects/Feature__mdt/Feature__mdt.object-meta.xml")
	legacyPath := filepath.Join(root, "src/objects/Feature__mdt/records/Default.md")
	modernPath := filepath.Join(root, "src/objects/Feature__mdt/records/Modern.md-meta.xml")
	writeFile(t, objectPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata">
<label>Feature</label>
<fields><fullName>Enabled__c</fullName><label>Enabled</label><type>Checkbox</type></fields>
</CustomObject>`)
	writeFile(t, legacyPath, `<CustomMetadata xmlns="http://soap.sforce.com/2006/04/metadata">
<label>Default Label</label>
<values><field>Enabled__c</field><value>true</value></values>
</CustomMetadata>`)
	writeFile(t, modernPath, `<CustomMetadata xmlns="http://soap.sforce.com/2006/04/metadata">
<label>Modern Label</label>
<values><field>Enabled__c</field><value>false</value></values>
</CustomMetadata>`)

	s, err := LoadProject(project.Project{ObjectFiles: []string{objectPath}, CustomMetadataFiles: []string{modernPath, legacyPath}})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.CustomMetadataRecords) != 2 {
		t.Fatalf("custom metadata records = %#v", s.CustomMetadataRecords)
	}
	first := s.CustomMetadataRecords[0]
	if first.FullName != "Feature.Default" || first.ObjectName != "Feature__mdt" || first.DeveloperName != "Default" || first.Label != "Default Label" {
		t.Fatalf("legacy nested custom metadata record = %#v", first)
	}
	second := s.CustomMetadataRecords[1]
	if second.FullName != "Feature.Modern" || second.ObjectName != "Feature__mdt" || second.DeveloperName != "Modern" || second.Label != "Modern Label" {
		t.Fatalf("modern nested custom metadata record = %#v", second)
	}
}

func fieldsByName(fields []Field) map[string]Field {
	out := make(map[string]Field, len(fields))
	for _, field := range fields {
		out[field.Name] = field
	}
	return out
}

func objectsByName(objects []Object) map[string]Object {
	out := make(map[string]Object, len(objects))
	for _, object := range objects {
		out[object.Name] = object
	}
	return out
}

func recordTypesByName(recordTypes []RecordType) map[string]RecordType {
	out := make(map[string]RecordType, len(recordTypes))
	for _, recordType := range recordTypes {
		out[recordType.DeveloperName] = recordType
	}
	return out
}

func validationRulesByName(rules []ValidationRule) map[string]ValidationRule {
	out := make(map[string]ValidationRule, len(rules))
	for _, rule := range rules {
		out[rule.Name] = rule
	}
	return out
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestObjectTriggerCapabilityRequiresDescribeEvidence(t *testing.T) {
	root := t.TempDir()
	objectPath := filepath.Join(root, "force-app/main/objects/Thing__c/Thing__c.object-meta.xml")
	writeFile(t, objectPath, `<?xml version="1.0" encoding="UTF-8"?>
<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata">
  <label>Thing</label>
</CustomObject>`)

	loaded, err := LoadProject(project.Project{ObjectFiles: []string{objectPath}})
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Objects) != 1 {
		t.Fatalf("objects = %#v", loaded.Objects)
	}
	if supported, known := loaded.Objects[0].SupportsTriggers(); known || supported {
		t.Fatalf("local metadata stated trigger capability: supported=%t known=%t", supported, known)
	}

	no := false
	yes := true
	if supported, known := (Object{Name: "ApexClass", Triggerable: &no}).SupportsTriggers(); !known || supported {
		t.Fatalf("describe-provided false = supported %t, known %t", supported, known)
	}
	if supported, known := (Object{Name: "Account", Triggerable: &yes}).SupportsTriggers(); !known || !supported {
		t.Fatalf("describe-provided true = supported %t, known %t", supported, known)
	}
}

func TestLoadProjectUsesPinnedSchemaSnapshot(t *testing.T) {
	root := t.TempDir()
	snapshotPath := filepath.Join(root, "org.schema.json")
	snapshotData, err := json.Marshal(Schema{Objects: []Object{{
		Name:  "Account",
		Label: "Snapshot Account",
		Fields: []Field{
			{Name: "Org_Only__c", Label: "Org Only", Type: "Text"},
			{Name: "Shared__c", Label: "Snapshot Shared", Type: "Text"},
		},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, snapshotPath, string(snapshotData))
	digestBytes := sha256.Sum256(snapshotData)
	digest := hex.EncodeToString(digestBytes[:])

	objectPath := filepath.Join(root, "force-app/main/objects/Account/Account.object-meta.xml")
	localOnlyPath := filepath.Join(root, "force-app/main/objects/Account/fields/Local_Only__c.field-meta.xml")
	sharedPath := filepath.Join(root, "force-app/main/objects/Account/fields/Shared__c.field-meta.xml")
	writeFile(t, objectPath, `<CustomObject xmlns="http://soap.sforce.com/2006/04/metadata"><label>Local Account</label></CustomObject>`)
	writeFile(t, localOnlyPath, `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Local_Only__c</fullName><label>Local Only</label><type>Text</type></CustomField>`)
	writeFile(t, sharedPath, `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Shared__c</fullName><label>Local Shared</label><type>Number</type></CustomField>`)

	base := project.Project{
		SchemaSnapshot:       snapshotPath,
		SchemaSnapshotSHA256: digest,
		ObjectFiles:          []string{objectPath},
		FieldFiles:           []string{localOnlyPath, sharedPath},
	}
	loaded, err := LoadProject(base)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Objects) != 1 || loaded.Objects[0].Name != "Account" || loaded.Objects[0].Label != "Local Account" {
		t.Fatalf("objects = %#v", loaded.Objects)
	}
	fields := fieldsByName(loaded.Objects[0].Fields)
	if len(fields) != 3 || fields["Org_Only__c"].Label != "Org Only" || fields["Local_Only__c"].Label != "Local Only" ||
		fields["Shared__c"].Label != "Local Shared" || fields["Shared__c"].Type != "Number" {
		t.Fatalf("fields = %#v", fields)
	}

	wrong := base
	wrong.SchemaSnapshotSHA256 = strings.Repeat("0", 64)
	if _, err := LoadProject(wrong); err == nil || !strings.Contains(err.Error(), wrong.SchemaSnapshotSHA256) || !strings.Contains(err.Error(), digest) {
		t.Fatalf("wrong-hash error = %v, want configured and actual digests", err)
	}

	for name, invalid := range map[string]project.Project{
		"missing digest": {SchemaSnapshot: snapshotPath},
		"missing path":   {SchemaSnapshotSHA256: digest},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := LoadProject(invalid); err == nil {
				t.Fatal("expected incomplete snapshot binding error")
			}
		})
	}
}

func TestLoadProjectPreservesLookupFilterPaths(t *testing.T) {
	root := t.TempDir()
	objectPath := filepath.Join(root, "objects/Child__c/Child__c.object-meta.xml")
	fieldPath := filepath.Join(root, "objects/Child__c/fields/Target__c.field-meta.xml")
	writeFile(t, objectPath, `<CustomObject><label>Child</label></CustomObject>`)
	writeFile(t, fieldPath, `<CustomField><fullName>Target__c</fullName><type>Lookup</type><referenceTo>Target__c</referenceTo><lookupFilter><active>true</active><booleanFilter>1 OR 2</booleanFilter><errorMessage>Target is inactive</errorMessage><filterItems><field>Target__c.Active__c</field><operation>equals</operation><value>True</value></filterItems><filterItems><field>$Source.Payment__c</field><operation>notEqual</operation><value/></filterItems><isOptional>false</isOptional></lookupFilter></CustomField>`)
	loaded, err := LoadProject(project.Project{Namespace: "pkg", ObjectFiles: []string{objectPath}, FieldFiles: []string{fieldPath}})
	if err != nil {
		t.Fatal(err)
	}
	info := objectsByName(loaded.Objects)["pkg__Child__c"].Fields[0].FilteredLookupInfo
	if !info.Active || info.OptionalFilter || info.BooleanFilter != "1 OR 2" || info.ErrorMessage != "Target is inactive" || len(info.FilterItems) != 2 {
		t.Fatalf("criteria = %#v", info)
	}
	if info.FilterItems[0].Field != "pkg__Target__c.pkg__Active__c" || info.FilterItems[1].Field != "$Source.pkg__Payment__c" || info.FilterItems[1].Value != "" {
		t.Fatalf("criteria paths/literal = %#v", info.FilterItems)
	}
}

func TestNamespaceObjectFieldPreservesDottedRollupReferences(t *testing.T) {
	field := Field{Name: "Total__c", SummarizedField: "Child__c.Amount__c", SummaryForeignKey: "Child__c.Parent__c"}
	got := namespaceObjectField("pack", "pack__Parent__c", field)
	if got.Name != "pack__Total__c" || got.SummarizedField != field.SummarizedField || got.SummaryForeignKey != field.SummaryForeignKey {
		t.Fatalf("roll-up %q references %q and %q", got.Name, got.SummarizedField, got.SummaryForeignKey)
	}
}
