package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func TestFlowApexCollectionFields(t *testing.T) {
	org := testDataOrg()
	machine := New(nil)
	machine.SetOrg(&org)
	objects := &flowApexObjects{vm: machine}
	item := func(title string, units int64) Value {
		v := Object("LineValue")
		v.Fields["title"], v.Fields["units"] = String(title), Int(units)
		return v
	}
	first, second := item("keep", 7), item("other", 2)
	box := Object("EnvelopeValue")
	box.Fields["items"] = List(first, second, first)
	box.Fields["child"] = first
	input := dml.FlowInterviewInput{InterviewStart: true, Records: map[string]storage.Record{"box": objects.record(box), "one": objects.record(first)}}
	input.SetApexObjects(objects)
	run := func(t *testing.T, steps ...storage.FlowStep) dml.FlowInterviewOutput {
		engine := machine.newDMLEngine(&Result{})
		output, err := engine.RunAutolaunchedFlowWithOutput(storage.FlowRule{Name: "Review", Steps: steps, TextTemplates: map[string]string{"caption": "{!box.child.title} {!box.child.units}"}}, input)
		if err != nil {
			t.Fatal(err)
		}
		return output
	}
	assign := func(to, op, from string) storage.FlowStep {
		return storage.FlowStep{Kind: "assignment", Assignment: storage.FlowAssignment{Target: to, Operator: op, SourceField: from}}
	}
	t.Run("selection", func(t *testing.T) {
		out := run(t,
			storage.FlowStep{Kind: "collectionProcessor", CollectionProcessor: storage.FlowCollectionProcessor{ProcessorType: "filter", CollectionReference: "box.items", TargetCollection: "chosen", Criteria: []storage.WorkflowCriteriaItem{{Field: "title", Operation: "Equals", Value: "keep"}}}},
			storage.FlowStep{Kind: "transform", Transform: storage.FlowTransform{TransformType: "sum", SourceCollection: "chosen", SumField: "units", TargetCollection: "total"}},
			assign("box.child.units", "AssignCount", "chosen"),
			assign("captionText", "Assign", "caption"),
		)
		if len(out.Collections["chosen"]) != 2 || out.Scalars["total"].Integer != 14 || out.Scalars["captiontext"].String != "keep 2" {
			t.Fatalf("selection: %d %+v", len(out.Collections["chosen"]), out.Scalars)
		}
	})
	t.Run("sort and map", func(t *testing.T) {
		out := run(t,
			storage.FlowStep{Kind: "collectionProcessor", CollectionProcessor: storage.FlowCollectionProcessor{ProcessorType: "sort", CollectionReference: "box.items", SortField: "units"}},
			storage.FlowStep{Kind: "transform", Transform: storage.FlowTransform{TransformType: "map", SourceCollection: "box.items", TargetCollection: "copy", FieldMappings: []storage.WorkflowFieldUpdate{{Field: "title", LiteralValue: "mapped"}}}},
		)
		updated, _ := objects.value(out.Records["box"])
		head := updated.Fields["items"].Coll.GetList()[0]
		mapped, _ := objects.value(out.Collections["copy"][0])
		if head.Ref != second.Ref || mapped.Fields["title"].Text != "mapped" || mapped.Fields["units"].Int != 2 || second.Fields["title"].Text != "other" {
			t.Errorf("sorted %v mapped %v", head, mapped)
		}
	})
	for op, want := range map[string]int{"RemoveFirst": 2, "RemoveAfterFirst": 1, "RemoveBeforeFirst": 1, "RemovePosition": 2, "RemoveAll": 0} {
		t.Run(op, func(t *testing.T) {
			step := assign("box.items", op, "")
			step.Assignment.Formula = "1"
			out := run(t, step, assign("size", "AssignCount", "box.items"))
			v, _ := objects.value(out.Records["box"])
			if n := len(v.Fields["items"].Coll.GetList()); n != want || out.Scalars["size"].Integer != int64(want) {
				t.Errorf("list length %d, count %d, want %d", n, out.Scalars["size"].Integer, want)
			}
		})
	}
	t.Run("arithmetic", func(t *testing.T) {
		out := run(t, assign("box.child.units", "Add", "one.units"), assign("box.child.units", "Subtract", "one.units"), assign("box.child.units", "Add", "one.units"))
		v, _ := objects.value(out.Records["box"])
		if v.Fields["child"].Fields["units"].Int != 14 || first.Fields["units"].Int != 7 {
			t.Errorf("arithmetic: %v", v)
		}
	})
}
