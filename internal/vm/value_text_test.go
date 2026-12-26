package vm

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

type valueTextCase struct {
	name  string
	value Value
	want  string
}

// valueTextCases covers every value kind and each object formatter that
// Value.String dispatches to, including formatters that omit fields.
func valueTextCases() []valueTextCase {
	big := strings.Repeat("x", 5000)

	record := Object("Account")
	record.Fields["Name"] = String("Acme")
	record.Fields["Id"] = platformScalar("Id", "001000000000001AAA")

	project := Object("Widget")
	project.projectClass = true
	project.Fields["count"] = Int(3)
	project.Fields["label"] = String("w")

	emptyProject := Object("Empty")
	emptyProject.projectClass = true

	plain := Object("Example")
	plain.Fields["name"] = String("sample")

	valueObject := Object("Example")
	valueObject.Fields["value"] = String("short")
	valueObject.Fields["unused"] = String(big)

	page := Object("PageReference")
	page.Fields["url"] = String("/short")
	page.Fields["unused"] = String(big)

	pageNoURL := Object("PageReference")
	pageNoURL.Fields["unused"] = String(big)

	sobjectType := Object("Schema.SObjectType")
	sobjectType.Fields["object"] = String("Account")
	sobjectType.Fields["unused"] = String(big)

	sobjectField := Object("Schema.SObjectField")
	sobjectField.Fields["object"] = String("Account")
	sobjectField.Fields["field"] = String("Name")
	sobjectField.Fields["unused"] = String(big)

	message := Object("Example.Problem")
	message.Fields["message"] = String("went wrong")
	message.Fields["unused"] = String(big)

	locator := Object("Database.QueryLocator")
	locator.Fields["Query"] = String("SELECT Id FROM Account")
	locator.Fields["value"] = String("ignored")

	options := Object("Database.DMLOptions")
	options.Fields["OptAllOrNone"] = Bool(true)
	header := Object("Database.AssignmentRuleHeader")
	header.Fields["UseDefaultRule"] = Bool(true)
	options.Fields["AssignmentRuleHeader"] = header

	convert := Object("Database.LeadConvert")
	convert.Fields["convertedStatus"] = String("Closed")

	action := Object("Invocable.Action")
	action.Fields["name"] = String("act")
	action.Fields["invocations"] = List(Int(1))
	action.Fields["value"] = String("ignored")

	location := newLocation(Int(1), Int(2))

	access := Object("AccessLevel")
	access.Fields["SYSTEM_MODE"] = Bool(true)

	stub := Object("Widget")
	stub.Ref = 7
	stub.Fields["__gladeStubbedType"] = String("Widget")
	stub.Fields["unused"] = String(big)

	request := Object("HttpRequest")
	request.platformHTTPDTO = true
	request.Fields["endpoint"] = String("https://example.test")
	request.Fields["method"] = String("GET")
	request.Fields["unused"] = String(big)

	template := Object("Messaging.RenderEmailTemplateBodyResult")
	template.Fields["errors"] = List()
	template.Fields["mergedBody"] = String("body")
	template.Fields["success"] = Bool(true)

	selfRef := Object("Node")
	selfRef.Ref = 11
	selfRef.Fields["name"] = String("n")
	selfRef.Fields["next"] = selfRef

	numbers := Map()
	numbers.Coll.GetMap()["b"] = Int(2)
	numbers.Coll.GetMap()["a"] = List(Int(1), Int(2))
	keyed := Map()
	keyed.Coll.GetMap()["k"] = String("v")
	keyed.Coll.GetMapKeys()["k"] = plain

	queried := Object("Account")
	queried.Fields["Id"] = platformScalar("Id", "001000000000001AAA")
	queried.Fields["Name"] = String("Acme")
	queried.Fields["Industry"] = String("Tech")
	selection := Map()
	for _, name := range []string{"name", "industry", "id"} {
		key := mapKey(String(name))
		selection.Coll.GetMap()[key] = Bool(true)
		selection.Coll.GetMapKeys()[key] = String(name)
		selection.SetMapOrder(append(selection.Coll.GetMapOrder(), key))
	}
	queried.Fields[sobjectQueriedFieldsField] = selection

	wideObject, wideObjectText := Object("Wide"), "Wide:{"
	wideMap, wideMapText := Map(), "{"
	for i := 0; i < 300; i++ {
		name := fmt.Sprintf("f%03d", i)
		wideObject.Fields[name] = Int(int64(i))
		wideMap.Coll.GetMap()[mapKey(String(name))] = Int(int64(i))
		wideMap.Coll.GetMapKeys()[mapKey(String(name))] = String(name)
		if i > 0 {
			wideObjectText += ", "
			wideMapText += ", "
		}
		wideObjectText += fmt.Sprintf("%s=%d", name, i)
		wideMapText += fmt.Sprintf("%s=%d", name, i)
	}
	wideObjectText += "}"
	wideMapText += "}"

	return []valueTextCase{
		{"sobject queried order", queried, "Account:{Name=Acme, Industry=Tech, Id=001000000000001AAA}"},
		{"wide object", wideObject, wideObjectText},
		{"wide map", wideMap, wideMapText},
		{"wide map in list", List(wideMap), "List" + "[" + wideMapText + "]"},
		{"null", Null, "null"},
		{"integer", Int(-42), "-42"},
		{"decimal", Value{Kind: ValueDecimal, Text: "1.25"}, "1.25"},
		{"decimal small", Value{Kind: ValueDecimal, Text: "0.000000012300"}, "1.2300E-8"},
		{"decimal small negative", Value{Kind: ValueDecimal, Text: "-0.000000012300"}, "-1.2300E-8"},
		// re_numfmt rows N3|PAIRF0|42 and N3|PAIRF0|65: a zero of scale 8 or 26
		// renders 0E-8 and 0E-26 (BigDecimal.toString); scale 6 or less stays plain.
		{"decimal zero scale", Value{Kind: ValueDecimal, Text: "0.00000000"}, "0E-8"},
		{"decimal zero scale 6", Value{Kind: ValueDecimal, Text: "0.000000"}, "0.000000"},
		{"decimal exponent", Value{Kind: ValueDecimal, Text: "1.2300E-8"}, "1.2300E-8"},
		{"double", decimalAsDouble(Decimal(0.5)), "0.5"},
		{"boolean", Bool(true), "true"},
		{"empty string", String(""), ""},
		{"string", String("héllo"), "héllo"},
		{"empty list", List(), "List[]"},
		{"list", List(Int(1), Null, String("a")), "List[1, null, a]"},
		{"nested list", List(List(Int(1)), List()), "List[List[1], List[]]"},
		{"set", Set(String("a"), Int(2)), "Set[a, 2]"},
		{"empty map", Map(), "{}"},
		{"map", numbers, "{a=(1, 2), b=2}"},
		{"map object key", keyed, "{Example:{name=sample}=v}"},
		{"sobject", record, "Account:{Id=001000000000001AAA, Name=Acme}"},
		{"project class", project, "Widget:[count=3, label=w]"},
		{"empty project class", emptyProject, "Empty:[]"},
		{"object fields", plain, "Example:{name=sample}"},
		{"object value omits fields", valueObject, "short"},
		{"page reference omits fields", page, "System.PageReference[/short]"},
		{"page reference without url", pageNoURL, "System.PageReference[null]"},
		{"sobject type", sobjectType, "Account"},
		{"sobject field", sobjectField, "Name"},
		{"message omits fields", message, "went wrong"},
		{"query locator", locator, "Database.QueryLocator[Query=SELECT Id FROM Account]"},
		{"dml options", options, "DMLOptions:[AllowFieldTruncation=null, AssignmentRuleHeader=AssignmentRuleHeader:[AssignmentRuleId=null, UseDefaultRule=true], DuplicateRuleHeader=null, EmailHeader=null, LocaleOptions=null, LocalizeErrors=null, OptAllOrNone=true]"},
		{"lead convert", convert, "Database.LeadConvert[getAccountId=null;getAccountRecord=null;getBypassAccountDedupeCheck=null;getBypassContactDedupeCheck=null;getContactId=null;getContactRecord=null;getConvertedStatus=Closed;getLeadId=null;getOpportunityId=null;getOpportunityName=null;getOpportunityRecord=null;getOwnerId=null;getRelatedPersonAccountId=null;getRelatedPersonAccountRecord=null;isDoNotCreateOpportunity=false;isOverwriteLeadSource=false;isSendNotificationEmail=false;]"},
		{"invocable action", action, "Action:[apiVersion=null, invocations=(1), invokeFromLightningComponent=null, name=act, namespace=null, type=null, version=null]"},
		{"location", location, "System.Location[getLatitude=1.0;getLongitude=2.0;]"},
		{"access level", access, "AccessLevel:[SYSTEM_MODE=true, USER_MODE=<>, currentAccessPermissions=<>, permSetId=null]"},
		{"stub proxy", stub, "Widget__sfdc_ApexStub:7"},
		{"http request", request, "System.HttpRequest[Endpoint=https://example.test, Method=GET]"},
		{"messaging template", template, "Messaging.RenderEmailTemplateBodyResult[getErrors=List[];getMergedBody=body;getSuccess=true;]"},
		{"cyclic object", selfRef, "Node:{name=n, next=Node:{...}}"},
		{"nested omitted fields", List(valueObject, page, List(message)), "List[short, System.PageReference[/short], List[went wrong]]"},
		{"empty object", Object("Thing"), "Thing:{}"},
		{"over bound string", String(big), big},
		{"over bound list", List(String(big), Int(1)), "List[" + big + ", 1]"},
	}
}

