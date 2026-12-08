package dml

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestWorkPlanInsertRequiresMatchingWorkOrderParent(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "WorkOrder")
	storage.EnsureStandardObject(&org, "WorkPlan")
	engine := NewEngine(&org)
	orders := engine.Insert([]storage.Record{
		{Object: "WorkOrder", Fields: map[string]storage.Value{"Subject": storage.StringValue("Parent")}},
		{Object: "WorkOrder", Fields: map[string]storage.Value{"Subject": storage.StringValue("Other")}},
	})
	for _, result := range orders {
		if !result.Success {
			t.Fatalf("insert work order: %+v", result)
		}
	}
	plan := storage.Record{Object: "WorkPlan", Fields: map[string]storage.Value{
		"Name":           storage.StringValue("Plan"),
		"ParentRecordId": storage.IDValue(orders[0].ID),
		"WorkOrderId":    storage.IDValue(orders[1].ID),
	}}
	result := engine.Insert([]storage.Record{plan})[0]
	if result.Success || result.StatusCode != "FIELD_INTEGRITY_EXCEPTION" ||
		result.Error != "Select the same work order in the Parent Record and Work Order fields" ||
		!slices.Equal(result.Fields, []string{"WorkOrderId"}) {
		t.Errorf("insert with mismatched work orders: %+v", result)
	}
	plan.Fields["WorkOrderId"] = storage.IDValue(orders[0].ID)
	if matched := engine.Insert([]storage.Record{plan})[0]; !matched.Success {
		t.Errorf("insert with matching work orders: %+v", matched)
	}
}

func TestWorkPlanLineItemDifferential(t *testing.T) {
	org := storage.NewOrgState()
	for _, object := range []string{"WorkOrder", "WorkOrderLineItem", "WorkPlan"} {
		storage.EnsureStandardObject(&org, object)
	}
	engine := NewEngine(&org)
	order := engine.Insert([]storage.Record{{Object: "WorkOrder", Fields: map[string]storage.Value{
		"Subject": storage.StringValue("Parent"),
	}}})[0]
	if !order.Success {
		t.Fatalf("work order: %+v", order)
	}
	line := engine.Insert([]storage.Record{{Object: "WorkOrderLineItem", Fields: map[string]storage.Value{
		"WorkOrderId": storage.IDValue(order.ID),
	}}})[0]
	if !line.Success {
		t.Fatalf("work order line: %+v", line)
	}
	plans := engine.Insert([]storage.Record{
		{Object: "WorkPlan", Fields: map[string]storage.Value{
			"Name":                storage.StringValue("Line parent"),
			"ParentRecordId":      storage.IDValue(line.ID),
			"WorkOrderLineItemId": storage.IDValue(line.ID),
		}},
		{Object: "WorkPlan", Fields: map[string]storage.Value{
			"Name":           storage.StringValue("Order parent"),
			"ParentRecordId": storage.IDValue(order.ID),
		}},
		{Object: "WorkPlan", Fields: map[string]storage.Value{
			"Name":                storage.StringValue("Order parent with line"),
			"ParentRecordId":      storage.IDValue(order.ID),
			"WorkOrderLineItemId": storage.IDValue(line.ID),
		}},
	})
	if !plans[0].Success || !plans[1].Success {
		t.Fatalf("work plans under line and order: %+v", plans[:2])
	}
	stored := org.Objects["WorkPlan"].Records
	linePlan := stored[plans[0].ID]
	if linePlan.Fields["WorkOrderLineItemId"].ID != line.ID || linePlan.Fields["ParentRecordId"].ID != line.ID ||
		linePlan.Fields["WorkOrderId"].Kind != "" {
		t.Errorf("unexpected line-parent lookups: %v", linePlan.Fields)
	}
	if got := stored[plans[1].ID].Fields["WorkOrderId"].ID; got != order.ID {
		t.Errorf("inherited WorkOrderId = %s, want %s", got, order.ID)
	}
	if plans[2].Success || len(plans[2].Errors) != 1 || plans[2].Errors[0].StatusCode != "FIELD_INTEGRITY_EXCEPTION" ||
		len(plans[2].Errors[0].Fields) != 1 || plans[2].Errors[0].Fields[0] != "WorkOrderLineItemId" ||
		len(stored) != 2 {
		t.Errorf("expected WorkOrderLineItemId integrity error and no third WorkPlan: %+v", plans[2])
	}
}

