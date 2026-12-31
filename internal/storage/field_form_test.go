package storage

import (
	"fmt"
	"reflect"
	"testing"
)

func TestFieldForm(t *testing.T) {
	text, integer, decimal := StringValue, IntegerValue, DecimalValue
	metadata := Field{Type: FieldReference, ReferenceTo: []string{"EntityDefinition"}}
	kind := func(kind FieldType) Field { return Field{Type: kind} }
	for _, tc := range []struct {
		field       Field
		value, want Value
	}{
		{kind(FieldDecimal), integer(7), decimal("7")},
		{kind(FieldDecimal), integer(-7), decimal("-7")},
		{kind(FieldDecimal), text("7"), decimal("7")},
		{kind(FieldDecimal), text(" 7.50 "), decimal("7.50")},
		{kind(FieldDecimal), text("007"), decimal("7")},
		{kind(FieldDecimal), text("1e3"), decimal("1E+3")},
		{kind(FieldDecimal), text("+7.0"), decimal("7.0")},
		{kind(FieldDecimal), text("-0.50"), decimal("-0.50")},
		{kind(FieldDecimal), text(".5"), decimal("0.5")},
		{kind(FieldDecimal), text("-0"), decimal("0")},
		{kind(FieldDecimal), text("0.00"), decimal("0.00")},
		{kind(FieldDecimal), text("12.5e-2"), decimal("0.125")},
		{kind(FieldDecimal), text("1.5E4"), decimal("1.5E+4")},
		{kind(FieldDecimal), text("1e-7"), decimal("1E-7")},
		{kind(FieldDecimal), text("9007199254740993"), decimal("9007199254740993")},
		{kind(FieldInteger), text("7"), integer(7)},
		{kind(FieldInteger), decimal("7.0"), integer(7)},
		{kind(FieldInteger), text("-1.20e1"), integer(-12)},
		{kind(FieldInteger), text("0.0"), integer(0)},
		{kind(FieldBoolean), text("true"), BooleanValue(true)},
		{kind(FieldBoolean), text("False"), BooleanValue(false)},
		{kind(FieldBoolean), text("1"), BooleanValue(true)},
		{kind(FieldBoolean), integer(1), BooleanValue(true)},
		{kind(FieldBoolean), integer(0), BooleanValue(false)},
		{kind(FieldDate), text("2026-12-28"), DateValue("2026-12-28")},
		{kind(FieldDateTime), text("2026-12-28T10:11:12Z"), DateTimeValue("2026-12-28T10:11:12Z")},
		{kind(FieldDateTime), text("2026-12-28T10:11:12.345+0000"), DateTimeValue("2026-12-28T10:11:12Z")},
		{kind(FieldDateTime), text("2026-12-28T12:11:12+02:00"), DateTimeValue("2026-12-28T10:11:12Z")},
		{kind(FieldDateTime), text("2026-12-28T10:11:12"), DateTimeValue("2026-12-28T10:11:12Z")},
		{kind(FieldDateTime), DateTimeValue("2026-12-28T10:11:12.345Z"), DateTimeValue("2026-12-28T10:11:12Z")},
		// Text that no zone or form explains keeps its spelling.
		{kind(FieldDateTime), text("2026-12-28"), DateTimeValue("2026-12-28")},
		{kind(FieldDateTime), text("2026-12-28T10:11"), DateTimeValue("2026-12-28T10:11")},
		{kind(FieldDateTime), text("12/28/2026, 9:30 AM"), DateTimeValue("12/28/2026, 9:30 AM")},
		{kind(FieldDateTime), text("9999-12-31T00:00:00Z"), DateTimeValue("9999-12-31T00:00:00Z")},
		{kind(FieldTime), text("09:30"), text("09:30:00.000Z")},
		{kind(FieldTime), text("9:30 PM"), text("21:30:00.000Z")},
		{kind(FieldReference), text("001000000000001"), IDValue("001000000000001")},
		{kind(FieldReference), text("001000000000001AAA"), IDValue("001000000000001AAA")},
		{kind(FieldID), text("001000000000001"), IDValue("001000000000001")},
		{kind(FieldString), integer(7), text("7")},
		{kind(FieldString), decimal("7.50"), text("7.50")},
		{kind(FieldString), BooleanValue(true), text("true")},
		{kind(FieldPicklist), integer(7), text("7")},
		{kind(FieldMultiPicklist), integer(7), text("7")},
	} {
		got, changed := FieldForm(tc.field, tc.value)
		if !changed || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s %+v = %+v, %t, want %+v", tc.field.Type, tc.value, got, changed, tc.want)
		}
		if again, changed := FieldForm(tc.field, got); changed || !reflect.DeepEqual(again, got) {
			t.Errorf("%s %+v changes twice, to %+v", tc.field.Type, tc.value, again)
		}
	}
	// These stay as they are.
	for _, tc := range []struct {
		field Field
		value Value
	}{
		{kind(FieldDecimal), decimal("7.50")}, {kind(FieldDecimal), text("")}, {kind(FieldDecimal), text("abc")}, {kind(FieldDecimal), text("1,000")},
		{kind(FieldDecimal), text("7/2")}, {kind(FieldDecimal), text("0x10")}, {kind(FieldDecimal), text("1e99999")}, {kind(FieldDecimal), BooleanValue(true)}, {kind(FieldDecimal), decimal("")}, {kind(FieldDecimal), NullValue()},
		{kind(FieldInteger), integer(7)}, {kind(FieldInteger), text("7.5")}, {kind(FieldInteger), text("99999999999999999999")}, {kind(FieldInteger), text("1e30")}, {kind(FieldInteger), text("")},
		{kind(FieldBoolean), BooleanValue(true)}, {kind(FieldBoolean), text("")}, {kind(FieldBoolean), text("yes")}, {kind(FieldBoolean), integer(2)},
		{kind(FieldDate), DateValue("2026-12-28")}, {kind(FieldDate), text("")}, {kind(FieldDate), text("2026-02-30")}, {kind(FieldDate), text("2026-12-28T10:11:12Z")}, {kind(FieldDate), DateTimeValue("2026-12-28T10:11:12Z")},
		{kind(FieldDate), text("1600-01-01")}, {kind(FieldDateTime), text("")}, {kind(FieldDateTime), DateTimeValue("2026-12-28T10:11:12Z")},
		{kind(FieldTime), text("10:11:12.000Z")}, {kind(FieldTime), text("10:11:12")}, {kind(FieldTime), text("soon")}, {kind(FieldTime), text("25:30")}, {kind(FieldBlob), text("AAEC")}, {kind(FieldAny), integer(7)}, {kind(FieldCalculated), integer(7)}, {kind(FieldSummary), integer(7)},
		{kind(FieldAddress), text("7")}, {kind(FieldLocation), text("7")},
		{kind(FieldReference), text("")}, {kind(FieldReference), text("Account")}, {metadata, text("001000000000001")}, {kind(FieldReference), IDValue("001000000000001")},
		{kind(FieldString), text("7")}, {kind(FieldString), IDValue("001000000000001")}, {kind(FieldString), NullValue()},
		{Field{}, integer(7)},
	} {
		if got, changed := FieldForm(tc.field, tc.value); changed || !reflect.DeepEqual(got, tc.value) {
			t.Errorf("%s %+v changed to %+v", tc.field.Type, tc.value, got)
		}
	}
}

