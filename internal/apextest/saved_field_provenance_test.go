package apextest

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

// Local contract: retain declaration ownership without changing the existing
// describe defaults on either route. These declarations have no native rows.
func TestSavedFieldProvenancePreservesDescribe(t *testing.T) {
	const flags = "f.isCreateable() + '/' + f.isUpdateable() + '/' + f.isDefaultedOnCreate()"
	fields := []struct {
		object, name, help     string
		read, saved, anonymous string
	}{
		{"DandBCompany", "IsDeleted", "", flags, "false/false/true", "true/true/false"},
		{"WorkforceCapacityUnit", "WorkforceCapacityId", "Capacity hint", "f.isNillable()", "false", "true"},
		{"WorkType", "EstimatedDuration", "Duration hint", "f.isNillable()", "false", "true"},
		// TimeZone is a required picklist, so neither route calls it nillable.
		// NATIVE required_picklists/org.tsv:213 istest 50.0-68.0
		{"OperatingHours", "TimeZone", "Schedule zone hint", "f.isNillable()", "false", "false"},
		{"EmailMessage", "RelatedToId", "Related record", "f.getRelationshipName()", "null", "null"},
	}
	var body strings.Builder
	var wantSaved, wantAnonymous []string
	body.WriteString("Map<String, Schema.SObjectType> types = Schema.getGlobalDescribe(); Schema.DescribeFieldResult f;\n")
	for _, field := range fields {
		fmt.Fprintf(&body, "f = types.get('%s').getDescribe().fields.getMap().get('%s').getDescribe();\n", field.object, field.name)
		fmt.Fprintf(&body, "System.debug('%s=' + %s);\n", field.name, field.read)
		wantSaved = append(wantSaved, field.name+"="+field.saved)
		wantAnonymous = append(wantAnonymous, field.name+"="+field.anonymous)
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		t.Run(api, func(t *testing.T) {
			root := savedDebugRecordProject(t, api, map[string]string{
				"DeclaredFields": "@IsTest private class DeclaredFields { @IsTest static void observe() {" + body.String() + "} }",
			})
			for _, field := range fields {
				path := filepath.Join(root, "force-app/main/default/objects", field.object, "fields", field.name+".field-meta.xml")
				xml := "<fullName>" + field.name + "</fullName>"
				if field.help != "" {
					xml += "<inlineHelpText>" + field.help + "</inlineHelpText>"
				}
				writeFile(t, path, "<CustomField>"+xml+"</CustomField>")
			}
			index := loadTestIndex(t, root)
			org := projectConformanceOrg(t, index, api)
			for _, field := range fields {
				if !storage.SavedLookupFieldIsConfigured(org.Objects[field.object].Definition, field.name) {
					t.Errorf("lost declaration of %s.%s", field.object, field.name)
				}
			}

			var saved []string
			run := Run(index, Options{
				NoDiskCache: true, Parallelism: 1,
				debugSink: func(_, _ string, lines []string) { saved = append(saved, lines...) },
			})
			if run.Summary().Passed != 1 || !slices.Equal(saved, wantSaved) {
				t.Errorf("saved describe: got %q, want %q (%+v)", saved, wantSaved, run.Summary())
			}

			program, err := vm.CompileAnonymousWithOptions(body.String(), vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := newConformanceRunner(t, index, conformanceRunnerOptions{Org: &org}).execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(result.Debug, wantAnonymous) {
				t.Errorf("anonymous describe: got %q, want %q", result.Debug, wantAnonymous)
			}
		})
	}
}
