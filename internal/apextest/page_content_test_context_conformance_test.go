package apextest

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

func TestPageReferenceContentTestContextNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/blob_pdf_rendering"
	raw, err := os.ReadFile(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	type pagePDFObservation struct {
		Header           string     `json:"head_hex"`
		RepeatFontOrders [][]string `json:"repeat_font_orders"`
		StreamDigest     string     `json:"stream_sha256"`
		Size             int
		Info             struct {
			Fonts    []string
			ObjCount int
			Producer string
		}
	}
	const repeatFile = "page-content-pdf-repeat.tsv"
	repeatRows, err := readTSV(filepath.Join(fixture, repeatFile))
	if err != nil {
		t.Fatal(err)
	}
	if len(repeatRows) != 5 {
		t.Fatalf("native PageReference PDF repeats = %d, want 4", len(repeatRows)-1)
	}
	repeats := make(map[[2]string]pagePDFObservation)
	for _, row := range repeatRows[1:] {
		var repeat pagePDFObservation
		if len(row) != 4 || row[1] != "anonymous" || json.Unmarshal([]byte(row[3]), &repeat) != nil ||
			repeat.StreamDigest == "" || len(repeat.RepeatFontOrders) != 2 {
			t.Fatalf("invalid PageReference PDF repeat in %s", repeatFile)
		}
		repeats[[2]string{row[0], row[2]}] = repeat
	}
	if len(repeats) != 4 {
		t.Fatal("duplicate PageReference PDF repeat")
	}
	baseFont := regexp.MustCompile(`/BaseFont/([^/>\s]+)`)
	object := regexp.MustCompile(`(?m)^\d+ 0 obj`)
	stream := regexp.MustCompile(`/Length (\d+)>>stream\n`)
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			writeClass := func(name, source string) {
				writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls"), source)
				writeFile(t, filepath.Join(root, "force-app/main/default/classes", name+".cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			}
			writeClass("PageContentHelper", `public class PageContentHelper {
 public static String observed;
 public static PageReference page;
 public static Boolean pdf;
 public static Blob render(PageReference p, Boolean asPDF) { if(asPDF) return p.getContentAsPDF(); return p.getContent(); }
}`)
			// Catch inside the trigger so DML wrapping cannot hide the exception type.
			writeFile(t, filepath.Join(root, "force-app/main/default/triggers/PageContentTrigger.trigger"), `trigger PageContentTrigger on Account (before insert) {
 try { PageContentHelper.render(PageContentHelper.page, PageContentHelper.pdf); PageContentHelper.observed = 'rendered'; }
 catch(Exception e) { PageContentHelper.observed = e.getTypeName() + '|' + e.getMessage(); }
}`)
			writeFile(t, filepath.Join(root, "force-app/main/default/triggers/PageContentTrigger.trigger-meta.xml"), `<ApexTrigger xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexTrigger>`)
			for _, page := range []string{"PdfProbePage", "PdfProbeHtmlPage"} {
				markup, err := os.ReadFile(filepath.Join(fixture, "project/main/default/pages", page+".page"))
				if err != nil {
					t.Fatal(err)
				}
				writeFile(t, filepath.Join(root, "force-app/main/default/pages", page+".page"), string(markup))
			}
			var methods strings.Builder
			methods.WriteString("@IsTest private class PageContentContextTest {\n")
			type anonymousProbe struct {
				code string
				pdf  *pagePDFObservation
			}
			anonymous := map[string]anonymousProbe{}
			count := 0
			for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
				row := strings.SplitN(line, "\t", 4)
				if len(row) != 4 || row[0] != api || !strings.HasPrefix(row[2], "page_getContent") {
					continue
				}
				pdf := strings.Contains(row[2], "getContentAsPDF")
				method, page := "getContent", "PdfProbePage"
				if pdf {
					method = "getContentAsPDF"
				}
				if strings.HasSuffix(row[2], "htmlpage") {
					page = "PdfProbeHtmlPage"
				}
				var native string
				var nativePDF *pagePDFObservation
				if row[1] == "isTest" {
					if json.Unmarshal([]byte(row[3]), &native) != nil || native != "System.VisualforceException|Methods defined as TestMethod do not support getContent call" {
						t.Fatalf("invalid native exception: %s", line)
					}
				} else if row[1] == "anonymous" && pdf {
					nativePDF = new(pagePDFObservation)
					if err := json.Unmarshal([]byte(row[3]), nativePDF); err != nil || nativePDF.Size == 0 || nativePDF.Header == "" || len(nativePDF.Info.Fonts) == 0 || nativePDF.Info.Producer == "" || nativePDF.Info.ObjCount == 0 {
						t.Fatalf("invalid native PDF observation: %s", line)
					}
					repeat, ok := repeats[[2]string{api, row[2]}]
					if !ok || repeat.Header != nativePDF.Header || repeat.Size != nativePDF.Size ||
						repeat.Info.ObjCount != nativePDF.Info.ObjCount || repeat.Info.Producer != nativePDF.Info.Producer ||
						!slices.Equal(repeat.Info.Fonts, nativePDF.Info.Fonts) {
						t.Fatalf("repeat of %s/%s differs from the original native observations", api, row[2])
					}
					nativePDF.RepeatFontOrders = repeat.RepeatFontOrders
					nativePDF.StreamDigest = repeat.StreamDigest
				} else if row[1] == "anonymous" {
					// Native PDF-page getContent succeeds; converting its bytes to
					// String is the separately captured StringException.
					var facets map[string]any
					if json.Unmarshal([]byte(row[3]), &facets) != nil {
						if json.Unmarshal([]byte(row[3]), &native) != nil || native != "System.StringException|BLOB is not a valid UTF-8 string" {
							t.Fatalf("invalid anonymous observation: %s", line)
						}
					}
				} else {
					t.Fatalf("unknown route: %s", row[1])
				}
				for _, entry := range []string{"pageToken", "constructor"} {
					reference := "Page." + page
					if entry == "constructor" {
						reference = "new PageReference('/apex/" + page + "')"
					}
					for _, route := range []string{"direct", "helper", "trigger"} {
						call := reference + "." + method + "()"
						if route == "helper" {
							call = fmt.Sprintf("PageContentHelper.render(%s, %t)", reference, pdf)
						}
						name := row[2] + "_" + entry + "_" + route
						if row[1] == "anonymous" {
							if route != "trigger" {
								anonymous[name] = anonymousProbe{
									code: "Blob body = " + call + "; System.assert(body.size() > 0);",
									pdf:  nativePDF,
								}
							}
							continue
						}
						body := "String observed; try { " + call + "; observed='rendered'; } catch(Exception e) { observed=e.getTypeName()+'|'+e.getMessage(); }"
						if route == "trigger" {
							body = fmt.Sprintf("PageContentHelper.page=%s; PageContentHelper.pdf=%t; insert new Account(Name='Content probe'); String observed=PageContentHelper.observed;", reference, pdf)
						}
						fmt.Fprintf(&methods, "@IsTest static void %s() { %s System.assertEquals('%s', observed); }\n", name, body, native)
						count++
					}
				}
			}
			if count != 24 || len(anonymous) != 16 {
				t.Fatalf("incomplete route matrix: tests=%d anonymous=%d", count, len(anonymous))
			}
			methods.WriteString("}")
			writeClass("PageContentContextTest", methods.String())
			index := loadTestIndex(t, root)
			p, err := project.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			run := Run(index, Options{SelectedClasses: []string{"PageContentContextTest"}, NoDiskCache: true, Parallelism: 1})
			if summary := run.Summary(); summary.Total != count || summary.Passed != count {
				for _, suite := range run.Suites {
					for _, result := range suite.Cases {
						if result.Problem != nil {
							t.Errorf("isTest/%s: %s: %s", result.MethodName, result.Problem.Type, result.Problem.Message)
						}
					}
				}
				t.Errorf("project route matrix: %+v", summary)
			}
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true})
			for name, probe := range anonymous {
				t.Run("anonymous/"+name, func(t *testing.T) {
					machine := runner.newMachine()
					machine.RegisterPageReference("PdfProbePage")
					machine.RegisterPageReference("PdfProbeHtmlPage")
					visualforce.SetVMRenderEnvironment(machine, p)
					t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })
					program, err := vm.CompileAnonymousWithOptions(probe.code, vm.CompileOptions{APIVersion: api})
					if err != nil {
						t.Fatal(err)
					}
					result, err := machine.Execute(program)
					if err != nil {
						t.Fatal(err)
					}
					if want := probe.pdf; want != nil {
						pdf := result.Vars["body"].Fields["value"].Text
						if len(pdf) != want.Size {
							t.Errorf("PDF size = %d, native %d", len(pdf), want.Size)
						}
						if !strings.HasPrefix(hex.EncodeToString([]byte(pdf[:min(len(pdf), 16)])), want.Header) {
							t.Error("PDF header differs from native")
						}
						if !strings.Contains(pdf, "/Producer("+want.Info.Producer) {
							t.Error("PDF producer differs from native")
						}
						if got := len(object.FindAllStringIndex(pdf, -1)); got != want.Info.ObjCount {
							t.Errorf("PDF object count = %d, native %d", got, want.Info.ObjCount)
						}
						var fonts []string
						for _, match := range baseFont.FindAllStringSubmatch(pdf, -1) {
							fonts = append(fonts, match[1])
						}
						// Repeat native renders of each linked page produced both Times
						// dictionary orders. Compare only sequences observed on this row.
						if !slices.Equal(fonts, want.Info.Fonts) && !slices.ContainsFunc(want.RepeatFontOrders, func(order []string) bool {
							return slices.Equal(fonts, order)
						}) {
							t.Errorf("PDF fonts = %v, native %v, repeat captures %v", fonts, want.Info.Fonts, want.RepeatFontOrders)
						}
						m := stream.FindStringSubmatchIndex(pdf)
						if m == nil {
							t.Fatal("PDF has no page stream")
						}
						length, err := strconv.Atoi(pdf[m[2]:m[3]])
						if err != nil || length > len(pdf)-m[1] {
							t.Fatal("PDF page stream length is invalid")
						}
						raw, err := zlib.NewReader(strings.NewReader(pdf[m[1] : m[1]+length]))
						if err != nil {
							t.Fatal(err)
						}
						defer raw.Close()
						commands, err := io.ReadAll(raw)
						if err != nil {
							t.Fatal(err)
						}
						if got := fmt.Sprintf("%x", sha256.Sum256(commands)); got != want.StreamDigest {
							t.Errorf("page commands SHA-256 = %s, native %s\n%s", got, want.StreamDigest, commands)
						}
					}
				})
			}
		})
	}
}

