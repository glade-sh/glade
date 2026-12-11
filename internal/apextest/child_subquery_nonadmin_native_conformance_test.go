package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/sema"
)

func TestChildSubqueryNonAdminNativeConformanceAPIThrough54(t *testing.T) {
	testChildSubqueryNonAdminNativeConformance(t, apexversion.Range{Until: 55})
}

func TestChildSubqueryNonAdminNativeConformanceAPI55To59(t *testing.T) {
	testChildSubqueryNonAdminNativeConformance(t, apexversion.Range{Since: 55, Until: 60})
}

func TestChildSubqueryNonAdminNativeConformanceAPI60To64(t *testing.T) {
	testChildSubqueryNonAdminNativeConformance(t, apexversion.Range{Since: 60, Until: 65})
}

func TestChildSubqueryNonAdminNativeConformanceAPI65AndLater(t *testing.T) {
	testChildSubqueryNonAdminNativeConformance(t, apexversion.Range{Since: 65})
}

// Native rows for a child subquery on Account (Opportunities, and a custom
// lookup child) whose child rows are written back after the parent changed
// underneath them. Profiles: read-only on the children, edit on the children,
// read-only on the child lookup field, read-only on Account, and the
// administrator. Each runs the query in system mode and in USER_MODE, then a
// system-mode and a USER_MODE stale update of the parent and of the children.
//
// APIs 50.0-66.0 reach the write-back. At 67.0 and 68.0 every probe fails in
// its own setup DML inside System.runAs before the query runs: unqualified DML
// under runAs enforces object and field permissions from API 67.0 (see
// runAsSecureDefaults), so those rows record the setup failure, not the
// write-back. The USER_MODE query rows at every API fail at the query itself
// because the probe profiles hold no field permission for the selected parent
// fields, so they record that query error.
//
// NATIVE child lookup denied in USER_MODE query internal/apextest/testdata/conformance/childsubq_nonadmin/org.tsv:344 istest 50.0
// NATIVE child lookup denied in USER_MODE query internal/apextest/testdata/conformance/childsubq_nonadmin/org.tsv:356 istest 62.0
// NATIVE runAs setup DML enforces permissions internal/apextest/testdata/conformance/childsubq_nonadmin/org.tsv:361 istest 67.0
func testChildSubqueryNonAdminNativeConformance(t *testing.T, versions apexversion.Range) {
	t.Helper()
	dir := filepath.Join("testdata", "conformance", "childsubq_nonadmin")
	raw, err := os.ReadFile(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	caseRaw, err := os.ReadFile(filepath.Join(dir, "cases.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	classes := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(caseRaw)), "\n")[1:] {
		fields := strings.Split(line, "\t")
		classes[fields[0]] = fields[2]
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	header := strings.Split(lines[0], "\t")
	column := map[string]int{}
	for i, name := range header {
		column[name] = i
	}
	projects := map[string]*shareMdtProject{}
	asserted := 0
	for n, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		id, api, outcome := fields[column["id"]], fields[column["api"]], fields[column["outcome"]]
		class, ok := classes[id]
		if !ok {
			t.Fatalf("org.tsv:%d case %s is not in cases.tsv", n+2, id)
		}
		if _, ok := apexversion.Major(api); !ok {
			t.Fatalf("org.tsv:%d invalid API %q", n+2, api)
		}
		if !versions.Allows(api) {
			continue
		}
		project := projects[api]
		if project == nil {
			project = loadChildSubqueryProject(t, dir, api)
			projects[api] = project
		}
		asserted++
		t.Run(id+"/"+api, func(t *testing.T) {
			got := project.runTestClass(t, class)
			var actual string
			for _, value := range got {
				actual = value
			}
			if len(got) != 1 {
				t.Fatalf("Glade ran %d methods of %s", len(got), class)
			}
			if actual == "pass" {
				actual = "Pass"
			} else {
				actual = "Fail " + actual
			}
			if childSubqueryNormalize(actual) != childSubqueryNormalize(strings.TrimPrefix(outcome, "t=")) {
				t.Fatalf("NATIVE childsubq_nonadmin org.tsv:%d istest %s\nnative <%s>\nGlade  <%s>", n+2, api, childSubqueryNormalize(strings.TrimPrefix(outcome, "t=")), childSubqueryNormalize(actual))
			}
		})
	}
	if asserted == 0 {
		t.Fatal("no native row asserted")
	}
}

func childSubqueryNormalize(text string) string {
	text = strings.ReplaceAll(text, `\n`, "\n")
	text = strings.ReplaceAll(text, "System.", "")
	return strings.TrimSpace(strings.Join(strings.Fields(text), " "))
}

func loadChildSubqueryProject(t *testing.T, dir, api string) *shareMdtProject {
	t.Helper()
	root := t.TempDir()
	source := filepath.Join(dir, "project")
	err := filepath.WalkDir(source, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		name, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		text := string(body)
		if strings.HasSuffix(name, ".cls-meta.xml") {
			text = strings.ReplaceAll(text, "__API__", api)
		}
		writeFile(t, filepath.Join(root, name), text)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	index := loadTestIndex(t, root)
	if analysis := sema.Analyze(index); index.HasErrors() || analysis.HasErrors() {
		t.Fatalf("native accepted project at %s; Glade: %v %v", api, index.Diagnostics, analysis.Diagnostics)
	}
	return &shareMdtProject{index: index, api: api}
}
