package dbmanager_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/dbmanager"
	"github.com/glade-sh/glade/internal/storage"
)

func TestFieldInputToStorageValueTypeCoercions(t *testing.T) {
	tests := []struct {
		name  string
		field storage.FieldType
		input dbmanager.FieldInput
		want  storage.Value
	}{
		{"bool string", storage.FieldBoolean, dbmanager.FieldInput{Value: " true "}, storage.BooleanValue(true)},
		{"integer int", storage.FieldInteger, dbmanager.FieldInput{Value: 7}, storage.IntegerValue(7)},
		{"integer int64", storage.FieldInteger, dbmanager.FieldInput{Value: int64(8)}, storage.IntegerValue(8)},
		{"integer float", storage.FieldInteger, dbmanager.FieldInput{Value: float64(9)}, storage.IntegerValue(9)},
		{"integer json number", storage.FieldInteger, dbmanager.FieldInput{Value: json.Number("10")}, storage.IntegerValue(10)},
		{"integer string", storage.FieldInteger, dbmanager.FieldInput{Value: " 11 "}, storage.IntegerValue(11)},
		{"decimal int", storage.FieldDecimal, dbmanager.FieldInput{Value: 3}, storage.DecimalValue("3")},
		{"decimal int64", storage.FieldDecimal, dbmanager.FieldInput{Value: int64(4)}, storage.DecimalValue("4")},
		{"decimal float", storage.FieldDecimal, dbmanager.FieldInput{Value: 2.5}, storage.DecimalValue("2.5")},
		{"decimal json number", storage.FieldDecimal, dbmanager.FieldInput{Value: json.Number("1.250")}, storage.DecimalValue("1.250")},
		{"decimal string", storage.FieldDecimal, dbmanager.FieldInput{Value: " 12.50 "}, storage.DecimalValue("12.50")},
		{"id from id", storage.FieldID, dbmanager.FieldInput{ID: " 001000000000001AAA "}, storage.IDValue("001000000000001AAA")},
		{"id from value", storage.FieldID, dbmanager.FieldInput{Value: "001000000000002AAA"}, storage.IDValue("001000000000002AAA")},
		{"date", storage.FieldDate, dbmanager.FieldInput{Value: "2024-02-29"}, storage.DateValue("2024-02-29")},
		{"datetime", storage.FieldDateTime, dbmanager.FieldInput{Value: "2024-02-29T01:02:03.000Z"}, storage.DateTimeValue("2024-02-29T01:02:03.000Z")},
		{"blob", storage.FieldBlob, dbmanager.FieldInput{Value: "aGk="}, storage.BlobValue("aGk=")},
		{"multipicklist from text", storage.FieldMultiPicklist, dbmanager.FieldInput{Value: "A; B;;C"}, storage.StringValue("A;B;C")},
		{"multipicklist empty", storage.FieldMultiPicklist, dbmanager.FieldInput{}, storage.StringValue("")},
		{"string from bool", storage.FieldString, dbmanager.FieldInput{Value: true}, storage.StringValue("true")},
		{"string from false", storage.FieldString, dbmanager.FieldInput{Value: false}, storage.StringValue("false")},
		{"string from whole float", storage.FieldString, dbmanager.FieldInput{Value: float64(42)}, storage.StringValue("42")},
		{"string from fractional float", storage.FieldString, dbmanager.FieldInput{Value: 1.5}, storage.StringValue("1.5")},
		{"string from float32", storage.FieldString, dbmanager.FieldInput{Value: float32(0.25)}, storage.StringValue("0.25")},
		{"string from int", storage.FieldString, dbmanager.FieldInput{Value: 5}, storage.StringValue("5")},
		{"string from int64", storage.FieldString, dbmanager.FieldInput{Value: int64(6)}, storage.StringValue("6")},
		{"string from json number", storage.FieldString, dbmanager.FieldInput{Value: json.Number("7.0")}, storage.StringValue("7.0")},
		{"string from nil", storage.FieldString, dbmanager.FieldInput{}, storage.StringValue("")},
		{"string from other", storage.FieldString, dbmanager.FieldInput{Value: []int{1, 2}}, storage.StringValue("[1 2]")},
		{"null state", storage.FieldString, dbmanager.FieldInput{State: "NULL", Value: "x"}, storage.NullValue()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, _, err := dbmanager.FieldInputToStorageValue(storage.Field{APIName: "F", Type: tc.field}, tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestFieldInputToStorageValueRejections(t *testing.T) {
	tests := []struct {
		name  string
		field storage.FieldType
		input dbmanager.FieldInput
		want  string
	}{
		{"bool garbage", storage.FieldBoolean, dbmanager.FieldInput{Value: "maybe"}, "expected boolean"},
		{"bool number", storage.FieldBoolean, dbmanager.FieldInput{Value: 1}, "expected boolean"},
		{"integer fraction", storage.FieldInteger, dbmanager.FieldInput{Value: 1.5}, "expected integer"},
		{"integer bad json number", storage.FieldInteger, dbmanager.FieldInput{Value: json.Number("1.5")}, "expected integer"},
		{"integer text", storage.FieldInteger, dbmanager.FieldInput{Value: "x"}, "expected integer"},
		{"integer bool", storage.FieldInteger, dbmanager.FieldInput{Value: true}, "expected integer"},
		{"decimal empty text", storage.FieldDecimal, dbmanager.FieldInput{Value: "  "}, "expected number"},
		{"decimal text", storage.FieldDecimal, dbmanager.FieldInput{Value: "abc"}, "expected number"},
		{"decimal nan text", storage.FieldDecimal, dbmanager.FieldInput{Value: "NaN"}, "expected number"},
		{"decimal bad json number", storage.FieldDecimal, dbmanager.FieldInput{Value: json.Number("x")}, "expected number"},
		{"decimal bool", storage.FieldDecimal, dbmanager.FieldInput{Value: true}, "expected number"},
		{"id empty", storage.FieldID, dbmanager.FieldInput{}, "expected id"},
		{"lookup empty", storage.FieldReference, dbmanager.FieldInput{ID: "  "}, "expected lookup id"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := dbmanager.FieldInputToStorageValue(storage.Field{APIName: "F", Type: tc.field}, tc.input)
			if err == nil || err.Error() != tc.want {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestFieldInputFromStorageValue(t *testing.T) {
	text := storage.Field{APIName: "S", Type: storage.FieldString}
	multi := storage.Field{APIName: "M", Type: storage.FieldMultiPicklist}
	if got := dbmanager.FieldInputFromStorageValue(text, storage.NullValue()); !got.Null {
		t.Fatalf("null = %#v", got)
	}
	if got := dbmanager.FieldInputFromStorageValue(multi, storage.StringValue("")); got.Value != nil || got.Values == nil || len(got.Values) != 0 {
		t.Fatalf("empty multipicklist = %#v", got)
	}
	got := dbmanager.FieldInputFromStorageValue(multi, storage.StringValue("A;B"))
	if got.Value != "A;B" || !reflect.DeepEqual(got.Values, []string{"A", "B"}) {
		t.Fatalf("multipicklist = %#v", got)
	}
	multiList := storage.Value{Kind: storage.ValueList, List: []storage.Value{storage.StringValue("A"), storage.IntegerValue(2), storage.BooleanValue(true), storage.BooleanValue(false), storage.NullValue(), storage.DecimalValue("1.5"), storage.IDValue("001")}}
	if got := dbmanager.FieldInputFromStorageValue(multi, multiList); got.Value != "A;2;true;false;;1.5;001" {
		t.Fatalf("list multipicklist = %#v", got)
	}
	if got := dbmanager.FieldInputFromStorageValue(text, storage.IntegerValue(3)); got.Value != int64(3) {
		t.Fatalf("integer = %#v", got)
	}
}

func TestStorageValueJSONKinds(t *testing.T) {
	tests := []struct {
		value storage.Value
		want  any
	}{
		{storage.NullValue(), nil},
		{storage.IntegerValue(5), int64(5)},
		{storage.BooleanValue(true), true},
		{storage.IDValue("001"), "001"},
		{storage.StringValue("s"), "s"},
		{storage.DateValue("2024-01-02"), "2024-01-02"},
		{storage.Value{Kind: storage.ValueList, List: []storage.Value{storage.IntegerValue(1), storage.NullValue()}}, []any{int64(1), nil}},
	}
	for _, tc := range tests {
		if got := dbmanager.StorageValueJSON(tc.value); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("StorageValueJSON(%#v) = %#v, want %#v", tc.value, got, tc.want)
		}
	}
}
