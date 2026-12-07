package apextest

import (
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"strings"
	"testing"
)

func TestSOQLFilterOrderNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/soql_filter_order"
	cases := readReleaseGateTSV(t, filepath.Join(dir, "cases.tsv"), "id,route,file,api")
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,shape,outcome,window")
	if len(cases) != 16 || len(rows) != 12*44*2+4*30 {
		t.Fatalf("incomplete matrix: %d runs, %d native observations", len(cases), len(rows))
	}

	// Each class/API pair has three native repeats of the same test setup.
	projects := map[string]*shareMdtProject{}
	replay := map[string]map[string]string{}
	remaining := map[string]map[string]string{}
	for _, c := range cases {
		id, route, source, api := c[0], c[1], c[2], c[3]
		run := id + "/" + route + "/" + api
		if remaining[run] != nil {
			t.Fatalf("unexpected case %v", c)
		}
		if projects[api] == nil {
			projects[api] = loadShareMdtProject(t, dir, api)
		}
		key := source + "/" + route + "/" + api
		if replay[key] == nil {
			project := projects[api]
			class := strings.TrimSuffix(filepath.Base(source), ".cls")
			switch {
			case route == "anonymous":
				answer := project.runAnonymous(t, filepath.Join(dir, source))
				replay[key] = filterOrderPrefixWindows(t, answer)
			case route == "istest" && class == "OrderFilterPrefixWindowTest":
				answer := project.runTestClass(t, class)["capture"]
				_, payload, ok := strings.Cut(answer, "OUT:")
				if !ok {
					t.Fatalf("%s: missing prefix windows in %q", run, answer)
				}
				replay[key] = filterOrderPrefixWindows(t, payload)
			case route == "istest":
				replay[key] = filterOrderObservations(t, project, class)
			default:
				t.Fatalf("unexpected case %v", c)
			}
		}
		// Consume each observation once per native repeat, including empty results.
		remaining[run] = maps.Clone(replay[key])
	}
	native := map[string]string{}
	for _, row := range rows {
		native[strings.Join([]string{row[0], row[3], row[5]}, "/")] = row[4]
	}
	for i, row := range rows {
		id, api, route, shape, window, want := row[0], row[1], row[2], row[3], row[5], row[4]
		cell := shape + "/" + window
		run := id + "/" + route + "/" + api
		actual, ok := remaining[run][cell]
		cite := fmt.Sprintf("NATIVE %s internal/apextest/%s/org.tsv:%d %s %s", shape, dir, i+2, route, api)
		if !ok {
			t.Fatalf("%s missing Glade cell or duplicate native row %s/%s", cite, id, cell)
		}
		delete(remaining[run], cell)
		// Verify that the explicit controls distinguish the two orders, including
		// the LIMIT window where the orders can return different records.
		var prefix string
		switch shape {
		case "control_account_prefix":
			prefix = "account_prefix"
		case "control_contacts_last":
			prefix = "contacts_last"
		}
		if prefix != "" {
			byID := native[id+"/"+prefix+"_by_id/"+window]
			byName := native[id+"/"+prefix+"_by_name/"+window]
			if byID == byName || want != byID {
				t.Errorf("%s %s/%s native %q, ordered by Id %q, ordered by name %q", cite, id, window, want, byID, byName)
			}
		}
		if actual != want {
			t.Errorf("%s %s/%s\n native %q\n Glade  %q", cite, id, window, want, actual)
		}
	}
	for id, cells := range remaining {
		if len(cells) != 0 {
			t.Errorf("%s has %d Glade observations without a native row", id, len(cells))
		}
	}
}

func filterOrderObservations(t *testing.T, project *shareMdtProject, class string) map[string]string {
	t.Helper()
	values := map[string]string{}
	for method, answer := range project.runTestClass(t, class) {
		_, payload, ok := strings.Cut(answer, "ORDER_ROWS|")
		var entries []string
		if !ok || json.Unmarshal([]byte(payload), &entries) != nil {
			t.Fatalf("%s.%s: %s", class, method, answer)
		}
		window := "all"
		if strings.HasPrefix(method, "five") {
			window = "5"
		}
		for _, entry := range entries {
			shape, value, ok := strings.Cut(entry, "|")
			cell := shape + "/" + window
			if _, duplicate := values[cell]; !ok || duplicate {
				t.Fatalf("invalid Glade observation %q", entry)
			}
			values[cell] = value
		}
	}
	if len(values) != 44*2 {
		t.Fatalf("%s returned %d observations", class, len(values))
	}
	return values
}

func filterOrderPrefixWindows(t *testing.T, payload string) map[string]string {
	t.Helper()
	var entries []string
	if err := json.Unmarshal([]byte(payload), &entries); err != nil {
		t.Fatalf("invalid prefix-window payload: %v", err)
	}
	values := map[string]string{}
	for _, entry := range entries {
		key, value, ok := strings.Cut(entry, "|")
		parts := strings.Split(key, "/")
		if !ok || len(parts) != 4 {
			t.Fatalf("invalid prefix-window observation %q", entry)
		}
		cell := "prefix_" + parts[0] + "_" + parts[1] + "_" + parts[3] + "/" + parts[2]
		if _, duplicate := values[cell]; duplicate {
			t.Fatalf("duplicate prefix-window observation %q", entry)
		}
		values[cell] = value
	}
	if len(values) != 30 {
		t.Fatalf("expected 30 prefix-window observations, got %d", len(values))
	}
	return values
}
