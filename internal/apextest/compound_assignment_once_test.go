package apextest

import (
	"fmt"
	"strings"
	"testing"
)

// What leads to the target of a compound assignment, of ++ and of -- runs once:
// the list, the index and the record before the field. Each form says how often
// the counted code ran and what the elements are afterwards.
//
// NATIVE IncT.ownOfStaticGetter IncT.recordFieldOfTheElementOfAGetter testdata/conformance/increment_of_a_list_element/org.tsv istest 50.0, 62.0, 67.0, 68.0
// NATIVE TurnCompoundT.listElement TurnCompoundT.fieldOfACall TurnCompoundT.indexIncremented testdata/conformance/receiver_then_argument/org.tsv istest 50.0, 62.0, 67.0, 68.0
func TestTargetOfACompoundAssignmentRunsOnce(t *testing.T) {
	const once = `public class Once {
	public static Integer hits = 0;
	public static List<Integer> counts; public static List<String> texts; public static List<Account> rows; public static List<Once> kept; public static Map<String, Account> byName; public static Map<String, List<Integer>> lists; public static List<List<Integer>> grid; public static Set<Integer> seen;
	public Integer n = 0; public List<Integer> own = new List<Integer>{ 1, 2, 3 }; public Once child; public Integer place = 0;
	public static List<Integer> asked { get { hits++; return counts; } }
	public static void begin() {
		hits = 0; counts = new List<Integer>{ 10, 20, 30 }; texts = new List<String>{ 'a', 'b', 'c' }; seen = new Set<Integer>();
		rows = new List<Account>{ new Account(NumberOfEmployees = 10, Name = 'a'), new Account(NumberOfEmployees = 20, Name = 'b'), new Account(NumberOfEmployees = 30, Name = 'c') };
		kept = new List<Once>{ new Once(), new Once(), new Once() }; byName = new Map<String, Account>{ 'x' => rows[0], 'y' => rows[1] };
		lists = new Map<String, List<Integer>>{ 'x' => counts }; grid = new List<List<Integer>>{ counts, new List<Integer>{ 7, 8 } };
	}
	public static Integer next() { return hits++; }
	public static Integer move(Account child, Account replacement) { child.Parent = replacement; return 5; }
	public static String key() { hits++; return hits == 1 ? 'x' : 'y'; }
	public static List<Integer> all() { hits++; return counts; }
	public static Once make() { hits++; return kept[hits - 1]; }
	public Integer step() { hits++; return place++; }
	public void ownIndex() { own[place++] += 5; }
	public void ownCall() { this.own[step()] += 5; }
	public static String say() {
		String out = hits + ' ' + counts + ' ' + String.join(texts, ','); for (Account a : rows) { out += ' ' + a.NumberOfEmployees + a.Name; } for (Once o : kept) { out += ' ' + o.n + o.own + o.place; }
		return out + ' ' + grid[1];
	}
}`
	// The start is: 0 (10, 20, 30) a,b,c 10a 20b 30c 0(1, 2, 3)0 0(1, 2, 3)0 0(1, 2, 3)0 (7, 8)
	type state struct{ hits, counts, texts, rows, kept, grid string }
	start := state{"0", "(10, 20, 30)", "a,b,c", "10a 20b 30c", "0(1, 2, 3)0 0(1, 2, 3)0 0(1, 2, 3)0", "(7, 8)"}
	forms := []struct {
		name, body string
		change     func(*state)
	}{
		{"indexIncremented", "Integer i = 0; Once.counts[i++] += 5; Once.hits = i;", func(s *state) { s.hits, s.counts = "1", "(15, 20, 30)" }},
		{"indexIncrementedBefore", "Integer i = 0; Once.counts[++i] += 5; Once.hits = i;", func(s *state) { s.hits, s.counts = "1", "(10, 25, 30)" }},
		{"localListIndexIncremented", "Integer i = 0; List<Integer> held = Once.counts; held[i++] += 5; held[i++] -= 5; Once.hits = i;", func(s *state) { s.hits, s.counts = "2", "(15, 15, 30)" }},
		{"loopOverAnIndex", "Integer i = 0; while (i < 3) { Once.counts[i++] *= 2; } Once.hits = i;", func(s *state) { s.hits, s.counts = "3", "(20, 40, 60)" }},
		{"indexCall", "Once.counts[Once.next()] += 5;", func(s *state) { s.hits, s.counts = "1", "(15, 20, 30)" }},
		{"indexCallText", "Once.texts[Once.next()] += 'z';", func(s *state) { s.hits, s.texts = "1", "az,b,c" }},
		{"indexAssigned", "Integer i = 0; Once.counts[i = i + 1] += 5; Once.hits = i;", func(s *state) { s.hits, s.counts = "1", "(10, 25, 30)" }},
		{"listCall", "Once.all()[1] += 5;", func(s *state) { s.hits, s.counts = "1", "(10, 25, 30)" }},
		{"listGetter", "Once.asked[1] += 5;", func(s *state) { s.hits, s.counts = "1", "(10, 25, 30)" }},
		{"listOfAMap", "Once.lists.get(Once.key())[1] += 5;", func(s *state) { s.hits, s.counts = "1", "(10, 25, 30)" }},
		{"listOfLists", "Once.grid[Once.next() + 1][0] += 5;", func(s *state) { s.hits, s.grid = "1", "(12, 8)" }},
		{"rowOfAnIndexCall", "Once.rows[Once.next()].NumberOfEmployees += 5;", func(s *state) { s.hits, s.rows = "1", "15a 20b 30c" }},
		{"rowOfAnIncrementedIndex", "Integer i = 0; Once.rows[i++].Name += 'z'; Once.hits = i;", func(s *state) { s.hits, s.rows = "1", "10az 20b 30c" }},
		{"rowOfAMap", "Once.byName.get(Once.key()).NumberOfEmployees -= 5;", func(s *state) { s.hits, s.rows = "1", "5a 20b 30c" }},
		{"fieldOfACall", "Once.make().n += 5;", func(s *state) { s.hits, s.kept = "1", "5(1, 2, 3)0 0(1, 2, 3)0 0(1, 2, 3)0" }},
		{"elementOfAFieldOfACall", "Once.make().own[0] += 5;", func(s *state) { s.hits, s.kept = "1", "0(6, 2, 3)0 0(1, 2, 3)0 0(1, 2, 3)0" }},
		{"elementOfAnElement", "Once.kept[Once.next()].own[1] += 5;", func(s *state) { s.hits, s.kept = "1", "0(1, 7, 3)0 0(1, 2, 3)0 0(1, 2, 3)0" }},
		{"ownFieldAsIndex", "Once.kept[0].ownIndex();", func(s *state) { s.kept = "0(6, 2, 3)1 0(1, 2, 3)0 0(1, 2, 3)0" }},
		{"ownMethodAsIndex", "Once.kept[0].ownCall();", func(s *state) { s.hits, s.kept = "1", "0(6, 2, 3)1 0(1, 2, 3)0 0(1, 2, 3)0" }},
		// EvalParent.moved reads the old parent and writes the sum to the new one.
		{"valueReplacesTheParent", "Once.rows[2].Parent = Once.rows[0]; Once.rows[2].Parent.NumberOfEmployees += Once.move(Once.rows[2], Once.rows[1]);", func(s *state) { s.rows = "10a 15b 30c" }},
		{"valueRunsOnceToo", "Once.counts[Once.next()] += Once.next();", func(s *state) { s.hits, s.counts = "2", "(11, 20, 30)" }},
		{"elementPlusPlus", "Once.counts[Once.next()]++;", func(s *state) { s.hits, s.counts = "1", "(11, 20, 30)" }},
		{"elementMinusMinusBefore", "Integer i = 0; --Once.counts[i++]; Once.hits = i;", func(s *state) { s.hits, s.counts = "1", "(9, 20, 30)" }},
		{"rowPlusPlus", "Once.rows[Once.next()].NumberOfEmployees++;", func(s *state) { s.hits, s.rows = "1", "11a 20b 30c" }},
		{"callPlusPlus", "Once.make().n++;", func(s *state) { s.hits, s.kept = "1", "1(1, 2, 3)0 0(1, 2, 3)0 0(1, 2, 3)0" }},
		{"plainIndex", "Integer i = 1; Once.counts[i] += 5; Once.rows[i].NumberOfEmployees += 5; Once.kept[i].own[i] += 5;", func(s *state) {
			s.counts, s.rows, s.kept = "(10, 25, 30)", "10a 25b 30c", "0(1, 2, 3)0 0(1, 7, 3)0 0(1, 2, 3)0"
		}},
		{"outOfBounds", "try { Once.counts[Once.next() + 3] += Once.next(); } catch (ListException e) { Once.texts[0] = 'caught'; }", func(s *state) { s.hits, s.texts = "1", "caught,b,c" }},
	}
	var test strings.Builder
	test.WriteString("@IsTest private class OnceTest {\n")
	for _, form := range forms {
		// Two passes: the second goes the way that the first one learned.
		fmt.Fprintf(&test, "\t@IsTest static void %s() { for (Integer pass = 0; pass < 2; pass++) { Once.begin(); %s System.debug(Once.say()); } }\n", form.name, form.body)
	}
	test.WriteString("}\n")
	for _, api := range []string{"50.0", "68.0"} {
		root := writeApexProject(t, api, map[string]string{"Once": once, "OnceTest": test.String()})
		for way, bound := range map[string]bool{"interpreter": false, "bound": true} {
			t.Run(api+"/"+way, func(t *testing.T) {
				said := runProgram(t, root, bound, false)
				for _, form := range forms {
					s := start
					form.change(&s)
					want := strings.Join([]string{s.hits, s.counts, s.texts, s.rows, s.kept, s.grid}, " ")
					if got := strings.Join(said["OnceTest."+form.name], "|"); got != want+"|"+want+"|ends pass" {
						t.Errorf("%s: %s\ngot  %s\nwant %s twice", form.name, form.body, got, want)
					}
				}
			})
		}
	}
}

func TestMoveParentBeforeCompoundAssignment(t *testing.T) {
	const source = `@IsTest private class MoveParent {
		static Account oldParent = new Account(Name='A'), newParent = new Account(Name='B');
		static List<Account> rows = new List<Account>{ new Account(Parent=oldParent) };
		static String move() {
			rows[0].Parent = newParent;
			return 'x';
		}
		@IsTest static void addAfterMove() {
			String text = move();
			rows[0].Parent.Name += text;
			System.assertEquals('A', oldParent.Name);
			System.assertEquals('Bx', newParent.Name);
			System.assertEquals('Bx', rows[0].Parent.Name);
		}
	}`
	for _, api := range []string{"50.0", "62.0", "67.0", "68.0"} {
		root := writeApexProject(t, api, map[string]string{"MoveParent": source})
		for way, bound := range map[string]bool{"interpreter": false, "bound": true} {
			t.Run(api+"/"+way, func(t *testing.T) {
				got := runProgram(t, root, bound, false)["MoveParent.addAfterMove"]
				if len(got) != 1 || got[0] != "ends pass" {
					t.Fatalf("addAfterMove: %v", got)
				}
			})
		}
	}
}
