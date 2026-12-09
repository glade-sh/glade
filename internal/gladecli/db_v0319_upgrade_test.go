package gladecli

import (
	"database/sql"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
)

func TestDBUpgradeFromV0319PreservesLinkedRecordsAndMetadata(t *testing.T) {
	const fixture = "testdata/v0319-upgrade"
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(fixture, "project"))); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "org.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	dump, err := os.ReadFile(filepath.Join(fixture, "state.sql"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(dump)); err != nil {
		t.Fatal(err)
	}
	// The original host directory and its filesystem identity are local to a checkout.
	if _, err := db.Exec("insert into org_meta values ('glade.project.root', ?)", root); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`update org_meta set value = json_set(value, '$.projectFlowRootId', ?) where key = 'glade.org.metadata'`, localProjectRootID(root)); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(fixture, "queries.json"))
	if err != nil {
		t.Fatal(err)
	}
	var legacy []dbQueryJSON
	if err := json.Unmarshal(data, &legacy); err != nil || len(legacy) != 3 {
		t.Fatalf("read three v0.3.19 query results: %v", err)
	}
	run := dbUpgradeRunner(t, root, path)
	checkRows := func() {
		t.Helper()
		for _, want := range legacy {
			var got dbQueryJSON
			decodeCLIEnvelopeData(t, run("query", "--json", want.Query), "db query", &got)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s changed across upgrade: got %+v, want %+v", want.Query, got.Records, want.Records)
			}
		}
	}
	accountSequence := func() int {
		t.Helper()
		var sequence int
		if err := db.QueryRow("select sequence from id_sequences where object_name = 'Account'").Scan(&sequence); err != nil {
			t.Fatal(err)
		}
		return sequence
	}
	before := accountSequence()
	checkRows()

	writeTestFile(t, filepath.Join(root, "force-app/main/default/objects/Parcel__c/fields/Note__c.field-meta.xml"),
		`<CustomField><fullName>Note__c</fullName><label>Note</label><type>Text</type><length>80</length></CustomField>`)
	var parcel dbDescribeObjectJSON
	decodeCLIEnvelopeData(t, run("describe", "--json", "Parcel__c"), "db describe", &parcel)
	byName := make(map[string]dbDescribeFieldJSON)
	for _, field := range parcel.Fields {
		byName[field.Name] = field
	}
	if lookup := byName["Account__c"]; lookup.Type != "REFERENCE" || !slices.Equal(lookup.ReferenceTo, []string{"Account"}) {
		t.Fatalf("Parcel account lookup after refresh: %+v", lookup)
	}
	if weight := byName["Weight__c"]; weight.Type != "DECIMAL" || weight.DisplayType != "DOUBLE" {
		t.Fatalf("Parcel weight after refresh: %+v", weight)
	}
	if byName["Note__c"].Type != "STRING" {
		t.Fatal("schema refresh did not add the Parcel note")
	}
	if got := accountSequence(); got != before {
		t.Fatalf("Account sequence after refresh = %d, want %d", got, before)
	}
	if err := runExec(t.Context(), []string{"--project", root, "--db", path, "--json", "insert new Account(Name = 'After upgrade');"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	var added dbQueryJSON
	decodeCLIEnvelopeData(t, run("query", "--json", "SELECT Id FROM Account WHERE Name = 'After upgrade'"), "db query", &added)
	if added.TotalSize != 1 || len(added.Records) != 1 || added.Records[0]["Id"] == nil {
		t.Fatal("new Account did not survive reopen")
	}
	if got := accountSequence(); got != before+1 {
		t.Fatalf("Account sequence after insert = %d, want %d", got, before+1)
	}
	checkRows()
}
