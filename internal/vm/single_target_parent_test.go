package vm

import (
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestLookupPointsToName(t *testing.T) {
	for _, features := range [][]string{nil, {"PersonAccounts"}} {
		org := storage.NewOrgState()
		org.Features = features
		machine := New(nil)
		machine.Org = &org
		for _, tc := range []struct {
			object, relationship string
			want                 bool
		}{
			{"Opportunity", "Contact", false},
			{"OpportunityContactRole", "Contact", false},
			{"Case", "Contact", false},
			{"Task", "Who", true},
			{"Task", "What", true},
			{"TaskWhoRelation", "Relation", true},
			{"SurveyInvitation", "Participant", true},
			{"Case", "Owner", true},
			{"Account", "Owner", false},
			{"Account", "CreatedBy", false},
			{"AccountFeed", "CreatedBy", true},
			{"Contract", "CustomerSigned", false},
		} {
			storage.EnsureStandardObject(&org, tc.object)
			relation, ok := machine.parentRelationshipMetadata(tc.object, tc.relationship)
			if !ok || machine.pointsToName(tc.object, relation) != tc.want {
				t.Errorf("%v %s.%s: found %v targets %v, want a Name = %v", features, tc.object, tc.relationship, ok, relation.ParentObjects, tc.want)
			}
		}
	}
}
