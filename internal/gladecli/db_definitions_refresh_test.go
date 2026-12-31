package gladecli

import (
	"bufio"
	"bytes"
	"database/sql"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// definitionsDB is a database with records whose project then changed its
// length, rule, labels and metadata records, but no object or field. An empty
// fingerprint makes it one of an earlier release.
func definitionsDB(t *testing.T, earlierRelease bool) (*devReloadProject, string) {
	t.Helper()
	p := newDevReloadProject(t, "first")
	path := filepath.Join(filepath.Dir(p.root), "org.sqlite")
	run := p.start(path)
	run.insert("Item__c", `{"Name":"kept","Note__c":"abc"}`)
	gone := run.insert("Item__c", `{"Name":"binned","Note__c":"abc"}`)
	run.call("DELETE", "/sobjects/Item__c/"+gone, "")
	if err := run.handler.Close(); err != nil {
		t.Fatal(err)
	}
	if earlierRelease {
		db := openDefinitionsSQL(t, path)
		if _, err := db.Exec("delete from org_meta where key = 'glade.project.definitionFingerprint'"); err != nil {
			t.Fatal(err)
		}
	}
	p.write(reloadStates()["facets"])
	return p, path
}

func openDefinitionsSQL(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// dumpDB returns every stored row by table and key.
func dumpDB(t *testing.T, path string) map[string]string {
	t.Helper()
	db := openDefinitionsSQL(t, path)
	defer db.Close()
	out := map[string]string{}
	for table, columns := range map[string]string{
		"org_meta": "key, value", "object_definitions": "name, definition_json",
		"records": "object_name || '/' || id, record_json", "id_sequences": "object_name, sequence",
	} {
		rows, err := db.Query("select " + columns + " from " + table)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var key, value string
			if err := rows.Scan(&key, &value); err != nil {
				t.Fatal(err)
			}
			out[table+":"+key] = value
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		_ = rows.Close()
	}
	return out
}

func definitionsOf(org storage.OrgState) string {
	greeting := ""
	for _, label := range org.Metadata.Labels {
		if label.Name == "Greeting" {
			greeting = label.Value
		}
	}
	values := []string{}
	for _, row := range org.Objects["Conf__mdt"].Records {
		values = append(values, row.Fields["Value__c"].String)
	}
	slices.Sort(values)
	definition := org.Objects["Item__c"].Definition
	return fmt.Sprintf("%d %d %s %s", definition.Fields["Note__c"].Length, len(definition.ValidationRules), greeting, strings.Join(values, ","))
}

const (
	oldDefinitions = "20 0 hello first"
	newDefinitions = "5 1 good day added,second"
)

func TestDBDefinitionsRefreshKeepsSavedState(t *testing.T) {
	for _, earlier := range []bool{true, false} {
		p, path := definitionsDB(t, earlier)
		before := dumpDB(t, path)
		store, org, err := openDBStore(io.Discard, path, p.root)
		if err != nil {
			t.Fatal(err)
		}
		_ = store.Close()
		if got := definitionsOf(org); got != newDefinitions {
			t.Errorf("earlier release %t: definitions = %s, want %s", earlier, got, newDefinitions)
		}
		after := dumpDB(t, path)
		for _, key := range slices.Sorted(maps.Keys(before)) {
			saved := strings.HasPrefix(key, "records:") && !strings.HasPrefix(key, "records:Conf__mdt/") || strings.HasPrefix(key, "id_sequences:") && key != "id_sequences:Conf__mdt"
			if saved && after[key] != before[key] {
				t.Errorf("earlier release %t: %s changed\n from %.300s\n to   %.300s", earlier, key, before[key], after[key])
			}
		}
		// The next open finds nothing to do.
		store, _, err = openDBStore(io.Discard, path, p.root)
		if err != nil {
			t.Fatal(err)
		}
		_ = store.Close()
		if again := dumpDB(t, path); !maps.Equal(after, again) {
			t.Errorf("earlier release %t: the second open wrote to the database", earlier)
		}
	}
}

// A refresh that stops at any table leaves every row as it was, and the
// database opens with its older definitions.
func TestDBDefinitionsRefreshInterrupted(t *testing.T) {
	p, path := definitionsDB(t, true)
	for _, table := range []string{"org_meta", "object_definitions", "records", "id_sequences"} {
		db := openDefinitionsSQL(t, path)
		var rows int
		if err := db.QueryRow("select count(*) from " + table).Scan(&rows); err != nil || rows == 0 {
			t.Fatalf("%s has %d rows, %v", table, rows, err)
		}
		// Fail at the last of the old number of rows, after the deletes.
		if _, err := db.Exec(fmt.Sprintf("create trigger stop_refresh before insert on %s when (select count(*) from %s) >= %d begin select raise(abort, 'stopped'); end", table, table, rows/2)); err != nil {
			t.Fatal(err)
		}
		before := dumpDB(t, path)
		store, org, err := openDBStore(io.Discard, path, p.root)
		if err != nil {
			t.Fatalf("stopped at %s, the database does not open: %v", table, err)
		}
		_ = store.Close()
		if got := definitionsOf(org); got != oldDefinitions {
			t.Errorf("stopped at %s: definitions = %s, want %s", table, got, oldDefinitions)
		}
		if !maps.Equal(before, dumpDB(t, path)) {
			t.Errorf("stopped at %s, the database changed", table)
		}
		if _, err := db.Exec("drop trigger stop_refresh"); err != nil {
			t.Fatal(err)
		}
	}
	store, org, err := openDBStore(io.Discard, path, p.root)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if got := definitionsOf(org); got != newDefinitions {
		t.Errorf("after the interruptions: definitions = %s, want %s", got, newDefinitions)
	}
}

// Several processes open one database of an earlier release at the same time.
func TestDBDefinitionsRefreshInTwoProcesses(t *testing.T) {
	if path := os.Getenv("GLADE_TEST_DEFINITIONS_DB"); path != "" {
		// Both processes are loaded before either opens.
		fmt.Println("ready")
		if _, err := bufio.NewReader(os.Stdin).ReadString('\n'); err != nil {
			t.Fatal(err)
		}
		store, org, err := openDBStore(io.Discard, path, os.Getenv("GLADE_TEST_DEFINITIONS_PROJECT"))
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		fmt.Printf("definitions %s records %d\n", definitionsOf(org), len(org.Objects["Item__c"].Records))
		return
	}
	p, path := definitionsDB(t, true)
	before := dumpDB(t, path)
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	type child struct {
		cmd   *exec.Cmd
		input io.WriteCloser
		out   *bufferedChild
	}
	var children []child
	for range 3 {
		cmd := exec.Command(binary, "-test.run=^TestDBDefinitionsRefreshInTwoProcesses$")
		cmd.Env = append(os.Environ(), shardSelectorEnv+"=", "GLADE_TEST_DEFINITIONS_DB="+path, "GLADE_TEST_DEFINITIONS_PROJECT="+p.root)
		input, err := cmd.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		out := &bufferedChild{ready: make(chan struct{})}
		cmd.Stdout, cmd.Stderr = out, out
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		children = append(children, child{cmd, input, out})
	}
	for _, c := range children {
		<-c.out.ready
	}
	for _, c := range children {
		if _, err := io.WriteString(c.input, "go\n"); err != nil {
			t.Error(err)
		}
	}
	for _, c := range children {
		if err := c.cmd.Wait(); err != nil {
			t.Errorf("%v: %s", err, c.out.text.String())
		}
		if want := "definitions " + newDefinitions + " records 2\n"; !strings.Contains(c.out.text.String(), want) {
			t.Errorf("a process saw %q, want %q", c.out.text.String(), want)
		}
	}
	after := dumpDB(t, path)
	for key, value := range before {
		if strings.HasPrefix(key, "records:Item__c/") && after[key] != value {
			t.Errorf("%s changed", key)
		}
	}
}

// bufferedChild closes ready at the first output of a child process.
type bufferedChild struct {
	text  bytes.Buffer
	ready chan struct{}
}

func (b *bufferedChild) Write(p []byte) (int, error) {
	if b.text.Len() == 0 {
		close(b.ready)
	}
	return b.text.Write(p)
}

// Commands that only read answer with the current definitions and write
// nothing. A file that cannot be written opens for every command.
func TestDBDefinitionsReadWithoutWrite(t *testing.T) {
	p, path := definitionsDB(t, true)
	before := dumpDB(t, path)
	run := func(dsn string, args ...string) string {
		t.Helper()
		var stdout, stderr bytes.Buffer
		args = append(args, "--project", p.root, "--db", dsn)
		if code := Run(t.Context(), args, &stdout, &stderr); code != 0 {
			t.Fatalf("glade %s: exit %d: %s", strings.Join(args, " "), code, stderr.String())
		}
		return stdout.String()
	}
	for _, dsn := range []string{path, "file:" + filepath.ToSlash(path) + "?mode=ro"} {
		if got := run(dsn, "db", "query", "--json", "SELECT Value__c FROM Conf__mdt ORDER BY Value__c"); !strings.Contains(got, "second") {
			t.Errorf("%s: db query has the older record: %s", dsn, got)
		}
		run(dsn, "db", "inspect")
		run(dsn, "db", "export")
		run(dsn, "db", "describe", "--json", "Item__c")
		run(dsn, "exec", "System.assertEquals('good day', System.Label.Greeting);", "--dry-run")
		if !maps.Equal(before, dumpDB(t, path)) {
			t.Fatalf("%s: a reading command wrote to the database", dsn)
		}
	}
	// A command that could save keeps the older definitions here, as 0.5.5 did.
	run("file:"+filepath.ToSlash(path)+"?mode=ro", "exec", "System.assertEquals(1, [SELECT COUNT() FROM Item__c]);")
	if !maps.Equal(before, dumpDB(t, path)) {
		t.Error("exec on a read-only file changed it")
	}
}

func TestDBRefreshKeepsWrittenFeatureParameters(t *testing.T) {
	parameters := func(up, down string) storage.OrgState {
		org := storage.NewOrgState()
		org.Metadata.FeatureParameters = []storage.FeatureParameterMetadata{
			{Name: "Used", Type: "Integer", DataflowDirection: "SubscriberToLmo", Value: up},
			{Name: "Limit", Type: "Integer", DataflowDirection: "LmoToSubscriber", Value: down},
		}
		return org
	}
	project := parameters("0", "20")
	refreshed := project
	keepDBFeatureParameterValues(&refreshed, parameters("7", "10"))
	if got := refreshed.Metadata.FeatureParameters; got[0].Value != "7" || got[1].Value != "20" {
		t.Errorf("parameters = %+v", got)
	}
	if project.Metadata.FeatureParameters[0].Value != "0" {
		t.Error("the project was changed in place")
	}
}

// Every command that goes on with older definitions says so once, with the
// reason, and keeps the records that stand in the way.
func TestDBSaysThatItKeepsOlderDefinitions(t *testing.T) {
	for name, block := range map[string]func(*testing.T, *devReloadProject, string){
		"records of an undeclared object": func(t *testing.T, _ *devReloadProject, path string) {
			db := openDefinitionsSQL(t, path)
			for _, statement := range []string{
				`insert into object_definitions(name, definition_json) values('Local__c', '{"apiName":"Local__c","label":"Local","keyPrefix":"a99","fields":{"Name":{"apiName":"Name","type":"string"}}}')`,
				`insert into records(object_name, id, record_json) values('Local__c', 'a99000000000001', '{"id":"a99000000000001","object":"Local__c","fields":{"Name":{"kind":"string","string":"mine"}}}')`,
			} {
				if _, err := db.Exec(statement); err != nil {
					t.Fatal(err)
				}
			}
		},
		"Note__c.field-meta.xml": func(t *testing.T, p *devReloadProject, _ string) {
			writeTestFile(t, filepath.Join(p.root, "force-app/main/default/objects/Item__c/fields/Note__c.field-meta.xml"), "<Broken")
		},
		"CustomLabels.labels-meta.xml": func(t *testing.T, p *devReloadProject, _ string) {
			writeTestFile(t, filepath.Join(p.root, "force-app/main/default/labels/CustomLabels.labels-meta.xml"), "<Broken")
		},
		"Admin.profile-meta.xml": func(t *testing.T, p *devReloadProject, _ string) {
			// The loader skips a broken profile. Nothing may be taken out of
			// the database beside it, here a label.
			writeTestFile(t, filepath.Join(p.root, "force-app/main/default/profiles/Admin.profile-meta.xml"), "<Broken")
			writeTestFile(t, filepath.Join(p.root, "force-app/main/default/labels/CustomLabels.labels-meta.xml"), reloadLabels(map[string]string{"Added": "new"}))
		},
		"One.md-meta.xml": func(t *testing.T, p *devReloadProject, _ string) {
			writeTestFile(t, filepath.Join(p.root, "force-app/main/default/customMetadata/Conf.One.md-meta.xml"), "<Broken")
		},
	} {
		t.Run(name, func(t *testing.T) {
			p, path := definitionsDB(t, true)
			block(t, p, path)
			before := dumpDB(t, path)
			for _, args := range [][]string{
				{"db", "query", "--json", "SELECT Name FROM Item__c"}, {"db", "inspect"}, {"db", "export"},
			} {
				var stdout, stderr bytes.Buffer
				if code := Run(t.Context(), append(args, "--project", p.root, "--db", path), &stdout, &stderr); code != 0 {
					t.Fatalf("%v: exit %d: %s", args, code, stderr.String())
				}
				want := name
				if strings.HasPrefix(name, "records") {
					want = "Local__c (1)"
				}
				if got := stderr.String(); strings.Count(got, "keeps its older objects") != 1 || !strings.Contains(got, want) {
					t.Errorf("%v: stderr = %q, want one warning with %q", args, got, want)
				}
			}
			store, org, err := openDBStore(io.Discard, path, p.root)
			if err != nil {
				t.Fatal(err)
			}
			_ = store.Close()
			if got := definitionsOf(org); got != oldDefinitions {
				t.Errorf("definitions = %s, want %s", got, oldDefinitions)
			}
			if !maps.Equal(before, dumpDB(t, path)) {
				t.Error("the database changed")
			}
		})
	}
}

// What Apex saved in a feature parameter outlives a file that cannot be read.
func TestDBBrokenFeatureParameterKeepsItsSavedValue(t *testing.T) {
	p := newDevReloadProject(t, "first")
	db := filepath.Join(filepath.Dir(p.root), "org.sqlite")
	path := filepath.Join(p.root, "force-app/main/default/featureParameters/Used.featureParameterInteger-meta.xml")
	good := `<FeatureParameterInteger xmlns="http://soap.sforce.com/2006/04/metadata"><dataflowDirection>SubscriberToLmo</dataflowDirection><masterLabel>Used</masterLabel><value>0</value></FeatureParameterInteger>`
	run := func(source string) string {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if code := Run(t.Context(), []string{"exec", source, "--project", p.root, "--db", db}, &stdout, &stderr); code != 0 {
			t.Fatalf("exec %s: exit %d: %s%s", source, code, stdout.String(), stderr.String())
		}
		return stderr.String()
	}
	const seven = "System.assertEquals(7, FeatureManagement.checkPackageIntegerValue('Used'));"
	writeTestFile(t, path, good)
	run("FeatureManagement.setPackageIntegerValue('Used', 7);")
	run(seven)
	for _, broken := range []string{"<Broken", strings.Replace(good, "<value>0<", "<value>none<", 1)} {
		writeTestFile(t, path, broken)
		if got := run("insert new Item__c(Name = 'beside');"); !strings.Contains(got, "Used.featureParameterInteger-meta.xml") {
			t.Errorf("no warning: %q", got)
		}
		writeTestFile(t, path, good)
		run(seven)
	}
}

// A new metadata type sorts before an old one with records. No two records
// share an ID then, whether its first record comes with it or later.
func TestDBNewMetadataTypeTakesNoStoredPrefix(t *testing.T) {
	const base = "force-app/main/default/"
	add := func(files map[string]string, name string, withRecord bool) map[string]string {
		files = maps.Clone(files)
		files[base+"objects/"+name+"__mdt/"+name+"__mdt.object-meta.xml"] = reloadMeta("CustomObject", "<label>"+name+"</label><pluralLabel>"+name+"s</pluralLabel><visibility>Public</visibility>")
		files[base+"objects/"+name+"__mdt/fields/Value__c.field-meta.xml"] = reloadText("Value__c", 40)
		if withRecord {
			files[base+"customMetadata/"+name+".One.md-meta.xml"] = reloadConf("of " + name)
		}
		return files
	}
	for name, steps := range map[string][]bool{"record later": {false, true}, "record at once": {true}} {
		t.Run(name, func(t *testing.T) {
			p := newDevReloadProject(t, "first")
			db := filepath.Join(filepath.Dir(p.root), "org.sqlite")
			first := maps.Clone(p.files)
			var org storage.OrgState
			open := func() {
				t.Helper()
				store, loaded, err := openDBStore(io.Discard, db, p.root)
				if err != nil {
					t.Fatal(err)
				}
				_ = store.Close()
				org = loaded
			}
			open()
			var kept storage.ID
			for id := range org.Objects["Conf__mdt"].Records {
				kept = id
			}
			for _, withRecord := range steps {
				p.write(add(first, "Alpha", withRecord))
				open()
			}
			if len(org.Objects["Alpha__mdt"].Records) != 1 || org.Objects["Conf__mdt"].Records[kept].Fields["Value__c"].String != "first" {
				t.Fatalf("records: %+v and %+v", org.Objects["Alpha__mdt"].Records, org.Objects["Conf__mdt"].Records)
			}
			holders := map[string]string{}
			for object, state := range org.Objects {
				for id := range state.Records {
					short := string(id)[:min(15, len(id))]
					if other, taken := holders[short]; taken {
						t.Errorf("%s and %s share the ID %s", other, object, short)
					}
					holders[short] = object
				}
				if prefix := state.Definition.KeyPrefix; strings.HasSuffix(object, "__mdt") {
					for id := range state.Records {
						if !strings.HasPrefix(string(id), prefix) {
							t.Errorf("%s has the prefix %s and the record %s", object, prefix, id)
						}
					}
				}
			}
		})
	}
}
