package server_test

import (
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
)

// P0 captures the same OutgoingEmailRelation field and capability shape at
// REST APIs 62.0 and 67.0.
func TestRESTWarmOutgoingEmailRelationNativeConformance(t *testing.T) {
	type field struct {
		Name   string
		Type   string
		Length int
	}
	want := []field{
		{"Id", "id", 18},
		{"ExternalId", "string", 255},
		{"OutgoingEmailId", "string", 255},
		{"RelationId", "reference", 18},
		{"RelationAddress", "string", 255},
	}
	for _, api := range []string{"62", "67"} {
		t.Run(api, func(t *testing.T) {
			org := storage.NewOrgState()
			org.EnableStandardSpreadSource()
			storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
			storage.EnsureStandardObject(&org, "OutgoingEmailRelation")
			var got struct {
				Fields     []field
				Queryable  bool
				Createable bool
				Updateable bool
				Deletable  bool
			}
			readRESTDescribe(t, &org, api, "OutgoingEmailRelation", &got)
			if !slices.Equal(got.Fields, want) {
				t.Errorf("fields = %v, want %v", got.Fields, want)
			}
			if !got.Queryable || !got.Createable || got.Updateable || got.Deletable {
				t.Errorf("query/create/update/delete = %t/%t/%t/%t, want true/true/false/false", got.Queryable, got.Createable, got.Updateable, got.Deletable)
			}
		})
	}
}
