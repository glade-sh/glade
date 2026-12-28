package apextest

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

// Run the same statements in a saved method and in anonymous Apex.
func checkReceiverDispatch(t *testing.T, classes map[string]string, body string) {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	dir := filepath.Join(root, "force-app", "classes")
	for name, source := range classes {
		writeFile(t, filepath.Join(dir, name+".cls"), source)
	}
	writeFile(t, filepath.Join(dir, "ReceiverTest.cls"), `@IsTest private class ReceiverTest {
		@IsTest static void check() {`+body+`}
	}`)
	index := loadTestIndex(t, root)
	inBothTiers(t, func(t *testing.T) {
		report := Run(index, Options{NoDiskCache: true, Parallelism: 1})
		if report.Summary().Passed != 1 {
			t.Errorf("saved method: %s", firstRunProblem(report))
		}
	})
	program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := requestRunner(t, index, "68.0").execute(program); err != nil {
		t.Errorf("anonymous: %v", err)
	}
}

// equals_only_set.json C125A2_001 and equals_own_type_only/org.tsv:42-45.
func TestSetIdentityWithOverloadedEquals(t *testing.T) {
	checkReceiverDispatch(t, map[string]string{
		"Key": `public class Key {
			public Boolean equals(Key other) { return false; }
			public Boolean equals(Object other) { return true; }
		}`,
	}, `
		Key a = new Key();
		Key b = new Key();
		System.assertEquals(false, a.equals(b));
		Set<Key> keys = new Set<Key>{a, b};
		System.assertEquals(2, keys.size());
		System.assertEquals(false, keys.add(a));
		System.assertEquals(true, keys.add(new Key()));
		System.assertEquals(3, keys.size());
	`)
}

// field_and_method_owners/org.tsv:2-9. An intermediate method must see its own writes.
func TestInheritedMethodReadsItsWrites(t *testing.T) {
	checkReceiverDispatch(t, map[string]string{
		"Base": `public virtual class Base { public String label; }`,
		"Middle": `public virtual class Middle extends Base {
			public String change() { this.label = 'new'; return label; }
			public String again() { label = 'again'; return this.label; }
		}`,
		"Leaf": `public class Leaf extends Middle { public String label = 'old'; }`,
	}, `
		Leaf item = new Leaf();
		Base parent = item;
		System.assertEquals('new', item.change());
		System.assertEquals('again', item.again());
		System.assertEquals('again', parent.label);
		System.assertEquals('old', item.label);
	`)
}

// equals_own_type_only/org.tsv:42-45 distinguishes Object and concrete views.
func TestEqualsThroughObjectField(t *testing.T) {
	checkReceiverDispatch(t, map[string]string{
		"WishEqualsBoth": readFixtureFile(t, filepath.Join("testdata", "conformance", "equals_own_type_only", "project", "force-app", "main", "default", "classes", "WishEqualsBoth.cls")),
		"Holder":         `public class Holder { public Object item; public WishEqualsBoth concrete; }`,
	}, `
		Holder h = new Holder();
		h.item = new WishEqualsBoth(1);
		h.concrete = (WishEqualsBoth) h.item;
		System.assertEquals(false, h.item.equals(new WishEqualsBoth(1)));
		System.assertEquals(true, h.concrete.equals(new WishEqualsBoth(1)));
	`)
}

// docs/CODE_COVERAGE.md:69-70. Only the executed getter counts.
func TestPropertyCoverageFollowsSelectedGetter(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"68.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	dir := filepath.Join(root, "force-app", "classes")
	writeFile(t, filepath.Join(dir, "Base.cls"), `public virtual class Base {
		public String label { get { return 'base'; } }
	}`)
	writeFile(t, filepath.Join(dir, "Child.cls"), `public class Child extends Base {
		public String label { get { return 'child'; } }
	}`)
	writeFile(t, filepath.Join(dir, "GetterTest.cls"), `@IsTest private class GetterTest {
		@IsTest static void check() {
			Base p = new Child();
			String s = p.label;
			System.assertEquals('child', s);
		}
	}`)
	report := testreport.NativePerTestRows(Run(loadTestIndex(t, root), Options{
		NoDiskCache: true, Parallelism: 1, CodeCoverage: true, CoverageSynchronous: true,
	}))
	if report.Summary().Passed != 1 {
		t.Fatalf("test did not pass: %s", firstRunProblem(report))
	}
	rows := report.Suites[0].Cases[0].Coverage
	if !slices.Equal(rowNames(rows), []string{"Base", "Child"}) {
		t.Fatalf("coverage rows = %v, want Base and Child", rowNames(rows))
	}
	if base := rows[0]; base.NumLinesCovered != 0 || base.NumLinesUncovered != 1 || len(base.CoveredLines) != 0 {
		t.Errorf("want Base line 2 uncovered, got %v", base)
	}
	if child := rows[1]; child.NumLinesCovered != 1 || child.NumLinesUncovered != 0 || !slices.Equal(child.CoveredLines, []int{2}) {
		t.Errorf("want only Child line 2 covered, got %v", child)
	}
}
