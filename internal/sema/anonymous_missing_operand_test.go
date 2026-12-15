package sema

import (
	"cmp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestMissingMemberCaretPreservesCapturedAssignments(t *testing.T) {
	// ST2 in case289_followups and C072 in source_syntax exercise early
	// missing-member rejections on assignment targets.
	for _, tc := range []struct{ source, field string }{
		{"ObjectPermissions g=new ObjectPermissions();g.PermissionsViewAllFields=true;", "PermissionsViewAllFields"},
		{"Integer x=1; x.noSuchSyntaxField=2;", "noSuchSyntaxField"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			result := AnalyzeAnonymous(typesys.Index{}, tc.source, "62.0")
			want := strings.Index(tc.source, tc.field) + 1
			for _, d := range result.Diagnostics {
				if cmp.Or(d.NativeMessage, d.Message) == "Variable does not exist: "+tc.field {
					if d.NativePosition == nil || d.NativePosition.Line != 1 || d.NativePosition.Column != want {
						t.Fatalf("caret = %+v, want 1:%d", d.NativePosition, want)
					}
					return
				}
			}
			t.Fatalf("missing assignment diagnostic: %v", result.Diagnostics)
		})
	}

	// unknown_sobject_field/org.tsv D_acct_cmp and D_case_cmp report
	// the missing field from both the lowered read and the write.
	_, bodies := readUnknownFieldRows(t)
	for _, tc := range []struct {
		id     string
		column int
	}{{"D_acct_cmp", 32}, {"D_case_cmp", 26}} {
		for _, api := range []string{"62.0", "67.0"} {
			t.Run(tc.id+"/"+api, func(t *testing.T) {
				row := unknownFieldRow{id: tc.id, api: api, route: "named", org: "case-user-surface"}
				sources := unknownFieldSources(row, bodies[tc.id])
				sources["/glade.yml"] = unknownFieldOrgShape(row.org)
				result := Analyze(unknownFieldIndex(t, "project", sources))
				matched := 0
				for _, d := range result.Diagnostics {
					if d.NativeMessage != "Variable does not exist: Zed" {
						continue
					}
					matched++
					if d.NativePosition == nil || d.NativePosition.Line != 3 || d.NativePosition.Column != tc.column {
						t.Errorf("caret = %+v, want 3:%d", d.NativePosition, tc.column)
					}
				}
				if matched != 2 {
					t.Fatalf("found %d missing-member diagnostics, want two: %v", matched, result.Diagnostics)
				}
			})
		}
	}
}

func TestMissingMemberCaretOnCallAndFieldOperands(t *testing.T) {
	for _, tc := range []struct{ name, reject, accept, field string }{
		{"qualified token", "Schema.SObjectField f=Schema.SObjectType.ObjectPermissions.fields.PermissionsViewAllFields.getSObjectField();", "Schema.SObjectField f=Schema.SObjectType.ObjectPermissions.fields.PermissionsModifyAllRecords.getSObjectField();", "PermissionsViewAllFields"},
		{"indexed field", "List<Account> l=[SELECT Id FROM Account LIMIT 1]; if(!l.isEmpty()){ Object v=l[0].NoSuchField; }", "List<Account> l=[SELECT Id FROM Account LIMIT 1]; if(!l.isEmpty()){ Object v=l[0].Id; }", "NoSuchField"},
		{"indexed assignment", "List<Account> l=[SELECT Id FROM Account LIMIT 1]; if(!l.isEmpty()){ l[0].NoSuchField='x'; }", "List<Account> l=[SELECT Id FROM Account LIMIT 1]; if(!l.isEmpty()){ l[0].Name='x'; }", "NoSuchField"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if control := AnalyzeAnonymous(typesys.Index{}, tc.accept, "62.0"); len(control.Diagnostics) != 0 {
				t.Fatalf("valid operand: %v", control.Diagnostics)
			}
			result := AnalyzeAnonymous(typesys.Index{}, tc.reject, "62.0")
			for _, d := range result.Diagnostics {
				if cmp.Or(d.NativeMessage, d.Message) != "Variable does not exist: "+tc.field {
					continue
				}
				want := strings.Index(tc.reject, tc.field) + 1
				if d.NativePosition == nil || d.NativePosition.Line != 1 || d.NativePosition.Column != want {
					t.Fatalf("caret = %+v, want 1:%d", d.NativePosition, want)
				}
				return
			}
			t.Fatalf("missing member diagnostic: %v", result.Diagnostics)
		})
	}
}

func TestMissingMemberCaretOnRepeatedRelationship(t *testing.T) {
	index := typesys.Index{Objects: []schema.Object{
		{Name: "A__c", Fields: []schema.Field{{Name: "Link__c", Type: "Lookup", ReferenceTo: []string{"B__c"}, RelationshipName: "Link__r"}}},
		{Name: "B__c"},
	}}
	const prefix = "A__c a = new A__c(); Object v = a.Link__r"
	if got := AnalyzeAnonymous(index, prefix+";", "67.0"); len(got.Diagnostics) != 0 {
		t.Fatalf("valid relationship: %v", got.Diagnostics)
	}
	got := AnalyzeAnonymous(index, prefix+".Link__r;", "67.0")
	if len(got.Diagnostics) != 1 {
		t.Fatalf("expected one unknown field: %v", got.Diagnostics)
	}
	d := got.Diagnostics[0]
	if d.NativeMessage != "Variable does not exist: Link__r" || !strings.Contains(d.Message, "on B__c") || d.NativePosition == nil || d.NativePosition.Line != 1 || d.NativePosition.Column != 43 {
		t.Fatalf("expected missing B__c.Link__r at 1:43: %+v at %+v", d, d.NativePosition)
	}
}