func TestWorkPlanComparesResolvedWorkOrderIDs(t *testing.T) {
	org := storage.NewOrgState()
	for _, object := range []string{"WorkOrder", "WorkPlan"} {
		storage.EnsureStandardObject(&org, object)
	}
	orders := org.Objects["WorkOrder"]
	shortID := storage.ID(orders.Definition.KeyPrefix + "000000000001")
	parentID := storage.ID(storage.ID18(string(shortID)))
	otherID := parentID[:17] + "B"
	for _, id := range []storage.ID{parentID, otherID} {
		orders.PutRecord(id, storage.Record{ID: id, Object: "WorkOrder"})
	}
	org.Objects["WorkOrder"] = orders
	engine := NewEngine(&org)

	conflict := engine.Insert([]storage.Record{{Object: "WorkPlan", Fields: map[string]storage.Value{
		"Name":           storage.StringValue("Conflicting order"),
		"ParentRecordId": storage.IDValue(parentID),
		"WorkOrderId":    storage.IDValue(otherID),
	}}})[0]
	if conflict.Success || len(conflict.Errors) != 1 || conflict.Errors[0].StatusCode != "FIELD_INTEGRITY_EXCEPTION" ||
		len(conflict.Errors[0].Fields) != 1 || conflict.Errors[0].Fields[0] != "WorkOrderId" ||
		len(org.Objects["WorkPlan"].Records) != 0 {
		t.Errorf("expected WorkOrderId integrity error and no WorkPlan: %+v", conflict)
	}

	orders.DeleteRecord(otherID)
	org.Objects["WorkOrder"] = orders
	matching := engine.Insert([]storage.Record{{Object: "WorkPlan", Fields: map[string]storage.Value{
		"Name":           storage.StringValue("Matching order"),
		"ParentRecordId": storage.IDValue(parentID),
		"WorkOrderId":    storage.IDValue(shortID),
	}}})[0]
	if !matching.Success {
		t.Errorf("matching short WorkOrderId: %+v", matching)
	}
}

func TestWorkPlanRejectsDifferentParentWorkOrder(t *testing.T) {
	org := storage.NewOrgState()
	for _, object := range []string{"WorkOrder", "WorkPlan"} {
		storage.EnsureStandardObject(&org, object)
	}
	engine := NewEngine(&org)
	orders := engine.Insert([]storage.Record{
		{Object: "WorkOrder", Fields: map[string]storage.Value{"Subject": storage.StringValue("Parent")}},
		{Object: "WorkOrder", Fields: map[string]storage.Value{"Subject": storage.StringValue("Other")}},
	})
	if !orders[0].Success || !orders[1].Success {
		t.Fatalf("work orders: %+v", orders)
	}
	result := engine.Insert([]storage.Record{{Object: "WorkPlan", Fields: map[string]storage.Value{
		"Name":           storage.StringValue("Different order"),
		"ParentRecordId": storage.IDValue(orders[0].ID),
		"WorkOrderId":    storage.IDValue(orders[1].ID),
	}}})[0]
	if result.Success || len(result.Errors) != 1 || result.Errors[0].StatusCode != "FIELD_INTEGRITY_EXCEPTION" ||
		len(result.Errors[0].Fields) != 1 || result.Errors[0].Fields[0] != "WorkOrderId" ||
		len(org.Objects["WorkPlan"].Records) != 0 {
		t.Fatalf("expected an unsaved WorkPlan with a WorkOrderId integrity error: %+v", result)
	}
}

func TestWorkPlanShortWorkOrderID(t *testing.T) {
	org := storage.NewOrgState()
	for _, object := range []string{"WorkOrder", "WorkPlan"} {
		storage.EnsureStandardObject(&org, object)
	}
	orders := org.Objects["WorkOrder"]
	short := storage.ID(orders.Definition.KeyPrefix + "00000000000A")
	full := storage.ID(storage.ID18(string(short)))
	other := short + "AAA"
	for _, id := range []storage.ID{other, full} {
		orders.PutRecord(id, storage.Record{ID: id, Object: "WorkOrder"})
	}
	org.Objects["WorkOrder"] = orders
	engine := NewEngine(&org)
	insert := func(parent, order storage.ID) Result {
		return engine.Insert([]storage.Record{{Object: "WorkPlan", Fields: map[string]storage.Value{
			"Name":           storage.StringValue("Short order reference"),
			"ParentRecordId": storage.IDValue(parent), "WorkOrderId": storage.IDValue(order),
		}}})[0]
	}
	var saved, integrityErrors int
	for range 128 {
		result := insert(full, short)
		switch {
		case result.Success:
			saved++
		case len(result.Errors) == 1 && result.Errors[0].StatusCode == "FIELD_INTEGRITY_EXCEPTION":
			integrityErrors++
		default:
			t.Fatalf("unexpected WorkPlan insert result: %+v", result)
		}
	}
	t.Logf("128 inserts: %d saved, %d integrity errors", saved, integrityErrors)
	if saved != 128 {
		t.Error("the short reference must identify the checksum-correct order")
	}
	if result := insert(short, full); !result.Success {
		t.Error("a short parent and its full WorkOrderId must identify the same order")
	}
	if result := insert(other, short); result.Success || len(result.Errors) != 1 || result.Errors[0].StatusCode != "FIELD_INTEGRITY_EXCEPTION" {
		t.Error("the other full parent and the short WorkOrderId must conflict")
	}

	orders.DeleteRecord(full)
	orders.PutRecord(short, storage.Record{ID: short, Object: "WorkOrder"})
	org.Objects["WorkOrder"] = orders
	for _, pair := range [][2]storage.ID{{short, full}, {full, short}} {
		var saved int
		for range 128 {
			if result := insert(pair[0], pair[1]); result.Success {
				saved++
			}
		}
		if saved != 128 {
			t.Errorf("parent %s and order %s with the canonical order stored short: %d of 128 inserts saved", pair[0], pair[1], saved)
		}
	}
	orders.DeleteRecord(short)
	alternate := short + "BBB"
	orders.PutRecord(alternate, storage.Record{ID: alternate, Object: "WorkOrder"})
	org.Objects["WorkOrder"] = orders
	before := len(org.Objects["WorkPlan"].Records)
	for _, pair := range [][2]storage.ID{{other, short}, {short, other}, {short, short}} {
		result := insert(pair[0], pair[1])
		if result.Success || len(result.Errors) != 1 || result.Errors[0].StatusCode != "FIELD_INTEGRITY_EXCEPTION" {
			t.Error("ambiguous reference without a checksum-correct order must fail")
		}
	}
	if len(org.Objects["WorkPlan"].Records) != before {
		t.Error("an unresolved short reference saved a WorkPlan")
	}
}

