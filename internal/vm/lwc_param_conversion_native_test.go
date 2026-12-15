package vm

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The two original scratch orgs and the API 50–68 recapture exercised 35
// argument shapes per parameter type. LWC imperative, cacheable imperative
// and Aura callers saved their outcomes in lwc_param_conversion/org.tsv.
// API 50 rows 12838, 12995 and 14064 cover the boxed Date clock, an omitted
// Aura argument and the empty-string SObject input respectively.

const lwcParamConversionFixture = "lwc_param_conversion"

type lwcParamCell struct{ typeName, argName string }

func lwcParamConversionCells(t *testing.T) map[string]map[lwcParamCell]string {
	t.Helper()
	file, err := os.Open(filepath.Join("..", "apextest", "testdata", "conformance", lwcParamConversionFixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1<<20), 1<<20)
	byAPI := map[string]map[lwcParamCell]string{}
	var header []string
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), "\t")
		if header == nil {
			header = fields
			continue
		}
		if len(fields) != len(header) {
			t.Fatalf("row has %d fields, want %d: %q", len(fields), len(header), scanner.Text())
		}
		row := map[string]string{}
		for i, name := range header {
			row[name] = fields[i]
		}
		// A transport failure of the whole Aura batch is not a conversion answer.
		if strings.Contains(row["outcome"], "aura:systemError") {
			continue
		}
		api := row["apex_api"]
		// These seven c2 SObject calls disagreed with c1. Another component
		// version on the same action agreed across both arms in every case.
		if row["type"] == "SObject" && row["arm"] == "c2" {
			switch api + "/" + row["component_api"] + "/" + row["route"] + "/" + row["case"] {
			case "54.0/67.0/imperative/str_empty", "67.0/59.0/imperative-cacheable/str_empty",
				"54.0/67.0/imperative/str_x", "62.0/67.0/imperative/str_x",
				"54.0/67.0/imperative/str_TRUE", "67.0/59.0/imperative-cacheable/str_TRUE",
				"67.0/62.0/imperative/str_datetime_offset":
				if row["outcome"] != "error:Value provided is invalid for action parameter 'value' of type 'SObject'" {
					t.Fatalf("unexpected disputed arm: %v", row)
				}
				continue
			}
		}
		key := lwcParamCell{row["type"], row["case"]}
		if byAPI[api] == nil {
			byAPI[api] = map[lwcParamCell]string{}
		}
		if prev, ok := byAPI[api][key]; ok && prev != row["outcome"] {
			t.Fatalf("conflicting outcomes for %v at %s: %s and %s", key, api, prev, row["outcome"])
		}
		byAPI[api][key] = row["outcome"]
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	return byAPI
}

func lwcParamConversionArgs(t *testing.T, name string) (map[string]any, bool) {
	t.Helper()
	values := map[string]any{
		"null": nil, "str_x": "x", "num_42": float64(42), "num_0": float64(0), "num_1": float64(1),
		"num_frac": 4.5, "num_big": float64(3000000000), "num_neg": float64(-7),
		"bool_true": true, "bool_false": false,
		"str_true": "true", "str_false": "false", "str_TRUE": "TRUE", "str_empty": "",
		"str_42": "42", "str_frac": "4.5", "str_date": "2024-01-02",
		"str_datetime_z": "2024-01-02T03:04:05.000Z", "str_datetime_noz": "2024-01-02T03:04:05.000",
		"str_datetime_offset": "2024-01-02T03:04:05.000+0100", "num_epoch": float64(1700000000000),
		"str_id18": "001000000000000AAA", "str_id15": "001000000000000",
		"obj_empty": map[string]any{}, "obj_name": map[string]any{"Name": "n"},
		"obj_sobj":       map[string]any{"sobjectType": "Account", "Name": "n"},
		"obj_sobj_wrong": map[string]any{"sobjectType": "Contact", "LastName": "n"},
		"arr_empty":      []any{}, "arr_str": []any{"a", "b"}, "arr_num": []any{float64(1), float64(2)},
		"arr_bool": []any{true}, "arr_mixed": []any{"a", float64(1)}, "arr_null": []any{"a", nil},
		"str_json_arr": `["a"]`,
	}
	if name == "missing" {
		return map[string]any{}, true
	}
	value, ok := values[name]
	if !ok {
		return nil, false
	}
	return map[string]any{"value": value}, true
}

