package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

const semiJoinNestingMessage = "Nesting of semi join sub-selects is not supported"

// A saved class fails to deploy when a child relationship subquery holds a
// semi-join whose select nests another semi-join. The failure is reported:
//
//   - at the opening bracket of the query (line 2, column 22 here), and
//   - with the native query excerpt: up to about 30 characters either side of
//     the nested select's object, cut at whitespace, a caret under that
//     object, "ERROR at Row:1:Column:<n>" where n is that object's 1-based
//     column in the query text, then semiJoinNestingMessage.
//
// The rows show this at every API from 50.0 to 68.0 for a single-line query
// that starts right after the bracket and has no bind and no comment before
// the nested object. Anonymous Apex, a semi-join nested in the main WHERE, and
// any query with a bind, a line break or a comment before the object, or a
// space after the bracket, keep the merge-base plain message and position.
//
// NATIVE semi-join-nesting-deploy semi_join_nesting/org.tsv:2 deploy 50.0
// NATIVE semi-join-nesting-deploy semi_join_nesting/org.tsv:37 deploy 67.0
// NATIVE semi-join-nesting-deploy semi_join_nesting/org.tsv:39 deploy 68.0
// NATIVE semi-join-nesting-deploy semi_join_nesting/org.tsv:115 deploy 68.0
// NATIVE grid loose-027ce5c7996a77f8a12d277a|68.0
// NATIVE grid loose-977e99b5cad3d2aa69d74ebc|68.0
// NATIVE grid loose-cc15e5f6a91c441ea2572192|68.0
func TestSemiJoinNestingDeployNativeConformance(t *testing.T) {
	rows, err := readTSV("testdata/conformance/semi_join_nesting/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(rows[0], ","); got != "probe,api,route,class,line,column,problem" {
		t.Fatalf("org.tsv header %q", got)
	}
	if len(rows)-1 != 3*19*2 {
		t.Fatalf("org.tsv has %d rows, want 114", len(rows)-1)
	}
	type deploy struct{ probe, api string }
	byDeploy := map[deploy]map[string][]string{}
	lines := map[string]int{}
	for i, row := range rows[1:] {
		if row[2] != "deploy" {
			t.Fatalf("org.tsv:%d route %q", i+2, row[2])
		}
		key := deploy{row[0], row[1]}
		if byDeploy[key] == nil {
			byDeploy[key] = map[string][]string{}
		}
		byDeploy[key][row[3]] = row
		lines[row[0]+"|"+row[1]+"|"+row[3]] = i + 2
	}
	apis := map[string]bool{}
	for key, classes := range byDeploy {
		apis[key.api] = true
		t.Run(fmt.Sprintf("%s|%s_NATIVE_deploy", key.probe, key.api), func(t *testing.T) {
			sources := map[string]string{}
			for class := range classes {
				sources[class] = readFixtureFile(t, filepath.Join("testdata/conformance/q3semijoin/queryreject", class+".cls"))
			}
			got := semiJoinNestingSavedDiagnostics(t, key.api, sources)
			for class, row := range classes {
				want := fmt.Sprintf("%s:%s %s", row[4], row[5], strings.ReplaceAll(row[6], `\n`, "\n"))
				if len(got[class]) != 1 || got[class][0] != want {
					t.Errorf("org.tsv:%d %s: Glade %q, native %q", lines[key.probe+"|"+key.api+"|"+class], class, got[class], want)
				}
			}
		})
	}
	if len(apis) != 19 {
		t.Fatalf("native APIs = %d, want 19 (50.0-68.0)", len(apis))
	}
}

// semiJoinNestingSavedDiagnostics deploys the classes at api and returns each
// class's error diagnostics as "<line>:<column> <message>".
func semiJoinNestingSavedDiagnostics(t *testing.T, api string, sources map[string]string) map[string][]string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
	dir := filepath.Join(root, "force-app/main/default/classes")
	for class, source := range sources {
		if trigger, ok := strings.CutSuffix(class, ".trigger"); ok {
			triggers := filepath.Join(root, "force-app/main/default/triggers")
			writeFile(t, filepath.Join(triggers, class), source)
			writeFile(t, filepath.Join(triggers, trigger+".trigger-meta.xml"), fmt.Sprintf(`<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexTrigger>`, api))
			continue
		}
		writeFile(t, filepath.Join(dir, class+".cls"), source)
		writeFile(t, filepath.Join(dir, class+".cls-meta.xml"), fmt.Sprintf(`<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>`, api))
	}
	got := map[string][]string{}
	for _, d := range sema.Analyze(loadTestIndex(t, root)).Diagnostics {
		if d.Severity != diagnostic.Error || d.Range == nil {
			continue
		}
		class := strings.TrimSuffix(filepath.Base(d.File), ".cls")
		got[class] = append(got[class], fmt.Sprintf("%d:%d %s", d.Range.Start.Line, d.Range.Start.Column, d.Message))
	}
	return got
}

// The grid deploys behind semi_join_nesting/org.tsv carry the two
// Q3QueryNested classes together with the other q3semijoin classes and a
// test class. The co-deployed classes fail for other reasons (other
// behaviors, not kept in org.tsv). Deploying the whole class set must not
// change the two Q3QueryNested failures. Visualforce pages of those deploys
// are left out: they hold no Apex.
//
// NATIVE semi-join-nesting-deploy semi_join_nesting/org.tsv:2 deploy 50.0
// NATIVE semi-join-nesting-deploy semi_join_nesting/org.tsv:26 deploy 62.0
// NATIVE semi-join-nesting-deploy semi_join_nesting/org.tsv:36 deploy 67.0
// NATIVE semi-join-nesting-deploy semi_join_nesting/org.tsv:38 deploy 68.0
func TestSemiJoinNestingDeployWithCoDeployedClasses(t *testing.T) {
	const fixture = "testdata/conformance/q3semijoin"
	rows, err := readTSV("testdata/conformance/semi_join_nesting/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	sources := map[string]string{
		"SjNestCoDeployProbe": "@IsTest private class SjNestCoDeployProbe {\n    @IsTest static void probe() {\nQ3ListProbe67.run();\n\n    }\n}\n",
	}
	for _, dir := range []string{"bundleclasses", "dynamicclasses", "listclasses", "project/classes", "queryreject", "rejectclasses", "wrapperclasses"} {
		files, err := filepath.Glob(filepath.Join(fixture, dir, "*.cls"))
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: %v (%d files)", dir, err, len(files))
		}
		for _, file := range files {
			sources[strings.TrimSuffix(filepath.Base(file), ".cls")] = readFixtureFile(t, file)
		}
	}
	for _, line := range []int{2, 26, 36, 38} {
		api := rows[line-1][1]
		t.Run(fmt.Sprintf("org.tsv:%d_NATIVE_deploy_%s", line, api), func(t *testing.T) {
			got := semiJoinNestingSavedDiagnostics(t, api, sources)
			for _, row := range rows[line-1 : line+1] {
				if row[0] != "loose-027ce5c7996a77f8a12d277a" || row[1] != api {
					t.Fatalf("org.tsv row %q is not the cited deploy", row[:4])
				}
				want := fmt.Sprintf("%s:%s %s", row[4], row[5], strings.ReplaceAll(row[6], `\n`, "\n"))
				if len(got[row[3]]) != 1 || got[row[3]][0] != want {
					t.Errorf("%s: Glade %q, native %q", row[3], got[row[3]], want)
				}
			}
		})
	}
}
