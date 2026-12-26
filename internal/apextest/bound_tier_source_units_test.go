package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

// Two projects below one folder can have a class of one name. Each has its own
// statics, plain ones as well as properties whose getter fills a collection at
// its first use, and its code reads and writes its own. The interpreter and
// bound bodies answer alike, in a new runtime and in one that was kept.
func TestStaticsOfTwoSourceUnitsStayApart(t *testing.T) {
	const units = 2
	root := t.TempDir()
	var paths []string
	for unit := range units {
		base := filepath.Join(root, fmt.Sprintf("unit%d", unit))
		writeFile(t, filepath.Join(base, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
		first := 10 * (unit + 1)
		want := ""
		for i := 1; i <= 3; i++ {
			want += fmt.Sprintf("%d,%d,%d,%d,%d,%d,%d,%d,true,%d,%d,%d,%d,true,%d,%d;", first+4, first+2*i, 1+2*i, first, first+i, 1+i, first, 1+i, 1+i, first, 1+2*i, 2, 2, first)
		}
		want += fmt.Sprintf("%d,1,%d", first+5, first+7)
		test := fmt.Sprintf("Depot%dTest", unit)
		for name, body := range map[string]string{
			"Depot": strings.ReplaceAll(`public class Depot {
	private static Integer rank = FIRST;
	public static Integer shown = FIRST;
	private Integer count = FIRST;
	public Integer up() { count++; count += 1; return count; }
	private static List<Integer> source = new List<Integer>{ FIRST };
	public static Integer seen { get; set; }
	private static List<Integer> rows { get { if (rows == null) { rows = new List<Integer>{ FIRST }; } return rows; } set; }
	private static Set<Integer> keys { get { if (keys == null) { keys = new Set<Integer>{ FIRST }; } return keys; } set; }
	private static Map<String, Integer> byName { get { if (byName == null) { byName = new Map<String, Integer>{ 'first' => FIRST }; } return byName; } set; }
	private List<Integer> ownRows { get { if (ownRows == null) { ownRows = source; } return ownRows; } set; }
	private Set<Integer> ownKeys { get { if (ownKeys == null) { ownKeys = new Set<Integer>{ FIRST }; } return ownKeys; } set; }
	private Map<String, Integer> ownByName { get { if (ownByName == null) { ownByName = new Map<String, Integer>{ 'first' => FIRST }; } return ownByName; } set; }
	public static String told() {
		String out = '';
		for (Integer i = 0; i < 3; i++) {
			rank++;
			rank += 1;
			source.add(i);
			seen = (seen == null ? FIRST : seen) + 1;
			rows.add(i);
			keys.add(100 + i);
			byName.put('k' + i, i);
			Depot one = new Depot();
			one.ownRows.add(i);
			one.ownKeys.add(100 + i);
			one.ownByName.put('k', i);
			one.up();
			out += one.up() + ',' + rank + ',' + source.size() + ',' + source[0] + ',' + seen + ',' + rows.size() + ',' + rows[0] + ',' + keys.size() + ',' + keys.contains(FIRST)
				+ ',' + byName.size() + ',' + byName.get('first') + ',' + one.ownRows.size() + ',' + one.ownKeys.size() + ',' + one.ownKeys.contains(FIRST) + ',' + one.ownByName.size() + ',' + one.ownByName.get('first') + ';';
		}
		source = new List<Integer>{ FIRST + 5 };
		rank = FIRST + 7;
		return out + source[0] + ',' + source.size() + ',' + rank;
	}
}`, "FIRST", fmt.Sprint(first)),
			test: fmt.Sprintf(`@IsTest private class %s {
	@IsTest static void first() { System.assertEquals('%[2]s', Depot.told()); }
	@IsTest static void again() { System.assertEquals('%[2]s', Depot.told()); }
	@IsTest static void onceMore() { System.assertEquals('%[2]s', Depot.told()); }
	@IsTest static void outside() {
		Integer sum = 0;
		for (Integer i = 0; i < 3; i++) { Depot.shown++; Depot.shown += 1; sum += Depot.shown; }
		System.assertEquals(%[3]d, sum);
		System.assertEquals(%[4]d, Depot.shown);
	}
}`, test, want, 3*first+12, first+6),
		} {
			path := filepath.Join(base, "force-app", "classes", name+".cls")
			writeFile(t, path, body)
			paths = append(paths, path)
		}
	}
	index := typesys.Build(project.Project{Root: root, SourceAPIVersion: "67.0", ApexFiles: paths}, schema.Schema{})
	for _, bound := range []bool{false, true} {
		for _, checks := range []bool{false, true} {
			t.Run(fmt.Sprintf("bound %t, checks %t", bound, checks), func(t *testing.T) {
				defer vm.SetBoundTier(bound)()
				defer vm.SetTypeContextVerification(checks)()
				for _, run := range []struct {
					name    string
					options Options
				}{
					{"new", Options{NoDiskCache: true, Parallelism: 1}},
					{"built with the cache", Options{Parallelism: 1}},
					{"kept in memory", Options{Parallelism: 1}},
					{"kept on the disk", Options{Parallelism: 1}},
					{"kept, four workers", Options{Parallelism: 4, ParallelMethods: true, RestoredRuntimeMultiWorker: true}},
				} {
					if run.name != "kept in memory" {
						InvalidateRuntimeCaches()
					}
					result := Run(index, run.options)
					if got := result.Summary(); got.Total != 4*units || got.Passed != 4*units {
						t.Errorf("%s: %d of %d pass: %s", run.name, got.Passed, got.Total, firstRunProblem(result))
					}
				}
			})
		}
	}
}
