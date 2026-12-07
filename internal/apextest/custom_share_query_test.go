package apextest

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

func TestCustomShareQueriesBySharingModel(t *testing.T) {
	const available = `    @IsTest static void manualShareQueries() {
        Probe__c parent = new Probe__c(Name = 'Shared');
        insert parent;
        Group grantee = new Group(Name = 'Share Recipient', Type = 'Regular');
        insert grantee;
        Probe__Share grant = new Probe__Share(ParentId = parent.Id, UserOrGroupId = grantee.Id, AccessLevel = 'Edit', RowCause = 'Manual');
        insert grant;

        List<Probe__Share> allShares = [SELECT Id, ParentId, UserOrGroupId, AccessLevel, RowCause FROM Probe__Share];
        System.assert(new Map<Id, Probe__Share>(allShares).containsKey(grant.Id));
        Id parentId = parent.Id;
        List<Probe__Share> parentShares = [SELECT Id FROM Probe__Share WHERE ParentId = :parentId];
        System.assert(new Map<Id, Probe__Share>(parentShares).containsKey(grant.Id));
        Probe__Share manual = [SELECT Id, ParentId, UserOrGroupId, AccessLevel, RowCause FROM Probe__Share WHERE RowCause = 'Manual'];
        System.assertEquals(grant.Id, manual.Id);
        System.assertEquals(parentId, manual.ParentId);
        System.assertEquals(grantee.Id, manual.UserOrGroupId);
        System.assertEquals('Edit', manual.AccessLevel);
        System.assertEquals('Manual', manual.RowCause);
    }`
	const unavailable = `    @IsTest static void absentShare() {
        System.assertEquals(false, Schema.getGlobalDescribe().containsKey('Probe__Share'));
        try {
            Database.query('SELECT Id FROM Probe__Share');
            System.assert(false, 'Unexpected queryable share table');
        } catch (QueryException e) {
            System.assert(e.getMessage().contains('not supported'), e.getMessage());
        }
    }`

	for _, tc := range []struct {
		model, external string
		hasShare        bool
	}{
		{model: "Private", hasShare: true},
		{model: "Read", hasShare: true},
		{model: "PublicReadOnly", hasShare: true},
		{model: "PublicReadWrite"},
		{model: "ControlledByParent"},
		{model: "ReadWrite", external: "ReadWrite"},
	} {
		t.Run(tc.model, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
			body, flags := available, ""
			if !tc.hasShare {
				body, flags = unavailable, "<enableSharing>true</enableSharing>"
			}
			if tc.external != "" {
				flags += "<externalSharingModel>" + tc.external + "</externalSharingModel>"
			}
			writeFile(t, filepath.Join(root, "force-app/main/default/objects/Probe__c/Probe__c.object-meta.xml"), `<CustomObject><label>Probe</label><pluralLabel>Probes</pluralLabel><nameField><label>Name</label><type>Text</type></nameField><sharingModel>`+tc.model+`</sharingModel>`+flags+`</CustomObject>`)
			writeFile(t, filepath.Join(root, "force-app/main/default/classes/ShareQueryTest.cls"), "@IsTest private class ShareQueryTest {\n"+body+"\n}")
			index := loadTestIndex(t, root)
			if !tc.hasShare {
				for _, source := range []string{"Object rows = [SELECT Id FROM Probe__Share];", "Probe__Share row = new Probe__Share();"} {
					if result := sema.AnalyzeAnonymous(index, source, "67.0"); !result.HasErrors() {
						t.Errorf("semantic analysis accepted unavailable share table: %s", source)
					}
				}
			}
			run := Run(index, Options{NoDiskCache: true})
			if got := run.Summary(); got.Total != 1 || got.Passed != 1 {
				report, _ := json.Marshal(run)
				t.Fatalf("share query failed: %s", report)
			}
		})
	}
}

func TestSchemaOnlyCustomHistoryQueriesWithPartialObject(t *testing.T) {
	partial := schema.Object{Name: "PROBE__c", Partial: true, EnableHistory: true}
	complete := schema.Object{Name: "Probe__c", FieldsComplete: true}
	for _, tc := range []struct {
		name    string
		objects []schema.Object
	}{
		{"partial-first", []schema.Object{partial, complete}},
		{"complete-first", []schema.Object{complete, partial}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index := typesys.Index{Objects: tc.objects}
			static := "List<Probe__History> rows = [SELECT Id FROM Probe__History];"
			if analysis := sema.AnalyzeAnonymous(index, static, "67.0"); analysis.HasErrors() {
				t.Errorf("static history query diagnostics: %v", analysis.Diagnostics)
			}
			org := orgFromIndex(index)
			for _, source := range []string{
				static + " System.assertEquals(0, rows.size());",
				"System.assertEquals(0, Database.query('SELECT Id FROM Probe__History').size());",
			} {
				program, err := vm.CompileAnonymous(source)
				if err != nil {
					t.Fatal(err)
				}
				machine := vm.New(nil)
				machine.SetOrg(&org)
				if _, err := machine.Execute(program); err != nil {
					t.Errorf("%s: %v", source, err)
				}
			}
		})
	}
}

func TestSchemaOnlyCustomShareQueriesWithConflictingOverlays(t *testing.T) {
	restricted := schema.Object{Name: "Probe__c", SharingModel: "ReadWrite", ExternalSharingModel: "Private"}
	public := schema.Object{Name: "PROBE__c", SharingModel: "ReadWrite", ExternalSharingModel: "ReadWrite"}
	partialPublic := public
	partialPublic.Partial = true
	for _, tc := range []struct {
		name     string
		objects  []schema.Object
		hasShare bool
	}{
		{"public-last", []schema.Object{restricted, public}, false},
		{"public-partial-last", []schema.Object{restricted, partialPublic}, false},
		{"private-last", []schema.Object{public, restricted}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			index := typesys.Index{Objects: tc.objects}
			static := "List<Probe__Share> rows = [SELECT Id FROM Probe__Share];"
			analysis := sema.AnalyzeAnonymous(index, static, "67.0")
			if analysis.HasErrors() == tc.hasShare {
				t.Errorf("static share query availability = %t, want %t; diagnostics: %v", !analysis.HasErrors(), tc.hasShare, analysis.Diagnostics)
			}
			org := orgFromIndex(index)
			dynamic := "List<SObject> rows = Database.query('SELECT Id FROM Probe__Share');"
			if !tc.hasShare {
				dynamic = "try { " + dynamic + " System.assert(false, 'Unexpected queryable share table'); } " +
					"catch (QueryException e) { System.assert(e.getMessage().contains('not supported'), e.getMessage()); }"
			}
			sources := []string{dynamic}
			if tc.hasShare {
				sources = append(sources, static)
			}
			for _, source := range sources {
				program, err := vm.CompileAnonymous(source)
				if err != nil {
					t.Fatal(err)
				}
				machine := vm.New(nil)
				machine.SetOrg(&org)
				if _, err := machine.Execute(program); err != nil {
					t.Errorf("%s: %v", source, err)
				}
			}
		})
	}
}
