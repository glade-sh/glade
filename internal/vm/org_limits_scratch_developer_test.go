package vm

import (
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// NATIVE OrgLimits full map scratch Developer org org_limits_keys/org.tsv ol-keys anonymous 50.0–68.0
func TestOrgLimitsScratchDeveloperMap(t *testing.T) {
	raw, err := os.ReadFile("testdata/conformance/org_limits_keys/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 20 || !strings.HasPrefix(lines[0], "id\tapi\troute\tcompiled\tsuccess\toutcome\t") {
		t.Fatalf("incomplete native matrix: %d lines", len(lines))
	}
	captured := make(map[string]bool, 19)
	var baseline map[string]int
	var baselineOrder []string
	for _, line := range lines[1:] {
		columns := strings.Split(line, "\t")
		if len(columns) != 9 || columns[0] != "ol-keys" || columns[2] != "anonymous" || columns[3] != "True" || columns[4] != "True" {
			t.Fatalf("unexpected native row %q", columns)
		}
		api := columns[1]
		if captured[api] {
			t.Fatalf("duplicate native API %s", api)
		}
		captured[api] = true
		marker := strings.TrimPrefix(columns[5], "OLK|keys=")
		countText, caps, ok := strings.Cut(marker, "|caps=")
		count, err := strconv.Atoi(countText)
		if !ok || err != nil || columns[8] != "0" {
			t.Fatalf("unexpected native row %q", columns)
		}
		want := make(map[string]int)
		var order []string
		for _, entry := range strings.Split(caps, ",") {
			name, text, ok := strings.Cut(entry, "=")
			value, err := strconv.Atoi(text)
			if !ok || err != nil {
				t.Fatalf("native cap entry %q", entry)
			}
			if _, duplicate := want[name]; duplicate {
				t.Fatalf("native row lists %s twice", name)
			}
			want[name] = value
			order = append(order, name)
		}
		if len(want) != count || !slices.IsSorted(order) {
			t.Fatalf("API %s: native row lists %d keys, marker reports %d, sorted=%t", api, len(want), count, slices.IsSorted(order))
		}
		fullSnapshot := api == "62.0" || api == "67.0" || api == "68.0"
		if fullSnapshot {
			if count != 75 {
				t.Fatalf("native row lists %d keys, want 75", count)
			}
			if baseline == nil {
				baseline, baselineOrder = want, order
			} else {
				if !slices.Equal(order, baselineOrder) {
					t.Fatal("native rows disagree on key order")
				}
				for _, name := range order {
					if want[name] != baseline[name] {
						t.Fatalf("native rows disagree on %s: %d vs %d", name, want[name], baseline[name])
					}
				}
			}
		}
		t.Run(api, func(t *testing.T) {
			machine := New(io.Discard)
			machine.currentMethod = Method{APIVersion: api}
			mapped, err := machine.call("OrgLimits.getMap", nil, nil, &Result{})
			if err != nil {
				t.Fatal(err)
			}
			var values []Value
			for _, value := range mapped.Coll.GetMap() {
				values = append(values, value)
			}
			checkOrgLimitCaps(t, values, want)
			if api == "56.0" || api == "57.0" {
				// NATIVE org_limits_keys/RUN-FACTS.txt PermissionSets getAll control.
				all, err := machine.call("OrgLimits.getAll", nil, nil, &Result{})
				if err != nil {
					t.Fatal(err)
				}
				var permissions []Value
				for _, limit := range all.Coll.GetList() {
					if limit.Fields["name"].String() == "PermissionSets" {
						permissions = append(permissions, limit)
					}
				}
				checkOrgLimitCaps(t, permissions, map[string]int{"PermissionSets": want["PermissionSets"]})
			}
			if fullSnapshot {
				checkOrgLimitCaps(t, machine.orgLimitValues(), want)
			}
		})
	}
	for major := 50; major <= 68; major++ {
		api := strconv.Itoa(major) + ".0"
		if !captured[api] {
			t.Errorf("missing native API %s", api)
		}
	}
}

func checkOrgLimitCaps(t *testing.T, limits []Value, want map[string]int) {
	t.Helper()
	observed := make(map[string]bool)
	for _, limit := range limits {
		name := limit.Fields["name"].String()
		if observed[name] {
			t.Fatalf("Glade lists %s twice", name)
		}
		observed[name] = true
		native, ok := want[name]
		if !ok {
			t.Errorf("Glade lists %s, missing in native", name)
		} else if got := int(limit.Fields["limit"].Int); got != native {
			t.Errorf("%s: native cap %d, Glade %d", name, native, got)
		}
	}
	for name := range want {
		if !observed[name] {
			t.Errorf("native lists %s, missing in Glade", name)
		}
	}
}