// The method bodies mirror the capture classes: each returns the parameter
// type and the value the platform handed to the method.
func lwcParamConversionBody(typeName string) string {
	switch typeName {
	case "List<String>":
		return `return 'List<String>:' + (value == null ? 'NULL' : 'n=' + value.size() + ':' + String.join(value, '|'));`
	case "Object":
		return `String kind = 'Other';
if (value == null) { kind = 'null'; }
else if (value instanceof String) { kind = 'String'; }
else if (value instanceof Integer) { kind = 'Integer'; }
else if (value instanceof Long) { kind = 'Long'; }
else if (value instanceof Double) { kind = 'Double'; }
else if (value instanceof Decimal) { kind = 'Decimal'; }
else if (value instanceof Boolean) { kind = 'Boolean'; }
else if (value instanceof List<Object>) { kind = 'List'; }
return 'Object:' + (value == null ? 'NULL' : String.valueOf(value)) + '#' + kind + '#' + (value == null ? 'NULL' : JSON.serialize(value));`
	}
	// The capture classes format through an Object parameter, which prints a
	// Date with a time component.
	return `Object boxed = value;
return '` + typeName + `:' + (boxed == null ? 'NULL' : String.valueOf(boxed));`
}

func invokeConversion(t *testing.T, route, typeName, apiVersion string, args map[string]any) UIInvocationResult {
	t.Helper()
	captureType := strings.TrimPrefix(strings.TrimPrefix(typeName, "System."), "Schema.")
	program, err := CompileAnonymousWithOptions(lwcParamConversionBody(captureType), CompileOptions{APIVersion: apiVersion})
	if err != nil {
		t.Fatalf("%s: %v", typeName, err)
	}
	machine := New(nil)
	modifier := "AuraEnabled"
	if route == "imperative-cacheable" {
		modifier = "AuraEnabled(cacheable=true)"
	}
	if err := machine.RegisterMethod(Method{Name: "Convert.run", ClassName: "Convert", ReturnType: "String", IsStatic: true, APIVersion: apiVersion, Modifiers: []string{modifier}, Params: []Param{{Name: "value", Type: typeName}}, Program: program}); err != nil {
		t.Fatal(err)
	}
	invoke := machine.InvokeLWCMethod
	if route == "aura" {
		invoke = machine.InvokeAuraAction
	}
	got, err := invoke("Convert", "run", args)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestLWCParameterConversionNative(t *testing.T) {
	testParameterConversionNative(t, "lwc")
}

func TestLWCQualifiedParameterConversionNative(t *testing.T) {
	byAPI := lwcParamConversionCells(t)
	cases := []struct {
		declaration string
		cell        lwcParamCell
	}{
		{"System.Date", lwcParamCell{"Date", "str_date"}},
		{"Schema.Account", lwcParamCell{"Account", "obj_sobj"}},
		{"Schema.Account", lwcParamCell{"Account", "obj_sobj_wrong"}},
	}
	for _, api := range []string{"59.0", "67.0"} {
		for _, route := range []string{"imperative", "imperative-cacheable", "aura"} {
			for _, tc := range cases {
				t.Run(api+"/"+route+"/"+tc.declaration+"/"+tc.cell.argName, func(t *testing.T) {
					want, captured := byAPI[api][tc.cell]
					args, found := lwcParamConversionArgs(t, tc.cell.argName)
					if !captured || !found {
						t.Fatal("missing native row or argument")
					}
					got := invokeConversion(t, route, tc.declaration, api, args)
					if strings.HasPrefix(want, "error:Mismatched entity type.") {
						if got.Success || got.Error == nil || got.Error.Type != "InvalidActionParameter" ||
							!strings.HasPrefix(got.Error.Message, "Mismatched entity type.") {
							t.Fatalf("got %#v, want an entity-mismatch error", got)
						}
						return
					}
					if !got.Success || got.ReturnValue != strings.TrimPrefix(want, "ok:") {
						t.Fatalf("got success=%t value=%#v error=%v, want %s", got.Success, got.ReturnValue, got.Error, want)
					}
				})
			}
		}
	}
}

// Native Aura components exercised the same parameter cases as LWC.
func TestAuraParameterConversionNative(t *testing.T) {
	testParameterConversionNative(t, "aura")
}

func testParameterConversionNative(t *testing.T, route string) {
	byAPI := lwcParamConversionCells(t)
	for version := 50; version <= 68; version++ {
		apiVersion := fmt.Sprintf("%d.0", version)
		cells := byAPI[apiVersion]
		if len(cells) != 13*35 {
			t.Fatalf("API %s: expected 455 native cells, got %d", apiVersion, len(cells))
		}
		for cell, want := range cells {
			args, ok := lwcParamConversionArgs(t, cell.argName)
			if !ok {
				t.Fatalf("no argument for case %q", cell.argName)
			}
			// Only non-cacheable LWC actions were captured at 54 and 62.
			// Uncaptured Aura record strings retain the generic binding error.
			if route == "aura" && (version == 54 || version == 62) &&
				(strings.HasPrefix(want, "error:Invalid literal") || strings.HasPrefix(want, "error:Could not parse") || cell == (lwcParamCell{"SObject", "str_empty"})) {
				want = fmt.Sprintf("error:Value provided is invalid for action parameter 'value' of type '%s'", cell.typeName)
			}
			t.Run(fmt.Sprintf("%s/%s/%s", apiVersion, cell.typeName, cell.argName), func(t *testing.T) {
				got := invokeConversion(t, route, cell.typeName, apiVersion, args)
				if message, rejected := strings.CutPrefix(want, "error:"); rejected {
					if got.Success || got.Error == nil {
						t.Fatalf("native rejected %v; got %#v", args["value"], got.ReturnValue)
					}
					// The entity-mismatch diagnostic contains a hosted identifier.
					if !strings.HasPrefix(message, "Mismatched entity type.") {
						if got.Error.Type != "InvalidActionParameter" || got.Error.Message != message {
							t.Fatalf("error = %s: %s, want InvalidActionParameter: %s", got.Error.Type, got.Error.Message, message)
						}
					}
					return
				}
				if !got.Success {
					t.Fatalf("native accepted %v as %s; got error %v", args["value"], want, got.Error)
				}
				if got.ReturnValue != strings.TrimPrefix(want, "ok:") {
					t.Fatalf("result = %#v, want %s", got.ReturnValue, strings.TrimPrefix(want, "ok:"))
				}
			})
		}
	}
}

// Compare identical calls across capture arms. Two original LWC calls
// returned null in one org and an invalid-parameter error in the other.
func TestLightningEmptySObjectNativeRows(t *testing.T) {
	type call struct{ route, apexAPI, componentAPI string }
	byCall := map[call]map[string]string{}
	for _, row := range determinismRows(t, lwcParamConversionFixture) {
		if row["type"] != "SObject" || row["case"] != "str_empty" {
			continue
		}
		key := call{row["route"], row["apex_api"], row["component_api"]}
		if byCall[key] == nil {
			byCall[key] = map[string]string{}
		}
		if byCall[key][row["arm"]] != "" {
			t.Fatalf("duplicate arm %s for %v", row["arm"], key)
		}
		byCall[key][row["arm"]] = row["outcome"]
	}
	if len(byCall) != 142 {
		t.Fatalf("got %d SObject/str_empty calls, want 142", len(byCall))
	}
	for key, arms := range byCall {
		t.Run(key.route+"/"+key.apexAPI+"/"+key.componentAPI, func(t *testing.T) {
			const accept = "ok:SObject:NULL"
			wantC2 := accept
			if key == (call{"imperative", "54.0", "67.0"}) || key == (call{"imperative-cacheable", "67.0", "59.0"}) {
				wantC2 = "error:Value provided is invalid for action parameter 'value' of type 'SObject'"
			}
			if len(arms) != 2 || arms["c1"] != accept || arms["c2"] != wantC2 {
				t.Fatalf("unexpected native arms %v", arms)
			}
			got := invokeConversion(t, key.route, "SObject", key.apexAPI, map[string]any{"value": ""})
			if !got.Success || got.Error != nil || got.ReturnValue != "SObject:NULL" {
				t.Fatalf("got success=%t value=%#v error=%#v, native arms %v", got.Success, got.ReturnValue, got.Error, arms)
			}
		})
	}
}

// lwc_param_conversion/org.tsv row 12776 uses the Account record parser.
func TestLightningMalformedAccountDiagnostic(t *testing.T) {
	for _, route := range []string{"aura", "lwc"} {
		for _, typ := range []string{"Account", "Schema.Account"} {
			got := invokeConversion(t, route, typ, "50.0", map[string]any{"value": "x"})
			if got.Success || got.Error == nil || got.Error.Type != "InvalidActionParameter" || got.Error.Message != "Invalid literal value [1, 1]: 'x'" {
				t.Errorf("%s %s: got success=%t error=%#v", route, typ, got.Success, got.Error)
			}
		}
	}
}

// Accepted own-type controls convert the same on both routes.
func TestAuraActionOwnTypeControlsMatchNativeRows(t *testing.T) {
	controls := []struct{ typeName, argName string }{
		{"String", "str_x"}, {"Integer", "num_42"}, {"Long", "num_42"}, {"Decimal", "num_frac"}, {"Double", "num_frac"},
		{"Boolean", "bool_true"}, {"Date", "str_date"}, {"Datetime", "str_datetime_z"}, {"Id", "str_id18"},
		{"List<String>", "arr_str"}, {"Object", "str_x"}, {"Account", "obj_name"},
	}
	cells := lwcParamConversionCells(t)["67.0"]
	for _, control := range controls {
		want := cells[lwcParamCell{control.typeName, control.argName}]
		if !strings.HasPrefix(want, "ok:") {
			t.Fatalf("%s/%s is not an accepted native control: %q", control.typeName, control.argName, want)
		}
		args, _ := lwcParamConversionArgs(t, control.argName)
		for _, route := range []string{"aura", "lwc"} {
			t.Run(route+"/"+control.typeName, func(t *testing.T) {
				got := invokeConversion(t, route, control.typeName, "67.0", args)
				if !got.Success || got.ReturnValue != strings.TrimPrefix(want, "ok:") {
					t.Fatalf("result = %#v error = %v, want %s", got.ReturnValue, got.Error, strings.TrimPrefix(want, "ok:"))
				}
			})
		}
	}
}

// The rows cover an SObject parameter whose object names its type with
// sobjectType. A record that names it through attributes keeps converting as
// it did before.
func TestLWCSObjectParameterWithAttributesKeepsJSONMapping(t *testing.T) {
	got := invokeConversion(t, "lwc", "SObject", "67.0", map[string]any{"value": map[string]any{"attributes": map[string]any{"type": "Account"}, "Name": "n"}})
	if !got.Success || got.ReturnValue != "SObject:Account:{Name=n}" {
		t.Fatalf("result = %#v, error = %#v", got.ReturnValue, got.Error)
	}
}
