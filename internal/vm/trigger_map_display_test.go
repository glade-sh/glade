package vm

import (
	"encoding/json"
	"testing"
)

func TestTriggerMapKeyDisplay(t *testing.T) {
	const raw = "@trigger::Parcel.Box"
	const public = "Parcel.Box"
	token := platformScalar("Type", public)
	token.Fields[reflectionTypeIdentityField] = String(raw)
	plain := platformScalar("Type", public)
	record := Object("Account")
	record.Fields["Name"] = String("a@trigger::x")
	box := Object(raw)
	box.classInstance = true
	box.Fields["label"] = String("@trigger::x")
	display := box
	display.Type = public
	for _, tc := range []struct {
		name      string
		key, want Value
	}{
		{"string", String(raw), String(raw)},
		{"record", record, record},
		{"token", token, plain},
		{"instance", box, display},
		{"list", List(token), List(plain)},
		{"set", Set(box, token), Set(display, plain)},
		{"nested", List(List(token, String(raw)), record), List(List(plain, String(raw)), record)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			key, want := mapKey(tc.key), mapKey(tc.want)
			m := Map()
			m.Coll.GetMap()[key] = Int(1)
			m.Coll.GetMapKeys()[key] = tc.key
			m.SetMapOrder([]string{key})
			snapshot := debugValue(m)
			if snapshot.Coll.GetMapOrder()[0] != want || snapshot.Coll.GetMapKeys()[want].Kind != tc.key.Kind {
				t.Errorf("debug key order %q, want %q", snapshot.Coll.GetMapOrder(), want)
			}
			for route, v := range map[string]Value{"wire": m, "debug": snapshot} {
				data, err := json.Marshal(v)
				if err != nil {
					t.Fatal(err)
				}
				var decoded Value
				if err := json.Unmarshal(data, &decoded); err != nil {
					t.Fatal(err)
				}
				if len(decoded.Coll.GetMap()) != 1 || decoded.Coll.GetMap()[want].Int != 1 {
					t.Errorf("%s: %s, want key %q", route, data, want)
				}
			}
			if m.Coll.GetMapOrder()[0] != key || m.Coll.GetMap()[key].Int != 1 || mapKey(m.Coll.GetMapKeys()[key]) != key {
				t.Error("display changed the live key")
			}
		})
	}
}
