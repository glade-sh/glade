package server_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// The P0 default REST captures at 62.0 and 67.0 both mark LinkedEntityId
// namePointing in ContentDocumentLink describe.
func TestRESTContentDocumentLinkNamePointingNativeConformance(t *testing.T) {
	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			org := restDescribeProfileOrg(t, "P0")
			storage.EnsureStandardObject(&org, "ContentDocumentLink")
			var description restDescribeFields
			readRESTDescribe(t, &org, api, "ContentDocumentLink", &description)
			if got := string(description.field(t, "LinkedEntityId")["namePointing"]); got != "true" {
				t.Errorf("namePointing = %q, want true", got)
			}
		})
	}
}

func TestRESTFirstPublishLocationFieldFacetsNativeConformance(t *testing.T) {
	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			org := restDescribeProfileOrg(t, "P0")
			storage.EnsureStandardObject(&org, "ContentVersion")
			var native, actual restDescribeFields
			readNativeRESTDescribe(t, "P0", api, "ContentVersion", &native)
			readRESTDescribe(t, &org, api, "ContentVersion", &actual)
			want := native.field(t, "FirstPublishLocationId")
			got := actual.field(t, "FirstPublishLocationId")
			for _, facet := range []string{
				"type", "length", "relationshipName", "namePointing", "searchPrefilterable",
				"nillable", "createable", "updateable", "filterable", "sortable",
				"polymorphicForeignKey", "idLookup",
			} {
				if len(want[facet]) == 0 {
					t.Fatalf("native capture omitted %s", facet)
				}
				if string(got[facet]) != string(want[facet]) {
					t.Errorf("%s = %s, want %s", facet, got[facet], want[facet])
				}
			}
		})
	}
}
func TestRESTPlainContentReferenceTargetsNativeConformance(t *testing.T) {
	for _, tc := range []struct{ object, field string }{
		{"ContentDocumentLink", "LinkedEntityId"},
		{"ContentVersion", "FirstPublishLocationId"},
	} {
		t.Run(tc.object, func(t *testing.T) {
			const api = "62"
			org := restDescribeProfileOrg(t, "P0")
			storage.EnsureStandardObject(&org, tc.object)
			org = reloadRESTDescribeOrg(t, org)
			var native, actual restDescribeFields
			readNativeRESTDescribe(t, "P0", api, tc.object, &native)
			readRESTDescribe(t, &org, api, tc.object, &actual)
			var want, got []string
			if err := json.Unmarshal(native.field(t, tc.field)["referenceTo"], &want); err != nil || len(want) == 0 {
				t.Fatalf("incomplete native targets: length %d, error %v", len(want), err)
			}
			if err := json.Unmarshal(actual.field(t, tc.field)["referenceTo"], &got); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, want) {
				t.Errorf("reference targets differ from native: got %d, want %d", len(got), len(want))
			}
			var infos []struct{ APIName string }
			if err := json.Unmarshal(actual.field(t, tc.field)["referenceToInfos"], &infos); err != nil {
				t.Fatal(err)
			}
			infoTargets := make([]string, 0, len(infos))
			for _, info := range infos {
				infoTargets = append(infoTargets, info.APIName)
			}
			if !slices.Equal(infoTargets, want) {
				t.Error("referenceToInfos does not follow the captured target order")
			}
		})
	}
}

func TestRESTFilesTargetsKeepDeclaredCatalogField(t *testing.T) {
	const object, name = "ContentDocumentLink", "LinkedEntityId"
	org := restDescribeProfileOrg(t, "P0")
	catalog, ok := storage.StandardObjectDefinition(object)
	if !ok {
		t.Fatalf("missing catalog definition for %s", object)
	}
	// A project declaration can use the same targets as the local catalog.
	source := catalog.Fields[name]
	org.Objects[object] = storage.ObjectState{Definition: storage.ObjectDefinition{
		APIName: object,
		Fields:  map[string]storage.Field{name: source},
	}}
	storage.EnsureStandardObject(&org, object)
	org = reloadRESTDescribeOrg(t, org)

	var actual restDescribeFields
	readRESTDescribe(t, &org, "62", object, &actual)
	var got []string
	if err := json.Unmarshal(actual.field(t, name)["referenceTo"], &got); err != nil {
		t.Fatal(err)
	}
	want := slices.Clone(source.ReferenceTo)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("reference targets differ from declaration: got %d, want %d", len(got), len(want))
	}
}
