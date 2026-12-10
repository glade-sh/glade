package soql

import (
	"fmt"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestCustomMetadataDefaultOrderNative(t *testing.T) {
	// Captured Cfg__mdt observations from custom_query_describe_order/org.tsv,
	// cases o5_62_r1_metadata and o6_67_r1_metadata.
	const defaultNames = "Birch,Dusk,Elm,Indigo,Mauve,Navy,Pearl,Umber,Zinc,amber,cider,frost,hazel,lemon,olive,ruby,wheat"
	const ascendingNames = "amber,Birch,cider,Dusk,Elm,frost,hazel,Indigo,lemon,Mauve,Navy,olive,Pearl,ruby,Umber,wheat,Zinc"
	const descendingNames = "Zinc,wheat,Umber,ruby,Pearl,olive,Navy,Mauve,lemon,Indigo,hazel,frost,Elm,Dusk,cider,Birch,amber"
	for _, tc := range []struct{ version, idOrder string }{
		{"62.0", "Pearl,Birch,Umber,olive,ruby,Dusk,Indigo,cider,lemon,Zinc,Navy,hazel,amber,wheat,Elm,frost,Mauve"},
		{"67.0", "olive,Elm,Umber,cider,ruby,Mauve,amber,lemon,Zinc,Pearl,frost,hazel,Navy,Birch,Indigo,Dusk,wheat"},
	} {
		t.Run(tc.version, func(t *testing.T) {
			const object = "Cfg__mdt"
			org := storage.NewOrgState()
			org.APIVersion = tc.version
			metadata := storage.ObjectState{
				Definition: storage.ObjectDefinition{
					APIName: object, KeyPrefix: "m00",
					Fields: map[string]storage.Field{
						"DeveloperName": {APIName: "DeveloperName", Type: storage.FieldString},
					},
				},
				Records: make(map[storage.ID]storage.Record),
			}
			for i, name := range strings.Split(tc.idOrder, ",") {
				id := storage.ID(fmt.Sprintf("m00%012d", i+1))
				metadata.PutRecord(id, storage.Record{
					ID: id, Object: object,
					Fields: map[string]storage.Value{"DeveloperName": storage.StringValue(name)},
				})
			}
			org.Objects[object] = metadata

			for _, observation := range []struct{ label, clause, want string }{
				{"default", "", defaultNames},
				// share_mdt_runas_access captures ignored label clauses.
				{"label", " ORDER BY Label", defaultNames},
				{"master_label", " ORDER BY MasterLabel DESC", defaultNames},
				{"label_then_name", " ORDER BY MasterLabel DESC, DeveloperName", ascendingNames},
				{"id", " ORDER BY Id", tc.idOrder},
				{"ascending", " ORDER BY DeveloperName", ascendingNames},
				{"descending", " ORDER BY DeveloperName DESC", descendingNames},
			} {
				t.Run(observation.label, func(t *testing.T) {
					query, err := Parse("SELECT DeveloperName FROM " + object + observation.clause)
					if err != nil {
						t.Fatal(err)
					}
					result, err := Execute(org, query)
					if err != nil {
						t.Fatal(err)
					}
					var names []string
					for _, record := range result.Records {
						value, _ := record.GetField("DeveloperName")
						names = append(names, value.String)
					}
					if got := strings.Join(names, ","); got != observation.want {
						t.Fatalf("DeveloperName order = %q, want %q", got, observation.want)
					}
				})
			}
		})
	}
}
