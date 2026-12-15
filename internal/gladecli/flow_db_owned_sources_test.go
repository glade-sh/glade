package gladecli

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dml"
	"github.com/glade-sh/glade/internal/storage"
)

func TestFlowDBRefreshProjectOwnedSources(t *testing.T) {
	source, err := os.ReadFile("../automation/testdata/flow_merge_format/Format_constant.flow-meta.xml")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, suffix    string
		external, extra bool
	}{
		{"internal_metadata", ".flow-meta.xml", false, false},
		{"internal_flow", ".flow", false, false},
		{"external_metadata", ".flow-meta.xml", true, false},
		{"external_flow", ".flow", true, false},
		{"extra_metadata", ".flow", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := t.TempDir()
			root := filepath.Join(parent, "project")
			writeTestProject(t, root)
			pkg := filepath.Join(root, "force-app")
			if tc.external {
				pkg = filepath.Join(parent, "outside")
				if tc.extra {
					writeTestFile(t, filepath.Join(root, "glade.yml"), "project:\n  extraMetadataDirs: [../outside]\n")
				} else {
					writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"../outside","default":true}]}`)
				}
			}
			dir := filepath.Join(pkg, "main/default/flows")
			old := filepath.Join(dir, "Tracked"+tc.suffix)
			writeTestFile(t, old, string(source))
			db := filepath.Join(root, "org.sqlite")
			store, org, err := openDBStore(nil, db, root)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, rule := range org.Objects["Account"].Definition.FlowRules {
				if strings.EqualFold(rule.Name, "Tracked") {
					found = true
				}
			}
			if !found {
				t.Fatal("original Flow not loaded")
			}
			if err := store.Close(); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(old, filepath.Join(dir, "Renamed"+tc.suffix)); err != nil {
				t.Fatal(err)
			}
			for _, pass := range []string{"cold", "warm"} {
				t.Run(pass, func(t *testing.T) {
					s, current, err := openDBStore(nil, db, root)
					if err != nil {
						t.Fatal(err)
					}
					defer s.Close()
					oldCount, newCount := 0, 0
					for _, rule := range current.Objects["Account"].Definition.FlowRules {
						if strings.EqualFold(rule.Name, "Tracked") {
							oldCount++
						}
						if strings.EqualFold(rule.Name, "Renamed") {
							newCount++
						}
					}
					if oldCount != 0 || newCount != 1 {
						t.Fatalf("after rename: old=%d new=%d", oldCount, newCount)
					}
				})
			}
		})
	}
}

// process_builder_review_reverse/org.tsv captures the two dispatch orders.
func TestFlowDBRefreshPreservesSharedCatalogOrder(t *testing.T) {
	root := t.TempDir()
	fixture := "../apextest/testdata/conformance/process_builder_review_reverse"
	if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
		t.Fatal(err)
	}
	db := filepath.Join(root, "org.sqlite")
	manifestPath := filepath.Join(root, "sfdx-project.json")
	historical, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	readerFirst := []string{"Fern_Mpr_A", "Fern_Mpr_Z"}
	writerFirst := []string{"Fern_Mpr_Z", "Fern_Mpr_A"}
	checkOrder := func(org storage.OrgState, want []string) {
		t.Helper()
		var catalog []string
		for _, rule := range org.Objects["Fern_Mpr__c"].Definition.FlowRules {
			catalog = append(catalog, rule.Name)
		}
		if !slices.Equal(catalog, readerFirst) {
			t.Fatalf("shared Flow catalog %v, want %v", catalog, readerFirst)
		}
		engine := dml.NewEngine(&org)
		var dispatched []string
		engine.AutomationTracer = func(event string, args map[string]any) {
			if event == "apex.flow.rule" {
				dispatched = append(dispatched, args["flow"].(string))
			}
		}
		results := engine.Insert([]storage.Record{{Object: "Fern_Mpr__c", Fields: map[string]storage.Value{
			"Name": storage.StringValue("Registration"), "Stage__c": storage.StringValue("go"),
		}}})
		if len(results) != 1 || !results[0].Success {
			t.Fatalf("insert = %#v", results)
		}
		if !slices.Equal(dispatched, want) {
			t.Fatalf("dispatched %v, want %v", dispatched, want)
		}
		record, ok := org.Objects["Fern_Mpr__c"].Records[results[0].ID]
		if !ok {
			t.Fatal("missing saved process record")
		}
		old, present := record.GetField("Old__c")
		if slices.Equal(want, writerFirst) {
			if !present || old.Kind != storage.ValueString || old.String != "B" {
				t.Fatalf("writer registered first: Old__c = %+v, want B", old)
			}
		} else if present && old.Kind != storage.ValueNull {
			t.Fatalf("reader registered first: Old__c = %+v, want null", old)
		}
	}
	check := func(path string, want []string) {
		t.Helper()
		store, org, err := openDBStore(nil, path, root)
		if err != nil {
			t.Fatal(err)
		}
		if err := store.Close(); err != nil {
			t.Fatal(err)
		}
		checkOrder(org, want)
	}
	checkStored := func(want []string, committed storage.ID) {
		t.Helper()
		store, err := storage.OpenSQLite(db)
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		org, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		if committed != "" {
			if _, ok := org.Objects["Account"].Records[committed]; !ok {
				t.Fatal("registration refresh lost a concurrent Account insert")
			}
		}
		checkOrder(org, want)
	}

	check(db, readerFirst)
	manifest, err := os.ReadFile(filepath.Join(fixture, "recaptured-project", "sfdx-project.json"))
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, manifestPath, string(manifest))
	t.Chdir(root)
	readonly := "file:org.sqlite?mode=ro"
	check(readonly, writerFirst)
	var stdout, stderr bytes.Buffer
	if code := Run(t.Context(), []string{"exec", "--json", "--project", root, "--db", readonly, "System.debug([SELECT count() FROM Fern_Mpr__c]);"}, &stdout, &stderr); code != 0 {
		t.Fatalf("unchanged read-only exec exited %d: %s%s", code, stdout.String(), stderr.String())
	}
	checkStored(readerFirst, "")

	var committed storage.ID
	restore := setDBOpenAfterLoadHookForTesting(func() {
		store, err := storage.OpenSQLite(db)
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		org, err := store.Load()
		if err != nil {
			t.Fatal(err)
		}
		engine := dml.NewEngine(&org)
		results := engine.Insert([]storage.Record{{Object: "Account", Fields: map[string]storage.Value{"Name": storage.StringValue("Concurrent")}}})
		if len(results) != 1 || !results[0].Success {
			t.Fatalf("concurrent insert = %#v", results)
		}
		committed = results[0].ID
		if err := store.Save(org); err != nil {
			t.Fatal(err)
		}
	})
	defer restore()
	check(db, writerFirst)
	restore()
	if committed == "" {
		t.Fatal("concurrent writer did not run")
	}
	checkStored(writerFirst, committed)
	check(db, writerFirst)
	check(readonly, writerFirst)

	// An actual schema rebind also carries the currently declared order.
	writeTestFile(t, manifestPath, string(historical))
	writeTestFile(t, filepath.Join(root, "force-app", "main", "default", "objects", "Fern_Mpr__c", "fields", "Rebind__c.field-meta.xml"),
		`<CustomField xmlns="http://soap.sforce.com/2006/04/metadata"><fullName>Rebind__c</fullName><label>Rebind</label><type>Text</type><length>80</length></CustomField>`)
	check(db, readerFirst)
	checkStored(readerFirst, committed)
}
