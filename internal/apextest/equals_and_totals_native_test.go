package apextest

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// observedRows maps each API and id of an org.tsv to its outcomes in order.
func observedRows(t *testing.T, dir, header string) map[string]map[string][]string {
	t.Helper()
	rows := map[string]map[string][]string{}
	for _, row := range readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), header) {
		if rows[row[1]] == nil {
			rows[row[1]] = map[string][]string{}
		}
		rows[row[1]][row[0]] = append(rows[row[1]][row[0]], strings.TrimSpace(row[5]))
	}
	return rows
}

// capturedProject copies the metadata of a capture. api is the version of the
// classes and triggers that have none of their own.
func capturedProject(t *testing.T, from, api string) string {
	t.Helper()
	root := t.TempDir()
	err := filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(root, "force-app/main/default", rel)
		writeFile(t, target, string(body))
		if _, err := os.Stat(path + "-meta.xml"); err == nil {
			return nil
		}
		if kind := map[string]string{".cls": "ApexClass", ".trigger": "ApexTrigger"}[filepath.Ext(path)]; kind != "" {
			writeFile(t, target+"-meta.xml", `<`+kind+` xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></`+kind+`>`)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// The permission set that the capture assigned.
	if config, err := os.ReadFile(filepath.Join(from, "../../../glade.yml")); err == nil {
		writeFile(t, filepath.Join(root, "glade.yml"), string(config))
	}
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
	return root
}

// compareObserved compares the failed assertion of each test with its row.
func compareObserved(t *testing.T, root string, want map[string][]string) {
	t.Helper()
	run := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1})
	for _, excluded := range run.ExcludedClasses {
		t.Fatalf("%s line %d: %s", excluded.ClassName, excluded.Line, excluded.Message)
	}
	seen := 0
	for _, suite := range run.Suites {
		for _, c := range suite.Cases {
			id, got := c.ClassName+"."+c.MethodName, "passed"
			if c.Problem != nil {
				got = strings.TrimSpace(strings.TrimPrefix(c.Problem.Message, "Assertion Failed: "))
			}
			seen++
			if len(want[id]) != 1 || got != want[id][0] {
				t.Errorf("NATIVE %s\nwant %q\ngot  %q", id, want[id], got)
			}
		}
	}
	if seen != len(want) {
		t.Errorf("%d tests ran for %d rows", seen, len(want))
	}
}

const observedTestHeader = "id,api,route,compiled,success,outcome,class_api,trigger_api"

// A comparison, contains and a Set never call equals(MyClass), whatever the
// versions of the class and of the code that compares, also below API 50.
//
// NATIVE typed_equals_versions/org.tsv istest 49.0, 50.0, 62.0, 68.0
func TestTypedEqualsVersionsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/typed_equals_versions"
	want := map[string][]string{}
	for _, rows := range observedRows(t, dir, observedTestHeader) {
		for id, outcomes := range rows {
			want[id] = outcomes
		}
	}
	inBothTiers(t, func(t *testing.T) { compareObserved(t, capturedProject(t, dir, "68.0"), want) })
}

// Automation changes a summed amount: the middle object and the top object of
// two totals have one turn each, after all of it and with the final value, which
// keeps the decimal place that a flow gives it.
//
// NATIVE summary_three_levels/org.tsv istest 50.0, 62.0, 67.0, 68.0
func TestSummaryThreeLevelsNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/summary_three_levels"
	rows := observedRows(t, dir, observedTestHeader)
	for api, want := range rows {
		t.Run(api, func(t *testing.T) {
			compareObserved(t, capturedProject(t, dir+"/force-app/main/default", api), want)
		})
	}
}

