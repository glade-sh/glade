package testreport

import (
	"bytes"
	"encoding/xml"
	"html"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteGitHubAnnotations(t *testing.T) {
	var out bytes.Buffer
	if err := WriteGitHubAnnotations(&out, sampleRun()); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{
		"::error file=force-app/main/classes/AccountTest.cls,line=42,col=9,title=System.AssertException::Expected true",
		"::error file=force-app/main/classes/BrokenTest.cls,line=3,col=17,title=ApexParser::Missing ';'",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("annotations missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "testCreatesAccount") {
		t.Fatalf("pass case should not emit annotation:\n%s", got)
	}
}

func TestWriteGitHubAnnotationsWithoutProperties(t *testing.T) {
	run := Run{Suites: []Suite{{
		Name: "AdHoc",
		Cases: []Case{{
			Name:    "fails",
			Status:  StatusFail,
			Problem: &Problem{Message: "failed before stack"},
		}},
	}}}
	var out bytes.Buffer
	if err := WriteGitHubAnnotations(&out, run); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "::error title=fail::failed before stack\n"; got != want {
		t.Fatalf("annotation = %q, want %q", got, want)
	}
}

func TestWriteHTML(t *testing.T) {
	var out bytes.Buffer
	if err := WriteHTML(&out, sampleRun(), HTMLReportOptions{Title: "Latest Glade Run"}); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{
		"<!doctype html>",
		"<title>Latest Glade Run</title>",
		"6 total",
		"AccountTest.testRejectsBlankName",
		"System.AssertException",
		"force-app/main/classes/AccountTest.cls:42",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("HTML missing %q:\n%s", want, got)
		}
	}
}

func TestRuntimeReportArtifactsPreserveFrameLocation(t *testing.T) {
	file := filepath.Join(t.TempDir(), "password=examples", "A&B.cls")
	run := Run{Suites: []Suite{{Cases: []Case{{
		Status: StatusRuntimeError, Problem: &Problem{
			Message: "failed", Detail: "runtime detail",
			Stack: []StackFrame{{File: file, Line: 7, Column: 3, Symbol: "Fixture.run"}},
		},
	}}}}}
	var out bytes.Buffer
	if err := WriteHTML(&out, run, HTMLReportOptions{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "<td>"+html.EscapeString(file+":7")+"</td>") {
		t.Error("HTML lost the escaped source file or line")
	}
	out.Reset()
	if err := WriteJUnitXML(&out, run); err != nil {
		t.Fatal(err)
	}
	var report junitTestSuites
	if err := xml.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	problem := report.Suites[0].Cases[0].Error
	if problem == nil || problem.Text != "runtime detail\nat Fixture.run ("+file+":7:3)" {
		t.Error("JUnit lost the source frame")
	}
}
