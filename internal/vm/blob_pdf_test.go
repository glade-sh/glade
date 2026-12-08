package vm

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func blobPDFThroughRoute(t *testing.T, input, route string, now time.Time) []byte {
	t.Helper()
	call := "Blob.toPdf"
	if route == "instance" {
		call = "Blob.valueOf('receiver').toPdf"
	}
	quoted := "'" + strings.NewReplacer("\\", "\\\\", "'", "\\'", "\n", "\\n").Replace(input) + "'"
	program, err := CompileAnonymous("Blob pdf = " + call + "(" + quoted + ");")
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	machine.fakeNow = now
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	return []byte(result.Vars["pdf"].Fields["value"].Text)
}

func TestBlobPDFRepeatedAnonymousNativeConformance(t *testing.T) {
	const source = `Blob first = Blob.toPdf('<p>same</p>'); Blob second = Blob.toPdf('<p>same</p>');`
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			firstRun, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			first := firstRun.Vars["first"].Fields["value"].Text
			second := firstRun.Vars["second"].Fields["value"].Text
			if first == second || len(first) != len(second) {
				t.Fatalf("expected distinct, equally sized PDF documents, got lengths %d and %d", len(first), len(second))
			}
			secondRun, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			if first != secondRun.Vars["first"].Fields["value"].Text || second != secondRun.Vars["second"].Fields["value"].Text {
				t.Fatal("a fresh execution did not reproduce the same document sequence")
			}
		})
	}
}

