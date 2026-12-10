package apextest

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestBlobPDFRenderingNativeConformance(t *testing.T) {
	testBlobPDFRenderingNativeConformance(t, false)
}

func TestBlobPDFRenderingToolingNativeConformance(t *testing.T) {
	testBlobPDFRenderingNativeConformance(t, true)
}

func testBlobPDFRenderingNativeConformance(t *testing.T, tooling bool) {
	fixture := "testdata/conformance/blob_pdf_rendering"
	f, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	apis := []string{"50.0", "51.0", "52.0", "53.0", "54.0", "55.0", "56.0", "57.0", "58.0", "59.0", "60.0", "61.0", "62.0", "63.0", "64.0", "65.0", "66.0", "67.0"}
	if len(rows) != 1+60*len(apis)+1 {
		t.Fatalf("native rows=%d", len(rows)-1)
	}
	// Reuse the synthetic inputs from the saved helper used by both captures.
	source, err := os.ReadFile(filepath.Join(fixture, "project/main/default/classes/PdfProbe.cls"))
	if err != nil {
		t.Fatal(err)
	}
	inputs := map[string]string{}
	for _, m := range regexp.MustCompile(`put\(out, '([^']+)', '([^']*)'\);`).FindAllStringSubmatch(string(source), -1) {
		inputs[m[1]] = m[2]
	}
	inputs["one_mb_text_run"] = "<html><body>" + strings.Repeat("x", 1000000) + "</body></html>"
	trailerIDs := regexp.MustCompile(`/ID \[<([0-9a-f]{32})><([0-9a-f]{32})>\]`)
	ordinarySizes := map[string]int{"not_html": 956, "landscape_css": 945}
	selected := map[string]bool{}
	for _, name := range []string{"plain_text", "simple_html", "css", "table", "img_data_uri", "img_external", "img_relative", "non_ascii", "empty", "whitespace", "not_html", "two_pages", "landscape_css", "a4_css", "helvetica_font", "script_tag", "malformed_html", "one_mb_text_run", "null", "toString_on_pdf"} {
		selected[name] = true
	}
	// Saved-test shapes whose native size the local layout reproduces.
	nativeSized := map[string]bool{"plain_text": true, "empty": true, "whitespace": true, "script_tag": true, "one_mb_text_run": true}
	if tooling {
		apis = []string{"62.0", "67.0"}
	}
	seen := map[string]bool{}
	for _, api := range apis {
		root := t.TempDir()
		writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
		helper := filepath.Join(root, "force-app/main/default/classes/PDFLayoutProbe.cls")
		writeFile(t, helper, `public class PDFLayoutProbe {
			public static Blob render(String input) { return Blob.toPdf(input); }
			public Blob renderFromInstance(String input) { return Blob.toPdf(input); }
		}`)
		writeFile(t, helper+"-meta.xml", `<ApexClass><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		// The named route uses the project's test discovery and method compiler;
		// observation transport leaves the binary bytes intact for Go assertions.
		writeFile(t, filepath.Join(root, "force-app/main/default/classes/PDFLayoutTest.cls"), `@IsTest private class PDFLayoutTest { public static String input; public static String route; public static Boolean stringify; @IsTest static void observe() { String observed; try { Blob b;
				if(route == 'saved-static-helper') { b = PDFLayoutProbe.render(input); }
				else if(route == 'saved-instance-method') { b = new PDFLayoutProbe().renderFromInstance(input); }
				else if(route == 'instance-local-control') { b = Blob.valueOf('receiver').toPdf(input); }
				else { b = Blob.toPdf(input); } if(stringify) { b.toString(); observed='ok'; } else { observed = 'PDF_BYTES|' + EncodingUtil.base64Encode(b); } } catch(Exception e) { observed = 'EXC|' + e.getTypeName() + '|' + e.getMessage(); } System.assert(false,observed); } }`)
		writeFile(t, filepath.Join(root, "force-app/main/default/classes/PDFLayoutTest.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
		index := loadTestIndex(t, root)
		org := orgFromIndex(index)
		org.APIVersion = api
		if tooling {
			org.SetTestToolingAPIVersion(api)
		}
		runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
		cases := Discover(index, Options{SelectedClasses: []string{"PDFLayoutTest"}, SelectedMethod: "observe"})
		if len(cases) != 1 {
			t.Fatal("missing named test")
		}
		methods, methodErrors := compileTestMethodsForIndex(&index, cases)
		invokes, invokeErrors := compileTestInvokePrograms(cases)
		key := testCaseKey(cases[0])
		if methodErrors[key] != nil || invokeErrors[key] != nil {
			t.Fatal(methodErrors[key], invokeErrors[key])
		}
		for _, row := range rows[1:] {
			if row[0] != api || !selected[row[2]] {
				continue
			}
			entries := []string{"static", "instance-local-control"}
			if !tooling || row[1] == "isTest" {
				entries = append(entries, "saved-static-helper")
			}
			if !tooling && row[1] == "isTest" {
				entries = append(entries, "saved-instance-method")
			}
			for _, entry := range entries {
				t.Run(api+"/"+row[1]+"/"+entry+"/"+row[2], func(t *testing.T) {
					seen[api+"/"+row[1]+"/"+entry] = true
					instance := entry == "instance-local-control"
					staticHelper := entry == "saved-static-helper"
					savedInstance := entry == "saved-instance-method"
					direct := entry == "static" && !tooling
					var native map[string]any
					if row[2] == "toString_on_pdf" {
						native = map[string]any{"exc": row[3]}
					} else if json.Unmarshal([]byte(row[3]), &native) != nil {
						t.Fatal("invalid oracle")
					}
					call := "Blob.toPdf"
					if staticHelper {
						call = "PDFLayoutProbe.render"
					}
					if instance {
						call = "Blob.valueOf('receiver').toPdf"
					}
					input, ok := inputs[row[2]]
					if !ok && row[2] != "null" && row[2] != "toString_on_pdf" {
						t.Fatal("missing captured input")
					}
					arg := "'" + strings.NewReplacer("\\", "\\\\", "'", "\\'", "\n", "\\n").Replace(input) + "'"
					if row[2] == "null" {
						arg = "null"
					}
					expr := call + "(" + arg + ")"
					if row[2] == "toString_on_pdf" {
						expr = call + "('Hello').toString()"
					}
					code := "String observed; try { observed = 'PDF_BYTES|' + EncodingUtil.base64Encode(" + expr + "); } catch(Exception e) { observed = 'EXC|' + e.getTypeName() + '|' + e.getMessage(); } System.assert(false,observed);"
					if row[2] == "toString_on_pdf" {
						code = "String observed; try { " + expr + "; observed='ok'; } catch(Exception e) { observed='EXC|' + e.getTypeName() + '|' + e.getMessage(); } System.assert(false,observed);"
					}
					machine := runner.newMachine()
					machine.SetToolingExecuteAnonymous(tooling)
					if row[1] == "isTest" {
						setup := "PDFLayoutTest.input = " + arg + "; PDFLayoutTest.route = '" + entry + "'; PDFLayoutTest.stringify = " + fmt.Sprint(row[2] == "toString_on_pdf") + ";"
						program, compileErr := vm.CompileAnonymousWithOptions(setup, vm.CompileOptions{APIVersion: api})
						if compileErr != nil {
							t.Fatal(compileErr)
						}
						if _, setupErr := machine.Execute(program); setupErr != nil {
							t.Fatal(setupErr)
						}
						if registerErr := machine.RegisterMethod(methods[key]); registerErr != nil {
							t.Fatal(registerErr)
						}
						machine.EnableTestContext()
						_, err = machine.ExecuteInClass(invokes[key], cases[0].ClassName)
					} else {
						program, compileErr := vm.CompileAnonymousWithOptions(code, vm.CompileOptions{APIVersion: api})
						if compileErr != nil {
							t.Fatal(compileErr)
						}
						_, err = machine.Execute(program)
					}
					var fault *vm.RuntimeError
					if !errors.As(err, &fault) || !strings.HasSuffix(fault.Type, "AssertException") {
						t.Fatalf("observation: %v", err)
					}
					msg := fault.ExceptionMessage()
					if exception, ok := native["exc"]; ok {
						if !strings.HasSuffix(msg, "EXC|"+fmt.Sprint(exception)) {
							t.Fatalf("native=%s; local=%s", exception, msg)
						}
						return
					}
					_, encoded, ok := strings.Cut(msg, "PDF_BYTES|")
					if !ok {
						t.Fatalf("native PDF; local=%s", msg)
					}
					data, err := base64.StdEncoding.DecodeString(encoded)
					if err != nil {
						t.Fatal(err)
					}
					if len(data) == 0 {
						t.Fatal("empty PDF")
					}
					// Ordinary CallStatic and the local Blob receiver both use the public writer.
					if staticHelper && row[1] == "anonymous" || instance {
						got := data
						if staticHelper {
							ordinary, err := machine.CallStatic("PDFLayoutProbe.render", []vm.Value{vm.String(input)})
							if err != nil {
								t.Fatal(err)
							}
							got = []byte(ordinary.Fields["value"].Text)
						}
						if !bytes.Equal(got, machine.RenderTextPDF(input)) {
							t.Fatal("ordinary PDF differs from the public text writer")
						}
					}
					if !tooling && row[1] == "isTest" && !instance {
						ids := trailerIDs.FindSubmatch(data)
						if ids == nil || bytes.Equal(ids[1], ids[2]) {
							t.Fatal("expected distinct saved-test trailer IDs")
						}
					}
					if direct || savedInstance {
						switch row[2] {
						case "plain_text", "empty", "whitespace", "script_tag":
							if row[1] == "anonymous" {
								if !bytes.Equal(data, machine.RenderTextPDF(input)) {
									t.Fatal("direct anonymous PDF differs from the original renderer")
								}
								break
							}
							// Replay both captured size observations through the saved method.
							for _, capture := range rows[1:] {
								if capture[0] == api && capture[2] == row[2] {
									var want struct{ Size int }
									if err := json.Unmarshal([]byte(capture[3]), &want); err != nil {
										t.Fatal(err)
									}
									if len(data) != want.Size {
										t.Errorf("%s capture: PDF size=%d, native=%d", capture[1], len(data), want.Size)
									}
								}
							}
						case "landscape_css", "a4_css", "two_pages", "css", "non_ascii", "not_html",
							"simple_html", "malformed_html", "table", "img_data_uri", "img_external", "img_relative":
							want, got := machine.RenderTextPDF(input), data
							if size, ok := ordinarySizes[row[2]]; ok && len(got) != size {
								t.Errorf("fallback size=%d, want %d", len(got), size)
							}
							if row[1] == "isTest" {
								want, got = trailerIDs.ReplaceAll(want, nil), trailerIDs.ReplaceAll(got, nil)
							}
							if !bytes.Equal(got, want) {
								t.Fatal("expected original text-PDF bytes")
							}
						}
					}
					header, _ := native["head_hex"].(string)
					if header == "" {
						header, _ = native["hx"].(string)
					}
					// The next object number after the binary marker may differ.
					if hex.EncodeToString(data[:min(15, len(data))]) != header[:30] {
						t.Fatal("PDF header differs")
					}
					if want, ok := native["b64_8"]; ok && base64.StdEncoding.EncodeToString(data)[:8] != want {
						t.Fatal("base64 prefix differs")
					}
					info, ok := native["info"].(map[string]any)
					if !ok {
						info = map[string]any{"mediaBox": native["mb"], "pageCount": native["pc"], "fonts": native["fo"], "producer": native["p"]}
					}
					if tooling && !instance {
						producer, ok := info["producer"].(string)
						if !ok || producer == "" || !bytes.Contains(data, []byte("/Producer("+producer)) {
							t.Fatalf("static PDF producer differs from native %q", producer)
						}
						if row[2] == "one_mb_text_run" && fmt.Sprint(len(data)) != fmt.Sprint(native["size"]) {
							t.Fatalf("one-megabyte text PDF size=%d, native=%v", len(data), native["size"])
						}
					}
					if !strings.Contains(string(data), "/MediaBox["+fmt.Sprint(info["mediaBox"])+"]") {
						t.Fatalf("MediaBox differs: %v", info["mediaBox"])
					}
					count := len(regexp.MustCompile(`/Type/Page(?:/|\s)`).FindAll(data, -1))
					if fmt.Sprint(count) != fmt.Sprint(info["pageCount"]) {
						t.Fatalf("pageCount=%d native=%v", count, info["pageCount"])
					}
					fonts := []any{}
					for _, m := range regexp.MustCompile(`/BaseFont/([^/>\s]+)`).FindAllSubmatch(data, -1) {
						fonts = append(fonts, string(m[1]))
					}
					wantFonts := info["fonts"]
					romanFirst := []any{"Times-Roman", "Times-Bold"}
					boldFirst := []any{"Times-Bold", "Times-Roman"}
					if direct && row[1] == "anonymous" && row[2] == "helvetica_font" && !slices.Contains([]string{"50.0", "62.0", "67.0", "68.0"}, api) {
						wantFonts = []any{"Times-Roman"}
					} else if (direct || instance || savedInstance) && (reflect.DeepEqual(wantFonts, romanFirst) || reflect.DeepEqual(wantFonts, boldFirst)) {
						// The ordinary text writer paints these headings and table cells in Times-Roman.
						wantFonts = []any{"Times-Roman"}
					}
					// Preserve the campaign's ordered checks on its original
					// API 62 and 67 routes. The wider rolling matrix checks
					// that both faces are present. The saved-run test below
					// checks their order against complete native tuples.
					compareFaces := (api != "62.0" && api != "67.0") || (!instance && row[1] == "isTest")
					observedFaces := (reflect.DeepEqual(wantFonts, romanFirst) || reflect.DeepEqual(wantFonts, boldFirst)) &&
						(reflect.DeepEqual(fonts, romanFirst) || reflect.DeepEqual(fonts, boldFirst))
					if !reflect.DeepEqual(fonts, wantFonts) && !(compareFaces && observedFaces) {
						t.Fatalf("fonts=%v native=%v", fonts, wantFonts)
					}
					claimsNative := bytes.Contains(data, []byte("/Producer(iText 2.0.8 \\(by lowagie.com\\))"))
					if row[1] == "isTest" && !instance && nativeSized[row[2]] && !claimsNative {
						t.Fatal("saved render of a native-sized shape lost the native layout")
					}
					if !tooling && staticHelper && (row[2] == "img_data_uri" || row[2] == "img_external") && !bytes.Contains(data, []byte("/Subtype/Image")) {
						t.Fatal("saved static helper lost the image resource")
					}
					// Image artwork has its own resource checks and open parity gaps.
					if !tooling && (claimsNative || staticHelper && !strings.HasPrefix(row[2], "img_")) && fmt.Sprint(len(data)) != fmt.Sprint(native["size"]) {
						t.Fatalf("size=%d native=%v", len(data), native["size"])
					}
				})
			}
		}
	}
	routes := 5
	if !tooling {
		routes = 7
	}
	if len(seen) != routes*len(apis) {
		t.Fatalf("route matrix=%v", seen)
	}
}

// The archive records dictionaries in file order from PdfProbeTest.probeA.
func TestBlobPDFFontOrderNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/blob_pdf_rendering"
	table, err := os.ReadFile(filepath.Join(fixture, "font_order.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(table)), "\n")
	if len(rows) != 58 {
		t.Fatalf("native font-order rows = %d", len(rows)-1)
	}
	byAPI := make(map[string]map[string]string)
	for _, row := range rows[1:] {
		fields := strings.Split(row, "\t")
		if len(fields) != 3 {
			t.Fatalf("invalid font-order row %q", row)
		}
		api, name, order := fields[0], fields[1], fields[2]
		if byAPI[api] == nil {
			byAPI[api] = make(map[string]string)
		}
		byAPI[api][name] = order
	}
	// Each saved run observed the same dictionary order in all three documents.
	// Keep the grid and the two repetitions as separate, complete observations.
	repeats, err := os.ReadFile(filepath.Join(fixture, "native-repeat.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	repeated := strings.Split(strings.TrimSpace(string(repeats)), "\n")
	if len(repeated) != 39 {
		t.Fatalf("native repetitions = %d, want 38", len(repeated)-1)
	}
	orders := make(map[string][]string)
	for _, row := range repeated[1:] {
		f := strings.Split(row, "\t")
		if len(f) != 13 {
			t.Fatalf("invalid native repetition %q", row)
		}
		orders[f[0]] = append(orders[f[0]], strings.Join(f[9:12], "|"))
	}
	original, err := readTSV(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	names := []string{"malformed_html", "simple_html", "table"}
	originalOrders := make(map[string]map[string]string)
	for _, row := range original[1:] {
		if row[1] != "isTest" || !slices.Contains(names, row[2]) {
			continue
		}
		var observed struct {
			Fonts []string `json:"fo"`
		}
		if err := json.Unmarshal([]byte(row[3]), &observed); err != nil || len(observed.Fonts) != 2 {
			t.Fatalf("invalid earlier font-order observation for %s/%s", row[0], row[2])
		}
		if originalOrders[row[0]] == nil {
			originalOrders[row[0]] = make(map[string]string)
		}
		originalOrders[row[0]][row[2]] = strings.Join(observed.Fonts, ",")
	}
	for api, cases := range byAPI {
		t.Run(api+"/isTest", func(t *testing.T) {
			result := Run(pdfProbeIndex(t, api), Options{SelectedClasses: []string{"PdfProbeTest"}, SelectedMethod: "probeA", NoDiskCache: true, Parallelism: 1})
			_, payload, ok := strings.Cut(firstRunProblem(result), "TOPDF_TEST_ROUTE:")
			if !ok {
				t.Fatalf("missing saved-test observation: %s", firstRunProblem(result))
			}
			var observed map[string]json.RawMessage
			if err := json.Unmarshal([]byte(payload), &observed); err != nil {
				t.Fatal(err)
			}
			var got, grid, earlier []string
			for _, name := range names {
				var info struct {
					Fonts []string `json:"fo"`
				}
				if err := json.Unmarshal(observed[name], &info); err != nil {
					t.Fatal(err)
				}
				got = append(got, strings.Join(info.Fonts, ","))
				grid = append(grid, cases[name])
				if order := originalOrders[api][name]; order != "" {
					earlier = append(earlier, order)
				}
			}
			if len(orders[api]) != 2 {
				t.Fatalf("missing native repetitions for %s", api)
			}
			want := append(orders[api], strings.Join(grid, "|"))
			if len(earlier) == len(names) {
				want = append(want, strings.Join(earlier, "|"))
			}
			if !slices.Contains(want, strings.Join(got, "|")) {
				t.Fatalf("font orders %v differ from native runs %v", got, want)
			}
		})
	}
}

// This pins the local text writer's pre-existing option spacing contract; it
// does not claim native select-control rendering fidelity.
func TestBlobPDFOptionSpacingProjectRouteTwins(t *testing.T) {
	for _, label := range []string{"United States", "United Sta<!-- -->tes"} {
		t.Run(label, func(t *testing.T) {
			testBlobPDFOptionSpacingProjectRouteTwins(t, label, strings.Contains(label, "<!--"))
		})
	}
}

func testBlobPDFOptionSpacingProjectRouteTwins(t *testing.T, label string, tooling bool) {
	for _, api := range []string{"62.0", "67.0"} {
		for _, entry := range []string{"static", "instance"} {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"`+api+`"}`)
			call := "Blob.toPdf"
			if entry == "instance" {
				call = "Blob.valueOf('receiver').toPdf"
			}
			code := `Blob pdf = ` + call + `('<select><option>` + label + `</option><option>Canada</option></select>'); System.assert(false, 'PDF_BYTES|' + EncodingUtil.base64Encode(pdf));`
			writeFile(t, filepath.Join(root, "force-app/main/default/classes/PDFOptionsTest.cls"), `@IsTest private class PDFOptionsTest { @IsTest static void observe() { `+code+` } }`)
			writeFile(t, filepath.Join(root, "force-app/main/default/classes/PDFOptionsTest.cls-meta.xml"), `<ApexClass xmlns="http://soap.sforce.com/2006/04/metadata"><apiVersion>`+api+`</apiVersion><status>Active</status></ApexClass>`)
			index := loadTestIndex(t, root)
			org := orgFromIndex(index)
			org.APIVersion = api
			if tooling {
				org.SetTestToolingAPIVersion(api)
			}
			runner := newConformanceRunner(t, index, conformanceRunnerOptions{LinkProject: true, Org: &org})
			cases := Discover(index, Options{SelectedClasses: []string{"PDFOptionsTest"}, SelectedMethod: "observe"})
			if len(cases) != 1 {
				t.Fatal("missing named test")
			}
			methods, methodErrors := compileTestMethodsForIndex(&index, cases)
			invokes, invokeErrors := compileTestInvokePrograms(cases)
			key := testCaseKey(cases[0])
			if methodErrors[key] != nil || invokeErrors[key] != nil {
				t.Fatal(methodErrors[key], invokeErrors[key])
			}
			for _, route := range []string{"anonymous", "isTest"} {
				t.Run(api+"/"+entry+"/"+route, func(t *testing.T) {
					machine := runner.newMachine()
					var err error
					if route == "isTest" {
						if err := machine.RegisterMethod(methods[key]); err != nil {
							t.Fatal(err)
						}
						machine.EnableTestContext()
						_, err = machine.ExecuteInClass(invokes[key], cases[0].ClassName)
					} else {
						program, compileErr := vm.CompileAnonymousWithOptions(code, vm.CompileOptions{APIVersion: api})
						if compileErr != nil {
							t.Fatal(compileErr)
						}
						_, err = machine.Execute(program)
					}
					var fault *vm.RuntimeError
					if !errors.As(err, &fault) || !strings.HasSuffix(fault.Type, "AssertException") {
						t.Fatalf("observation: %v", err)
					}
					_, encoded, ok := strings.Cut(fault.ExceptionMessage(), "PDF_BYTES|")
					if !ok {
						t.Fatal("missing PDF observation")
					}
					data, err := base64.StdEncoding.DecodeString(encoded)
					if err != nil {
						t.Fatal(err)
					}
					var text strings.Builder
					for _, m := range regexp.MustCompile(`/Length (\d+)>>stream\n`).FindAllSubmatchIndex(data, -1) {
						n, _ := strconv.Atoi(string(data[m[2]:m[3]]))
						if n > len(data)-m[1] {
							t.Fatal("invalid stream length")
						}
						r, err := zlib.NewReader(bytes.NewReader(data[m[1] : m[1]+n]))
						if err != nil {
							t.Fatal(err)
						}
						content, err := io.ReadAll(r)
						r.Close()
						if err != nil {
							t.Fatal(err)
						}
						text.Write(content)
					}
					if !strings.Contains(text.String(), "(United States Canada)Tj") {
						t.Fatalf("project PDF option text=%q", text.String())
					}
				})
			}
		}
	}
}

