package apextest

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestDescribeFieldMapJSONOrder(t *testing.T) {
	// Project the captured Order and Lead properties onto a few fields whose
	// native order differs from alphabetical order, including the API 57 boundary.
	const class = "FieldMapOrderProbe"
	const source = `@IsTest private class FieldMapOrderProbe {
		@IsTest static void probe() {
			Set<String> selected = new Set<String>{'Id','Type','Status','AccountId','LastReferencedDate',
				'Name','Website','IndividualId','Pronouns'};
			for (String objectName : new List<String>{'Order','Lead'}) {
				Map<String,Schema.SObjectField> fields = Schema.getGlobalDescribe().get(objectName).getDescribe().fields.getMap();
				Map<String,Boolean> access = new Map<String,Boolean>();
				for (String key : fields.keySet()) {
					Schema.DescribeFieldResult field = fields.get(key).getDescribe();
					if (selected.contains(field.getName())) access.put(field.getName(), field.isAccessible());
				}
				System.debug(JSON.serialize(access));
			}
		}
	}`
	for _, api := range []string{"50.0", "56.0", "57.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			index := nativeBoundaryIndexWithClassAPIs(t, api, map[string]string{class: source}, nil, nil,
				nativeBoundaryMetadata{scratchDefinition: `{"edition":"Developer"}`})
			var debug []string
			run := Run(index, Options{SelectedClasses: []string{class}, NoDiskCache: true, Parallelism: 1,
				debugSink: func(_, _ string, lines []string) { debug = append(debug, lines...) },
			})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Status != testreport.StatusPass {
				t.Fatalf("describe probe failed: %+v", run.Summary())
			}
			want := []string{
				`{"LastReferencedDate":true,"Name":true,"Type":true,"Status":true,"AccountId":true,"Id":true}`,
				`{"IndividualId":true,"LastReferencedDate":true,"Status":true,"Website":true,"Name":true,"Id":true}`,
			}
			if api == "57.0" || api == "68.0" {
				want[1] = `{"Pronouns":false,"IndividualId":true,"LastReferencedDate":true,"Status":true,"Website":true,"Name":true,"Id":true}`
			}
			if !slices.Equal(debug, want) {
				t.Fatalf("serialized field maps = %q, want %q", debug, want)
			}
		})
	}
}