func TestWorkPlanInheritsResolvableWorkOrderID(t *testing.T) {
	short := storage.ID(storage.StandardKeyPrefix("WorkOrder") + "00000000000A")
	full := storage.ID(storage.ID18(string(short)))
	legacyA, legacyB := short+"AAA", short+"BBB"
	for _, tc := range []struct {
		name       string
		storedKeys []storage.ID
		wantOrder  storage.ID
	}{
		{
			name:       "ambiguous full reference",
			storedKeys: []storage.ID{legacyA, legacyB},
		},
		{
			name:       "exact full reference",
			storedKeys: []storage.ID{legacyA, short, full},
			wantOrder:  full,
		},
		{
			name:       "canonical reference stored short",
			storedKeys: []storage.ID{legacyA, legacyB, short},
			wantOrder:  short,
		},
		{
			name:       "unique legacy reference",
			storedKeys: []storage.ID{legacyA},
			wantOrder:  legacyA,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := storage.NewOrgState()
			for _, object := range []string{"WorkOrder", "WorkPlan"} {
				storage.EnsureStandardObject(&org, object)
			}
			orders := org.Objects["WorkOrder"]
			for _, id := range tc.storedKeys {
				orders.PutRecord(id, storage.Record{ID: id, Object: "WorkOrder"})
			}
			org.Objects["WorkOrder"] = orders

			engine := NewEngine(&org)
			result := engine.Insert([]storage.Record{{Object: "WorkPlan", Fields: map[string]storage.Value{
				"Name":           storage.StringValue("Imported order parent"),
				"ParentRecordId": storage.IDValue(full),
			}}})[0]
			if !result.Success {
				t.Fatalf("WorkPlan insert: %+v", result)
			}
			saved := org.Objects["WorkPlan"].Records[result.ID]
			if got, want := saved.Fields["WorkOrderId"].ID, tc.wantOrder; got != want {
				t.Errorf("saved WorkOrderId = %q, want %q", got, want)
			}
			if tc.wantOrder == "" && saved.Fields["ParentRecordId"].ID != full {
				t.Error("an ambiguous reference must preserve the supplied ParentRecordId")
			}
		})
	}
}

func TestWorkPlanMatchesExactLegacyParentWithCanonicalOrderReference(t *testing.T) {
	org := storage.NewOrgState()
	for _, object := range []string{"WorkOrder", "WorkPlan"} {
		storage.EnsureStandardObject(&org, object)
	}
	orders := org.Objects["WorkOrder"]
	short := storage.ID(orders.Definition.KeyPrefix + "00000000000A")
	full := storage.ID(storage.ID18(string(short)))
	parentID := short + "AAA"
	for _, id := range []storage.ID{parentID, short + "BBB"} {
		orders.PutRecord(id, storage.Record{ID: id, Object: "WorkOrder"})
	}
	org.Objects["WorkOrder"] = orders

	engine := NewEngine(&org)
	var saved, integrityErrors int
	for range 128 {
		result := engine.Insert([]storage.Record{{Object: "WorkPlan", Fields: map[string]storage.Value{
			"Name":           storage.StringValue("Imported work order"),
			"ParentRecordId": storage.IDValue(parentID),
			"WorkOrderId":    storage.IDValue(full),
		}}})[0]
		switch {
		case result.Success:
			saved++
		case len(result.Errors) == 1 && result.Errors[0].StatusCode == "FIELD_INTEGRITY_EXCEPTION":
			integrityErrors++
		default:
			t.Fatalf("unexpected WorkPlan insert result: %+v", result)
		}
	}
	t.Logf("128 inserts: %d saved, %d integrity errors", saved, integrityErrors)
	if saved != 128 {
		t.Error("the canonical reference must match the exact parent with the same prefix")
	}
}
