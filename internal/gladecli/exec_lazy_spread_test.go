package gladecli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// eagerExecProjectLoader builds the exec org the way the full-catalog start
// did: every standard object installed before the first statement runs.
func eagerExecProjectLoader(root string, loadOrg bool) execProjectLoad {
	load := loadExecProject(root, loadOrg)
	if load.err == nil && load.orgErr == nil && loadOrg {
		storage.MaterializeStandardObjectSpread(&load.org)
	}
	return load
}

func execJSONData(t *testing.T, root, source string, loader func(string, bool) execProjectLoad) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := runExecWithProjectLoader(context.Background(), []string{"--project", root, "--json", source}, &out, io.Discard, loader)
	if err != nil {
		return "", err
	}
	var envelope struct {
		Status string `json:"status"`
		Data   struct {
			Debug []string       `json:"debug"`
			Vars  map[string]any `json:"vars"`
		} `json:"data"`
	}
	if err := json.Unmarshal(out.Bytes(), &envelope); err != nil {
		t.Fatalf("exec JSON: %v\n%s", err, out.String())
	}
	normalized, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	return string(normalized), nil
}

// The exec org adds catalog objects on first reference. Every answer that
// depends on the schema must match an org that installed the whole catalog up
// front: counts, describes, global describe, child relationships, type and Id
// lookups, and the feature gates.
func TestRunExecLazySpreadMatchesEagerSpread(t *testing.T) {
	for _, shape := range []struct{ name, config string }{
		{"no inputs", ""},
		{"communities", "org:\n  features: [Communities]\n"},
		{"communities quotes multicurrency", "org:\n  features: [Communities, NetworksEnabled, Quotes, MultiCurrency]\n"},
	} {
		t.Run(shape.name, func(t *testing.T) {
			root := execStandardOrgProject(t, shape.config)
			for _, source := range []string{
				`System.debug([SELECT COUNT() FROM AsyncApexJob]); System.debug([SELECT COUNT() FROM CronTrigger]); System.debug([SELECT COUNT() FROM OrgWideEmailAddress]);`,
				`System.debug(Schema.getGlobalDescribe().size()); System.debug(Schema.getGlobalDescribe().containsKey('quote')); System.debug(Schema.getGlobalDescribe().containsKey('network'));`,
				`System.debug(Schema.SObjectType.Account.getChildRelationships().size()); System.debug(Schema.SObjectType.Opportunity.getChildRelationships().size());`,
				`System.debug(OpportunityLineItem.SObjectType.getDescribe().fields.getMap().size()); System.debug(PricebookEntry.SObjectType.getDescribe().getKeyPrefix()); System.debug(EmailTemplate.SObjectType.getDescribe().getLabelPlural());`,
				`System.debug([SELECT Id, (SELECT Id FROM OpportunityLineItems) FROM Opportunity].size()); System.debug([SELECT Id, (SELECT Id FROM GroupMembers) FROM Group].size());`,
				`Id job = '707000000000001AAA'; System.debug(job.getSObjectType()); System.debug(Type.forName('AsyncApexJob')); System.debug(Type.forName('ApexClass'));`,
				`Group g = new Group(Name='Lazy', Type='Regular'); insert g; insert new GroupMember(GroupId=g.Id, UserOrGroupId=UserInfo.getUserId()); System.debug([SELECT COUNT() FROM GroupMember WHERE GroupId = :g.Id]); System.debug(String.valueOf(g.Id).substring(0, 3));`,
				`try { System.debug([SELECT COUNT() FROM Quote]); } catch (QueryException e) { System.debug(e.getMessage()); } try { System.debug([SELECT COUNT() FROM Network]); } catch (QueryException e) { System.debug(e.getMessage()); }`,
				`try { System.debug([SELECT COUNT() FROM CurrencyType]); } catch (QueryException e) { System.debug(e.getMessage()); } System.debug(Schema.SObjectType.Opportunity.fields.getMap().containsKey('currencyisocode'));`,
				`System.debug(Schema.describeSObjects(new List<String>{'ApexClass', 'EmailTemplate', 'Pricebook2'}).size()); System.debug(new AsyncApexJob().getSObjectType()); System.debug(Schema.SObjectType.Task.fields.WhatId.getDescribe().getReferenceTo().size());`,
				// Semi-join and anti-join subqueries on cold objects, static and dynamic.
				`System.debug([SELECT COUNT() FROM Account WHERE Id IN (SELECT AccountId FROM Entitlement)]); System.debug([SELECT COUNT() FROM Account WHERE Id NOT IN (SELECT AccountId FROM Entitlement)]); System.debug([SELECT COUNT() FROM Contact WHERE Id IN (SELECT ContactId FROM ServiceContract)]);`,
				`System.debug(Database.query('SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Entitlement WHERE Id IN (SELECT EntitlementId FROM ServiceContract))').size()); System.debug(Database.countQuery('SELECT COUNT() FROM Contact WHERE Id NOT IN (SELECT ContactId FROM ServiceContract)'));`,
				// TYPEOF on cold types.
				`System.debug([SELECT TYPEOF What WHEN Account THEN Name WHEN Solution THEN SolutionName END FROM Task].size()); System.debug([SELECT Id, TYPEOF Owner WHEN User THEN Username WHEN Group THEN Name END FROM Case].size());`,
				// Captured-only key prefixes: Entitlement 550, ServiceContract 810, Site 0DM, ServiceResource 0Hn.
				`Id e = '550000000000001AAA'; System.debug(e.getSObjectType()); Id s = Id.valueOf('810000000000001AAA'); System.debug(s.getSObjectType()); System.debug(((Id) '0DM000000000001AAA').getSObjectType()); Id r = '0Hn000000000001AAA'; System.debug(r.getSObjectType().newSObject(r));`,
				`Id s = '810000000000001AAA'; Database.DeleteResult one = Database.delete(s, false); System.debug(one.isSuccess() + ' ' + one.getErrors()[0].getStatusCode()); List<Database.DeleteResult> many = Database.delete(new List<Id>{'550000000000001AAA', '0Hn000000000001AAA'}, false); System.debug(many.size() + ' ' + many[1].getErrors()[0].getStatusCode());`,
			} {
				eager, eagerErr := execJSONData(t, root, source, eagerExecProjectLoader)
				lazy, lazyErr := execJSONData(t, root, source, loadExecProject)
				if (eagerErr == nil) != (lazyErr == nil) || (eagerErr != nil && eagerErr.Error() != lazyErr.Error()) {
					t.Errorf("%s\n eager err %v\n lazy err  %v", source, eagerErr, lazyErr)
					continue
				}
				if eager != lazy {
					t.Errorf("%s\n eager %s\n lazy  %s", source, eager, lazy)
				}
			}
		})
	}
}

