package sema

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestRepeatedSavedMemberTokenPositions(t *testing.T) {
	for _, tc := range []struct {
		name, token, api, source string
		schema                   schema.Schema
	}{
		{name: "schema token reads", token: "warehouse__Parcel__c", api: "67.0", source: `public class Probe {
			public static void run() {
				System.assertEquals(Schema.SObjectType.warehouse__Parcel__c, Schema.SObjectType.warehouse__Parcel__c);
			}
		}`},
		{name: "schema token call receivers", token: "warehouse__Parcel__c", api: "67.0", source: `public class Probe {
			public static void run() {
				System.assertEquals(Schema.SObjectType.warehouse__Parcel__c.getName(), Schema.SObjectType.warehouse__Parcel__c /* receiver */ .getName());
			}
		}`},
		{name: "child member calls", token: "ContactPointOttSvcs", api: "67.0", source: `@IsTest private class Probe {
			@IsTest static void run() {
				Account row = [SELECT Id,(SELECT Id FROM ContactPointOttSvcs LIMIT 1) FROM Account LIMIT 1];
				System.assertEquals(row.ContactPointOttSvcs.size(), row.ContactPointOttSvcs /* receiver */ .size());
			}
		}`},
		{name: "parenthesized field reads", token: "SystemModstamp", api: "55.0", source: `public class Probe {
			public static void run(CaptureRule__mdt row) {
				System.assertEquals((row).SystemModstamp, (row).SystemModstamp);
			}
		}`, schema: schema.Schema{Objects: []schema.Object{{Name: "CaptureRule__mdt"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			statement := strings.Index(tc.source, "System.assertEquals")
			first := statement + strings.Index(tc.source[statement:], tc.token)
			want := []int{first, strings.LastIndex(tc.source, tc.token)}
			root := t.TempDir()
			path := filepath.Join(root, "Probe.cls")
			writeSemaFile(t, path, tc.source)
			result := Analyze(typesys.Build(project.Project{Root: root, SourceAPIVersion: tc.api, ApexFiles: []string{path}}, tc.schema))
			var got []int
			for _, d := range result.Diagnostics {
				if d.Severity == diagnostic.Error && d.NativeMessage == "Variable does not exist: "+tc.token {
					if !d.HasNativeTokenRange || d.Range == nil || d.Range.End.Offset-d.Range.Start.Offset != len(tc.token) {
						t.Fatalf("invalid native token range: %+v", d)
					}
					got = append(got, d.Range.Start.Offset)
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, want) {
				t.Errorf("diagnostic offsets = %v, want %v", got, want)
			}
		})
	}
}