// TestBoundedStringMatchesString checks that the bounded renderer is the
// String renderer: exact text when it fits, otherwise an exact prefix.
func TestBoundedStringMatchesString(t *testing.T) {
	for _, c := range valueTextCases() {
		t.Run(c.name, func(t *testing.T) {
			want := c.value.String()
			if want != c.want {
				t.Fatalf("String = %q, want %q", want, c.want)
			}
			for _, limit := range []int{0, 1, 2, 7, 64, 255, 256, 257, 1000, len(want) - 1, len(want), len(want) + 1} {
				if limit < 0 {
					continue
				}
				got, truncated := c.value.BoundedString(limit)
				if len(want) <= limit {
					if got != want || truncated {
						t.Fatalf("limit %d: got %q truncated=%v, want exact %q", limit, got, truncated, want)
					}
				} else if got != want[:limit] || !truncated {
					t.Fatalf("limit %d: got %q truncated=%v, want prefix %q", limit, got, truncated, want[:limit])
				}
			}
		})
	}
}

func TestBoundedStringStopsCyclicList(t *testing.T) {
	list := List(Null)
	list.Coll.GetList()[0] = list
	const want = "List[(already output)]"
	if got := list.String(); got != want {
		t.Fatalf("String = %q, want %q", got, want)
	}
	for _, limit := range []int{0, 5, len(want) - 1, len(want), 64} {
		got, truncated := list.BoundedString(limit)
		if got != want[:min(limit, len(want))] || truncated != (limit < len(want)) {
			t.Fatalf("limit %d: got %q truncated=%v", limit, got, truncated)
		}
	}
}

