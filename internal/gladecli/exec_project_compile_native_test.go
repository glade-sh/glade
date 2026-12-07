package gladecli

import (
	"context"
	"encoding/csv"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExecProjectCompileNativeConformance(t *testing.T) {
	const root = "../apextest/testdata/conformance/surf_collections_strings/neighbor-probes-r2/exec"
	tables, err := filepath.Glob(filepath.Join(root, "G6-*", "org.tsv"))
	if err != nil || len(tables) == 0 {
		t.Fatalf("find saved-class probe tables: %v (%v)", tables, err)
	}
	for _, table := range tables {
		exerciseExecProjectCompileRows(t, table)
	}
}

func exerciseExecProjectCompileRows(t *testing.T, table string) {
	t.Helper()
	f, err := os.Open(table)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("read %s: %v (%d rows)", table, err, len(rows))
	}
	for _, row := range rows[1:] {
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			project := filepath.Join(filepath.Dir(table), "v"+strings.TrimSuffix(row[1], ".0"))
			matches, err := filepath.Glob(filepath.Join(project, "force-app", "main", "default", "classes", "*.cls"))
			if err != nil || len(matches) != 1 {
				t.Fatalf("find saved probe class at %s: %v (%v)", project, matches, err)
			}
			class := strings.TrimSuffix(filepath.Base(matches[0]), ".cls")
			method := "probe"
			if row[2] == "named deployment" {
				method = "run"
			}
			want, location, ok := strings.Cut(row[5], " @ ")
			if !ok {
				t.Fatalf("missing native diagnostic position in %q", row[5])
			}
			err = runExec(context.Background(), []string{"--project", project, "--json", class + "." + method + "();"}, io.Discard)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("exec error = %v, want %q", err, want)
			}
			if !strings.Contains(err.Error(), class+".cls:"+location+":") {
				t.Fatalf("exec error = %v, want diagnostic at %s", err, location)
			}
		})
	}
}

func TestExecProjectCompileReferences(t *testing.T) {
	project := t.TempDir()
	writeTestFile(t, filepath.Join(project, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	classes := filepath.Join(project, "force-app", "main", "default", "classes")
	writeTestFile(t, filepath.Join(classes, "Caller.cls"), `public class Caller {
		public static void invoke() { Broken.invoke(); }
	}`)
	writeTestFile(t, filepath.Join(classes, "Broken.cls"), `public class Broken {
		public static void invoke() {
			Date value = Date.today();
			Long millis = value.getTime();
		}
	}`)
	exec := func(source string) error {
		return runExec(context.Background(), []string{"--project", project, "--json", source}, io.Discard)
	}
	if err := exec("String broken = 'ok'; System.assertEquals(2, broken.length());"); err != nil {
		t.Fatalf("exec with unrelated invalid class: %v", err)
	}
	if err := exec("Caller.invoke();"); err == nil || !strings.Contains(err.Error(), "void getTime() from the type Date") {
		t.Fatalf("exec with invalid saved dependency: %v", err)
	}
}

func TestExecProjectCompileDeferredDiagnosticKeepsBlockingError(t *testing.T) {
	project := t.TempDir()
	writeTestFile(t, filepath.Join(project, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	classes := filepath.Join(project, "force-app", "main", "default", "classes")
	writeTestFile(t, filepath.Join(classes, "Wrapper.cls"), `public class Wrapper {
		public static void invoke() { DeferredPublish.invoke(); }
	}`)
	writeTestFile(t, filepath.Join(classes, "DeferredPublish.cls"), `public class DeferredPublish {
		public static void invoke() { EventBus.publish(new Account(Name = 'not an event')); }
	}`)
	writeTestFile(t, filepath.Join(classes, "Broken.cls"), `public class Broken {
		public static void invoke() {
			Date value = Date.today();
			Long millis = value.getTime();
		}
	}`)

	exec := func(source string) error {
		return runExec(context.Background(), []string{"--project", project, "--json", source}, io.Discard)
	}
	err := exec("Wrapper.invoke(); Broken.invoke();")
	const deferred = "Argument must be a Platform Event sObject type."
	if err == nil || !strings.Contains(err.Error(), "Broken.cls:") || !strings.Contains(err.Error(), "void getTime() from the type Date") || strings.Contains(err.Error(), deferred) {
		t.Fatalf("exec error = %v, want only the blocking error in Broken.cls", err)
	}
	if err := exec("if (false) { Wrapper.invoke(); }"); err != nil {
		t.Fatalf("exec with unreached deferred call: %v", err)
	}
	if err := exec("Wrapper.invoke();"); err == nil || !strings.Contains(err.Error(), deferred) {
		t.Fatalf("exec with reached deferred call: %v, want %q", err, deferred)
	}
}

func TestExecProjectCompileReferencesAfterMultilineString(t *testing.T) {
	project := t.TempDir()
	writeTestFile(t, filepath.Join(project, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	classes := filepath.Join(project, "force-app", "main", "default", "classes")
	writeTestFile(t, filepath.Join(classes, "Caller.cls"), `public class Caller {
		public static void good() {}
		public static void broken() {
			Date value = Date.today();
			Long millis = value.getTime();
		}
	}`)
	exec := func(source string) error {
		return runExec(context.Background(), []string{"--project", project, "--json", source}, io.Discard)
	}
	if err := exec("String text = '''\ndon't call Caller.good()\n''';"); err != nil {
		t.Fatalf("exec with the class name only inside a string: %v", err)
	}
	const call = "Caller.good();"
	want := exec(call)
	if want == nil || !strings.Contains(want.Error(), "Caller.cls:") || !strings.Contains(want.Error(), "void getTime() from the type Date") {
		t.Fatalf("exec with invalid saved class: %v", want)
	}
	const literal = "String text = '''\ndon't\n''';"
	for _, prefix := range []string{literal, strings.ReplaceAll(literal, "\n", "\r\n")} {
		if err := exec(prefix + "\n" + call); err == nil || err.Error() != want.Error() {
			t.Errorf("exec after multiline string %q: got %v, want %v", prefix, err, want)
		}
	}
}