func TestSameNumber(t *testing.T) {
	number := DecimalValue
	for _, tc := range []struct {
		left, right Value
		same        bool
	}{
		{number("7"), number("7.00"), true}, {IntegerValue(7), number("7.0"), true}, {number("007"), IntegerValue(7), true}, {number("1e3"), number("1000"), true},
		{number("0.50"), number("5E-1"), true}, {number("-0"), number("0.0"), true}, {IntegerValue(0), number("0"), true}, {IntegerValue(-7), number("-7.0"), true},
		{number("100"), number("10"), false}, {number("7"), number("-7"), false}, {number("9007199254740993"), number("9007199254740992"), false},
		{number("7"), StringValue("7"), false}, {number(""), number("0"), false}, {number("abc"), number("abc"), true}, {number("abc"), number("x"), false}, {StringValue("7"), StringValue("7"), false},
	} {
		if SameNumber(tc.left, tc.right) != tc.same || SameNumber(tc.right, tc.left) != tc.same {
			t.Errorf("%+v and %+v: same number is not %t", tc.left, tc.right, tc.same)
		}
	}
}

func TestRecordForm(t *testing.T) {
	definition := ObjectDefinition{Fields: map[string]Field{"Num__c": {Type: FieldDecimal}, "Name": {Type: FieldString}}}
	same := Record{Fields: map[string]Value{"Num__c": DecimalValue("7"), "Name": StringValue("A"), "Other": IntegerValue(1)}}
	if got, changed := RecordForm(definition, same); changed != nil || !sameMapInstance(got.Fields, same.Fields) {
		t.Errorf("a typed record was copied: %v", changed)
	}
	if allocs := testing.AllocsPerRun(100, func() { RecordForm(definition, same) }); allocs != 0 {
		t.Errorf("a typed record allocates %.0f times", allocs)
	}
	old := Record{Fields: map[string]Value{"Num__c": IntegerValue(7), "Name": StringValue("A")}}
	got, changed := RecordForm(definition, old)
	if fmt.Sprint(changed) != "[Num__c]" || got.Fields["Num__c"].Decimal != "7" || old.Fields["Num__c"].Kind != ValueInteger {
		t.Errorf("record = %+v, changed %v, original %+v", got.Fields, changed, old.Fields)
	}
}

// The rows that Glade itself puts into a new org have the kinds of their
// fields, so loading a saved org changes none of them.
func TestSeededRecordsHaveFieldForm(t *testing.T) {
	org := NewOrgState()
	EnsureDeterministicPlatformData(&org)
	for name, object := range org.Objects {
		for id, record := range object.Records {
			typed, changed := RecordForm(object.Definition, record)
			for _, field := range changed {
				t.Errorf("%s/%s %s is %+v, as a %s field %+v", name, id, field, record.Fields[field], object.Definition.Fields[field].Type, typed.Fields[field])
			}
		}
	}
}

func TestPlainNumber(t *testing.T) {
	for text, want := range map[string]string{
		"10.0": "10", "10": "10", "3.50": "3.5", "1e1": "10", "1.5E3": "1500", "12.5e-2": "0.125", "0.0": "0", "-0.0": "0", "0": "0", "-7.00": "-7", "0.50": "0.5",
		"100": "100", "9007199254740993": "9007199254740993", "1234567890123456.70": "1234567890123456.7", "1e-7": "0.0000001",
	} {
		if got := PlainNumber(text); got.Kind != ValueDecimal || got.Decimal != want {
			t.Errorf("%s = %+v, want %s", text, got, want)
		}
	}
}