func TestBoundedStringBoundsWork(t *testing.T) {
	text := String(strings.Repeat("x", 128<<10))
	shared := make([]Value, 63)
	for i := range shared {
		shared[i] = text
	}
	ints := make([]Value, 200000)
	for i := range ints {
		ints[i] = Int(int64(i))
	}
	keyed := Map()
	keyed.Coll.GetMap()["k"] = Int(1)
	keyed.Coll.GetMapKeys()["k"] = List(ints...)
	hugeMap := Map()
	hugeObject := Object("Huge")
	for i := 0; i < 200000; i++ {
		name := fmt.Sprintf("k%06d", i)
		hugeMap.Coll.GetMap()[name] = Int(int64(i))
		hugeObject.Fields[name] = Int(int64(i))
	}
	deep := Int(1)
	for i := 0; i < 10000; i++ {
		deep = List(deep)
	}
	// The first text of an object asks whether its type is a standard object,
	// and the names of those are read once per process, for about 14 MB. Without
	// this the test fails when no other test has asked before.
	small := Object("Huge")
	small.Fields["k"] = Int(1)
	small.BoundedString(256)
	for name, value := range map[string]Value{
		"shared large strings": List(shared...),
		"many integers":        List(ints...),
		"large map key":        keyed,
		"huge map":             hugeMap,
		"huge object":          hugeObject,
		"huge map in list":     List(hugeMap),
		"deep nesting":         deep,
	} {
		t.Run(name, func(t *testing.T) {
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			start := time.Now()
			got, truncated := value.BoundedString(256)
			elapsed := time.Since(start)
			runtime.ReadMemStats(&after)
			if !truncated || len(got) != 256 {
				t.Fatalf("got %d bytes truncated=%v", len(got), truncated)
			}
			if n := after.TotalAlloc - before.TotalAlloc; n > 1<<20 {
				t.Fatalf("allocated %d bytes", n)
			}
			if elapsed > time.Second {
				t.Fatalf("took %s", elapsed)
			}
		})
	}
}

func TestBoundedStringDecimalAndAccessLevelWork(t *testing.T) {
	decimal := Value{Kind: ValueDecimal, Text: "0." + strings.Repeat("0", 7) + strings.Repeat("1", 1<<20)}
	want := decimal.String()
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	got, truncated := decimal.BoundedString(256)
	runtime.ReadMemStats(&after)
	if !truncated || got != want[:256] {
		t.Fatalf("decimal prefix mismatch")
	}
	if n := after.TotalAlloc - before.TotalAlloc; n > 1<<16 {
		t.Fatalf("decimal allocated %d bytes", n)
	}
	deep := Object("AccessLevel")
	for i := 0; i < 10000; i++ {
		next := Object("AccessLevel")
		next.Fields["SYSTEM_MODE"] = deep
		deep = next
	}
	got, truncated = deep.BoundedString(256)
	if !truncated || len(got) != 256 {
		t.Fatalf("access level: %d bytes, truncated=%v", len(got), truncated)
	}
}

