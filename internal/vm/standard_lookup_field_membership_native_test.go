package vm

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestStandardLookupFieldMembershipNativeConformance(t *testing.T) {
	raw, err := os.ReadFile("../apextest/testdata/conformance/standard-lookup-field-membership/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) < 7 || lines[0] != "id\tapi\troute\tchannel\tentry\tobservation_json" {
		t.Fatal("expected six native test observations")
	}

	// These 62.0 and 67.0 captures reached a lookup setup or query after
	// describe. Warm the same VM before checking the older API callers.
	// See nulls_order_remaining_lookup (CommSubscriptionChannelType and
	// WorkCapacityUsage), nulls_order_existing_lookup (WorkCapacityLimit),
	// nulls_order_clear_update_boundary (ContractLineOutcome), and
	// nulls_order_product_diagnostics_lookup (WorkOrderLineItem).
	controls := []struct{ object, field string }{
		{"CommSubscriptionChannelType", "MessagingChannelId"},
		{"CommSubscriptionChannelType", "MessagingChannelUsageId"},
		{"ContractLineOutcome", "RecordsetFilterCriteriaId"},
		{"WorkOrderLineItem", "ProductServiceCampaignItemId"},
		{"WorkCapacityLimit", "ServiceTerritoryId"},
		{"WorkCapacityUsage", "ServiceTerritoryId"},
	}
	org := storage.NewOrgState()
	org.APIVersion = "67.0"
	for _, control := range controls {
		storage.EnsureStandardObject(&org, control.object)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	check := func(t *testing.T, api, object, field string, present bool) {
		t.Helper()
		machine.currentMethod = Method{APIVersion: api, SourceContextBound: true}
		fields := fieldMapGet(t, machine, fieldMapWrapper(t, machine, object))
		if _, got := fields.Coll.GetMap()[mapKey(String(strings.ToLower(field)))]; got != present {
			t.Errorf("%s.%s present=%t, native=%t", object, field, got, present)
		}
	}

	for _, api := range []string{"62.0", "67.0"} {
		for _, control := range controls {
			t.Run(api+"/"+control.object+"/"+control.field, func(t *testing.T) {
				check(t, api, control.object, control.field, true)
			})
		}
	}

	const assertionPrefix = "Assertion Failed: CAPTURE|"
	type fieldObservation struct {
		Skip        string
		ReferenceTo []string
		Updateable  *bool
	}
	expectedOriginal := map[string]int{"50.0": 5, "58.0": 1}
	counts := map[string]int{}
	seen := map[string]bool{}
	for _, line := range lines[1:] {
		columns := strings.SplitN(line, "\t", 6)
		if len(columns) != 6 || columns[2] != "istest" || columns[3] != "exception" {
			t.Fatalf("malformed native row %q", line)
		}
		key := columns[1] + "/" + columns[4]
		if seen[key] {
			t.Fatalf("duplicate native lookup observation: %s", key)
		}
		seen[key] = true
		counts[columns[1]]++
		var observations []struct {
			Type    string `json:"exception_type"`
			Message string
		}
		if err := json.Unmarshal([]byte(columns[5]), &observations); err != nil {
			t.Fatal(err)
		}
		if len(observations) != 1 || observations[0].Type != "System.AssertException" || !strings.HasPrefix(observations[0].Message, assertionPrefix) {
			t.Fatalf("%s invalid native assertion: %v", columns[4], observations)
		}
		object, payload, ok := strings.Cut(strings.TrimPrefix(observations[0].Message, assertionPrefix), "|")
		if !ok || object == "" {
			t.Fatalf("%s missing native describe observation", columns[4])
		}
		fields := make(map[string]fieldObservation)
		if field, answer, single := strings.Cut(payload, "|"); single {
			var observed fieldObservation
			if err := json.Unmarshal([]byte(answer), &observed); err != nil {
				t.Fatal(err)
			}
			fields[field] = observed
		} else if err := json.Unmarshal([]byte(payload), &fields); err != nil {
			t.Fatal(err)
		}
		present := make(map[string]bool, len(fields))
		names := make([]string, 0, len(fields))
		for field, observed := range fields {
			absent := observed.Skip == "field absent" || observed.Skip == "field absent from describe"
			if !absent && (expectedOriginal[columns[1]] != 0 || (observed.ReferenceTo == nil && observed.Updateable == nil)) {
				t.Fatalf("%s %s.%s unexpected observation: %q", columns[1], object, field, observed.Skip)
			}
			present[field] = !absent
			names = append(names, field)
		}
		if len(names) == 0 {
			t.Fatalf("%s %s has no observed fields", columns[1], object)
		}
		slices.Sort(names)
		for _, field := range names {
			t.Run(columns[1]+"/"+object+"/"+field, func(t *testing.T) {
				check(t, columns[1], object, field, present[field])
			})
		}
	}
	for api, want := range expectedOriginal {
		if counts[api] != want {
			t.Fatalf("API %s has %d original lookup observations, want %d", api, counts[api], want)
		}
	}
	for api, count := range counts {
		if expectedOriginal[api] == 0 && count != 5 {
			t.Fatalf("API %s has %d lookup observations, want 5", api, count)
		}
	}
}