// Each transaction of a real job calls hashCode twice for each key of a Map and
// each member of a Set before its first line, and equals not at all.
//
// NATIVE job_map_keys/org.tsv saved 50.0, 62.0, 67.0, 68.0
func TestJobMapKeysNativeConformance(t *testing.T) {
	const dir = "testdata/conformance/job_map_keys"
	native := observedRows(t, dir, "id,api,route,compiled,success,outcome")
	inBothTiers(t, func(t *testing.T) {
		for api, rows := range native {
			root := capturedProject(t, dir+"/force-app/main/default", api)
			index := loadTestIndex(t, root)
			for id, source := range map[string]string{
				"queueable queue0": "System.enqueueJob(new RtQueue(1));",
				"batch batch":      "Database.executeBatch(new RtBatch(), 1);",
			} {
				t.Run(api+"/"+id, func(t *testing.T) {
					org, err := OrgFromIndexWithConfiguredPermissions(index)
					if err != nil {
						t.Fatal(err)
					}
					org.APIVersion = api
					runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
					var machine *vm.VM
					result, err := runAnonymousObservationWithMachine(t, runner, index, source, api, &machine)
					if err != nil {
						t.Fatal(err)
					}
					if err := machine.DrainAsync(&result); err != nil {
						t.Fatal(err)
					}
					var got []string
					for _, record := range machine.Org.Objects["RtObj__c"].Records {
						got = append(got, record.Fields["Say__c"].String)
					}
					want := slices.Clone(rows[id])
					slices.Sort(got)
					slices.Sort(want)
					if !slices.Equal(got, want) {
						t.Errorf("NATIVE job_map_keys %s %s\nwant %q\ngot  %q", id, api, want, got)
					}
				})
			}
		}
	})
}

// A collection counts once however many fields hold it, wherever it is in the
// job, and also with a hashCode of a parent class. A transient field is not part
// of the job. No row has a hashCode that throws there: the job runs, as in 0.5.5.
func TestJobKeysAreHashedOncePerCollection(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"67.0"}`)
	for name, source := range map[string]string{
		"Tag": `public virtual class Tag {
	public static List<String> log = new List<String>();
	public String name;
	public Boolean fails = false;
	public Tag(String name) { this.name = name; }
	public Integer hashCode() { log.add(name); if (fails) { throw new IllegalArgumentException('no hash'); } return name.hashCode(); }
	public Boolean equals(Object o) { log.add('equals'); return o instanceof Tag && ((Tag) o).name == name; }
}`,
		"SubTag": `public class SubTag extends Tag { public SubTag(String name) { super(name); } }`,
		"Holder": `public class Holder { public Map<String, Set<Tag>> inner = new Map<String, Set<Tag>>(); }`,
		"Work": `public class Work implements Queueable {
	Set<Tag> a = new Set<Tag>();
	Object again;
	List<Holder> holders = new List<Holder>{ new Holder() };
	transient Set<Tag> gone = new Set<Tag>{ new Tag('transient') };
	Map<Id, List<Account>> records = new Map<Id, List<Account>>();
	Map<String, Tag> values = new Map<String, Tag>{ 'x' => new Tag('value') };
	public Work(Boolean fails) {
		Tag one = new Tag('one'), two = new Tag('two');
		a.add(one); a.add(two); again = a;
		holders[0].inner.put('k', new Set<Tag>{ new SubTag('sub') });
		one.fails = fails;
		Tag.log.clear();
	}
	public void execute(QueueableContext c) {
		System.debug('LOG ' + String.join(Tag.log, ' '));
	}
}`,
	} {
		writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls"), source)
	}
	index := loadTestIndex(t, root)
	inBothTiers(t, func(t *testing.T) {
		for _, fails := range []string{"false", "true"} {
			org := orgFromIndex(index)
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			var machine *vm.VM
			result, err := runAnonymousObservationWithMachine(t, runner, index, "System.enqueueJob(new Work("+fails+"));", "67.0", &machine)
			if err != nil {
				t.Fatal(err)
			}
			if err := machine.DrainAsync(&result); err != nil {
				t.Fatal(err)
			}
			if want := []string{"LOG one two one two sub sub"}; !slices.Equal(result.Debug, want) {
				t.Errorf("fails %s: %q, want %q", fails, result.Debug, want)
			}
		}
	})
}
