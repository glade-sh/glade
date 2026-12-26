package vm

import (
	"testing"

	live "github.com/glade-sh/glade/internal/vm"
)

// A value without a list and one with an empty list are two things, on both ways.
func TestNoContentAndEmptyContentStayApart(t *testing.T) {
	for _, c := range []struct {
		name string
		list []live.Value
	}{{"no list", nil}, {"an empty list", []live.Value{}}, {"one element", []live.Value{{Kind: live.ValueString, Text: "a"}}}} {
		value := live.Value{Kind: live.ValueList, Type: "List<String>", Ref: 7, Coll: live.NewColl(live.Coll{List: c.list})}
		saved := SaveValue(value)
		if (saved.List == nil) != (c.list == nil) || len(saved.List) != len(c.list) {
			t.Errorf("%s is saved as %#v", c.name, saved.List)
		}
		back := RestoreValue(saved)
		if got := back.Coll.GetList(); (got == nil) != (c.list == nil) || len(got) != len(c.list) || back.Ref != 7 || back.Type != "List<String>" {
			t.Errorf("%s comes back as %#v in %s %d", c.name, got, back.Type, back.Ref)
		}
	}
	if SaveClasses(nil) != nil || RestoreClasses(nil) != nil || SaveClasses([]live.Class{}) == nil || RestoreClasses([]Class{}) == nil {
		t.Error("no classes and an empty list of classes are the same")
	}
}
