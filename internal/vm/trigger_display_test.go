package vm

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/typesys"
)

func TestTriggerDisplayKeepsBothTypeKeys(t *testing.T) {
	key := typesys.TriggerOwner("", "Outer") + ".Box"
	id := func(name string) Value {
		token := Object("Type")
		token.Text = "Outer.Box"
		token.Fields[reflectionTypeIdentityField] = String(name)
		return token
	}
	a, b := id(key), id("Outer.Box")
	first, second := mapKey(a), mapKey(b)
	v := Map()
	v.SetMap(map[string]Value{first: Int(1), second: Int(2)})
	v.SetMapKeys(map[string]Value{first: a, second: b})
	v.SetMapOrder([]string{first, second})
	if first == second || !strings.Contains(first, "@trigger") {
		t.Fatal("missing distinct lexical key")
	}
	for _, view := range []Value{v, debugValueForTriggerTest(v)} {
		payload, err := json.Marshal(view)
		if err != nil {
			t.Fatal(err)
		}
		var decoded Value
		if err := json.Unmarshal(payload, &decoded); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(payload), "@trigger") || len(decoded.Coll.GetMap()) != 2 {
			t.Error(string(payload))
		}
	}
	if typeValueIdentityName(v.Coll.GetMapKeys()[first]) != key || v.Coll.GetMapOrder()[0] != first {
		t.Fatal("changed runtime identity")
	}
	if got := triggerDisplayName("Map<" + key + "," + key + ">"); got != "Map<Outer.Box,Outer.Box>" {
		t.Fatal(got)
	}
}

func debugValueForTriggerTest(v Value) Value {
	machine := New(nil)
	machine.Globals = map[string]Value{"tokens": v}
	return machine.debugLocals()["tokens"]
}