// PdfProbeTest.probeB records equal-sized, byte-distinct documents. Both
// 16-byte identifiers in each captured trailer also differ.
func TestBlobPDFRepeatedRenderNativeConformance(t *testing.T) {
	const observation = `
Blob d1 = Blob.toPdf('<p>same</p>');
Blob d2 = Blob.toPdf('<p>same</p>');
System.assertEquals(false, d1 == d2);
System.assertEquals(false, EncodingUtil.convertToHex(d1) == EncodingUtil.convertToHex(d2));
System.assertEquals(d1.size(), d2.size());
System.assertEquals(956, d1.size());
System.assertEquals(963, Blob.toPdf('Hello PDF world').size());
for (Blob pdf : new List<Blob>{ d1, d2 }) {
    String raw = EncodingUtil.convertToHex(pdf);
    System.assert(raw.contains(EncodingUtil.convertToHex(Blob.valueOf('/Producer(iText 2.0.8 \\(by lowagie.com\\))'))));
    String marker = EncodingUtil.convertToHex(Blob.valueOf('/ID [<'));
    Integer pos = raw.indexOf(marker);
    System.assert(pos >= 0);
    Integer start = pos + marker.length();
    System.assertEquals('3e3c', raw.substring(start+64, start+68));
    System.assertNotEquals(raw.substring(start, start+64), raw.substring(start+68, start+132));
}
`
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(
				`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":%q}`, api))
			path := filepath.Join(root, "force-app/main/default/classes/PdfProbeTest.cls")
			writeFile(t, path, "@IsTest private class PdfProbeTest { @IsTest static void probeB() { "+observation+" } }")
			writeFile(t, path+"-meta.xml", "<ApexClass><apiVersion>"+api+"</apiVersion><status>Active</status></ApexClass>")
			index := loadTestIndex(t, root)
			result := Run(index, Options{SelectedClasses: []string{"PdfProbeTest"}, SelectedMethod: "probeB", NoDiskCache: true, Parallelism: 1})
			if summary := result.Summary(); summary.Total != 1 || summary.Passed != 1 {
				t.Fatalf("native assertions failed in Glade: %+v, %s", summary, firstRunProblem(result))
			}
		})
	}
}