// The native test results at APIs 55 and 64 report the getContent failure
// message without an exception type. Apex code can still catch the exception.
func TestPageReferenceContentUncaughtNativeConformance(t *testing.T) {
	const class = "PageContentFailureTest"
	const call = "new PageReference('/apex/ContentProbe').getContent();"
	rows, err := readTSV("testdata/conformance/page_content_test_report/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+19*2 {
		t.Fatalf("expected 38 native rows, got %d", len(rows)-1)
	}
	type observation struct {
		Outcome string
		Message string
		Type    string
	}
	native := map[string]map[string]observation{}
	for _, row := range rows[1:] {
		if len(row) != 4 || row[2] != "direct_missing_page_getContent" {
			t.Fatalf("invalid native row: %q", row)
		}
		var want observation
		if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
			t.Fatal(err)
		}
		if native[row[0]] == nil {
			native[row[0]] = map[string]observation{}
		}
		native[row[0]][row[1]] = want
	}
	for version := 50; version <= 68; version++ {
		api := strconv.Itoa(version) + ".0"
		if len(native[api]) != 2 {
			t.Fatalf("expected two native routes at API %s, got %d", api, len(native[api]))
		}
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
			writeFile(t, path, `@IsTest private class PageContentFailureTest {
				@IsTest static void probe() {
					`+call+`
				}
				@IsTest static void scriptThrown() {
					throw new VisualforceException('Methods defined as TestMethod do not support getContent call');
				}
			}`)
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")

			index := loadTestIndex(t, root)
			t.Run("anonymous", func(t *testing.T) {
				want := native[api]["anonymous"]
				p, err := project.Load(root)
				if err != nil {
					t.Fatal(err)
				}
				program, err := vm.CompileAnonymousWithOptions(call, vm.CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true})
				_, err = runner.execute(program, func(machine *vm.VM) {
					visualforce.SetVMRenderEnvironment(machine, p)
					t.Cleanup(func() { visualforce.ClearVMRenderEnvironment(machine) })
				})
				var fault *vm.RuntimeError
				if !errors.As(err, &fault) || want.Outcome != "uncaught-runtime" ||
					strings.TrimPrefix(fault.Type, "System.") != strings.TrimPrefix(want.Type, "System.") ||
					fault.ExceptionMessage() != want.Message {
					t.Fatalf("native anonymous fault %+v, got %v", want, err)
				}
			})

			want := native[api]["isTest"]
			run := Run(index, Options{SelectedClasses: []string{class}, Parallelism: 1, NoDiskCache: true})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 2 {
				t.Fatalf("expected two test results, got %+v", run.Summary())
			}
			wantTypes := map[string]string{"probe": want.Type, "scriptThrown": "System.VisualforceException"}
			for _, result := range run.Suites[0].Cases {
				wantType, ok := wantTypes[result.MethodName]
				if !ok || !strings.EqualFold(string(result.Status), want.Outcome) || result.Problem == nil ||
					result.Problem.Type != wantType || result.Problem.ResultMessage() != want.Message {
					t.Errorf("%s: expected failure with type %q, got status %q and problem %+v", result.MethodName, wantType, result.Status, result.Problem)
				}
			}
			var junit bytes.Buffer
			if err := testreport.WriteJUnitXML(&junit, run); err != nil {
				t.Fatal(err)
			}
			var report struct {
				Cases []struct {
					Name    string `xml:"name,attr"`
					Failure *struct {
						Type    string            `xml:"type,attr"`
						Reason  testreport.Reason `xml:"reason,attr"`
						Message string            `xml:"message,attr"`
					} `xml:"failure"`
				} `xml:"testsuite>testcase"`
			}
			if err := xml.Unmarshal(junit.Bytes(), &report); err != nil {
				t.Fatal(err)
			}
			if len(report.Cases) != len(wantTypes) {
				t.Fatalf("expected two JUnit cases, got %s", &junit)
			}
			for _, result := range report.Cases {
				wantType, ok := wantTypes[result.Name]
				failure := result.Failure
				if !ok || failure == nil || failure.Type != wantType ||
					failure.Reason != testreport.ReasonRuntimeError || failure.Message != want.Message {
					t.Errorf("expected JUnit failure %s with reason %q and type %q, got %s", result.Name, testreport.ReasonRuntimeError, wantType, &junit)
				}
			}

		})
	}
}