// PdfProbe.run renders the pair inside the saved class on the anonymous route.
func TestBlobPDFRepeatedAnonymousSavedHelperNativeConformance(t *testing.T) {
	const observation = `
Blob d1 = Blob.toPdf('<p>same</p>');
Blob d2 = Blob.toPdf('<p>same</p>');
System.assertEquals(false, EncodingUtil.convertToHex(d1) == EncodingUtil.convertToHex(d2));
System.assertEquals(d1.size(), d2.size());
`
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			options := CompileOptions{APIVersion: api}
			body, err := CompileAnonymousWithOptions(observation, options)
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			if err := machine.RegisterClass(Class{Name: "PdfProbe", APIVersion: api, Methods: map[string]Method{
				"run": {Name: "PdfProbe.run", ClassName: "PdfProbe", IsStatic: true, ReturnType: "void", APIVersion: api, Program: body},
			}}); err != nil {
				t.Fatal(err)
			}
			entry, err := CompileAnonymousWithOptions("PdfProbe.run();", options)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(entry); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestBlobPDFTrailerIdentity(t *testing.T) {
	raw, err := os.ReadFile("testdata/conformance/pdf_trailer_identity/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(rows) != 20 {
		t.Fatalf("got %d native rows, want one per API 50–68", len(rows)-1)
	}
	pair := regexp.MustCompile(`^<([0-9a-f]{32})><([0-9a-f]{32})>$`)
	seenNative := make(map[string]bool)
	seenLocal := make(map[string]bool)
	for i, row := range rows[1:] {
		fields := strings.Split(row, "\t")
		api := fmt.Sprintf("%d.0", 50+i)
		if len(fields) != 3 || fields[0] != api {
			t.Fatalf("invalid native row for %s", api)
		}
		t.Run(api, func(t *testing.T) {
			body, err := CompileAnonymousWithOptions("return Blob.toPdf('<p>same</p>');", CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			machine.EnableTestContext()
			err = machine.RegisterMethod(Method{Name: "PDFIdentity.render", ClassName: "PDFIdentity", IsStatic: true, Access: "public", ReturnType: "Blob", APIVersion: api, Program: body})
			if err != nil {
				t.Fatal(err)
			}
			calls, err := CompileAnonymousWithOptions("Blob first = PDFIdentity.render(); Blob second = PDFIdentity.render();", CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			result, err := machine.ExecuteInClass(calls, "PDFIdentity")
			if err != nil {
				t.Fatal(err)
			}
			var localIDs, nativeIDs []string
			for j, name := range []string{"first", "second"} {
				pdf := result.Vars[name].Fields["value"].Text
				_, trailer, ok := strings.Cut(pdf, "trailer\n")
				_, ids, hasID := strings.Cut(trailer, "/ID [")
				encoded, _, closed := strings.Cut(ids, "]")
				local, native := pair.FindStringSubmatch(encoded), pair.FindStringSubmatch(fields[j+1])
				if !ok || !hasID || !closed || local == nil || native == nil {
					t.Fatalf("%s document has invalid trailer IDs", name)
				}
				localIDs = append(localIDs, local[1:]...)
				nativeIDs = append(nativeIDs, native[1:]...)
			}
			// Each captured render has two fresh identifiers, including across executions.
			for n, nativeID := range nativeIDs {
				if seenNative[nativeID] {
					t.Fatalf("native capture repeats trailer ID %d", n)
				}
				if seenLocal[localIDs[n]] {
					t.Errorf("local render repeats trailer ID %d", n)
				}
				seenNative[nativeID] = true
				seenLocal[localIDs[n]] = true
			}
		})
	}
}

func TestBlobPDFRepeatDocumentBytes(t *testing.T) {
	const input = "<p>same</p>"
	for _, tc := range []struct{ name, api, call string }{
		{"anonymous API 61", "61.0", "Blob.toPdf"},
		{"instance API 62", "62.0", "Blob.valueOf('receiver').toPdf"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expr := tc.call + "('" + input + "')"
			program, err := CompileAnonymousWithOptions("Blob first = "+expr+"; Blob second = "+expr+";", CompileOptions{APIVersion: tc.api})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			result, err := machine.Execute(program)
			if err != nil {
				t.Fatal(err)
			}
			want := string(machine.RenderTextPDF(input))
			for _, name := range []string{"first", "second"} {
				if name == "second" && tc.call == "Blob.toPdf" {
					// NATIVE plain internal/apextest/testdata/conformance/g2p_pdf/org.tsv:156 anonymous 61.0
					// The ordinary writer repeats the first 16 bytes of the sequence-1 digest.
					id := [16]byte{0x15, 0x97, 0x15, 0x3e, 0x15, 0xf3, 0x51, 0xc7, 0xdc, 0x6e, 0x91, 0x0a, 0x4a, 0xba, 0x20, 0x4b}
					want = string(renderTextPDF(input, machine.fakeNow, producerString(), [2][16]byte{id, id}, false))
				}
				if got := result.Vars[name].Fields["value"].Text; got != want {
					t.Errorf("%s differs from its expected document bytes", name)
				}
			}
		})
	}
}

// No native capture records the trailer ID pair for these routes, so they
// keep the text writer's repeated first half.
func TestBlobPDFUncapturedRoutesRepeatTrailerIDHalf(t *testing.T) {
	pair := regexp.MustCompile(`/ID \[<([0-9a-f]{32})><([0-9a-f]{32})>\]`)
	program, err := CompileAnonymousWithOptions(`Blob first = Blob.toPdf('<p>same</p>'); Blob second = Blob.toPdf('<p>same</p>');`, CompileOptions{APIVersion: "62.0"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := New(nil).Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	docs := map[string]string{
		"anonymous first":  result.Vars["first"].Fields["value"].Text,
		"anonymous second": result.Vars["second"].Fields["value"].Text,
		"text writer":      string(RenderTextPDF("<p>same</p>", time.Time{}, "local")),
	}
	for name, pdf := range docs {
		ids := pair.FindStringSubmatch(pdf)
		if ids == nil || ids[1] != ids[2] {
			t.Errorf("%s: trailer ID halves differ", name)
		}
	}
}

// Saved-test captures pin plain text and unstyled paragraphs. Shapes whose
// native size differs from the captured layout keep the text writer.
func TestBlobPDFSavedLayoutKeyedOnCapturedMarkup(t *testing.T) {
	id := regexp.MustCompile(`/ID \[<[0-9a-f]{32}><[0-9a-f]{32}>\]`)
	render := func(input string) []byte {
		machine := New(nil)
		machine.EnableTestContext()
		machine.currentMethod = Method{ClassName: "PDFShapeTest", APIVersion: "62.0"}
		machine.fakeNow = time.Time{}
		return machine.renderStaticBlobPDF(input)
	}
	for _, input := range []string{
		"Hello PDF world", "", "   ", "<p>same</p>",
		`<html><body><script>document.write("js")</script><p>after script</p></body></html>`,
	} {
		if !bytes.Contains(render(input), []byte("/Producer(iText 2.0.8 \\(by lowagie.com\\))")) {
			t.Errorf("%q: missing the captured saved layout", input)
		}
	}
	for _, input := range []string{
		`<html><head><style>@page{size:A4}</style></head><body><p>a4</p></body></html>`,
		`<html><head><style>body{font-family:Arial;color:#f00} p{margin:40px}</style></head><body><p>styled</p></body></html>`,
		`<html><head><style>@page{size:landscape;margin:0}</style></head><body><p>wide</p></body></html>`,
		`<html><body><p>unclosed <b>bold<p>next</body>`,
		`<html><body><p>café naïve € 日本語 Здравствуй</p></body></html>`,
		`<<<<not html >>>> & stuff`,
		`<html><body><h1>Title</h1><p>Hello <b>bold</b> world</p></body></html>`,
		`<html><body><table border="1"><tr><th>A</th><th>B</th></tr><tr><td>1</td><td>2</td></tr></table></body></html>`,
		`<html><head><style>.pb{page-break-before:always}</style></head><body><p>one</p><div class="pb"></div><p>two</p></body></html>`,
	} {
		got := id.ReplaceAll(render(input), nil)
		want := id.ReplaceAll(RenderTextPDF(input, time.Time{}, producerString()), nil)
		if !bytes.Equal(got, want) {
			t.Errorf("%q: saved render left the text writer", input)
		}
	}
}

// parseBlobPDF checks classic xref offsets and direct stream lengths, then
// extracts escaped literal strings from Flate content streams.
func parseBlobPDF(t *testing.T, data []byte) (int, string) {
	t.Helper()
	sx := regexp.MustCompile(`startxref\s+(\d+)`).FindSubmatch(data)
	if sx == nil {
		t.Fatal("missing startxref")
	}
	offset, _ := strconv.Atoi(string(sx[1]))
	if offset < 0 || offset >= len(data) {
		t.Fatal("invalid xref offset")
	}
	lines := strings.Split(string(data[offset:]), "\n")
	if lines[0] != "xref" {
		t.Fatal("xref offset does not address xref")
	}
	var start, count int
	if _, err := fmt.Sscanf(lines[1], "%d %d", &start, &count); err != nil || start != 0 || count < 6 || len(lines) < count+2 {
		t.Fatal("invalid xref table")
	}
	free := map[int]int{}
	for n, line := range lines[2 : count+2] {
		var off, generation int
		var state string
		if _, err := fmt.Sscanf(line, "%d %d %s", &off, &generation, &state); err != nil {
			t.Fatal(err)
		}
		if state == "f" {
			free[n] = off
		}
		if state == "n" && (off < 0 || off >= len(data) || !bytes.HasPrefix(data[off:], []byte(fmt.Sprintf("%d 0 obj", n)))) {
			t.Fatalf("invalid object %d offset %d", n, off)
		}
	}
	linked := map[int]bool{0: true}
	for next := free[0]; next != 0; next = free[next] {
		if _, ok := free[next]; !ok || linked[next] {
			t.Fatal("invalid free-object chain")
		}
		linked[next] = true
	}
	if len(linked) != len(free) {
		t.Fatal("unlinked free xref entry")
	}
	var text []string
	streams := regexp.MustCompile(`/Length (\d+)>>stream\n`).FindAllSubmatchIndex(data, -1)
	for _, m := range streams {
		length, _ := strconv.Atoi(string(data[m[2]:m[3]]))
		end := m[1] + length
		if end > len(data) || !bytes.HasPrefix(data[end:], []byte("\nendstream")) {
			t.Fatal("invalid direct stream length")
		}
		zr, err := zlib.NewReader(bytes.NewReader(data[m[1]:end]))
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(zr)
		zr.Close()
		if err != nil {
			t.Fatal(err)
		}
		for _, lit := range regexp.MustCompile(`\(((?:\\.|[^\\)])*)\)Tj`).FindAllSubmatch(content, -1) {
			text = append(text, regexp.MustCompile(`\\(.)`).ReplaceAllString(string(lit[1]), "$1"))
		}
	}
	if len(streams) == 0 {
		t.Fatal("missing Flate streams")
	}
	pages := len(regexp.MustCompile(`/Type/Page(?:/|\s)`).FindAll(data, -1))
	return pages, strings.Join(text, " ")
}

func TestBlobPDFStaticAndInstanceStructureRoundTrip(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, route := range []string{"static", "instance"} {
		t.Run(route, func(t *testing.T) {
			input := `<style>.pb { page-break-before: always; }</style><p>one (a)\b café 日本語</p><div class="pb"></div><p>two</p>`
			data := blobPDFThroughRoute(t, input, route, now)
			pages, text := parseBlobPDF(t, data)
			if pages != 2 || text != "one (a)\\b caf\xe9 two" {
				t.Fatalf("pages=%d text=%q", pages, text)
			}
			for _, want := range []string{"%PDF-1.4\n%\xe2\xe3\xcf\xd3\n", "/Type/Pages/Count 2", "/MediaBox[0 0 612 792]", "/BaseFont/Times-Roman", "/Encoding/WinAnsiEncoding", "/Filter/FlateDecode", "/Producer(glade ", "/CreationDate(D:20260102030405Z)", "/ID [<"} {
				if !bytes.Contains(data, []byte(want)) {
					t.Errorf("missing %q", want)
				}
			}
			if !bytes.Equal(data, blobPDFThroughRoute(t, input, route, now)) {
				t.Error("same clock/input must be deterministic")
			}
			if bytes.Equal(data, blobPDFThroughRoute(t, input, route, now.Add(time.Second))) {
				t.Error("dates must follow the VM clock")
			}
		})
	}
}

func TestBlobPDFStaticAndInstancePageLayout(t *testing.T) {
	for _, route := range []string{"static", "instance"} {
		for _, tc := range []struct {
			name, input, box string
			pages            int
		}{
			{"empty", "", "612 792", 1},
			{"landscape", `<style>@page{size:landscape}</style><p>wide</p>`, "792 612", 1},
			{"a4", `<style>@page{size:A4}</style>a4`, "595.28 841.88", 1},
			{"inlineBreak", `one<div style="page-break-before:always">two</div>`, "612 792", 2},
			{"paragraphOverflow", strings.Repeat("<p>line</p>", 150), "612 792", 3},
			{"unbrokenMegabyte", strings.Repeat("x", 1000000), "612 792", 1},
		} {
			t.Run(route+"/"+tc.name, func(t *testing.T) {
				data := blobPDFThroughRoute(t, tc.input, route, time.Time{})
				pages, _ := parseBlobPDF(t, data)
				if pages != tc.pages || !bytes.Contains(data, []byte("/MediaBox[0 0 "+tc.box+"]")) {
					t.Fatalf("pages=%d want=%d; box=%s", pages, tc.pages, tc.box)
				}
			})
		}
	}
}

func TestBlobPDFNativeSamplesStructureRoundTrip(t *testing.T) {
	for _, name := range []string{"sample62.0_SAMPLE_PLAIN.pdf", "sample62.0_TEST.pdf"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile("../apextest/testdata/conformance/blob_pdf_rendering/" + name)
			if err != nil {
				t.Fatal(err)
			}
			pages, text := parseBlobPDF(t, data)
			if pages != 1 || text != "Hello PDF world" {
				t.Fatalf("pages=%d text=%q", pages, text)
			}
		})
	}
}

func TestBlobPDFStaticAndInstanceWinAnsiWhitespace(t *testing.T) {
	for _, route := range []string{"static", "instance"} {
		for _, input := range []string{"Â… text", "text Â…", "text Â… text"} {
			t.Run(route+"/"+input, func(t *testing.T) {
				data := blobPDFThroughRoute(t, input, route, time.Time{})
				_, text := parseBlobPDF(t, data)
				want := strings.ReplaceAll(input, "Â…", "\xc2\x85")
				if text != want {
					t.Fatalf("WinAnsi text=%q want=%q", text, want)
				}
			})
		}
	}
}

func TestBlobPDFStaticAndInstanceOptionSpacing(t *testing.T) {
	for _, route := range []string{"static", "instance"} {
		for _, tc := range []struct{ name, input, want string }{
			{"inlineText", `<p>Can<span>a</span>da</p>`, "Canada"},
			{"adjacentOptions", `<select><option>United States</option><option>Canada</option></select>`, "United States Canada"},
			{"surroundingText", `Before<select><option>United States</option><option>Canada</option></select>After`, "Before United States Canada After"},
			{"existingSpaces", `Before <select><option> United States </option><option> Canada </option></select> After`, "Before United States Canada After"},
		} {
			t.Run(route+"/"+tc.name, func(t *testing.T) {
				data := blobPDFThroughRoute(t, tc.input, route, time.Time{})
				_, text := parseBlobPDF(t, data)
				if text != tc.want {
					t.Fatalf("option text=%q want=%q", text, tc.want)
				}
			})
		}
	}
}

// The source and render route for this capture are in PdfProbeTest.sample.
// Supply the capture's clock and compare both sides of its volatile trailer ID.
func TestBlobPDFSavedSampleBytes(t *testing.T) {
	native, err := os.ReadFile("../apextest/testdata/conformance/blob_pdf_rendering/sample62.0_TEST.pdf")
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	machine.fakeNow = capturedPDFTime(t, native)
	machine.EnableTestContext()
	machine.currentMethod = Method{ClassName: "PDFSampleTest", APIVersion: "62.0"}
	pdf := machine.renderStaticBlobPDF("<html><body><p>Hello PDF world</p></body></html>")
	assertCapturedPDFBytes(t, pdf, native)
}

func capturedPDFTime(t *testing.T, native []byte) time.Time {
	t.Helper()
	stamp := regexp.MustCompile(`/CreationDate\(D:(\d{14})Z\)`).FindSubmatch(native)
	if len(stamp) != 2 {
		t.Fatal("native PDF has no UTC creation date")
	}
	now, err := time.Parse("20060102150405", string(stamp[1]))
	if err != nil {
		t.Fatal(err)
	}
	return now
}

func assertCapturedPDFBytes(t *testing.T, pdf, native []byte) {
	t.Helper()
	id := regexp.MustCompile(`/ID \[<[0-9a-f]{32}><[0-9a-f]{32}>\]`)
	actualID, capturedID := id.FindIndex(pdf), id.FindIndex(native)
	if actualID == nil || capturedID == nil {
		t.Fatal("missing PDF document identifiers")
	}
	if !bytes.Equal(pdf[:actualID[0]], native[:capturedID[0]]) ||
		!bytes.Equal(pdf[actualID[1]:], native[capturedID[1]:]) {
		t.Fatalf("saved Blob.toPdf bytes differ from the captured document (local %d bytes, native %d)", len(pdf), len(native))
	}
}

func TestBlobPDFCallStaticInvocation(t *testing.T) {
	program, err := CompileAnonymous("return Blob.toPdf('same');")
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterMethod(Method{Name: "PDF.render", ClassName: "PDF", IsStatic: true, ReturnType: "Blob", APIVersion: "61.0", Program: program}); err != nil {
		t.Fatal(err)
	}
	render := func() string {
		t.Helper()
		pdf, err := machine.CallStatic("PDF.render", nil)
		if err != nil {
			t.Fatal(err)
		}
		return pdf.Fields["value"].Text
	}
	first := render()
	if second := render(); second != first {
		t.Error("separate invocations produced different first documents")
	}
	// These calls share the outer request, as Visualforce callbacks do.
	defer machine.BeginReportTransaction()()
	if render() != first || render() == first {
		t.Error("callbacks did not share the request's document sequence")
	}
}