func TestExecColdRetailLookupNativeConformance(t *testing.T) {
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "custom_lookup_missing_insert", "neighbor-0z4")
	root := t.TempDir()
	if err := copySelectionFixture(filepath.Join(fixture, "project"), root); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	writeTestFile(t, filepath.Join(root, "glade.yml"), "test:\n  permissionSets: [ColdLookupCapture]\n")
	native := map[string]string{}
	for _, row := range readCriteriaTSV(t, filepath.Join(fixture, "org.tsv")) {
		if row["shape"] == "retail" && row["api"] == "67.0" && row["route"] == "anonymous" {
			native[row["case"]] = row["observation"]
		}
	}
	for _, id := range []string{"0Z4000000000001", "0Z4000000000001CAA"} {
		caseName := fmt.Sprintf("database%d", len(id))
		t.Run(caseName, func(t *testing.T) {
			want := native[caseName]
			if want == "" {
				t.Fatalf("missing API 67.0 anonymous retail observation for %s", caseName)
			}
			// A persisted database org starts lean, so its cold run must
			// recognize the feature-backed prefix before anything installs it.
			// The in-memory cold and post-query runs are controls on the lazy
			// spread route.
			db := filepath.Join(t.TempDir(), "org.sqlite")
			for _, query := range []struct {
				state, prefix string
				persisted     bool
			}{
				{"persisted_cold", "", true},
				{"cold", "", false},
				{"after_query", "Integer n = [SELECT COUNT() FROM AssessmentTaskDefinition];\n", false},
			} {
				source := query.prefix + fmt.Sprintf(`
					Id ref = '%s';
					Database.SaveResult result = Database.insert(new JuniperRow__c(Name='single', Parent__c=ref), false);
					if (result.isSuccess()) {
						System.debug('OK');
					} else {
						Database.Error e = result.getErrors()[0];
						System.debug(String.valueOf(e.getStatusCode()) + '|' + JSON.serialize(e.getFields()) + '|' + e.getMessage());
					}
					System.debug('rows=' + [SELECT COUNT() FROM JuniperRow__c]);`, id)
				args := []string{"--project", root, "--json", source}
				if query.persisted {
					args = []string{"--project", root, "--db", db, "--json", source}
				}
				var stdout bytes.Buffer
				if err := runExec(context.Background(), args, &stdout); err != nil {
					t.Fatalf("%s: %v", query.state, err)
				}
				var result struct{ Debug []string }
				decodeCLIEnvelopeData(t, stdout.Bytes(), "exec", &result)
				if !slices.Equal(result.Debug, []string{want, "rows=0"}) {
					t.Errorf("%s: got %q, want %q and zero saved rows", query.state, result.Debug, want)
				}
			}
		})
	}
	t.Run("persisted_bulk", func(t *testing.T) {
		const source = `
			for (Boolean allRows : new List<Boolean>{false, true}) {
				Integer before = [SELECT COUNT() FROM JuniperRow__c];
				List<String> outcomes = new List<String>();
				try {
					Database.SaveResult[] results = Database.insert(new List<JuniperRow__c>{
						new JuniperRow__c(Name='valid'),
						new JuniperRow__c(Name='invalid', Parent__c='0Z4000000000001'),
						new JuniperRow__c(Name='valid2')
					}, allRows);
					for (Database.SaveResult r : results) {
						outcomes.add(r.isSuccess() ? 'ok' : String.valueOf(r.getErrors()[0].getStatusCode()));
					}
				} catch (DmlException e) {
					outcomes.add('index=' + e.getDmlIndex(0) + '|' + e.getDmlType(0));
				}
				Integer saved = [SELECT COUNT() FROM JuniperRow__c] - before;
				System.debug(String.join(outcomes, ',') + '|saved=' + saved);
			}`
		var stdout bytes.Buffer
		db := filepath.Join(t.TempDir(), "org.sqlite")
		if err := runExec(context.Background(), []string{"--project", root, "--db", db, "--json", source}, &stdout); err != nil {
			t.Fatal(err)
		}
		var result struct{ Debug []string }
		decodeCLIEnvelopeData(t, stdout.Bytes(), "exec", &result)
		if want := []string{native["partial"], native["allOrNone"]}; !slices.Equal(result.Debug, want) {
			t.Fatalf("persisted bulk insert got %q, want %q", result.Debug, want)
		}
	})
}

