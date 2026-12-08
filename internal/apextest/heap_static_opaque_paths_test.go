package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

// The strict static heap snapshot is kept across statements until a write can
// reach it. Each method warms with statics in place, then writes statics
// through a path that runs code or engine writes outside the statement:
// triggers, DML on static records (with and without a trigger), Type.forName
// and newInstance, Comparable.compareTo during sort and custom iterators.
// Callbacks write static records through a local alias, and the loops index
// statics with constant bounds: a store through a static name or a call on a
// static collection would drop the snapshot on its own and hide the path. Every heap measurement is compared with a full walk, which panics on a
// mismatch.
func TestStrictHeapStaticSnapshotOpaquePaths(t *testing.T) {
	defer vm.SetHeapFullWalkVerification(true, false)()
	const api = "62.0"
	// Early acts within the first heapAccountDeferStatements checks of the
	// scope, where the static snapshot prices the statics; late acts after
	// them, where the heap account does.
	warm := map[string]string{
		"Early": `for (Integer i = 0; i < 4; i++) { Account w = H.rows[i]; }`,
		"Late":  `for (Integer i = 0; i < 48; i++) { Account w = H.rows[Math.mod(i, 40)]; }`,
	}
	after := `for (Integer i = 0; i < 8; i++) { Account w = H.rows[i]; } System.assert(Limits.getHeapSize() > 0);`
	methods := map[string]string{
		"triggerOnLocal":   `insert new Account(Name = 'local row');`,
		"dmlStaticRows":    `insert H.rows; update H.rows; System.assertNotEquals(null, H.rows[0].Id);`,
		"dmlStaticPart":    `List<Account> part = new List<Account>{ H.rows[0], H.rows[1] }; insert part; H.rows[1].Name = 'renamed after insert';`,
		"dmlPartialStatic": `Database.SaveResult[] r = Database.insert(H.rows, false); System.assert(r[0].isSuccess());`,
		"dmlUpsertDelete":  `upsert H.rows; delete H.rows[2]; undelete H.rows[2];`,
		"dmlNoTrigger":     `insert H.contacts; System.assertNotEquals(null, H.contacts[0].Id); H.contacts[0].LastName = 'changed after insert'; update H.contacts; delete H.contacts[1]; undelete H.contacts[1];`,
		"dmlNoTriggerPart": `Database.SaveResult[] r = Database.insert(H.contacts, false); System.assert(r[0].isSuccess()); Database.upsert(H.contacts, false);`,
		"forNameNew":       `Object made = Type.forName('Maker').newInstance(); Type t = Type.forName('Maker'); Object again = t.newInstance(); System.assertNotEquals(null, H.rows[0].Description);`,
		"comparableSort":   `List<Rank> ranks = new List<Rank>(); for (Integer i = 9; i >= 0; i--) { ranks.add(new Rank(i)); } ranks.sort(); System.assertNotEquals(null, H.rows[1].Description);`,
		"staticSort":       `for (Integer i = 9; i >= 0; i--) { H.ranks.add(new Rank(i)); } H.ranks.sort(); System.assertEquals(0, H.ranks[0].v);`,
		"iterableFor":      `Integer s = 0; for (Integer x : new Walk()) { s += x; } System.assertEquals(10, s); System.assertNotEquals(null, H.rows[4].Description);`,
		"iteratorLoop":     `Iterator<Integer> it = new Walk().iterator(); while (it.hasNext()) { it.next(); } System.assertNotEquals(null, H.rows[4].Description);`,
	}
	body := ""
	for name, action := range methods {
		for when, loop := range warm {
			body += `@IsTest static void ` + name + when + `() { H.seed(); ` + loop + ` ` + action + ` ` + after + ` }` + "\n"
		}
	}
	root := gapNeighborProject(t, api, map[string]string{
		"classes/H.cls": `public class H {
  public static List<Account> rows = new List<Account>();
  public static List<Contact> contacts = new List<Contact>();
  public static Map<String, Object> cfg = new Map<String, Object>();
  public static List<String> log = new List<String>();
  public static List<Rank> ranks = new List<Rank>();
  public static void seed() { for (Integer i = 0; i < 40; i++) { rows.add(new Account(Name = 'Seed ' + i)); contacts.add(new Contact(LastName = 'Seed ' + i)); cfg.put('k' + i, 'v' + i); } }
}`,
		"classes/H.cls-meta.xml": gapClassMeta(api),
		"classes/Rank.cls": `public class Rank implements Comparable {
  public Integer v;
  public Rank(Integer v) { this.v = v; }
  public Integer compareTo(Object other) { Account a = H.rows[v]; a.Description = 'compared ' + v + ' with a padded entry'; return v - ((Rank) other).v; }
}`,
		"classes/Rank.cls-meta.xml": gapClassMeta(api),
		"classes/Walk.cls": `public class Walk implements Iterator<Integer>, Iterable<Integer> {
  Integer i = 0;
  public Boolean hasNext() { return i < 5; }
  public Integer next() { Account a = H.rows[i]; a.Description = 'walked ' + i + ' with a padded entry'; return i++; }
  public Iterator<Integer> iterator() { return this; }
}`,
		"classes/Walk.cls-meta.xml": gapClassMeta(api),
		"classes/Maker.cls": `public class Maker {
  public Maker() { Account a = H.rows[0]; a.Description = 'made by Type.forName with a padded entry'; }
}`,
		"classes/Maker.cls-meta.xml": gapClassMeta(api),
		"triggers/HTrg.trigger": `trigger HTrg on Account (before insert, after insert, before update, after update, before delete, after undelete) {
  Account a = H.rows[0];
  a.Description = 'trigger ' + Trigger.operationType + ' with a padded entry';
  if (Trigger.isBefore && Trigger.new != null) { for (Account r : Trigger.new) { r.Description = 'set by the before trigger with a long text'; } }
}`,
		"triggers/HTrg.trigger-meta.xml": gapTriggerMeta(api),
		"classes/HeapPaths.cls":          "@IsTest private class HeapPaths {\n" + body + "}",
		"classes/HeapPaths.cls-meta.xml": gapClassMeta(api),
	})
	report := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{"HeapPaths"}, NoDiskCache: true, Parallelism: 1, LimitMode: vm.LimitModeStrict})
	if s := report.Summary(); s.Total != 2*len(methods) || s.Passed != 2*len(methods) {
		for _, suite := range report.Suites {
			for _, c := range suite.Cases {
				if c.Problem != nil {
					t.Errorf("%s: %s %s", c.MethodName, c.Status, c.Problem.Message)
				}
			}
		}
		t.Fatalf("summary %+v, want %d passed", s, 2*len(methods))
	}
}