func TestPageReferenceContentCaughtExceptionJSON(t *testing.T) {
	const class = "PageContentExceptionJSONTest"
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"64.0"}`)
	path := filepath.Join(root, "force-app/main/default/classes", class+".cls")
	writeFile(t, path, `@IsTest private class PageContentExceptionJSONTest {
		@IsTest static void probe() {
			try {
				new PageReference('/apex/ContentProbe').getContent();
				System.assert(false, 'Expected a VisualforceException');
			} catch (VisualforceException e) {
				System.assertEquals('System.VisualforceException', e.getTypeName());
				System.assertEquals('Methods defined as TestMethod do not support getContent call', e.getMessage());
				JSONGenerator generator = JSON.createGenerator(false);
				// NATIVE json_page_content_exception/org.tsv:5 probe istest 64.0
				String refused;
				try { generator.writeObject(e); } catch (JSONException x) { refused = x.getMessage(); }
				System.assertEquals('Type unsupported in JSON: VisualforceException', refused);
			}
		}
	}`)
	writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>64.0</apiVersion><status>Active</status></ApexClass>")

	run := Run(loadTestIndex(t, root), Options{SelectedClasses: []string{class}, Parallelism: 1, NoDiskCache: true})
	if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
		t.Fatalf("expected one test result, got %+v", run.Summary())
	}
	result := run.Suites[0].Cases[0]
	if result.Status != "pass" {
		t.Fatalf("expected the refusal of the caught exception to pass, got status %q and problem %+v", result.Status, result.Problem)
	}
}
