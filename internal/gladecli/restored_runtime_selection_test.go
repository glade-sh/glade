package gladecli

import "testing"

func TestRestoredRuntimeServesSmallSelections(t *testing.T) {
	few, many := []string{"OrderTest", "InvoiceTest"}, make([]string, restoredRuntimeClasses+1)
	for _, tc := range []struct {
		name, setting string
		classes       []string
		method        string
		want          bool
	}{
		{name: "whole project"},
		{name: "whole project, switched on", setting: "1", want: true},
		{name: "one class", classes: few[:1], want: true},
		{name: "one method", classes: few[:1], method: "opens", want: true},
		{name: "method in every class", method: "opens", want: true},
		{name: "a few classes", classes: few, want: true},
		{name: "most of a project", classes: many},
		{name: "one class, switched off", setting: "0", classes: few[:1]},
		{name: "one method, switched off", setting: "0", classes: few[:1], method: "opens"},
	} {
		if got := restoresRuntime(tc.setting, tc.classes, tc.method); got != tc.want {
			t.Errorf("%s: %t, want %t", tc.name, got, tc.want)
		}
	}
}
