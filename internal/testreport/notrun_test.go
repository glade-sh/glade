package testreport

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func notRunFixture() Run {
	run := passingRun()
	run.NotRun = []NotRunSource{
		{Kind: "flow", Name: "Waits", File: "/p/flows/Waits.flow-meta.xml", Problems: []NotRunProblem{{Code: "GLADEAUTO002", Message: `wait node "W" is not supported`}, {Message: "second"}}},
		{Kind: "class", Name: "A", File: "/p/classes/A.cls", Problems: []NotRunProblem{{Line: 4, Message: "body"}}},
	}
	return run
}

func TestNotRunSourcesInReports(t *testing.T) {
	run := notRunFixture()
	if summary := run.Summary(); summary.NotRun != 2 || !summary.OK() {
		t.Fatalf("summary = %+v", summary)
	}
	for name, tc := range map[string]struct {
		write func(*bytes.Buffer) error
		want  []string
	}{
		"console": {func(b *bytes.Buffer) error { return WriteConsole(b, run) }, []string{
			"Not run:  2\n",
			"Glade did not fully run 2 files:\n",
			`  flow Waits (Waits.flow-meta.xml): wait node "W" is not supported; second` + "\n",
			"  class A (A.cls): line 4: body\n",
		}},
		"github": {func(b *bytes.Buffer) error { return WriteGitHubAnnotations(b, run) }, []string{
			"::warning file=/p/classes/A.cls,line=4,title=Not run by Glade%3A class A::body\n",
		}},
		"html": {func(b *bytes.Buffer) error { return WriteHTML(b, run, HTMLReportOptions{}) }, []string{
			"<h2>Not run by Glade</h2>", "<td>class</td><td>A</td><td>/p/classes/A.cls</td><td>line 4: body</td>",
		}},
	} {
		var out bytes.Buffer
		if err := tc.write(&out); err != nil {
			t.Fatal(err)
		}
		for _, want := range tc.want {
			if !strings.Contains(out.String(), want) {
				t.Errorf("%s misses %q:\n%s", name, want, out.String())
			}
		}
	}
	data, err := json.Marshal(run)
	if err != nil {
		t.Fatal(err)
	}
	var decoded Run
	if err := json.Unmarshal(data, &decoded); err != nil || len(decoded.NotRun) != 2 || decoded.NotRun[0].Problems[0].Code != "GLADEAUTO002" {
		t.Fatalf("decoded = %+v, %v", decoded.NotRun, err)
	}
}

func TestExcludedTriggersAreCalledTriggers(t *testing.T) {
	for _, tc := range []struct {
		files []string
		want  string
	}{
		{[]string{"A.cls"}, "1 class"},
		{[]string{"T.trigger"}, "1 trigger"},
		{[]string{"A.cls", "B.cls", "T.trigger"}, "2 classes and 1 trigger"},
	} {
		run := passingRun()
		for _, file := range tc.files {
			run.ExcludedClasses = append(run.ExcludedClasses, CompileExclusion{ClassName: "X", Root: "X", File: file, Message: "m"})
		}
		var out bytes.Buffer
		if err := WriteConsole(&out, run); err != nil {
			t.Fatal(err)
		}
		if want := "Compile errors excluded " + tc.want + ":\n"; !strings.Contains(out.String(), want) {
			t.Errorf("%v: report misses %q:\n%s", tc.files, want, out.String())
		}
	}
}
