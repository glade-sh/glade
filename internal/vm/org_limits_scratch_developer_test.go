package vm

import (
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

// The OrgLimits map of a scratch Developer org (no features): every key
// System.OrgLimits.getMap lists with its native cap, byte-identical at API
// 62.0, 67.0 and 68.0 — the map is a property of the org shape, not of the
// API version. The TestHeapLimitsOrgConformance fixture observes platform
// limit behavior identical at the same three versions, and round 2's
// org-limits-concurrent capture counted these same 75 keys at 62.0/63.0.
// The elastic async entries stay absent: apex_release_gates/org.tsv
// OlProbe66/OL1 OlProbe67/OL1 OlProbe67/OL2 (anonymous istest 66.0 67.0).
// NATIVE OrgLimits full map scratch developer org org_limits_keys/org.tsv ol-keys anonymous 62.0 67.0 68.0
func TestOrgLimitsScratchDeveloperMap(t *testing.T) {
	raw, err := os.ReadFile("testdata/conformance/org_limits_keys/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 4 || !strings.HasPrefix(lines[0], "id\tapi\troute\tcompiled\tsuccess\toutcome\t") {
		t.Fatalf("incomplete native matrix: %d lines", len(lines))
	}
	var want map[string]int
	var wantOrder []string
	for _, line := range lines[1:] {
		columns := strings.Split(line, "\t")
		if len(columns) != 9 || columns[2] != "anonymous" || columns[3] != "True" || columns[4] != "True" {
			t.Fatalf("unexpected native row %q", columns)
		}
		marker := strings.TrimPrefix(columns[5], "OLK|keys=")
		count, caps, ok := strings.Cut(marker, "|caps=")
		if !ok || columns[8] != "0" {
			t.Fatalf("unexpected native row %q", columns)
		}
		if count != "75" {
			t.Fatalf("native row lists %s keys, want 75", count)
		}
		row := make(map[string]int)
		var order []string
		for _, entry := range strings.Split(caps, ",") {
			name, text, ok := strings.Cut(entry, "=")
			if !ok {
				t.Fatalf("native cap entry %q", entry)
			}
			value, err := strconv.Atoi(text)
			if err != nil {
				t.Fatalf("native cap entry %q", entry)
			}
			if _, duplicate := row[name]; duplicate {
				t.Fatalf("native row lists %s twice", name)
			}
			row[name] = value
			order = append(order, name)
		}
		if len(row) != 75 {
			t.Fatalf("native row lists %d keys, want 75", len(row))
		}
		if want == nil {
			want, wantOrder = row, order
			continue
		}
		for _, name := range wantOrder {
			if row[name] != want[name] {
				t.Fatalf("native rows disagree on %s: %d vs %d", name, row[name], want[name])
			}
		}
		if strings.Join(order, ",") != strings.Join(wantOrder, ",") {
			t.Fatal("native rows disagree on key order")
		}
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			machine := New(io.Discard)
			machine.currentMethod = Method{APIVersion: api}
			observed := make(map[string]int)
			for _, limit := range machine.orgLimitValues() {
				name := limit.Fields["name"].String()
				if _, duplicate := observed[name]; duplicate {
					t.Fatalf("API %s lists %s twice", api, name)
				}
				observed[name] = int(limit.Fields["limit"].Int)
			}
			if len(observed) != len(want) {
				missing := make([]string, 0)
				extra := make([]string, 0)
				for _, name := range wantOrder {
					if _, ok := observed[name]; !ok {
						missing = append(missing, name)
					}
				}
				for name := range observed {
					if _, ok := want[name]; !ok {
						extra = append(extra, name)
					}
				}
				t.Fatalf("API %s lists %d keys, native lists %d (missing %v extra %v)",
					api, len(observed), len(want), missing, extra)
			}
			for _, name := range wantOrder {
				if observed[name] != want[name] {
					t.Errorf("%s@%s: native cap %d, glade %d", name, api, want[name], observed[name])
				}
			}
		})
	}
}
