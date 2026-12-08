package sema

import (
	"testing"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sobject"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestCustomShareUsesMergedSharingModels(t *testing.T) {
	full := schema.Object{Name: "Probe__c", SharingModel: "ReadWrite"}
	partial := schema.Object{Name: "Probe__c", Partial: true, ExternalSharingModel: "ReadWrite"}
	for _, tc := range []struct {
		name    string
		objects []schema.Object
	}{
		{"object-first", []schema.Object{full, partial}},
		{"overlay-first", []schema.Object{partial, full}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			registry := sobject.BuildDescribeRegistry(schema.Schema{Objects: tc.objects})
			if _, err := registry.Describe("Probe__Share"); err == nil {
				t.Error("runtime registry exposed a share table for fully public defaults")
			}
			index := typesys.Index{Objects: tc.objects}
			checker := newQuerySemanticsChecker(index)
			if parent, ok := checker.object("Probe__c"); !ok || parent.ExternalSharingModel != "ReadWrite" {
				t.Error("query schema lost the declared external sharing model")
			}
			for _, sourceTypes := range [][]typesys.TypeSymbol{nil, {{Name: "ProbeTest"}}} {
				index.Types = sourceTypes
				for _, object := range prepareAnalysisIndex(index).Objects {
					if object.Name == "Probe__Share" {
						t.Errorf("semantic analysis with %d source types exposed a share table for fully public defaults", len(sourceTypes))
					}
				}
			}
		})
	}
}

func TestCustomShareRowCauseUsesMergedSharingDefinitions(t *testing.T) {
	for _, tc := range []struct {
		name    string
		objects []schema.Object
	}{
		{"external-default-overlay", []schema.Object{
			{Name: "Probe__c", SharingModel: "ReadWrite", ExternalSharingModel: "ReadWrite", SharingReasons: []string{"Keep__c"}},
			{Name: "Probe__c", Partial: true, ExternalSharingModel: "Private"},
		}},
		{"reason-overlay", []schema.Object{
			{Name: "Probe__c", SharingModel: "ReadWrite", ExternalSharingModel: "Private"},
			{Name: "Probe__c", Partial: true, SharingReasons: []string{"Keep__c"}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			registry := sobject.BuildDescribeRegistry(schema.Schema{Objects: tc.objects})
			if _, err := registry.Describe("Probe__Share"); err != nil {
				t.Fatalf("runtime registry has no share table: %v", err)
			}
			index := typesys.Index{Objects: tc.objects}
			if result := AnalyzeAnonymous(index, "System.debug(Schema.Probe__Share.RowCause.Keep__c);", "67.0"); result.HasErrors() {
				t.Errorf("declared sharing reason rejected: %v", result.Diagnostics)
			}
			if result := AnalyzeAnonymous(index, "System.debug(Schema.Probe__Share.RowCause.Other__c);", "67.0"); !result.HasErrors() {
				t.Error("undeclared sharing reason accepted")
			}
		})
	}
}