// queriedRecordForText builds an Account whose query order is names; fields
// holds the stored field names.
func queriedRecordForText(fields, names []string) Value {
	record := Object("Account")
	for i, name := range fields {
		record.Fields[name] = Int(int64(i))
	}
	selection := Map()
	for _, name := range names {
		key := mapKey(String(name))
		selection.Coll.GetMap()[key] = Bool(true)
		selection.Coll.GetMapKeys()[key] = String(name)
		selection.SetMapOrder(append(selection.Coll.GetMapOrder(), key))
	}
	record.Fields[sobjectQueriedFieldsField] = selection
	return record
}

func TestBoundedStringQueriedRecordOrder(t *testing.T) {
	var fields, reversed, sparse []string
	for i := 0; i < 400; i++ {
		fields = append(fields, fmt.Sprintf("Field%03d__c", i))
		reversed = append(reversed, fmt.Sprintf("field%03d__c", 399-i))
		// Most leading query names have no stored field.
		sparse = append(sparse, fmt.Sprintf("absent%03d__c", i))
		if i%50 == 49 {
			sparse = append(sparse, fmt.Sprintf("field%03d__c", i))
		}
	}
	// The first name is selected again later, and one name has two stored
	// spellings.
	repeated := append(append([]string{}, reversed...), reversed[0])
	variants := append(append([]string{}, fields...), "FIELD398__c", "field007__c")
	for name, record := range map[string]Value{
		"reversed":      queriedRecordForText(fields, reversed),
		"partly listed": queriedRecordForText(fields, reversed[:150]),
		"sparse":        queriedRecordForText(fields, sparse),
		"repeated":      queriedRecordForText(fields, repeated),
		"variants":      queriedRecordForText(variants, reversed),
	} {
		t.Run(name, func(t *testing.T) {
			want := record.String()
			for _, limit := range []int{0, 1, 8, 9, 23, 64, 256, 257, 1000, 4000, len(want) - 1, len(want), len(want) + 1} {
				got, truncated := record.BoundedString(limit)
				if len(want) <= limit {
					if got != want || truncated {
						t.Fatalf("limit %d: got %q truncated=%v, want the exact text", limit, got, truncated)
					}
				} else if got != want[:limit] || !truncated {
					t.Fatalf("limit %d: got %q truncated=%v, want prefix %q", limit, got, truncated, want[:limit])
				}
			}
		})
	}
}

func TestBoundedStringQueriedRecordBoundsWork(t *testing.T) {
	const width = 200000
	fields := make([]string, width)
	names := make([]string, width)
	for i := range fields {
		fields[i] = fmt.Sprintf("f%06d__c", i)
		names[width-1-i] = fields[i]
	}
	record := queriedRecordForText(fields, names)
	want := "Account:{f199999__c=199999, f199998__c=199998, "
	for _, limit := range []int{0, len("Account:{"), 256} {
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		got, truncated := record.BoundedString(limit)
		runtime.ReadMemStats(&after)
		if !truncated || len(got) != limit || (limit == 256 && !strings.HasPrefix(got, want)) {
			t.Fatalf("limit %d: got %q truncated=%v", limit, got, truncated)
		}
		if n := after.TotalAlloc - before.TotalAlloc; n > 1<<16 {
			t.Fatalf("limit %d: allocated %d bytes", limit, n)
		}
	}
}

// NATIVE eleven internal/apextest/testdata/conformance/g2p_email_error_key_order/org.tsv:25 anonymous 50.0
func TestSetDisplayLimitPreservesMapKeyIdentity(t *testing.T) {
	executeAliasEscapeProgram(t, New(nil), `
Set<String> first = new Set<String>{'k','j','i','h','g','f','e','d','c','b','a'};
Set<String> second = first.clone();
second.remove('k');
second.add('z');
System.assertEquals('{a, b, c, d, e, f, g, h, i, j, ...}', '' + first);
System.assertEquals('' + first, '' + second);

Map<String,Set<String>> a = new Map<String,Set<String>>{'keys' => first};
Map<String,Set<String>> b = new Map<String,Set<String>>{'keys' => second};
Map<Object,Integer> values = new Map<Object,Integer>();
values.put(a, 1);
values.put(b, 2);
System.assertEquals(2, values.size(), 'distinct map keys');
System.assertEquals(1, values.get(a));
System.assertEquals(2, values.get(b));
`)
}
