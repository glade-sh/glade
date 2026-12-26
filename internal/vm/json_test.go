package vm

import (
	"errors"
	"go/ast"
	goparser "go/parser"
	gotoken "go/token"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestExecJSONGeneratorWritesObjectsArraysAndScalars(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartObject();
gen.writeStringField('name', 'Acme');
gen.writeNumberField('n', 7);
gen.writeBooleanField('ok', true);
gen.writeNullField('missing');
gen.writeFieldName('items');
gen.writeStartArray();
gen.writeString('x');
gen.writeNumber(2);
gen.writeBoolean(false);
gen.writeNull();
gen.writeEndArray();
gen.writeEndObject();
System.assertEquals('{"name":"Acme","n":7,"ok":true,"missing":null,"items":["x",2,false,null]}', gen.getAsString());
System.assert(gen.isClosed());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONGeneratorWriteStringAcceptsIdValues(t *testing.T) {
	program, err := CompileAnonymous(`
Id accountId = '001000000000001AAA';
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartObject();
gen.writeStringField('accountId', accountId);
gen.writeFieldName('ids');
gen.writeStartArray();
gen.writeString(accountId);
gen.writeEndArray();
gen.writeEndObject();
System.assertEquals('{"accountId":"001000000000001AAA","ids":["001000000000001AAA"]}', gen.getAsString());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONOutputDoesNotEscapeHTMLCharacters(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartObject();
gen.writeStringField('body', '<p>This email rocks</p>');
gen.writeEndObject();
System.assertEquals('{"body":"<p>This email rocks</p>"}', gen.getAsString());
System.assertEquals('"<p>This email rocks</p>"', JSON.serialize('<p>This email rocks</p>'));
System.assertEquals('"<p>This email rocks</p>"', JSON.serializePretty('<p>This email rocks</p>'));
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONSerializeSObjectOrdersGeneratedFieldsLast(t *testing.T) {
	program, err := CompileAnonymous(`
Account a = new Account(Name = 'Acme');
insert a;
String text = JSON.serialize(a);
System.assert(text.contains('"Name"'));
System.assert(!text.contains('"CreatedDate"'));
System.assert(!text.contains('"IsDeleted"'));
Object decoded = JSON.deserializeUntyped(text);
System.assertNotEquals(null, decoded);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONSerializeSkipsTransientApexClassFields(t *testing.T) {
	program, err := CompileAnonymous(`
ToolingChild child = new ToolingChild();
child.Type = 'PackageInstallRequest';
child.Name = 'Install';
String body = JSON.serialize(child, true);
System.assertEquals('{"Name":"Install"}', body);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name: "ToolingBase",
		Fields: map[string]Field{
			"Type": {Name: "Type", Type: "String", Modifiers: []string{"public", "transient"}},
		},
		FieldOrder: []string{"Type"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{
		Name:       "ToolingChild",
		SuperClass: "ToolingBase",
		Fields: map[string]Field{
			"Name": {Name: "Name", Type: "String", Modifiers: []string{"public"}},
		},
		FieldOrder: []string{"Name"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONParserGeneratorMethodsAreCaseInsensitive(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator gen = json.CREATEGENERATOR(false);
gen.WriteStartObject();
gen.WRITESTRINGFIELD('name', 'Acme');
gen.writeFieldName('items');
gen.WriteStartArray();
gen.WriteNumber(7);
gen.writeEndArray();
gen.WRITEENDOBJECT();
System.assertEquals('{"name":"Acme","items":[7]}', gen.GETASSTRING());
System.assert(gen.ISCLOSED());

JSONParser parser = JSON.createparser('{"name":"Acme"}');
System.assertEquals(JSONToken.START_OBJECT, parser.NEXTTOKEN());
System.assertEquals(jsontoken.FIELD_NAME, parser.nexttoken());
System.assertEquals('name', parser.GETTEXT());
System.assertEquals(JSONToken.VALUE_STRING, parser.NextValue());
System.assertEquals('Acme', parser.getText());
parser.ClearCurrentToken();
System.assertEquals(null, parser.GetCurrentToken());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONAliasSupportsDeserializeStrict(t *testing.T) {
	program, err := CompileAnonymous(`
// A45 K085-K091: aliases share typed Object rejection; String values work.
Map<String,String> parsed = (Map<String,String>)Json.deserializeStrict('{"Name":"Acme"}', Map<String,String>.class);
System.assert('Acme'.equals(parsed.get('Name')));
Map<String,String> parsedSystem = (Map<String,String>)System.JSON.deserialize('{"Name":"Trail"}', Map<String,String>.class);
System.assert('Trail'.equals(parsedSystem.get('Name')));
Map<String,String> parsedLower = (Map<String,String>)json.deserialize('{"Name":"Lower"}', Map<String,String>.class);
System.assert('Lower'.equals(parsedLower.get('Name')));
Map<String,List<String>> parsedNested = (Map<String,List<String>>)JSON.deserialize('{"Account":["Id","Name"]}', Map<String,List<String>>.Class);
System.assertEquals('Name', parsedNested.get('Account')[1]);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeLowercaseIDSupportsGenericUpdate(t *testing.T) {
	program, err := CompileAnonymous(`
Account existing = new Account(Name = 'Old');
insert existing;
List<sObject> records = (List<sObject>)JSON.deserialize('[{"attributes":{"type":"Account"},"id":"' + existing.Id + '","Name":"New"}]', List<sObject>.class);
List<Database.SaveResult> results = Database.update(records, false);
System.assertEquals(true, results[0].isSuccess());
Account loaded = [SELECT Name FROM Account WHERE Id = :existing.Id];
System.assertEquals('New', loaded.Name);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// NATIVE SaveResult id text internal/apextest/testdata/conformance/g2p_neighbor_probes/org.tsv:148 istest 63.0
func TestExecJSONSerializeSaveResultUsesFullID(t *testing.T) {
	program, err := CompileAnonymous(`
Database.SaveResult saved = Database.insert(new Account(Name='Stored ID'), false);
System.assert(saved.isSuccess());
Map<String, Object> wire = (Map<String, Object>) JSON.deserializeUntyped(JSON.serialize(saved));
System.assertEquals(18, ((String) wire.get('id')).length());
String scalar = (String) JSON.deserializeUntyped(JSON.serialize(saved.getId()));
System.assertEquals(18, scalar.length());
System.assertEquals(wire.get('id'), scalar);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestJSONSerializePopulatedAssetErrorDetails(t *testing.T) {
	program, err := CompileAnonymousWithOptions(`
String errorFields = '{"statusCode":"FIELD_INTEGRITY_EXCEPTION","message":"Every asset needs an account, a contact, or both.","fields":["AccountId","ContactId"],';
Database.SaveResult saved = JSON.deserialize('{"errors":[' + errorFields + '"extendedErrorDetails":[{"row":17}]},' + errorFields + '"extendedErrorDetails":[],"sourceRow":17}]}', Database.SaveResult.class);
for (String encoded : new List<String>{JSON.serialize(saved.getErrors()), JSON.serializePretty(saved.getErrors())}) {
    List<Database.Error> errors = (List<Database.Error>) JSON.deserialize(encoded, List<Database.Error>.class);
    System.assertEquals('[{"row":17}]', JSON.serialize(errors[0].getExtendedErrorDetails()));
    List<Object> wire = (List<Object>) JSON.deserializeUntyped(encoded);
    System.assertEquals(17, ((Map<String,Object>) wire[1]).get('sourceRow'));
}`, CompileOptions{APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil).Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeDatabaseResultsPreservesOpaqueIDs(t *testing.T) {
	program, err := CompileAnonymous(`
String payload = '{"id":"001000000000000001","success":true}';
System.assertEquals('001000000000000001', ((Database.SaveResult)JSON.deserialize(payload, Database.SaveResult.class)).getId());
System.assertEquals('001000000000000001', ((Database.DeleteResult)JSON.deserialize(payload, Database.DeleteResult.class)).getId());
System.assertEquals('001000000000000001', ((Database.EmptyRecycleBinResult)JSON.deserialize(payload, Database.EmptyRecycleBinResult.class)).getId());
System.assertEquals('001000000000000001', ((Database.MergeResult)JSON.deserialize(payload, Database.MergeResult.class)).getId());
System.assertEquals('001000000000000001', ((Database.UndeleteResult)JSON.deserialize(payload, Database.UndeleteResult.class)).getId());
System.assertEquals('001000000000000001', ((Database.UpsertResult)JSON.deserialize('{"id":"001000000000000001","success":true,"created":true}', Database.UpsertResult.class)).getId());
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil).Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeDuplicateIDCasePrefersCanonicalID(t *testing.T) {
	program, err := CompileAnonymous(`
Account canonical = new Account(Name = 'Canonical');
Account lowercase = new Account(Name = 'Lowercase');
insert new List<Account>{canonical, lowercase};
List<sObject> records = (List<sObject>)JSON.deserialize('[{"attributes":{"type":"Account"},"id":"' + lowercase.Id + '","Id":"' + canonical.Id + '","Name":"Changed"}]', List<sObject>.class);
List<Database.SaveResult> results = Database.update(records, false);
System.assertEquals(true, results[0].isSuccess());
Account canonicalLoaded = [SELECT Name FROM Account WHERE Id = :canonical.Id];
Account lowercaseLoaded = [SELECT Name FROM Account WHERE Id = :lowercase.Id];
System.assertEquals('Changed', canonicalLoaded.Name);
System.assertEquals('Lowercase', lowercaseLoaded.Name);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeEmptyCanonicalIDFallsBackToLowercaseID(t *testing.T) {
	program, err := CompileAnonymous(`
Account lowercase = new Account(Name = 'Lowercase');
insert lowercase;
List<sObject> records = (List<sObject>)JSON.deserialize('[{"attributes":{"type":"Account"},"Id":"","id":"' + lowercase.Id + '","Name":"Changed"}]', List<sObject>.class);
List<Database.SaveResult> results = Database.update(records, false);
System.assertEquals(true, results[0].isSuccess());
Account loaded = [SELECT Name FROM Account WHERE Id = :lowercase.Id];
System.assertEquals('Changed', loaded.Name);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeListSObjectUsesAttributesType(t *testing.T) {
	program, err := CompileAnonymous(`
List<sObject> records = (List<sObject>)JSON.deserialize('[{"attributes":{"type":"Account"},"Name":"Local Probe"}]', List<sObject>.class);
System.assertEquals(1, records.size());
System.assertEquals('Local Probe', (String)records[0].get('Name'));
List<string> ids = (List<string>)JSON.deserialize('["001000000000001AAA"]', List<string>.class);
System.assertEquals('001000000000001AAA', ids[0]);
	Widget__c widget = (Widget__c)JSON.deserialize('{"Data__c":"{}"}', Widget__c.class);
System.assertEquals('{}', (String)widget.get('Data__c'));
Widget__c strictWidget = (Widget__c)JSON.deserializeStrict('{"Data__c":"strict"}', Widget__c.class);
System.assertEquals('strict', (String)strictWidget.get('Data__c'));
	`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeUntypedMapRemoveReturnsRemovedValue(t *testing.T) {
	program, err := CompileAnonymous(`
Map<String,Object> untyped = (Map<String,Object>)JSON.deserializeUntyped('{"items":[{"name":"one"}],"nextCursor":null}');
List<Object> items = (List<Object>)untyped.remove('items');
System.assertEquals(1, items.size());
System.assertEquals(false, untyped.containsKey('items'));
try {
	List<Object> bad = (List<Object>)untyped;
	System.assert(false, 'cast should fail');
} catch (System.TypeException e) {
	System.assertEquals('Invalid conversion from runtime type Map<String,ANY> to List<ANY>', e.getMessage());
}
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeUntypedMapIsInstanceOfMapStringObject(t *testing.T) {
	program, err := CompileAnonymous(`
Object root = JSON.deserializeUntyped('{"payload":{"id":"V-1"},"items":[{"id":"I-1"}]}');
System.assert(root instanceof Map<String,Object>, 'root map should be Map<String,Object>');
Map<String,Object> rootMap = (Map<String,Object>)root;
Object payload = rootMap.get('payload');
System.assert(payload instanceof Map<String,Object>, 'payload should be Map<String,Object>');
Object items = rootMap.get('items');
System.assert(items instanceof List<Object>, 'items should be List<Object>');
Object firstItem = ((List<Object>)items)[0];
System.assert(firstItem instanceof Map<String,Object>, 'list item should be Map<String,Object>');
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONUntypedListCastsMapsToTypedSObjects(t *testing.T) {
	program, err := CompileAnonymous(`
Object raw = JSON.deserializeUntyped('[{"attributes":{"type":"Account"},"Name":"Acme"}]');
List<Account> accounts = (List<Account>)raw;
System.assertEquals(1, accounts.size());
System.assertEquals('Acme', accounts.get(0).Name);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeSObjectSystemFields(t *testing.T) {
	program, err := CompileAnonymous(`
Widget__c widget = (Widget__c)JSON.deserializeStrict('{"CreatedDate":"2026-05-13T10:30:00Z","IsDeleted":false}', Widget__c.class);
System.assertEquals(Date.newInstance(2026, 5, 13), widget.CreatedDate.date());
System.assertEquals(false, widget.IsDeleted);
Widget__c withParent = (Widget__c)JSON.deserializeStrict('{"Account__r":{"attributes":{"type":"Account"},"Name":"Parent"}}', Widget__c.class);
System.assertEquals('Parent', withParent.Account__r.Name);
// A18 review control R330/R332: strict JSON rejects an unknown relationship.
try {
    JSON.deserializeStrict('{"UnmodeledLines__r":{"totalSize":0,"done":true,"records":[]}}', Widget__c.class);
    System.assert(false, 'Expected an unknown relationship rejection');
} catch (System.JSONException e) {
    System.assert(e.getMessage().equals('No such column \'UnmodeledLines__r\' on sobject of type Widget__c'));
}
		`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	org.Namespace = "pkg"
	org.Objects["pkg__Widget__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName:   "pkg__Widget__c",
			KeyPrefix: "a00",
			Fields: map[string]storage.Field{
				"pkg__Data__c":    {APIName: "pkg__Data__c", Type: storage.FieldString},
				"pkg__Account__c": {APIName: "pkg__Account__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "pkg__Account__r"},
			},
			Relations: []storage.Relationship{
				{Field: "pkg__Account__c", ParentObjects: []string{"Account"}, ParentRelationship: "pkg__Account__r", ChildRelationship: "Widgets__r"},
			},
		},
		Records: map[storage.ID]storage.Record{},
	}
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONGeneratorPrettyPrints(t *testing.T) {
	program, err := CompileAnonymous(`
	JSONGenerator gen = JSON.createGenerator(true);
gen.writeStartObject();
gen.writeStringField('name', 'Acme');
gen.writeFieldName('items');
gen.writeStartArray();
gen.writeString('x');
gen.writeNumber(2);
gen.writeEndArray();
gen.writeEndObject();
String text = gen.getAsString();
System.assertEquals('{\n  "name" : "Acme",\n  "items" : [ "x", 2 ]\n}', text);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// A18 R313: multiple root values are separated by a space.
func TestExecJSONGeneratorSeparatesRootValues(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator gen = JSON.createGenerator(false);
gen.writeString('first');
gen.writeNumber(2);
System.assert(gen.getAsString().equals('"first" 2'));
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatalf("err = %v", err)
	}
}

// A18 R312: native JSON contract.
func TestExecJSONGeneratorReportsPendingFieldName(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartObject();
gen.writeFieldName('firstName');
gen.writeFieldName('lastName');
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	err = func() error {
		_, execErr := machine.Execute(program)
		return execErr
	}()
	if err == nil || !strings.Contains(err.Error(), `Can not write a field name, expecting a value`) {
		t.Fatalf("err = %v", err)
	}
}

// A18 R309: native JSON contract.
func TestExecJSONGeneratorRejectsFieldNameInArrayAsJSONException(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartArray();
String caught = '';
try {
	gen.writeFieldName('bad');
} catch (JSONException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assert(caught.contains('JSONException:Can not write a field name, expecting a value'));
gen.writeString('ok');
gen.writeEndArray();
System.assertEquals('["ok"]', gen.getAsString());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// A18 R307: native JSON contract.
func TestExecJSONGeneratorRejectsEndObjectInArrayAsJSONException(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartArray();
String caught = '';
try {
	gen.writeEndObject();
} catch (JSONException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assert(caught.contains('JSONException:Current context not an object but ARRAY'));
gen.writeString('ok');
gen.writeEndArray();
System.assertEquals('["ok"]', gen.getAsString());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// A18 R308: native JSON contract.
func TestExecJSONGeneratorRejectsEndArrayInObjectAsJSONException(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartObject();
String caught = '';
try {
	gen.writeEndArray();
} catch (JSONException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assert(caught.contains('JSONException:Current context not an ARRAY but OBJECT'));
gen.writeStringField('ok', 'yes');
gen.writeEndObject();
System.assertEquals('{"ok":"yes"}', gen.getAsString());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// A18 R307: native JSON contract.
func TestExecJSONGeneratorUnhandledEndObjectInArrayHasJSONExceptionType(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartArray();
gen.writeEndObject();
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	_, err = machine.Execute(program)
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) {
		t.Fatalf("err = %#v, want RuntimeError", err)
	}
	if runtimeErr.Type != "JSONException" {
		t.Fatalf("type = %q, want JSONException", runtimeErr.Type)
	}
	if !strings.Contains(runtimeErr.Message, "Current context not an object but ARRAY") {
		t.Fatalf("message = %q", runtimeErr.Message)
	}
}

// A18 R308: native JSON contract.
func TestExecJSONGeneratorUnhandledEndArrayInObjectHasJSONExceptionType(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartObject();
gen.writeEndArray();
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	_, err = machine.Execute(program)
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) {
		t.Fatalf("err = %#v, want RuntimeError", err)
	}
	if runtimeErr.Type != "JSONException" {
		t.Fatalf("type = %q, want JSONException", runtimeErr.Type)
	}
	if !strings.Contains(runtimeErr.Message, "Current context not an ARRAY but OBJECT") {
		t.Fatalf("message = %q", runtimeErr.Message)
	}
}

// A18 R309: native JSON contract.
func TestExecJSONGeneratorUnhandledFieldNameInArrayHasJSONExceptionType(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartArray();
gen.writeFieldName('bad');
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	_, err = machine.Execute(program)
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) {
		t.Fatalf("err = %#v, want RuntimeError", err)
	}
	if runtimeErr.Type != "JSONException" {
		t.Fatalf("type = %q, want JSONException", runtimeErr.Type)
	}
	if !strings.Contains(runtimeErr.Message, "Can not write a field name, expecting a value") {
		t.Fatalf("message = %q", runtimeErr.Message)
	}
}

func TestExecJSONGeneratorCloseFinishesOpenOutput(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator emptyGen = JSON.createGenerator(false);
emptyGen.close();
System.assertEquals('', emptyGen.getAsString());

Boolean caught = false;
JSONGenerator objectGen = JSON.createGenerator(false);
objectGen.writeStartObject();
objectGen.close();
System.assert(objectGen.isClosed());
caught = false;
try {
	objectGen.writeEndObject();
} catch (JSONException e) {
	caught = true;
	System.assertEquals('System.JSONException', e.getTypeName());
	System.assertEquals('Current context not an object but ROOT', e.getMessage());
}
System.assert(caught);
System.assertEquals('{}', objectGen.getAsString());
System.assert(objectGen.isClosed());

JSONGenerator pendingGen = JSON.createGenerator(false);
pendingGen.writeStartObject();
pendingGen.writeFieldName('x');
System.assertEquals('{"x"}', pendingGen.getAsString());
System.assert(pendingGen.isClosed());

JSONGenerator completeGen = JSON.createGenerator(false);
completeGen.writeStartObject();
completeGen.writeFieldName('x');
completeGen.writeString('ok');
completeGen.writeEndObject();
System.assertEquals('{"x":"ok"}', completeGen.getAsString());
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil).Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONGeneratorCloseInFinallyPreservesThrownException(t *testing.T) {
	program, err := CompileAnonymous(`
String typeName = '';
try {
	JSONGenerator gen = JSON.createGenerator(false);
	try {
		gen.writeStartObject();
		throw new LocalException('from builder');
	} finally {
		gen.close();
	}
} catch (Exception e) {
	typeName = e.getTypeName();
}
System.assertEquals('LocalException', typeName);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{Name: "LocalException", SuperClass: "Exception"}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONGeneratorRejectsClosedStateWrite(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name: "write after close",
			source: `
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartArray();
gen.writeEndArray();
gen.close();
gen.writeNull();
`,
			want: "System.UnexpectedException: Salesforce System Error",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			program, err := CompileAnonymous(tc.source)
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			if _, err := machine.Execute(program); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestExecJSONGeneratorWriteAfterGetAsStringEscapesCatch(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartArray();
gen.writeString('done');
gen.writeEndArray();
System.assertEquals('["done"]', gen.getAsString());
Boolean caught = false;
try { gen.writeNull(); } catch (Exception e) { caught = true; }
System.assert(false, 'native error must escape');
`)
	if err != nil {
		t.Fatal(err)
	}
	result, err := New(nil).Execute(program)
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.Type != "System.UnexpectedException" || result.Vars["caught"].Bool {
		t.Fatalf("got %v, caught=%v; want uncaught unexpected error", err, result.Vars["caught"])
	}
}

// A18 R312/R313/R319: native JSON contract.
func TestExecJSONGeneratorStateErrorsAreCatchableAndRecoverable(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator objectGen = JSON.createGenerator(false);
objectGen.writeStartObject();
String caught = '';
try {
	objectGen.writeNull();
} catch (JSONException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assert(caught.contains('JSONException:JSONGenerator object value requires writeFieldName first'));
objectGen.writeStringField('ok', 'yes');
objectGen.writeEndObject();
System.assertEquals('{"ok":"yes"}', objectGen.getAsString());

JSONGenerator pendingGen = JSON.createGenerator(false);
pendingGen.writeStartObject();
pendingGen.writeFieldName('first');
caught = '';
try {
	pendingGen.writeStringField('second', 'bad');
} catch (JSONException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assert(caught.contains('JSONException:Can not write a field name, expecting a value'));
pendingGen.writeString('fixed');
pendingGen.writeEndObject();
System.assertEquals('{"first":"fixed"}', pendingGen.getAsString());

JSONGenerator rootGen = JSON.createGenerator(false);
rootGen.writeString('a');
rootGen.writeString('b');
System.assert(rootGen.getAsString().equals('"a" "b"'));

JSONGenerator nullGen = JSON.createGenerator(false);
caught = '';
try {
	nullGen.writeObject((Object)null);
} catch (System.NullPointerException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assert(caught.equals('System.NullPointerException:null argument for JSONGenerator.writeObject()'));

JSONGenerator endGen = JSON.createGenerator(false);
caught = '';
try {
	endGen.writeEndArray();
} catch (JSONException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assert(caught.contains('JSONException:Current context not an ARRAY but ROOT'));
endGen.writeStartArray();
endGen.writeNull();
endGen.writeEndArray();
System.assertEquals('[null]', endGen.getAsString());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONParserNavigatesTokensAndAccessors(t *testing.T) {
	program, err := CompileAnonymous(`
JSONParser parser = JSON.createParser('{"name":"Acme","n":7,"ratio":1.5,"ok":true,"missing":null,"items":["x",2]}');
System.assertEquals(JSONToken.START_OBJECT, parser.nextToken());
System.assertEquals(JSONToken.FIELD_NAME, parser.nextToken());
System.assertEquals('name', parser.getText());
System.assertEquals(JSONToken.VALUE_STRING, parser.nextToken());
System.assertEquals('name', parser.getCurrentName());
System.assertEquals('Acme', parser.getText());
System.assertEquals(JSONToken.FIELD_NAME, parser.nextToken());
System.assertEquals('n', parser.getText());
System.assertEquals(JSONToken.VALUE_NUMBER_INT, parser.nextValue());
System.assertEquals(7, parser.getIntegerValue());
System.assertEquals(JSONToken.FIELD_NAME, parser.nextToken());
System.assertEquals(JSONToken.VALUE_NUMBER_FLOAT, parser.nextValue());
System.assertEquals(1.5, parser.getDecimalValue());
System.assertEquals(JSONToken.FIELD_NAME, parser.nextToken());
System.assertEquals(JSONToken.VALUE_TRUE, parser.nextValue());
System.assertEquals(true, parser.getBooleanValue());
System.assertEquals(JSONToken.FIELD_NAME, parser.nextToken());
System.assertEquals(JSONToken.VALUE_NULL, parser.nextValue());
System.assertEquals(JSONToken.FIELD_NAME, parser.nextToken());
System.assertEquals('items', parser.getText());
System.assertEquals(JSONToken.START_ARRAY, parser.nextToken());
parser.skipChildren();
System.assertEquals(JSONToken.END_ARRAY, parser.getCurrentToken());
System.assertEquals(JSONToken.END_OBJECT, parser.nextToken());
System.assertEquals(null, parser.nextToken());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONParserAllowsUnreadTrailingMalformedText(t *testing.T) {
	program, err := CompileAnonymous(`
JSONParser parser = JSON.createParser('{"a":1}"');
System.assertEquals(JSONToken.START_OBJECT, parser.nextToken());
System.assertEquals(JSONToken.FIELD_NAME, parser.nextToken());
System.assertEquals('a', parser.getText());
System.assertEquals(JSONToken.VALUE_NUMBER_INT, parser.nextToken());
System.assertEquals(1, parser.getIntegerValue());
System.assertEquals(JSONToken.END_OBJECT, parser.nextToken());
System.assertEquals(null, parser.nextToken());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONParserPlatformAccessors(t *testing.T) {
	// A30 native J005/J054 record the native assertion expectations.
	program, err := CompileAnonymous(`
JSONParser parser = JSON.createParser('{"date":"2024-02-29","when":"2024-02-29T12:34:56Z","clock":"05:06:07","id":"001B000001DVM9t","blob":"YWJj"}');
parser.nextToken();
System.assertEquals(JSONToken.FIELD_NAME, parser.nextToken());
System.assertEquals(JSONToken.VALUE_STRING, parser.nextValue());
Date dateValue = parser.getDateValue();
System.assertEquals(Date.newInstance(2024, 2, 29), dateValue);
parser.nextToken();
parser.nextValue();
Datetime whenValue = parser.getDatetimeValue();
System.assertEquals(Datetime.newInstance(2024, 2, 29, 12, 34, 56), whenValue);
parser.nextToken();
parser.nextValue();
Time clockValue = parser.getTimeValue();
System.assertEquals(Time.newInstance(5, 6, 7, 0), clockValue);
parser.nextToken();
parser.nextValue();
Id idValue = parser.getIdValue();
System.assertEquals('001B000001DVM9tIAH', idValue.toString());
System.assertEquals('001B000001DVM9t', idValue.to15());
parser.nextToken();
parser.nextValue();
Blob blobValue = parser.getBlobValue();
System.assertEquals('abc', blobValue.toString());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// A18 R263: nonnumeric tokens reject numeric accessors.
func TestExecJSONParserRejectsWrongAccessorState(t *testing.T) {
	program, err := CompileAnonymous(`
JSONParser parser = JSON.createParser('{"n":"not-number"}');
parser.nextToken();
parser.nextToken();
parser.nextValue();
Integer n = parser.getIntegerValue();
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err == nil || !strings.Contains(err.Error(), "not numeric") {
		t.Fatalf("err = %v", err)
	}
}

// A18 R269/R286: native JSON contract.
func TestExecJSONParserErrorsAreCatchableAndStatePreserving(t *testing.T) {
	program, err := CompileAnonymous(`
String caught = '';
try {
	JSONParser bad = JSON.createParser('{"broken":');
} catch (JSONException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assert(caught.contains('JSONException:Unexpected end-of-input'));

JSONParser parser = JSON.createParser('[null,true,"not-a-date"]');
System.assertEquals(null, parser.getText());
System.assertEquals(JSONToken.START_ARRAY, parser.nextToken());
System.assertEquals(JSONToken.VALUE_NULL, parser.nextToken());
caught = '';
try {
	parser.getBooleanValue();
} catch (JSONException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assert(caught.contains('JSONException:Current token (VALUE_NULL) not of boolean type'));
System.assertEquals(JSONToken.VALUE_TRUE, parser.nextToken());
System.assertEquals(true, parser.getBooleanValue());
System.assertEquals(JSONToken.VALUE_STRING, parser.nextToken());
caught = '';
try {
	parser.getDateValue();
} catch (JSONException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assert(caught.contains('JSONException:JSONParser.getDateValue cannot parse Date'));
System.assertEquals(JSONToken.END_ARRAY, parser.nextToken());
System.assertEquals(null, parser.nextToken());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONGeneratorWritesRawValues(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartObject();
gen.writeRawField('config', '{"enabled":true,"nums":[1,2]}');
gen.writeFieldName('items');
gen.writeStartArray();
gen.writeRawValue('{"raw":true}');
gen.writeRaw('[false,null]');
gen.writeEndArray();
gen.writeEndObject();
System.assertEquals('{"config":{"enabled":true,"nums":[1,2]},"items":[{"raw":true},[false,null]]}', gen.getAsString());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONGeneratorRejectsInvalidRawValue(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartArray();
gen.writeRawValue('{bad');
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err == nil || !strings.Contains(err.Error(), `JSONGenerator.writeRawValue expects valid raw JSON value`) {
		t.Fatalf("err = %v", err)
	}
}

func TestExecJSONParserClearCurrentTokenAndNumericAccessors(t *testing.T) {
	program, err := CompileAnonymous(`
JSONParser parser = JSON.createParser('{"whole":12,"fraction":1.25}');
System.assertEquals(null, parser.getCurrentName());
System.assertEquals(JSONToken.START_OBJECT, parser.nextToken());
System.assertEquals(null, parser.getCurrentName());
System.assertEquals(JSONToken.FIELD_NAME, parser.nextToken());
System.assertEquals('whole', parser.getCurrentName());
System.assertEquals(JSONToken.VALUE_NUMBER_INT, parser.nextValue());
System.assertEquals('whole', parser.getCurrentName());
System.assertEquals(12, parser.getLongValue());
parser.clearCurrentToken();
System.assertEquals(null, parser.getCurrentToken());
System.assertEquals('whole', parser.getCurrentName());
System.assertEquals(JSONToken.FIELD_NAME, parser.nextToken());
System.assertEquals(JSONToken.VALUE_NUMBER_FLOAT, parser.nextValue());
System.assertEquals(1.25, parser.getDoubleValue());
System.assertEquals(1.25, parser.getDecimalValue());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONParserClearAndSkipChildrenStateEdges(t *testing.T) {
	program, err := CompileAnonymous(`
JSONParser parser = JSON.createParser('{"outer":{"inner":1},"tail":2}');
System.assertEquals(JSONToken.START_OBJECT, parser.nextToken());
System.assertEquals(JSONToken.FIELD_NAME, parser.nextToken());
System.assertEquals('outer', parser.getCurrentName());
System.assertEquals(JSONToken.START_OBJECT, parser.nextValue());
System.assertEquals('outer', parser.getCurrentName());
parser.skipChildren();
System.assertEquals(JSONToken.END_OBJECT, parser.getCurrentToken());
System.assertEquals('outer', parser.getCurrentName());
parser.clearCurrentToken();
System.assertEquals(null, parser.getCurrentToken());
System.assertEquals('outer', parser.getCurrentName());
System.assertEquals(JSONToken.FIELD_NAME, parser.nextToken());
System.assertEquals('tail', parser.getCurrentName());
System.assertEquals(JSONToken.VALUE_NUMBER_INT, parser.nextValue());
System.assertEquals('tail', parser.getCurrentName());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeTypedPrimitiveCollectionAndPlatformScalars(t *testing.T) {
	// A30 native J005/J054 record the native assertion expectations.
	program, err := CompileAnonymous(`
Integer n = JSON.deserialize('7', Integer.class);
System.assertEquals(7, n);
Long big = JSON.deserialize('9223372036854775807', Long.class);
System.assertEquals(9223372036854775807L, big);
Decimal ratio = JSON.deserialize('1.25', Decimal.class);
System.assertEquals(1.25, ratio);
Boolean ok = JSON.deserialize('true', Boolean.class);
System.assertEquals(true, ok);
String text = JSON.deserialize('"Acme"', String.class);
System.assertEquals('Acme', text);
String numericText = JSON.deserialize('12.5', String.class);
System.assertEquals('12.5', numericText);
Object missing = JSON.deserialize('null', String.class);
System.assertEquals(null, missing);
Date dateValue = JSON.deserialize('"2024-02-29"', Date.class);
System.assertEquals(Date.newInstance(2024, 2, 29), dateValue);
// A date payload with a trailing time component is rejected by Salesforce; the native row lives in TestNativeUnitRegressionRows.
Datetime whenValue = JSON.deserialize('"2024-02-29T12:34:56Z"', Datetime.class);
System.assertEquals(Datetime.newInstance(2024, 2, 29, 12, 34, 56), whenValue);
Time timeValue = JSON.deserialize('"05:06:07"', Time.class);
System.assertEquals(Time.newInstance(5, 6, 7, 0), timeValue);
Id idValue = JSON.deserialize('"001B000001DVM9t"', Id.class);
System.assertEquals('001B000001DVM9tIAH', idValue.toString());
UUID uuidValue = JSON.deserialize('"00112233-4455-6677-8899-aabbccddeeff"', UUID.class);
System.assertEquals('00112233-4455-6677-8899-aabbccddeeff', uuidValue.toString());
System.assertEquals('"00112233-4455-6677-8899-aabbccddeeff"', JSON.serialize(uuidValue));
Map<String, Object> uuidFieldPayload = new Map<String, Object>{ 'Name' => uuidValue };
Account uuidFieldRoundTrip = (Account) JSON.deserialize(JSON.serialize(uuidFieldPayload), Account.class);
System.assertEquals(uuidValue.toString(), uuidFieldRoundTrip.Name);
Blob blobValue = JSON.deserialize('"YWJj"', Blob.class);
System.assertEquals('abc', blobValue.toString());
Type listType = Type.forName('List<Integer>');
List<Integer> nums = JSON.deserialize('[1,2,null]', listType);
System.assertEquals(3, nums.size());
System.assertEquals(2, nums.get(1));
System.assertEquals(null, nums.get(2));
Type mapType = Type.forName('Map<String,Integer>');
Map<String,Integer> counts = JSON.deserialize('{"a":1,"b":null}', mapType);
System.assertEquals(1, counts.get('a'));
System.assertEquals(null, counts.get('b'));
Type idMapType = Type.forName('Map<Id,String>');
Map<Id,String> byId = JSON.deserialize('{"001B000001DVM9t":"Acme"}', idMapType);
System.assertEquals('Acme', byId.get(idValue));
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONRoundTripsTypedIdSObjectMap(t *testing.T) {
	program, err := CompileAnonymous(`
Id accountId = '001B000001DVM9tIAH';
Map<Id, Account> accounts = new Map<Id, Account>();
accounts.put(accountId, new Account(FirstName = 'NewFirst'));
String raw = JSON.serialize(accounts);
Map<Id, Account> decoded = (Map<Id, Account>)JSON.deserialize(raw, Map<Id, Account>.class);
System.assertEquals(1, decoded.size());
System.assert(decoded.containsKey(accountId));
System.assertEquals('NewFirst', decoded.get(accountId).FirstName);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONRoundTripTypedIdSObjectMapCanUpdateRecord(t *testing.T) {
	program, err := CompileAnonymous(`
Account account = new Account(Name = 'Old');
insert account;
Map<Id, Account> updates = new Map<Id, Account>();
updates.put(account.Id, new Account(Name = 'New'));
String raw = JSON.serialize(updates);
Map<Id, Account> decoded = (Map<Id, Account>)JSON.deserialize(raw, Map<Id, Account>.class);
Account updateRecord = decoded.get(account.Id);
updateRecord.Id = account.Id;
update updateRecord;
Account loaded = [SELECT Name FROM Account WHERE Id = :account.Id];
System.assertEquals('New', loaded.Name);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONRoundTripTypedIdSObjectMapCanClearRecordField(t *testing.T) {
	program, err := CompileAnonymous(`
Subscription__c membership = new Subscription__c();
insert membership;
Account account = new Account(Name = 'Old', Subscription__c = membership.Id);
insert account;
Map<Id, Account> updates = new Map<Id, Account>();
Account updateAccount = new Account();
updateAccount.put('Subscription__c', null);
updates.put(account.Id, updateAccount);
String raw = JSON.serialize(updates);
Map<Id, Account> decoded = (Map<Id, Account>)JSON.deserialize(raw, Map<Id, Account>.class);
Account updateRecord = decoded.get(account.Id);
updateRecord.Id = account.Id;
update updateRecord;
Account loaded = [SELECT Subscription__c FROM Account WHERE Id = :account.Id];
System.assertEquals(null, loaded.Subscription__c);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	org.Objects["Account"].Definition.Fields["Subscription__c"] = storage.Field{APIName: "Subscription__c", Type: storage.FieldReference, ReferenceTo: []string{"Subscription__c"}}
	org.Objects["Subscription__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "Subscription__c", KeyPrefix: "a01", Fields: map[string]storage.Field{
			"Id": {APIName: "Id", Type: storage.FieldID},
		}},
		Records: map[storage.ID]storage.Record{},
	}
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONRoundTripsClassWithTypedIdSObjectMap(t *testing.T) {
	program, err := CompileAnonymous(`
Id accountId = '001B000001DVM9tIAH';
SavedState state = new SavedState();
state.NewValues = new Map<Id, Account>();
state.NewValues.put(accountId, new Account(FirstName = 'NewFirst'));
String raw = JSON.serialize(state);
SavedState decoded = (SavedState)JSON.deserialize(raw, SavedState.class);
System.assertEquals(1, decoded.NewValues.size());
System.assert(decoded.NewValues.containsKey(accountId));
System.assertEquals('NewFirst', decoded.NewValues.get(accountId).FirstName);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name: "SavedState",
		Fields: map[string]Field{
			"NewValues": {Name: "NewValues", Type: "Map<Id,Account>"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONRoundTripsExplicitNullSObjectFieldInTypedIdMap(t *testing.T) {
	program, err := CompileAnonymous(`
Id accountId = '001B000001DVM9tIAH';
SavedState state = new SavedState();
state.NewValues = new Map<Id, Account>();
state.NewValues.put(accountId, new Account(Subscription__c = null));
String raw = JSON.serialize(state);
SavedState decoded = (SavedState)JSON.deserialize(raw, SavedState.class);
Account updateRecord = decoded.NewValues.get(accountId);
System.assert(updateRecord.getPopulatedFieldsAsMap().containsKey('Subscription__c'));
System.assertEquals(null, updateRecord.Subscription__c);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	org.Objects["Account"].Definition.Fields["Subscription__c"] = storage.Field{APIName: "Subscription__c", Type: storage.FieldReference, ReferenceTo: []string{"Subscription__c"}}
	machine.SetOrg(&org)
	if err := machine.RegisterClass(Class{
		Name: "SavedState",
		Fields: map[string]Field{
			"NewValues": {Name: "NewValues", Type: "Map<Id,Account>"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeTypedSetsAndNestedCollections(t *testing.T) {
	program, err := CompileAnonymous(`
Type setType = Type.forName('Set<String>');
Set<String> tags = JSON.deserialize('["red","blue","red",null]', setType);
System.assertEquals(3, tags.size());
System.assert(tags.contains('red'));
System.assert(tags.contains('blue'));
System.assert(tags.contains(null));

Type nestedType = Type.forName('Map<String,List<Set<Integer>>>');
Map<String,List<Set<Integer>>> nested = JSON.deserialize('{"one":[[1,2,2],[3,null]],"empty":[]}', nestedType);
System.assertEquals(2, nested.get('one').size());
System.assertEquals(2, nested.get('one').get(0).size());
System.assert(nested.get('one').get(0).contains(1));
System.assert(nested.get('one').get(0).contains(2));
System.assert(nested.get('one').get(1).contains(3));
System.assert(nested.get('one').get(1).contains(null));
System.assertEquals(0, nested.get('empty').size());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONSerializeApexClassUsesSalesforceFieldOrder(t *testing.T) {
	program, err := CompileAnonymous(`
OrderedPayload payload = new OrderedPayload();
payload.parameters = new List<String>{'one'};
payload.failureReason = 'bad';
payload.failureCode = 'Unauthorized';
payload.trigger = 'Manual';
payload.status = 'Failed';
payload.completed = 'done';
payload.started = 'start';
payload.source = 'Caqh';
payload.providerId = 'provider';
payload.id = 'id';
System.assertEquals('{"trigger":"Manual","status":"Failed","started":"start","source":"Caqh","providerId":"provider","parameters":["one"],"id":"id","failureReason":"bad","failureCode":"Unauthorized","completed":"done"}', JSON.serialize(payload));
	`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name: "OrderedPayload",
		Fields: map[string]Field{
			"parameters":    {Name: "parameters", Type: "List<String>"},
			"failureReason": {Name: "failureReason", Type: "String"},
			"failureCode":   {Name: "failureCode", Type: "String"},
			"trigger":       {Name: "trigger", Type: "String"},
			"status":        {Name: "status", Type: "String"},
			"completed":     {Name: "completed", Type: "String"},
			"started":       {Name: "started", Type: "String"},
			"source":        {Name: "source", Type: "String"},
			"providerId":    {Name: "providerId", Type: "String"},
			"id":            {Name: "id", Type: "String"},
		},
		FieldOrder: []string{"parameters", "failureReason", "failureCode", "trigger", "status", "completed", "started", "source", "providerId", "id"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// A18 R126/R213: strict unknown-field diagnostics use Type.field.
func TestExecJSONDeserializeTypedApexClassNestedFields(t *testing.T) {
	program, err := CompileAnonymous(`
JsonPerson person = JSON.deserialize('{"ExternalId":"E-7","Name":"Ada","Primary":{"City":"Delta","Zip":99501},"Addresses":[{"City":"Port","Zip":1},{"City":"Lake","Zip":2}],"AddressBook":{"home":{"City":"Cabin","Zip":3}},"Tags":["north","north","south"],"Scores":{"math":9,"trail":10},"OptionalAddress":null}', JsonPerson.class);
System.assertEquals('E-7', person.ExternalId);
System.assertEquals('Ada', person.Name);
System.assertEquals('Delta', person.Primary.City);
System.assertEquals(99501, person.Primary.Zip);
System.assertEquals(2, person.Addresses.size());
JsonAddress lake = person.Addresses.get(1);
System.assertEquals('Lake', lake.City);
JsonAddress home = person.AddressBook.get('home');
System.assertEquals('Cabin', home.City);
System.assertEquals(2, person.Tags.size());
System.assert(person.Tags.contains('north'));
System.assert(person.Tags.contains('south'));
System.assertEquals(10, person.Scores.get('trail'));
System.assertEquals(null, person.OptionalAddress);
System.assertEquals(null, person.Missing);

JSONParser parser = JSON.createParser('{"ExternalId":"E-9","Name":"Parser","Primary":{"City":"Root","Zip":1}}');
JsonPerson parsed = (JsonPerson)parser.readValueAs(JsonPerson.class);
System.assertEquals('E-9', parsed.ExternalId);
System.assertEquals('Parser', parsed.Name);
System.assertEquals('Root', parsed.Primary.City);

JSONParser nestedParser = JSON.createParser('{"records":[{"ExternalId":"E-10","Name":"Nested","Primary":{"City":"Branch","Zip":2}}],"done":true}');
while (nestedParser.nextToken() != null) {
	if (nestedParser.getText() == 'records') {
		nestedParser.nextToken();
		List<JsonPerson> records = (List<JsonPerson>)nestedParser.readValueAs(List<JsonPerson>.class);
		System.assertEquals(1, records.size());
		System.assertEquals('E-10', records[0].ExternalId);
		System.assertEquals('Branch', records[0].Primary.City);
		System.assertEquals(JSONToken.FIELD_NAME, nestedParser.nextToken());
		System.assertEquals('done', nestedParser.getText());
		System.assertEquals(JSONToken.VALUE_TRUE, nestedParser.nextValue());
		System.assertEquals(true, nestedParser.getBooleanValue());
	}
}
System.assertEquals(null, nestedParser.nextToken());
System.assertEquals(null, parser.nextToken());

Boolean strictCaught = false;
try {
	JsonPerson bad = JSON.deserializeStrict('{"ExternalId":"E-8","Nope":"x"}', JsonPerson.class);
} catch (JSONException e) {
	strictCaught = true;
	System.assert(e.getMessage().contains('Unknown field: JsonPerson.Nope'));
}
System.assert(strictCaught);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name: "JsonBase",
		Fields: map[string]Field{
			"ExternalId": {Name: "ExternalId", Type: "String"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{
		Name: "JsonAddress",
		Fields: map[string]Field{
			"City": {Name: "City", Type: "String"},
			"Zip":  {Name: "Zip", Type: "Integer"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{
		Name:       "JsonPerson",
		SuperClass: "JsonBase",
		Fields: map[string]Field{
			"Name":            {Name: "Name", Type: "String"},
			"Primary":         {Name: "Primary", Type: "JsonAddress"},
			"Addresses":       {Name: "Addresses", Type: "List<JsonAddress>"},
			"AddressBook":     {Name: "AddressBook", Type: "Map<String,JsonAddress>"},
			"Tags":            {Name: "Tags", Type: "Set<String>"},
			"Scores":          {Name: "Scores", Type: "Map<String,Integer>"},
			"OptionalAddress": {Name: "OptionalAddress", Type: "JsonAddress"},
			"Missing":         {Name: "Missing", Type: "String"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeLwcControllerDTOs(t *testing.T) {
	program, err := CompileAnonymous(`
// A45 K092: a nonempty Object map in the DTO is unsupported.
String caught='';
try {
    JSON.deserialize(
        '{"name":"Widget","status":"Ready","rows":[{"label":"A","count":2}],"extra":{"ok":true},"statusLabels":{"Ready":"go"}}',
        LwcDTO.class
    );
} catch(JSONException e) {
    caught=e.getMessage();
}
System.assert('Apex Type unsupported in JSON: Object'.equals(caught),caught);
// A45 K093: the remaining DTO and enum-keyed map work with an empty Object map.
LwcDTO dto = (LwcDTO)JSON.deserialize(
    '{"name":"Widget","status":"Ready","rows":[{"label":"A","count":2}],"extra":{},"statusLabels":{"Ready":"go"}}',
    LwcDTO.class
);
System.assertEquals('Widget', dto.name);
System.assertEquals(LwcDTO.Status.Ready, dto.status);
System.assertEquals('A', dto.rows[0].label);
System.assertEquals(2, dto.rows[0].count);
System.assert(dto.extra.isEmpty());
System.assertEquals('go', dto.statusLabels.get(LwcDTO.Status.Ready));
System.assert(JSON.serialize(dto).contains('"status":"Ready"'));
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name: "LwcDTO.Status",
		EnumValues: []string{
			"Draft",
			"Ready",
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{
		Name: "LwcDTO.Row",
		Fields: map[string]Field{
			"label": {Name: "label", Type: "String"},
			"count": {Name: "count", Type: "Integer"},
		},
		FieldOrder: []string{"label", "count"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{
		Name: "LwcDTO",
		Fields: map[string]Field{
			"name":   {Name: "name", Type: "String"},
			"status": {Name: "status", Type: "Status"},
			"rows":   {Name: "rows", Type: "List<Row>"},
			"extra":  {Name: "extra", Type: "Map<String,Object>"},
			"statusLabels": {
				Name: "statusLabels",
				Type: "Map<Status,String>",
			},
		},
		FieldOrder: []string{"name", "status", "rows", "extra", "statusLabels"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeTypedApexClassMatchesLowerCamelFields(t *testing.T) {
	program, err := CompileAnonymous(`
JsonVerification decoded = (JsonVerification)JSON.deserialize('{"id":"V-7","lastUpdated":"2026-05-25T10:11:12Z","providerInfo":{"providerId":"P-1"}}', JsonVerification.class);
System.assertEquals('V-7', decoded.Id);
System.assertEquals(Datetime.valueOfGmt('2026-05-25 10:11:12'), decoded.LastUpdated);
System.assertEquals('P-1', decoded.ProviderInfo.ProviderId);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name: "JsonBaseRecord",
		Fields: map[string]Field{
			"Id": {Name: "Id", Type: "String"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{
		Name: "JsonProviderInfo",
		Fields: map[string]Field{
			"ProviderId": {Name: "ProviderId", Type: "String"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{
		Name:       "JsonVerification",
		SuperClass: "JsonBaseRecord",
		Fields: map[string]Field{
			"LastUpdated":  {Name: "LastUpdated", Type: "Datetime"},
			"ProviderInfo": {Name: "ProviderInfo", Type: "JsonProviderInfo"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestTypedValueFromJSONResolvesNestedFieldTypes(t *testing.T) {
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name: "SampleDataMapping.Rows",
		Fields: map[string]Field{
			"sfField": {Name: "sfField", Type: "String"},
			"tpField": {Name: "tpField", Type: "String"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{
		Name: "SampleDataMapping.License",
		Fields: map[string]Field{
			"rows": {Name: "rows", Type: "List<Rows>"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	value, err := machine.typedValueFromJSON("SampleDataMapping.License", map[string]any{
		"rows": []any{
			map[string]any{"sfField": "Name", "tpField": "name"},
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	rows := value.Fields["rows"]
	if rows.Kind != ValueList || len(rows.Coll.GetList()) != 1 {
		t.Fatalf("rows = %#v", rows)
	}
	if got := rows.Coll.GetList()[0].Type; got != "SampleDataMapping.Rows" {
		t.Fatalf("row type = %q", got)
	}
	if got := rows.Coll.GetList()[0].Fields["sfField"].Text; got != "Name" {
		t.Fatalf("sfField = %q", got)
	}
}

func TestTypedValueFromJSONResolvesNamespacedInnerSObjectWrapperFields(t *testing.T) {
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name:      "Outer.Response",
		Namespace: "PKG",
		Fields: map[string]Field{
			"CartItems": {Name: "CartItems", Type: "List<CartItemWrapper>", Access: "public"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{
		Name:      "Outer.CartItemWrapper",
		Namespace: "PKG",
		Fields: map[string]Field{
			"CartItem": {Name: "CartItem", Type: "CartItem__c", Access: "public"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	org := testDataOrg()
	org.Objects["CartItem__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: "CartItem__c",
			Fields: map[string]storage.Field{
				"Id":           {APIName: "Id", Type: storage.FieldID},
				"OrderItem__c": {APIName: "OrderItem__c", Type: storage.FieldReference, ReferenceTo: []string{"OrderItem__c"}},
				"Total__c":     {APIName: "Total__c", Type: storage.FieldDecimal},
			},
		},
		Records: map[storage.ID]storage.Record{},
	}
	machine.SetOrg(&org)
	value, err := machine.typedValueFromJSON("PKG.Outer.Response", map[string]any{
		"CartItems": []any{
			map[string]any{
				"CartItem": map[string]any{"OrderItem__c": "a01000000000001", "Total__c": int64(5)},
			},
		},
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	items := value.Fields["CartItems"]
	if items.Kind != ValueList || len(items.Coll.GetList()) != 1 {
		t.Fatalf("CartItems = %#v", items)
	}
	wrapper := items.Coll.GetList()[0]
	cartItem := wrapper.Fields["CartItem"]
	if cartItem.Kind != ValueObject || cartItem.Type != "CartItem__c" {
		t.Fatalf("CartItem = %#v", cartItem)
	}
	if got := cartItem.Fields["OrderItem__c"].Text; got != "a01000000000001" {
		t.Fatalf("OrderItem__c = %q", got)
	}
	if got := cartItem.Fields["Total__c"].Decimal; got != 5 {
		t.Fatalf("Total__c = %v", got)
	}
	blank, err := machine.typedValueFromJSON("CartItem__c", map[string]any{"Total__c": ""}, false)
	if err != nil {
		t.Fatal(err)
	}
	// API67 native rows R039/R048: blank SObject Decimal fields become zero.
	if got := blank.Fields["Total__c"]; got.Kind != ValueDecimal || got.Decimal != 0 {
		t.Fatalf("blank Total__c = %#v, want Decimal zero", got)
	}
	explicitNull, err := machine.typedValueFromJSON("CartItem__c", map[string]any{"Total__c": nil}, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := explicitNull.Fields["Total__c"]; got.Kind != ValueNull {
		t.Fatalf("explicit null Total__c = %#v, want null", got)
	}
}

func TestExecJSONDeserializeDatabaseResultDTOs(t *testing.T) {
	program, err := CompileAnonymous(`
Database.SaveResult saved = JSON.deserialize('{"success":false,"id":null,"errors":[{"statusCode":"UNABLE_TO_LOCK_ROW","message":"locked","fields":["Name"]}]}', Database.SaveResult.class);
System.assert(!saved.isSuccess());
System.assertEquals(null, saved.getId());
System.assertEquals(1, saved.getErrors().size());
System.assertEquals('locked', saved.getErrors()[0].getMessage());
System.assertEquals('UNABLE_TO_LOCK_ROW', String.valueOf(saved.getErrors()[0].getStatusCode()));
System.assertEquals('Name', saved.getErrors()[0].getFields()[0]);

Database.DeleteResult deleted = JSON.deserialize('{"success":true,"id":"001B000001DVM9t","errors":[]}', Database.DeleteResult.class);
System.assert(deleted.isSuccess());
System.assertEquals('001B000001DVM9t', deleted.getId());
System.assertEquals(0, deleted.getErrors().size());

Database.LeadConvertResult converted = JSON.deserialize('{"success":true,"leadid":"00Q000000000001","accountid":"001000000000001","contactid":"003000000000001","opportunityid":null,"relatedpersonaccountid":"001000000000002","errors":[]}', Database.LeadConvertResult.class);
System.assert(converted.isSuccess());
System.assertEquals('00Q000000000001', converted.getLeadId());
System.assertEquals('001000000000001', converted.getAccountId());
System.assertEquals('003000000000001', converted.getContactId());
System.assertEquals(null, converted.getOpportunityId());
System.assertEquals('001000000000002', converted.getRelatedPersonAccountId());
System.assertEquals(0, converted.getErrors().size());

Database.LeadConvertResult failedConversion = JSON.deserialize('{"success":false,"leadid":"00Q000000000001","errors":[{"message":"convertedStatus is required","statusCode":"REQUIRED_FIELD_MISSING"}]}', Database.LeadConvertResult.class);
System.assert(!failedConversion.isSuccess());
System.assertEquals(1, failedConversion.getErrors().size());
System.assertEquals('convertedStatus is required', failedConversion.getErrors()[0].getMessage());
System.assertEquals('REQUIRED_FIELD_MISSING', String.valueOf(failedConversion.getErrors()[0].getStatusCode()));

Database.LeadConvertResult opaqueIds = JSON.deserialize('{"success":true,"leadid":"00Q000000000000001","accountid":"001000000000000001"}', Database.LeadConvertResult.class);
System.assertEquals('00Q000000000000001', opaqueIds.getLeadId());
System.assertEquals('001000000000000001', opaqueIds.getAccountId());

Approval.LockResult approvalLocked = JSON.deserialize('{"success":true,"id":"001000000000000001"}', Approval.LockResult.class);
System.assert(approvalLocked.isSuccess());
System.assertEquals('001000000000000001', approvalLocked.getId());
Approval.UnlockResult approvalUnlocked = JSON.deserialize('{"success":true,"id":"001000000000000001"}', Approval.UnlockResult.class);
System.assertEquals('001000000000000001', approvalUnlocked.getId());

Approval.ProcessResult approvalProcessed = JSON.deserialize('{"success":true,"entityId":"001000000000000001","instanceStatus":"Pending","actorIds":["005000000000001AAA"],"newWorkitemIds":["04i000000000001AAA"],"errors":[]}', Approval.ProcessResult.class);
System.assert(approvalProcessed.isSuccess());
System.assertEquals('001000000000000001', approvalProcessed.getEntityId());
System.assertEquals('Pending', approvalProcessed.getInstanceStatus());
System.assertEquals(1, approvalProcessed.getActorIds().size());
System.assertEquals(1, approvalProcessed.getNewWorkitemIds().size());
System.assertEquals(0, approvalProcessed.getErrors().size());

List<Approval.ProcessResult> failedApproval = JSON.deserialize('[{"success":false,"entityId":"001000000000000001","errors":[{"message":"No applicable approval process was found.","statusCode":"NO_APPLICABLE_PROCESS"}]}]', List<Approval.ProcessResult>.class);
System.assertEquals(1, failedApproval.size());
System.assert(!failedApproval[0].isSuccess());
System.assertEquals('No applicable approval process was found.', failedApproval[0].getErrors()[0].getMessage());
System.assertEquals('NO_APPLICABLE_PROCESS', String.valueOf(failedApproval[0].getErrors()[0].getStatusCode()));

Database.SaveResult quotedNull = JSON.deserialize('{"success":true,"id":"null"}', Database.SaveResult.class);
System.assert(quotedNull.isSuccess());
Boolean quotedNullIdRejected = false;
try {
  quotedNull.getId();
} catch (System.StringException ex) {
  quotedNullIdRejected = true;
  System.assertEquals('Invalid id: null', ex.getMessage());
}
System.assert(quotedNullIdRejected);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeTypedMappingErrorsAreCatchable(t *testing.T) {
	program, err := CompileAnonymous(`
String caught = '';
try {
	Type mapType = Type.forName('Map<String,Integer>');
	Object value = JSON.deserialize('{"bad":"not-a-number"}', mapType);
} catch (JSONException e) {
	caught = e.getMessage();
}
System.assert(caught.contains('JSON.deserialize cannot map JSON String to Integer'));

String keyCaught = '';
try {
	Type mapType = Type.forName('Map<List<String>,String>');
	Object value = JSON.deserialize('{"1":"one"}', mapType);
} catch (JSONException e) {
	keyCaught = e.getMessage();
}
// A45 K095: unsupported key mappings retain the exact native exception message.
System.assert('No mapping for apex type: List<String>'.equals(keyCaught), 'K095 expected <No mapping for apex type: List<String>> actual <' + keyCaught + '>');
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeAcceptsApexEscapedDoubleQuotes(t *testing.T) {
	program, err := CompileAnonymous(`
String body = '{\"Name\":\"Acme\"}';
Account decoded = JSON.deserialize(body, Account.class);
System.assertEquals('Acme', decoded.Name);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeSObjectUsesSchemaFieldTypes(t *testing.T) {
	// A30 native J005/J054 record the native assertion expectations.
	program, err := CompileAnonymous(`
Account decoded = JSON.deserialize('{"Name":"Acme","RenewalDate__c":"2024-02-29","AnnualRevenue":12.5,"LastSeen__c":"2024-02-29T12:34:56Z","Score__c":7,"Active__c":true,"ParentId":"001B000001DVM9t"}', Account.class);
Date renewal = decoded.RenewalDate__c;
System.assertEquals(Date.newInstance(2024, 2, 29), renewal);
Decimal revenue = decoded.AnnualRevenue;
System.assertEquals(12.5, revenue);
Datetime lastSeen = decoded.LastSeen__c;
System.assertEquals(Datetime.newInstance(2024, 2, 29, 12, 34, 56), lastSeen);
Integer score = decoded.Score__c;
System.assertEquals(7, score);
Boolean active = decoded.Active__c;
System.assertEquals(true, active);
Id parent = decoded.ParentId;
System.assertEquals('001B000001DVM9tIAH', parent.toString());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["RenewalDate__c"] = storage.Field{APIName: "RenewalDate__c", Type: storage.FieldDate}
	account.Definition.Fields["AnnualRevenue"] = storage.Field{APIName: "AnnualRevenue", Type: storage.FieldDecimal}
	account.Definition.Fields["LastSeen__c"] = storage.Field{APIName: "LastSeen__c", Type: storage.FieldDateTime}
	account.Definition.Fields["Score__c"] = storage.Field{APIName: "Score__c", Type: storage.FieldInteger}
	account.Definition.Fields["Active__c"] = storage.Field{APIName: "Active__c", Type: storage.FieldBoolean}
	account.Definition.Fields["ParentId"] = storage.Field{APIName: "ParentId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}}
	org.Objects["Account"] = account
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeSObjectDoesNotApplyMetadataDefaults(t *testing.T) {
	program, err := CompileAnonymous(`
CartItem__c decoded = (CartItem__c)JSON.deserialize('{"Id":"a00000000000001AAA"}', CartItem__c.class);
System.assertEquals(null, decoded.TotalTax__c);
System.assert(decoded.isSet(CartItem__c.TotalTax__c.getDescribe().getName()));
System.assert(!decoded.getPopulatedFieldsAsMap().containsKey('TotalTax__c'));
System.assertEquals(false, decoded.Recurring__c);
System.assert(decoded.isSet(CartItem__c.Recurring__c.getDescribe().getName()));
System.assert(!decoded.getPopulatedFieldsAsMap().containsKey('Recurring__c'));
	`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	org.Objects["CartItem__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: "CartItem__c",
			Fields: map[string]storage.Field{
				"Id":          {APIName: "Id", Type: storage.FieldID},
				"TotalTax__c": {APIName: "TotalTax__c", Type: storage.FieldDecimal, DefaultValue: "0"},
				"Recurring__c": {
					APIName:      "Recurring__c",
					Type:         storage.FieldBoolean,
					DefaultValue: "false",
				},
			},
		},
		Records: map[storage.ID]storage.Record{},
	}
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONSerializeMapPreservesExplicitNullForSObjectFieldWithMetadataDefault(t *testing.T) {
	program, err := CompileAnonymous(`
Map<String, Object> fields = new Map<String, Object>{
  'Id' => 'a00000000000001AAA',
  'TotalTax__c' => null,
  'TaxableItemLineCount__c' => 1
};
String payload = JSON.serialize(fields);
System.assert(payload.contains('"TotalTax__c":null'), payload);
CartItem__c decoded = (CartItem__c)JSON.deserialize(payload, CartItem__c.class);
System.assertEquals(null, decoded.TotalTax__c);
System.assert(decoded.isSet('TotalTax__c'));
System.assert(decoded.getPopulatedFieldsAsMap().containsKey('TotalTax__c'));
System.assertEquals(1, decoded.TaxableItemLineCount__c);
	`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	org.Objects["CartItem__c"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName: "CartItem__c",
			Fields: map[string]storage.Field{
				"Id":                      {APIName: "Id", Type: storage.FieldID},
				"TotalTax__c":             {APIName: "TotalTax__c", Type: storage.FieldDecimal, DefaultValue: "0"},
				"TaxableItemLineCount__c": {APIName: "TaxableItemLineCount__c", Type: storage.FieldDecimal},
			},
		},
		Records: map[storage.ID]storage.Record{},
	}
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeSObjectReferenceFieldPrefersIdConstructor(t *testing.T) {
	idCtor, err := CompileAnonymous(`
this.Failed = false;
this.ScheduleOrderId = orderId;
`)
	if err != nil {
		t.Fatal(err)
	}
	stringCtor, err := CompileAnonymous(`
this.Failed = true;
this.ErrorMessage = errorMessage;
`)
	if err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymous(`
Account decoded = JSON.deserialize('{"ParentId":"001B000001DVM9t"}', Account.class);
JsonIdCtorProbe result = new JsonIdCtorProbe(decoded.ParentId);
System.assertEquals(false, result.Failed);
System.assertEquals(decoded.ParentId, result.ScheduleOrderId);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name: "JsonIdCtorProbe",
		Fields: map[string]Field{
			"ErrorMessage":    {Name: "ErrorMessage", Type: "String"},
			"Failed":          {Name: "Failed", Type: "Boolean"},
			"ScheduleOrderId": {Name: "ScheduleOrderId", Type: "Id"},
		},
		Constructors: []Method{
			{
				Name:      "JsonIdCtorProbe",
				ClassName: "JsonIdCtorProbe",
				Params:    []Param{{Name: "orderId", Type: "Id"}},
				Program:   idCtor,
			},
			{
				Name:      "JsonIdCtorProbe",
				ClassName: "JsonIdCtorProbe",
				Params:    []Param{{Name: "errorMessage", Type: "String"}},
				Program:   stringCtor,
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	org := testDataOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["ParentId"] = storage.Field{APIName: "ParentId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}}
	org.Objects["Account"] = account
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeSObjectAllowsFabricatedIdValue(t *testing.T) {
	program, err := CompileAnonymous(`
Account decoded = JSON.deserialize('{"Id":"id-1","Name":"Acme"}', Account.class);
System.assertEquals('id-1', decoded.Id);
System.assertEquals('Acme', decoded.Name);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeSObjectAllowsFabricatedReferenceValue(t *testing.T) {
	program, err := CompileAnonymous(`
Account decoded = JSON.deserialize('{"ParentId":"Manual","Name":"Acme"}', Account.class);
System.assertEquals('Manual', decoded.ParentId);
System.assertEquals('Acme', decoded.Name);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["ParentId"] = storage.Field{APIName: "ParentId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}}
	org.Objects["Account"] = account
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeSObjectBlobFieldUsesSchemaType(t *testing.T) {
	program, err := CompileAnonymous(`
Attachment decoded = (Attachment)JSON.deserialize('{"Body":"YWJj"}', Attachment.class);
System.assertEquals(Blob.valueOf('abc'), decoded.Body);
Attachment plain = (Attachment)JSON.deserialize('{"Body":"abc"}', Attachment.class);
System.assertEquals(Blob.valueOf('abc'), plain.Body);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	storage.EnsureDeterministicPlatformData(&org)
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// A18 R239/R240: native JSON contract.
func TestExecJSONDeserializeSObjectChildRelationshipRecords(t *testing.T) {
	program, err := CompileAnonymous(`
Account decoded = JSON.deserialize('{"Name":"Acme","NumberOfEmployees":"7","Contacts":{"totalSize":"2","done":"true","records":[{"attributes":{"type":"Contact"},"LastName":"One","DoNotCall":"true"},{"attributes":{"type":"Contact"},"LastName":"Two","DoNotCall":"false"}]}}', Account.class);
Integer employees = decoded.NumberOfEmployees;
System.assertEquals(7, employees);
List<Contact> contacts = decoded.Contacts;
System.assertEquals(2, contacts.size());
System.assertEquals('One', contacts[0].LastName);
System.assertEquals(true, contacts[0].DoNotCall);
System.assertEquals('Two', contacts[1].LastName);
System.assertEquals(false, contacts[1].DoNotCall);
Boolean arrayRejected = false;
try {
	Account decodedArray = JSON.deserialize('{"Name":"Acme","Contacts":[{"attributes":{"type":"Contact"},"LastName":"Three"}]}', Account.class);
} catch (JSONException e) {
	arrayRejected = true;
	System.assert(e.getMessage().equals('QueryResult must start with \'{\''));
}
System.assert(arrayRejected);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	account := org.Objects["Account"]
	account.Definition.Fields["NumberOfEmployees"] = storage.Field{APIName: "NumberOfEmployees", Type: storage.FieldInteger}
	org.Objects["Account"] = account
	org.Objects["Contact"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{
			APIName:     "Contact",
			Label:       "Contact",
			PluralLabel: "Contacts",
			KeyPrefix:   "003",
			Fields:      map[string]storage.Field{"LastName": {APIName: "LastName", Type: storage.FieldString}, "DoNotCall": {APIName: "DoNotCall", Type: storage.FieldBoolean}, "AccountId": {APIName: "AccountId", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Account"}},
			Relations:   []storage.Relationship{{Field: "AccountId", ParentObjects: []string{"Account"}, ParentRelationship: "Account", ChildRelationship: "Contacts"}},
		},
		Records: make(map[storage.ID]storage.Record),
	}
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeCustomChildRelationshipRecordsUseChildType(t *testing.T) {
	program, err := CompileAnonymous(`
Parent__c decoded = JSON.deserialize('{"Children__r":{"totalSize":1,"done":true,"records":[{"Parent__c":"001000000000001AAA"}]}}', Parent__c.class);
System.assertEquals(null, decoded.Children__r[0].Parent__r.Name);
`)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.OrgState{Objects: map[string]storage.ObjectState{
		"Account": {
			Definition: storage.ObjectDefinition{
				APIName:   "Account",
				KeyPrefix: "001",
				Fields: map[string]storage.Field{
					"Id":   {APIName: "Id", Type: storage.FieldID},
					"Name": {APIName: "Name", Type: storage.FieldString},
				},
			},
			Records: map[storage.ID]storage.Record{},
		},
		"Parent__c": {
			Definition: storage.ObjectDefinition{
				APIName:   "Parent__c",
				KeyPrefix: "a01",
				Fields:    map[string]storage.Field{"Id": {APIName: "Id", Type: storage.FieldID}},
			},
			Records: map[storage.ID]storage.Record{},
		},
		"Child__c": {
			Definition: storage.ObjectDefinition{
				APIName:   "Child__c",
				KeyPrefix: "a00",
				Fields: map[string]storage.Field{
					"Id":           {APIName: "Id", Type: storage.FieldID},
					"Container__c": {APIName: "Container__c", Type: storage.FieldReference, ReferenceTo: []string{"Parent__c"}, RelationshipName: "Children"},
					"Parent__c":    {APIName: "Parent__c", Type: storage.FieldReference, ReferenceTo: []string{"Account"}, RelationshipName: "Accounts"},
				},
				Relations: []storage.Relationship{
					{
						Field:              "Container__c",
						ParentObjects:      []string{"Parent__c"},
						ParentRelationship: "Children",
						ChildRelationship:  "Children__r",
					},
					{
						Field:              "Parent__c",
						ParentObjects:      []string{"Account"},
						ParentRelationship: "Accounts",
					},
				},
			},
			Records: map[storage.ID]storage.Record{},
		},
	}}
	machine := New(nil)
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeManagedChildRelationshipPrefersCurrentPackageObject(t *testing.T) {
	program, err := CompileAnonymous(`
Cart__c decoded = (Cart__c) JSON.deserialize('{"CartItems__r":{"totalSize":1,"done":true,"records":[{"Name":"Item"}]}}', Cart__c.class);
List<CartItem__c> items = decoded.CartItems__r;
System.assertEquals(1, items.size());
System.assertEquals('Item', items[0].Name);
`)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.OrgState{Namespace: "PKG", Objects: map[string]storage.ObjectState{
		"PKG__Cart__c": {
			Definition: storage.ObjectDefinition{
				APIName:   "PKG__Cart__c",
				KeyPrefix: "a01",
				Fields:    map[string]storage.Field{"Id": {APIName: "Id", Type: storage.FieldID}},
			},
			Records: map[storage.ID]storage.Record{},
		},
		"CartItem": {
			Definition: storage.ObjectDefinition{
				APIName:   "CartItem",
				KeyPrefix: "a02",
				Fields: map[string]storage.Field{
					"Name": {APIName: "Name", Type: storage.FieldString},
				},
				Relations: []storage.Relationship{{
					Field:              "Cart__c",
					ParentObjects:      []string{"Cart__c"},
					ParentRelationship: "Cart__r",
					ChildRelationship:  "CartItems__r",
				}},
			},
			Records: map[storage.ID]storage.Record{},
		},
		"PKG__CartItem__c": {
			Definition: storage.ObjectDefinition{
				APIName:   "PKG__CartItem__c",
				KeyPrefix: "a03",
				Fields: map[string]storage.Field{
					"Id":           {APIName: "Id", Type: storage.FieldID},
					"Name":         {APIName: "Name", Type: storage.FieldString},
					"PKG__Cart__c": {APIName: "PKG__Cart__c", Type: storage.FieldReference, ReferenceTo: []string{"PKG__Cart__c"}, RelationshipName: "PKG__Cart__r", ChildRelationshipName: "PKG__CartItems__r"},
				},
				Relations: []storage.Relationship{{
					Field:              "PKG__Cart__c",
					ParentObjects:      []string{"PKG__Cart__c"},
					ParentRelationship: "PKG__Cart__r",
					ChildRelationship:  "PKG__CartItems__r",
				}},
			},
			Records: map[storage.ID]storage.Record{},
		},
	}}
	machine := New(nil)
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeManagedParentRelationshipWithNamespace(t *testing.T) {
	program, err := CompileAnonymous(`
zpkg__BundleLine__c line = (zpkg__BundleLine__c)JSON.deserialize('{"zpkg__OrderItem__r":{"zpkg__Entity__c":null}}', zpkg__BundleLine__c.class);
System.assertNotEquals(null, line.zpkg__OrderItem__r);
System.assertEquals(null, line.zpkg__OrderItem__r.zpkg__Entity__c);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := storage.OrgState{Namespace: "otherpkg", Objects: map[string]storage.ObjectState{
		"zpkg__OrderItem__c": {
			Definition: storage.ObjectDefinition{
				APIName:   "zpkg__OrderItem__c",
				KeyPrefix: "a01",
				Fields: map[string]storage.Field{
					"Id":              {APIName: "Id", Type: storage.FieldID},
					"zpkg__Entity__c": {APIName: "zpkg__Entity__c", Type: storage.FieldReference, ReferenceTo: []string{"zpkg__Entity__c"}, RelationshipName: "zpkg__Entity__r"},
				},
			},
			Records: map[storage.ID]storage.Record{},
		},
		"zpkg__BundleLine__c": {
			Definition: storage.ObjectDefinition{
				APIName:   "zpkg__BundleLine__c",
				KeyPrefix: "a02",
				Fields: map[string]storage.Field{
					"Id":                 {APIName: "Id", Type: storage.FieldID},
					"zpkg__OrderItem__c": {APIName: "zpkg__OrderItem__c", Type: storage.FieldReference, ReferenceTo: []string{"zpkg__OrderItem__c"}, RelationshipName: "zpkg__OrderItem__r"},
				},
				Relations: []storage.Relationship{{
					Field:              "zpkg__OrderItem__c",
					ParentObjects:      []string{"zpkg__OrderItem__c"},
					ParentRelationship: "zpkg__OrderItem__r",
				}},
			},
			Records: map[storage.ID]storage.Record{},
		},
		"zpkg__Entity__c": {
			Definition: storage.ObjectDefinition{
				APIName:   "zpkg__Entity__c",
				KeyPrefix: "a03",
				Fields:    map[string]storage.Field{"Id": {APIName: "Id", Type: storage.FieldID}},
			},
			Records: map[storage.ID]storage.Record{},
		},
	}}
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeNamespacedChildRecordParentShellUsesUnqualifiedLookup(t *testing.T) {
	program, err := CompileAnonymous(`
Parent__c decoded = JSON.deserialize('{"Children__r":{"totalSize":1,"done":true,"records":[{"Product2__c":"a02000000000001AAA"}]}}', Parent__c.class);
System.assertEquals(null, decoded.Children__r[0].Product2__r.Event2__c);
`)
	if err != nil {
		t.Fatal(err)
	}
	org := storage.OrgState{Namespace: "PKG", Objects: map[string]storage.ObjectState{
		"Parent__c": {
			Definition: storage.ObjectDefinition{
				APIName:   "Parent__c",
				KeyPrefix: "a01",
				Fields:    map[string]storage.Field{"Id": {APIName: "Id", Type: storage.FieldID}},
			},
			Records: map[storage.ID]storage.Record{},
		},
		"Product__c": {
			Definition: storage.ObjectDefinition{
				APIName:   "Product__c",
				KeyPrefix: "a02",
				Fields: map[string]storage.Field{
					"Id":        {APIName: "Id", Type: storage.FieldID},
					"Event2__c": {APIName: "Event2__c", Type: storage.FieldReference, ReferenceTo: []string{"Event__c"}, RelationshipName: "Event2__r"},
				},
			},
			Records: map[storage.ID]storage.Record{},
		},
		"Child__c": {
			Definition: storage.ObjectDefinition{
				APIName:   "Child__c",
				KeyPrefix: "a00",
				Fields: map[string]storage.Field{
					"PKG__Container__c": {APIName: "PKG__Container__c", Type: storage.FieldReference, ReferenceTo: []string{"Parent__c"}, RelationshipName: "Children"},
					"PKG__Product2__c":  {APIName: "PKG__Product2__c", Type: storage.FieldReference, ReferenceTo: []string{"Product__c"}, RelationshipName: "Product2__r"},
				},
				Relations: []storage.Relationship{
					{
						Field:              "PKG__Container__c",
						ParentObjects:      []string{"Parent__c"},
						ParentRelationship: "Children",
						ChildRelationship:  "Children__r",
					},
					{
						Field:              "PKG__Product2__c",
						ParentObjects:      []string{"Product__c"},
						ParentRelationship: "Product2__r",
					},
				},
			},
			Records: map[storage.ID]storage.Record{},
		},
	}}
	machine := New(nil)
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeSObjectChildRelationshipFromSerializedMapSupportsGetSObjects(t *testing.T) {
	program, err := CompileAnonymous(`
Map<String, Object> payload = new Map<String, Object>();
payload.put('Id', 'a00000000000001AAA');
payload.put('samplepkg__LatestTraining__r', new Map<String, Object>{
	'records' => new List<SObject>{
		new Education__c(Id = 'a01000000000001AAA', SchoolName__c = 'Test School')
	},
	'totalSize' => 1,
	'done' => true
});
Sanction_Exclusion_Scan__c decoded = (Sanction_Exclusion_Scan__c)JSON.deserialize(JSON.serialize(payload), Sanction_Exclusion_Scan__c.class);
List<Education__c> records = (List<Education__c>)decoded.getSObjects('samplepkg__LatestTraining__r');
System.assertEquals(1, records.size());
System.assertEquals('Test School', records[0].SchoolName__c);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := storage.OrgState{Namespace: "samplepkg", Objects: map[string]storage.ObjectState{
		"Sanction_Exclusion_Scan__c": {
			Definition: storage.ObjectDefinition{
				APIName:   "Sanction_Exclusion_Scan__c",
				KeyPrefix: "a00",
				Fields: map[string]storage.Field{
					"Id": {APIName: "Id", Type: storage.FieldID},
				},
			},
			Records: map[storage.ID]storage.Record{},
		},
		"Education__c": {
			Definition: storage.ObjectDefinition{
				APIName:   "Education__c",
				KeyPrefix: "a01",
				Fields: map[string]storage.Field{
					"Id":                  {APIName: "Id", Type: storage.FieldID},
					"SchoolName__c":       {APIName: "SchoolName__c", Type: storage.FieldString},
					"LastVerification__c": {APIName: "LastVerification__c", Type: storage.FieldReference, ReferenceTo: []string{"Sanction_Exclusion_Scan__c"}, RelationshipName: "LastVerification__r"},
				},
				Relations: []storage.Relationship{{
					Field:              "LastVerification__c",
					ParentObjects:      []string{"Sanction_Exclusion_Scan__c"},
					ParentRelationship: "LastVerification__r",
					ChildRelationship:  "LatestTraining",
				}},
			},
			Records: map[storage.ID]storage.Record{},
		},
	}}
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeStrictAllowsDuplicateSObjectFields(t *testing.T) {
	program, err := CompileAnonymous(`
Account decoded = JSON.deserializeStrict('{"Name":"First","Name":"Second"}', Account.class);
System.assertEquals('Second', decoded.Name);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeAllowsDuplicateFieldsOutsideStrict(t *testing.T) {
	program, err := CompileAnonymous(`
Account decoded = JSON.deserialize('{"Name":"First","Name":"Second"}', Account.class);
System.assertEquals('Second', decoded.Name);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeNonStrictKeepsObjectWhenFieldTargetUnsupported(t *testing.T) {
	program, err := CompileAnonymous(`
LooseContainer decoded = JSON.deserialize('{"name":"root","opaque":{"id":"x"}}', LooseContainer.class);
System.assertNotEquals(null, decoded);
System.assertEquals('root', decoded.name);
System.assertNotEquals(null, decoded.opaque);
	`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name: "LooseContainer",
		Fields: map[string]Field{
			"name":   {Name: "name", Type: "String"},
			"opaque": {Name: "opaque", Type: "MissingTarget"},
		},
		FieldOrder: []string{"name", "opaque"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// A18 R126/R213: native JSON contract.
func TestExecJSONDeserializeStrictRejectsUnknownApexClassFieldsAsJSONException(t *testing.T) {
	program, err := CompileAnonymous(`
String caught = '';
try {
	Object decoded = JSON.deserializeStrict('{"Name":"Acme","Extra__c":"x"}', JsonDTO.class);
} catch (JSONException e) {
	caught = e.getMessage();
}
System.assert(caught.contains('Unknown field: JsonDTO.Extra__c'));
System.assert(caught.contains('JsonDTO'));
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name: "JsonDTO",
		Fields: map[string]Field{
			"Name": {Name: "Name", Type: "String"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeIgnoresNonStrictApexClassUnknownFields(t *testing.T) {
	program, err := CompileAnonymous(`
Object decoded = JSON.deserialize('{"Name":"Acme","Extra__c":"x"}', JsonDTO.class);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name: "JsonDTO",
		Fields: map[string]Field{
			"Name": {Name: "Name", Type: "String"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
	decoded := machine.Globals["decoded"]
	if decoded.Type != "JsonDTO" {
		t.Fatalf("decoded.Type = %q, want JsonDTO", decoded.Type)
	}
	if got := decoded.Fields["Name"]; got.Kind != ValueString || got.Text != "Acme" {
		t.Fatalf("Name = %#v, want string Acme", got)
	}
	if got, exists := decoded.Fields["Extra__c"]; exists {
		t.Fatalf("unexpected Extra__c = %#v", got)
	}
}

func TestExecJSONDeserializeApexClassIgnoresExtraFieldsAPI67(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source string
	}{
		{
			name: "ordinaryExtra",
			source: `
Car decoded = (Car)JSON.deserialize('{"make":"SFDC","year":"2020","extra":"drop-me"}', Car.class);
System.assert(decoded.make.equals('SFDC'));
System.assert(decoded.year.equals('2020'));
System.assertEquals(false, JSON.serialize(decoded).contains('"extra"'));
`,
		},
		{
			name: "strictExtra",
			source: `
Boolean caught = false;
try {
	Car decoded = (Car)JSON.deserializeStrict('{"make":"SFDC","year":"2020","extra":"drop-me"}', Car.class);
} catch (Exception e) {
	caught = true;
}
System.assertEquals(true, caught);
`,
		},
		{
			name: "ordinaryKnown",
			source: `
Car decoded = (Car)JSON.deserialize('{"make":"SFDC","year":"2020"}', Car.class);
System.assert(decoded.make.equals('SFDC'));
System.assert(decoded.year.equals('2020'));
`,
		},
		{
			name: "strictKnown",
			source: `
Car decoded = (Car)JSON.deserializeStrict('{"make":"SFDC","year":"2020"}', Car.class);
System.assert(decoded.make.equals('SFDC'));
System.assert(decoded.year.equals('2020'));
`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(tc.source, CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			if program.APIVersion != "67.0" {
				t.Fatalf("compiled API version = %q, want 67.0", program.APIVersion)
			}
			machine := New(nil)
			if err := machine.RegisterClass(Class{
				Name:       "Car",
				APIVersion: "67.0",
				Fields: map[string]Field{
					"make": {Name: "make", Type: "String"},
					"year": {Name: "year", Type: "String"},
				},
				FieldOrder: []string{"make", "year"},
			}); err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// A18 R233: native JSON contract.
func TestExecJSONDeserializeTypedRejectsMismatchedShapes(t *testing.T) {
	program, err := CompileAnonymous(`
Object n = JSON.deserialize('"not-a-number"', Integer.class);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err == nil || !strings.Contains(err.Error(), "Value does not match expected type at [line:1, column:1]") {
		t.Fatalf("err = %v", err)
	}
}

func TestExecJSONDeserializeTypedRejectsUnsupportedMapKeyTargets(t *testing.T) {
	program, err := CompileAnonymous(`
// A45 K094/K095: native diagnoses the unsupported key before the Object value.
Type mapType = Type.forName('Map<List<String>,Object>');
Object value = JSON.deserialize('{"1":"one"}', mapType);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err == nil || err.Error() != "JSONException: No mapping for apex type: List<String>" {
		t.Fatalf("err = %v", err)
	}
}

func TestExecJSONDeserializeRejectsUnsupportedObjectTargets(t *testing.T) {
	program, err := CompileAnonymous(`
Object value = JSON.deserialize('{"Name":"Acme"}', UnknownJsonShape.class);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	err = func() error {
		_, execErr := machine.Execute(program)
		return execErr
	}()
	var runtimeErr *RuntimeError
	if !errors.As(err, &runtimeErr) || runtimeErr.Type != "UnsupportedFeature" {
		t.Fatalf("err = %#v, want UnsupportedFeature", err)
	}
	if runtimeErr.Message != `unsupported call "JSON.deserialize local class/SObject mapping for UnknownJsonShape"` {
		t.Fatalf("message = %q", runtimeErr.Message)
	}
}

func TestExecJSONDeserializeUntypedEdgesAndCatchableMalformedInput(t *testing.T) {
	program, err := CompileAnonymous(`
Object root = JSON.deserializeUntyped('{"name":"Acme","ok":true,"missing":null,"whole":12,"ratio":1.25,"items":[1,"two",false,{"inner":null}]}');
System.assertEquals('Acme', root.get('name'));
System.assertEquals(true, root.get('ok'));
System.assertEquals(null, root.get('missing'));
System.assertEquals(12, root.get('whole'));
System.assertEquals(1.25, root.get('ratio'));
Object items = root.get('items');
System.assertEquals(4, items.size());
System.assertEquals(1, items.get(0));
System.assertEquals('two', items.get(1));
System.assertEquals(false, items.get(2));
System.assertEquals(null, items.get(3).get('inner'));
Object firstRootOnly = JSON.deserializeUntyped('{"provider":{"sfObject":"User"}},"license":{"sfObject":"Contact"}');
System.assertEquals(true, firstRootOnly.containsKey('provider'));
System.assertEquals(false, firstRootOnly.containsKey('license'));
String caught = '';
try {
	JSON.deserializeUntyped('{"broken":');
} catch (JSONException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assertEquals('System.JSONException:Unexpected end-of-input within/between OBJECT entries at [line:1, column:21]', caught);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONOracleRows(t *testing.T) {
	program, err := CompileAnonymous(`
String caught = '';
try {
	JSON.deserializeUntyped('{"payload":9223372036854775808}');
} catch (JSONException e) {
	caught = e.getMessage();
}
System.assertEquals('For input string: "9223372036854775808" at [line:1, column:12]', caught);

Object duplicateUntyped = JSON.deserializeUntyped('{"Name":"First","Name":"Second"}');
System.assertEquals('{"Name":"Second"}', JSON.serialize(duplicateUntyped));
// A45 K062: typed Object is unsupported, including duplicate-key input.
caught = '';
try {
	JSON.deserialize('{"Name":"First","Name":"Second"}', Object.class);
} catch (JSONException e) {
	caught = e.getMessage();
}
System.assert('Apex Type unsupported in JSON: Object'.equals(caught), caught);

Map<String,Object> primitive = new Map<String,Object>();
primitive.put('n', null);
primitive.put('a', 1);
primitive.put('b', 2);
System.assertEquals('{"b":2,"a":1,"n":null}', JSON.serialize(primitive));
String expectedPretty = '{' + '\n' +
	'  "b" : 2,' + '\n' +
	'  "a" : 1,' + '\n' +
	'  "n" : null' + '\n' +
	'}';
System.assertEquals(expectedPretty, JSON.serializePretty(primitive));

Map<String,Integer> stringKeys = (Map<String,Integer>)JSON.deserialize('{"b":null,"a":1}', Map<String,Integer>.class);
System.assertEquals('{"a":1,"b":null}', JSON.serialize(stringKeys));
Map<String,Integer> duplicateTypedMap = (Map<String,Integer>)JSON.deserialize('{"a":"bad","a":1}', Map<String,Integer>.class);
System.assertEquals('{"a":1}', JSON.serialize(duplicateTypedMap));

Map<Id,String> idKeys = (Map<Id,String>)JSON.deserialize('{"001B000001DVM9tIAH":"Acme"}', Map<Id,String>.class);
System.assertEquals('{"001B000001DVM9tIAH":"Acme"}', JSON.serialize(idKeys));

caught = '';
try {
	Integer wrongShape = (Integer)JSON.deserialize('{"a":1}', Integer.class);
} catch (JSONException e) {
	caught = e.getMessage();
}
System.assertEquals('JSON.deserialize cannot map JSON object to Integer', caught);

caught = '';
try {
	Account unknownField = JSON.deserializeStrict('{"Name":"Acme","NoSuchField__c":"x"}', Account.class);
} catch (JSONException e) {
	caught = e.getMessage();
}
System.assertEquals('No such column \'NoSuchField__c\' on sobject of type Account', caught);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONSerializeUntypedMapPreservesIdLikeStringKeys(t *testing.T) {
	program, err := CompileAnonymous(`
Map<String, Object> values = (Map<String, Object>)JSON.deserializeUntyped('{"positiveParameters":[{"type":"Npi"}],"negativeParameters":[]}');
String encoded = JSON.serialize(values);
System.assert(encoded.contains('positiveParameters'), encoded);
System.assert(encoded.contains('negativeParameters'), encoded);
System.assert(!encoded.contains('positiveparametAAA'), encoded);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeUntypedKeepsEscapedNewlineValid(t *testing.T) {
	program, err := CompileAnonymous(`
Map<String, Object> values = (Map<String, Object>)JSON.deserializeUntyped('{"address":"796 N ST\\nLORTON VA 22079"}');
String address = (String)values.get('address');
System.assert(address.contains('\n'));
String encoded = JSON.serialize(values);
System.assert(encoded.contains('\\n'), encoded);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONSerializeDatetimeIncludesMillisecondsAndRejectsSObjectField(t *testing.T) {
	program, err := CompileAnonymous(`
System.assertEquals('"2024-02-29T12:34:56.000Z"', JSON.serialize(Datetime.newInstanceGmt(2024, 2, 29, 12, 34, 56)));
Boolean caught = false;
try {
	JSON.serialize(Account.Description, false);
} catch (Exception e) {
	caught = true;
}
System.assert(caught);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONMalformedDeserializeErrorsAreCatchable(t *testing.T) {
	program, err := CompileAnonymous(`
String caught = '';
try {
	Account decoded = JSON.deserialize('{"Name":', Account.class);
} catch (JSONException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assert(caught.contains('JSONException:Unexpected end-of-input'), caught);
caught = '';
try {
	Account decoded = JSON.deserialize('}]', Account.class);
} catch (JSONException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assert(caught.contains('JSONException:malformed JSON:'), caught);
caught = '';
try {
	List<Account> decoded = (List<Account>)JSON.deserialize('"}]', List<Account>.class);
} catch (JSONException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assert(caught.contains('JSONException:malformed JSON:'), caught);
caught = '';
try {
	List<Account> decoded = (List<Account>)JSON.deserialize('{"bad: JSON"}', List<Account>.class);
} catch (JSONException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assert(caught.contains('JSONException:Malformed JSON:'), caught);
caught = '';
try {
	Account decoded = JSON.deserializeStrict('{"Name":"First","Name":"Second"}', Account.class);
} catch (JSONException e) {
	caught = e.getTypeName() + ':' + e.getMessage();
}
System.assertEquals('', caught);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	org := testDataOrg()
	machine.SetOrg(&org)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONMalformedTypedNestedObjectUsesSalesforceEOFMessage(t *testing.T) {
	program, err := CompileAnonymous(`
String caught = '';
try {
    List<Account> decoded = (List<Account>)JSON.deserialize('[{"Name":"Acme"', List<Account>.class);
} catch (JSONException e) {
    caught = e.getTypeName() + ':' + e.getMessage();
}
System.assert(caught.contains('JSONException:Unexpected end-of-input'), caught);
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Execute(program, nil); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONSerializePrettyAndGeneratorOutputEdges(t *testing.T) {
	program, err := CompileAnonymous(`
Map<String,Object> root = new Map<String,Object>();
root.put('name', 'Acme');
root.put('scriptName', 'X');
root.put('missing', null);
List<Object> items = new List<Object>();
items.add(1);
items.add(null);
root.put('items', items);
root.put('webhooks', new List<String>{ 'DatasetScanMatchesChanged' });
String compact = JSON.serialize(root, true);
System.assertEquals('{"webhooks":["DatasetScanMatchesChanged"],"items":[1,null],"missing":null,"scriptName":"X","name":"Acme"}', compact);
String pretty = JSON.serializePretty(root, true);
System.assert(pretty.contains('  "items" : [ 1, null ]'));
System.assert(pretty.contains('  "scriptName" : "X"'));
System.assert(pretty.contains('"webhooks" : [ "DatasetScanMatchesChanged" ]'));
System.assert(pretty.contains('  "missing" : null'));
System.assert(pretty.contains('  "name" : "Acme"'));
Account account = new Account(Name = 'NoNull', Phone = null);
System.assert(JSON.serializePretty(account, true).contains('Phone'));
System.assert(JSON.serializePretty(account, false).contains('"Phone" : null'));

JSONGenerator gen = JSON.createGenerator(true);
gen.writeStartObject();
gen.writeObjectField('root', root);
gen.writeRawField('raw', '{"ok":true}');
gen.writeEndObject();
String generated = gen.getAsString();
System.assert(generated.contains('  "root" : {"webhooks":["DatasetScanMatchesChanged"],"items":[1,null],"missing":null,"scriptName":"X","name":"Acme"}'));
System.assert(generated.contains('"raw" : {"ok":true}'));
System.assert(gen.isClosed());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONSerializePrettyObjectArraysRemainValid(t *testing.T) {
	program, err := CompileAnonymous(`
List<Object> empty = new List<Object>();
System.assertEquals(0, ((List<Object>)JSON.deserializeUntyped(JSON.serializePretty(empty))).size());

List<Object> rows = new List<Object>();
Map<String,Object> first = new Map<String,Object>();
first.put('a', 1);
rows.add(first);
String one = JSON.serializePretty(rows);
System.assertEquals(1, ((List<Object>)JSON.deserializeUntyped(one)).size());

Map<String,Object> second = new Map<String,Object>();
second.put('b', 2);
rows.add(second);
Map<String,Object> root = new Map<String,Object>();
root.put('rows', rows);
String many = JSON.serializePretty(root);
Map<String,Object> decodedRoot = (Map<String,Object>)JSON.deserializeUntyped(many);
List<Object> decodedRows = (List<Object>)decodedRoot.get('rows');
System.assertEquals(2, decodedRows.size());
System.assertEquals(1, ((Map<String,Object>)decodedRows[0]).get('a'));
System.assertEquals(2, ((Map<String,Object>)decodedRows[1]).get('b'));
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONParserAndTokenRemainingEdges(t *testing.T) {
	// A30 native J005/J054 record the native assertion expectations.
	program, err := CompileAnonymous(`
JSONParser parser = JSON.createParser('[{"id":"001B000001DVM9t","blob":"YWJj"},false]');
System.assertEquals(JSONToken.START_ARRAY, parser.nextToken());
System.assertEquals(JSONToken.START_OBJECT, parser.nextToken());
System.assertEquals(JSONToken.FIELD_NAME, parser.nextToken());
System.assertEquals('id', parser.getCurrentName());
System.assertEquals(JSONToken.VALUE_STRING, parser.nextValue());
System.assertEquals('001B000001DVM9tIAH', parser.getIdValue().toString());
System.assertEquals(JSONToken.FIELD_NAME, parser.nextToken());
System.assertEquals('blob', parser.getCurrentName());
System.assertEquals(JSONToken.VALUE_STRING, parser.nextValue());
System.assertEquals('abc', parser.getBlobValue().toString());
System.assertEquals(JSONToken.END_OBJECT, parser.nextToken());
System.assertEquals(JSONToken.VALUE_FALSE, parser.nextToken());
System.assertEquals(false, parser.getBooleanValue());
System.assertEquals(JSONToken.END_ARRAY, parser.nextToken());
System.assertEquals(null, parser.nextToken());
System.assertEquals(null, parser.getCurrentToken());
System.assertEquals(null, parser.getCurrentName());
System.assertEquals('START_OBJECT', JSONToken.START_OBJECT.name());
System.assertEquals('START_OBJECT', JSONToken.START_OBJECT.toString());
System.assertEquals(1, JSONToken.START_OBJECT.ordinal());
System.assertEquals(JSONToken.VALUE_NUMBER_FLOAT, JSONToken.VALUE_NUMBER_FLOAT);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONGeneratorWritesPlatformAndObjectValues(t *testing.T) {
	program, err := CompileAnonymous(`
JSONGenerator gen = JSON.createGenerator(false);
gen.writeStartObject();
gen.writeDateField('date', Date.newInstance(2024, 2, 29));
gen.writeDateTimeField('when', Datetime.newInstanceGmt(2024, 2, 29, 12, 34, 56));
gen.writeTimeField('clock', Time.newInstance(5, 6, 7, 0));
gen.writeIdField('id', Id.valueOf('001B000001DVM9t'));
gen.writeBlobField('blob', Blob.valueOf('abc'));
gen.writeFieldName('nested');
List<Object> nested = new List<Object>();
nested.add(true);
gen.writeObject(nested);
gen.writeEndObject();
String text = gen.getAsString();
System.assert(text.contains('"date":"2024-02-29"'));
System.assert(text.contains('"when":"2024-02-29T12:34:56.000Z"'));
System.assert(text.contains('"clock":"05:06:07.000Z"'));
System.assert(text.contains('"id":"001B000001DVM9tIAH"'));
System.assert(text.contains('"blob":"YWJj"'));
System.assert(text.contains('"nested"'));
System.assert(text.contains('[true]'));
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONSerializeSuppressNullEdgesAndNestedMaps(t *testing.T) {
	program, err := CompileAnonymous(`
Map<String,Object> nested = new Map<String,Object>();
nested.put('kept', 'yes');
nested.put('missing', null);
List<Object> items = new List<Object>();
items.add(nested);
items.add(null);
Map<String,Object> root = new Map<String,Object>();
root.put('items', items);
String compact = JSON.serialize(root, true);
System.assert(compact.contains('"items":[{'));
System.assert(compact.contains('"kept":"yes"'));
System.assert(compact.contains('"missing":null'));
System.assert(compact.contains('},null]'));
String pretty = JSON.serializePretty(root, true);
System.assert(pretty.contains('  "items" : ['));
System.assert(pretty.contains('    "kept" : "yes"'));
System.assert(pretty.contains('    "missing" : null'));
Account account = new Account(Name = 'NoNull', Phone = null);
String objectSuppressed = JSON.serialize(account, true);
System.assert(objectSuppressed.contains('"Name":"NoNull"'));
System.assert(objectSuppressed.contains('Phone'));
String objectIncluded = JSON.serialize(account, false);
System.assert(objectIncluded.contains('"Phone":null'));
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONSerializeEnumValueInUntypedMap(t *testing.T) {
	program, err := CompileAnonymous(`
Map<String,Object> root = new Map<String,Object>();
root.put('statusCode', System.StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION);
String body = JSON.serialize(root);
System.assertEquals('{"statusCode":"FIELD_CUSTOM_VALIDATION_EXCEPTION"}', body);
Database.Error decoded = (Database.Error)JSON.deserialize(body, Database.Error.class);
System.assertEquals(System.StatusCode.FIELD_CUSTOM_VALIDATION_EXCEPTION.name(), decoded.getStatusCode().name());
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONDeserializeTypedPropertySetterPersistsReceiverMutation(t *testing.T) {
	getter, err := CompileAnonymous("return backingRows;")
	if err != nil {
		t.Fatal(err)
	}
	setter, err := CompileAnonymous("backingRows = value;")
	if err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymous(`
MappingContainer decoded = (MappingContainer)JSON.deserialize('{"rows":[{"tpField":"gender","sfField":"LeadSource"}]}', MappingContainer.class);
System.assertEquals(1, decoded.rows.size());
System.assertEquals('gender', decoded.rows.get(0).tpField);
System.assertEquals('LeadSource', decoded.rows.get(0).sfField);
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterClass(Class{
		Name: "MappingRow",
		Fields: map[string]Field{
			"tpField": {Name: "tpField", Type: "String"},
			"sfField": {Name: "sfField", Type: "String"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := machine.RegisterClass(Class{
		Name: "MappingContainer",
		Fields: map[string]Field{
			"backingRows": {Name: "backingRows", Type: "List<MappingRow>"},
			"rows": {
				Name:     "rows",
				Type:     "List<MappingRow>",
				Property: true,
				Getter:   &Method{Name: "MappingContainer.rows.get", ClassName: "MappingContainer", ReturnType: "List<MappingRow>", Program: getter},
				Setter:   &Method{Name: "MappingContainer.rows.set", ClassName: "MappingContainer", Params: []Param{{Name: "value", Type: "List<MappingRow>"}}, Program: setter},
			},
		},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONMapMemberOrderAndURLEncoding(t *testing.T) {
	program, err := CompileAnonymous(`
Map<String,Object> left = new Map<String,Object>{'leaf' => 1, 'stem' => 2};
Map<String,Object> right = new Map<String,Object>{'stem' => 2, 'leaf' => 1};
String a = JSON.serialize(left);
String b = JSON.serialize(right);
String encodedA = EncodingUtil.urlEncode(a, 'UTF-8');
String encodedB = EncodingUtil.urlEncode(b, 'UTF-8');
System.assertEquals('{"stem":2,"leaf":1}', a);
System.assertEquals('{"leaf":1,"stem":2}', b);
System.assertEquals('%7B%22stem%22%3A2%2C%22leaf%22%3A1%7D', encodedA);
System.assertEquals('%7B%22leaf%22%3A1%2C%22stem%22%3A2%7D', encodedB);
System.assertEquals(left, JSON.deserializeUntyped(a));
System.assertEquals(JSON.deserializeUntyped(a), JSON.deserializeUntyped(b));
System.assertEquals(a, EncodingUtil.urlDecode(encodedA, 'UTF-8'));
System.assertEquals(b, EncodingUtil.urlDecode(encodedB, 'UTF-8'));

right.put('stem', 3);
String changed = JSON.serialize(right);
System.assertEquals('{"leaf":1,"stem":3}', changed);
System.assertNotEquals(JSON.deserializeUntyped(b), JSON.deserializeUntyped(changed));

String separators = String.fromCharArray(new List<Integer>{8232,8233});
String literalEscape = String.fromCharArray(new List<Integer>{92}) + 'u2028';
Map<String,Object> unicodeMap = new Map<String,Object>{separators => 1, literalEscape => 2, 'leaf' => separators};
System.assertEquals('%7B%22leaf%22%3A%22%E2%80%A8%E2%80%A9%22%2C%22%5C%5Cu2028%22%3A2%2C%22%E2%80%A8%E2%80%A9%22%3A1%7D', EncodingUtil.urlEncode(JSON.serialize(unicodeMap), 'UTF-8'));
System.assertEquals('%7B%0A++%22leaf%22+%3A+%22%E2%80%A8%E2%80%A9%22%2C%0A++%22%5C%5Cu2028%22+%3A+2%2C%0A++%22%E2%80%A8%E2%80%A9%22+%3A+1%0A%7D', EncodingUtil.urlEncode(JSON.serializePretty(unicodeMap), 'UTF-8'));
`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil).Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONSerializeMapMutationOrder(t *testing.T) {
	program, err := CompileAnonymous(`
Map<String,Object> m = new Map<String,Object>();
m.put('n', null);
m.put('a', 1);
m.put('b', 2);
// 1. initial keySet() order
List<String> keys = new List<String>(m.keySet());
System.assertEquals(3, keys.size());
System.assertEquals('n', keys[0]);
System.assertEquals('a', keys[1]);
System.assertEquals('b', keys[2]);
// 5. JSON is reverse Map order
System.assertEquals('{"b":2,"a":1,"n":null}', JSON.serialize(m));
// 2. update does not move a key
m.put('a', 10);
List<String> keys2 = new List<String>(m.keySet());
System.assertEquals('n', keys2[0]);
System.assertEquals('a', keys2[1]);
System.assertEquals('b', keys2[2]);
System.assertEquals('{"b":2,"a":10,"n":null}', JSON.serialize(m));
// 3. remove deletes it from keySet()
m.remove('a');
List<String> afterRemove = new List<String>(m.keySet());
System.assertEquals(2, afterRemove.size());
System.assertEquals('n', afterRemove[0]);
System.assertEquals('b', afterRemove[1]);
// 4. reinsert moves it to the end
m.put('a', 10);
List<String> keys3 = new List<String>(m.keySet());
System.assertEquals(3, keys3.size());
System.assertEquals('n', keys3[0]);
System.assertEquals('b', keys3[1]);
System.assertEquals('a', keys3[2]);
System.assertEquals('{"a":10,"b":2,"n":null}', JSON.serialize(m));
// 6. clear() followed by put('b',20), put('a',10)
m.clear();
m.put('b', 20);
m.put('a', 10);
List<String> afterClear = new List<String>(m.keySet());
System.assertEquals(2, afterClear.size());
System.assertEquals('b', afterClear[0]);
System.assertEquals('a', afterClear[1]);
System.assertEquals('{"a":10,"b":20}', JSON.serialize(m));
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

func TestExecJSONSerializeMapLegacySpecialKeysReverseInsertionOrder(t *testing.T) {
	program, err := CompileAnonymous(`
Map<String,Object> m = new Map<String,Object>();
m.put('parameters', new List<String>{'one'});
m.put('failureReason', 'bad');
m.put('failureCode', 'Unauthorized');
m.put('trigger', 'Manual');
m.put('status', 'Failed');
m.put('completed', 'done');
m.put('started', 'start');
m.put('source', 'Caqh');
m.put('providerId', 'provider');
m.put('id', 'id');
System.assertEquals('{"id":"id","providerId":"provider","source":"Caqh","started":"start","completed":"done","status":"Failed","trigger":"Manual","failureCode":"Unauthorized","failureReason":"bad","parameters":["one"]}', JSON.serialize(m));
`)
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if _, err := machine.Execute(program); err != nil {
		t.Fatal(err)
	}
}

// The nullTosuppress native row for API 61 retains the null target and field entry.
func TestJSONSendEmailErrorNullRecipientWireOrder(t *testing.T) {
	program, err := CompileAnonymousWithOptions(`
Messaging.SingleEmailMessage msg = new Messaging.SingleEmailMessage();
msg.setSubject('Juniper');
msg.setPlainTextBody('Alder');
msg.setToAddresses(new List<String>{null});
Messaging.SendEmailResult sent = Messaging.sendEmail(new Messaging.SingleEmailMessage[]{msg}, false)[0];
String expected = '{"targetObjectId":null,"statusCode":"INVALID_EMAIL_ADDRESS","message":"Email address is invalid: null","fields":["toAddresses",null]}';
System.assertEquals(expected, JSON.serialize(sent.getErrors()[0], true));
System.assertEquals('[' + expected + ']', JSON.serialize(sent.getErrors(), true));
`, CompileOptions{APIVersion: "61.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := New(nil).Execute(program); err != nil {
		t.Fatal(err)
	}

	// The first dispatch returns, so restoring a second guard cannot change
	// either wire result above. Check the serializer's type guards directly.
	fset := gotoken.NewFileSet()
	file, err := goparser.ParseFile(fset, "json_runtime.go", nil, goparser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	var guards []gotoken.Position
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "jsonFromValueForSerializeWithState" {
			continue
		}
		ast.PreorderStack(fn.Body, nil, func(n ast.Node, parents []ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != gotoken.STRING {
				return true
			}
			if name, _ := strconv.Unquote(lit.Value); name == "Messaging.SendEmailError" {
				switch parent := parents[len(parents)-1].(type) {
				case *ast.CaseClause:
					guards = append(guards, fset.Position(lit.Pos()))
				case *ast.BinaryExpr:
					if parent.Op == gotoken.EQL {
						guards = append(guards, fset.Position(lit.Pos()))
					}
				}
			}
			return true
		})
	}
	if len(guards) != 1 {
		t.Fatalf("expected one Messaging.SendEmailError serializer dispatch, found %d at %v", len(guards), guards)
	}
}
