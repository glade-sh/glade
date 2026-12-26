package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func dataWeaveContactResultRows(n int) (Value, dataweave.TypedValue) {
	rows := List(make([]Value, n)...)
	source := dataweave.TypedValue{Kind: "list", Elements: make([]dataweave.TypedValue, n)}
	for i := range rows.Coll.GetList() {
		row := Object("Contact")
		row.Fields["Email"] = Null
		row.Fields["FirstName"] = String("River")
		row.Fields["LastName"] = String("Jones")
		rows.Coll.GetList()[i] = row
		source.Elements[i] = dataweave.TypedValue{Kind: "object", Type: "Contact", Fields: []dataweave.TypedField{
			{Name: "FirstName"}, {Name: "LastName"}, {Name: "Email"},
		}}
	}
	return rows, source
}

func TestDataWeaveContactResultOrderAllocations(t *testing.T) {
	rows, source := dataWeaveContactResultRows(200)
	var order Value
	allocs := testing.AllocsPerRun(10, func() {
		order = dataWeaveSObjectListFieldOrder(rows, source)
	})
	if order.Kind == ValueNull || allocs > 10 {
		t.Fatalf("retaining field order for 200 Contacts took %.0f allocations", allocs)
	}
}

func BenchmarkDataWeaveContactResultOrder(b *testing.B) {
	rows, source := dataWeaveContactResultRows(200)
	b.ReportAllocs()
	for b.Loop() {
		dataWeaveSObjectListFieldOrder(rows, source)
	}
}

func TestDataWeaveContactResultPreservesEachFieldOrder(t *testing.T) {
	rows, source := dataWeaveContactResultRows(4)
	source.Elements[2].Fields = []dataweave.TypedField{{Name: "LastName"}, {Name: "Email"}}
	result := Object("DataWeave.Result")
	result.Fields["value"] = rows
	result.Fields["__gladeTypedResult"] = Bool(true)
	result.Fields["__gladeDataWeaveFieldOrder"] = dataWeaveSObjectListFieldOrder(rows, source)
	got, _, _, _, err := callDataWeaveResultMember(result, "getValueAsString", nil)
	const standard = "Contact:{FirstName=River, LastName=Jones, Email=null}"
	const variant = "Contact:{LastName=Jones, Email=null}"
	want := "(" + standard + ", " + standard + ", " + variant + ", " + standard + ")"
	if err != nil || got.Text != want {
		t.Fatalf("getValueAsString() = %q, %v; want %q", got.Text, err, want)
	}
}