// A minimal project must not pay for the catalog at startup: the org starts
// lean and marks the spread as pending, so exec stays close to its cost before
// the spread was shared with glade test.
func TestRunExecProjectOrgStartsLean(t *testing.T) {
	root := execStandardOrgProject(t, "")
	load := loadExecProject(root, true)
	if load.err != nil || load.orgErr != nil {
		t.Fatalf("load: %v %v", load.err, load.orgErr)
	}
	if !load.org.LazyStandardSpreadEnabled() {
		t.Fatal("exec org does not mark the standard spread as lazy")
	}
	if n := len(load.org.Objects); n > 400 {
		t.Fatalf("exec org starts with %d objects; the catalog must stay lazy", n)
	}
	eager := load.org.Clone()
	if !storage.MaterializeStandardObjectSpread(&eager) {
		t.Fatal("materialize reported no change")
	}
	if len(eager.Objects) < 10*len(load.org.Objects) {
		t.Fatalf("materialized spread has %d objects, lean org %d", len(eager.Objects), len(load.org.Objects))
	}
}

// Startup cost of the exec org on a minimal project. Compare against a build
// that installs the whole catalog with:
//
//	go test ./internal/gladecli -run '^$' -bench 'ExecProjectOrgStartup' -benchmem
func BenchmarkExecProjectOrgStartup(b *testing.B) {
	root := b.TempDir()
	if err := os.WriteFile(filepath.Join(root, "sfdx-project.json"), []byte(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`), 0o644); err != nil {
		b.Fatal(err)
	}
	b.Run("lazy", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			load := loadExecProject(root, true)
			if load.err != nil || load.orgErr != nil {
				b.Fatal(load.err, load.orgErr)
			}
		}
	})
	b.Run("exec", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			if err := runExec(context.Background(), []string{"--project", root, "--json", "Integer n = [SELECT COUNT() FROM Account];"}, io.Discard); err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkExecStandardObjectStartup exercises project metadata that causes
// the startup seed pass to install additional standard definitions.
func BenchmarkExecStandardObjectStartup(b *testing.B) {
	root := b.TempDir()
	projectFile := filepath.Join(root, "sfdx-project.json")
	if err := os.WriteFile(projectFile, []byte(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`), 0o644); err != nil {
		b.Fatal(err)
	}
	for _, name := range []string{"Account", "Contact", "Lead", "Opportunity", "Case", "Order", "Contract", "Task", "Event", "Asset"} {
		dir := filepath.Join(root, "force-app", "main", "default", "objects", name, "fields")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			b.Fatal(err)
		}
		field := `<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>StartupNote__c</fullName><label>Startup Note</label><length>80</length><type>Text</type></CustomField>`
		if err := os.WriteFile(filepath.Join(dir, "StartupNote__c.field-meta.xml"), []byte(field), 0o644); err != nil {
			b.Fatal(err)
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		load := loadExecProject(root, true)
		if load.err != nil || load.orgErr != nil {
			b.Fatal(load.err, load.orgErr)
		}
		if _, ok := load.org.Objects["Account"].Definition.Fields["StartupNote__c"]; !ok {
			b.Fatal("project field was not loaded")
		}
	}
}
