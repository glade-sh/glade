package vm

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func blobPDFThroughRoute(t *testing.T, input, route string, now time.Time, api ...string) []byte {
	t.Helper()
	call := "Blob.toPdf"
	if route == "instance" {
		call = "Blob.valueOf('receiver').toPdf"
	}
	quoted := "'" + strings.NewReplacer("\\", "\\\\", "'", "\\'", "\n", "\\n").Replace(input) + "'"
	machine := New(nil)
	machine.fakeNow = now
	result := executeBlobPDF(t, machine, "Blob pdf = "+call+"("+quoted+");", api...)
	return []byte(result.Vars["pdf"].Fields["value"].Text)
}

func executeBlobPDF(t *testing.T, machine *VM, source string, api ...string) Result {
	t.Helper()
	options := CompileOptions{}
	if len(api) > 0 {
		options.APIVersion = api[0]
	}
	program, err := CompileAnonymousWithOptions(source, options)
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

var blobPDFTrailerIDs = regexp.MustCompile(`/ID \[<([a-f0-9]{32})><([a-f0-9]{32})>\]`)

func TestBlobPDFRepeatedToolingAnonymousNativeConformance(t *testing.T) {
	const source = `Blob first = Blob.toPdf('<p>same</p>'); Blob second = Blob.toPdf('<p>same</p>');`
	f, err := os.Open("../apextest/testdata/conformance/blob_pdf_rendering/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma, reader.LazyQuotes = '\t', true
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, row := range rows[1:] {
		if row[1] != "anonymous" || row[2] != "repeated_same_paragraph" {
			continue
		}
		count++
		t.Run(row[0], func(t *testing.T) {
			var want struct {
				Size1, Size2 int
				Equal        bool
			}
			if err := json.Unmarshal([]byte(row[3]), &want); err != nil {
				t.Fatal(err)
			}
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: row[0]})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			machine.SetToolingExecuteAnonymous(true)
			seen := make(map[string]bool)
			for range 2 {
				result, err := machine.Execute(program)
				if err != nil {
					t.Fatal(err)
				}
				first := result.Vars["first"].Fields["value"].Text
				second := result.Vars["second"].Fields["value"].Text
				if len(first) != want.Size1 || len(second) != want.Size2 || (first == second) != want.Equal {
					t.Fatalf("PDF sizes and equality = %d, %d, %t, want %d, %d, %t", len(first), len(second), first == second, want.Size1, want.Size2, want.Equal)
				}
				for _, doc := range []string{first, second} {
					trailer := blobPDFTrailerIDs.FindStringSubmatch(doc)
					if trailer == nil {
						t.Fatal("missing trailer IDs")
					}
					for _, id := range trailer[1:] {
						if seen[id] {
							t.Fatal("PDF trailer ID repeated")
						}
						seen[id] = true
					}
				}
			}
		})
	}
	if count != 19 {
		t.Fatalf("found %d native repeated-render rows, want 19", count)
	}
}

func TestBlobPDFInstanceRepeatedRenderPreservesBytes(t *testing.T) {
	const input = "<p>same</p>"
	const instance = "Blob.valueOf('receiver').toPdf('" + input + "')"
	const static = "Blob.toPdf('" + input + "')"
	source := "Blob first = " + instance + "; Blob second = " + instance + "; Blob staticFirst = " + static + "; Blob staticSecond = " + static + ";"
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "62.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	machine.SetToolingExecuteAnonymous(true)
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	want := string(machine.RenderTextPDF(input))
	for _, name := range []string{"first", "second"} {
		if got := result.Vars[name].Fields["value"].Text; got != want {
			t.Errorf("%s differs from the ordinary PDF renderer", name)
		}
	}
	ids := make(map[string]bool)
	for _, name := range []string{"staticFirst", "staticSecond"} {
		doc := result.Vars[name].Fields["value"].Text
		pair := blobPDFTrailerIDs.FindStringSubmatch(doc)
		if pair == nil {
			t.Fatalf("%s is missing trailer IDs", name)
		}
		for _, id := range pair[1:] {
			if ids[id] {
				t.Fatalf("%s reuses a trailer ID", name)
			}
			ids[id] = true
		}
	}
}

func TestBlobPDFLiteralBeforeTag(t *testing.T) {
	render := func(input string) []byte {
		return renderTextPDF(input, time.Time{}, nativeBlobPDFProducer, true, &pdfRenderState{})
	}
	for _, tag := range []string{"b", "x-card", "widget", `widget title=""`, "widget disabled", "widget disabled ", "B disabled "} {
		name, _, _ := strings.Cut(tag, " ")
		for _, suffix := range []string{"", "</" + name + ">"} {
			for _, label := range []string{"Visible", ">Visible", "> Visible"} {
				_, text := parseBlobPDF(t, render("<<"+tag+">"+label+suffix))
				if strings.ReplaceAll(text, " ", "") != "<"+strings.ReplaceAll(label, " ", "") {
					t.Errorf("tag %s, suffix %q painted %q, want %q", tag, suffix, text, "<"+label)
				}
			}
		}
	}
	for input, want := range map[string]string{
		"<<widget disabled >> Visible": "<> Visible",
		"<<B disabled >> Visible":      "<> Visible",
		"<<<<B disabled >>>> Visible":  "<<<>>> Visible",
	} {
		_, got := parseBlobPDF(t, render(input))
		if !strings.HasPrefix(got, strings.Split(want, ">")[0]) || !strings.HasSuffix(got, "> Visible") {
			t.Errorf("%q painted %q, want %q", input, got, want)
		}
	}
}

func TestBlobPDFAnonymousProducerNativeConformance(t *testing.T) {
	// Native control: 74a3601562:internal/apextest/testdata/conformance/
	// saved_test_outcomes/{producer.apex,controls.tsv}, API 68.0 anonymous.
	const source = `Blob pdf = Blob.toPdf('<style>.pb { page-break-before: always; }</style><p>one (a)\\b café 日本語</p><div class="pb"></div><p>two</p>');`
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	result, err := New(nil).Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	// Match PdfProbe.info, which records the bytes up to the first right parenthesis.
	const native = `iText 2.0.8 \(by lowagie.com\`
	pdf := result.Vars["pdf"].Fields["value"].Text
	_, metadata, found := strings.Cut(pdf, "/Producer(")
	producer, _, closed := strings.Cut(metadata, ")")
	if !found || !closed || producer != native {
		t.Fatalf("PDF producer = %q, native %q", producer, native)
	}
}

func TestBlobPDFRepeatedAnonymousNativeConformance(t *testing.T) {
	const source = `Blob first = Blob.toPdf('<p>same</p>'); Blob second = Blob.toPdf('<p>same</p>');`
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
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
			producer := producerString()
			if api == "68.0" {
				producer = nativeBlobPDFProducer
			}
			if first != string(RenderTextPDF("<p>same</p>", machine.fakeNow, producer)) {
				t.Error("first anonymous render differs from the original PDF bytes")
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

// Check the tie-break for independently captured orders and keep the
// unambiguous Bold-first observation at 63.0.
func TestBlobPDFSavedFontOrderKeepsRollingOrder(t *testing.T) {
	const heading = "<html><body><h1>Title</h1><p>Hello <b>bold</b> world</p></body></html>"
	const malformed = "<html><body><p>unclosed <b>bold<p>next</body>"
	for _, tc := range []struct {
		api, input string
		boldFirst  bool
	}{
		{"50.0", heading, false},
		{"52.0", malformed, false},
		{"52.0", heading, true},
		{"61.0", heading, false},
		{"63.0", heading, true},
	} {
		for range 8 {
			data := renderSavedTestPDF(t, tc.api, tc.input)
			roman := bytes.Index(data, []byte("/BaseFont/Times-Roman/"))
			bold := bytes.Index(data, []byte("/BaseFont/Times-Bold/"))
			if roman < 0 || bold < 0 {
				t.Fatal("missing Times font dictionary")
			}
			if got := bold < roman; got != tc.boldFirst {
				t.Fatalf("API %s with %q: Bold first = %t, want %t", tc.api, tc.input, got, tc.boldFirst)
			}
		}
	}
}

func TestBlobPDFRepeatDocumentBytes(t *testing.T) {
	const input = "<p>same</p>"
	// SHA-256 of the original renderer's complete PDF at the Unix epoch.
	const legacyDigest = "d707968b134d0de807aaa90b237cda696a463eacbcc36136097cb003bb2dbe4c"
	now := time.Unix(0, 0).UTC()
	check := func(t *testing.T, name, pdf string) {
		t.Helper()
		if digest := fmt.Sprintf("%x", sha256.Sum256([]byte(pdf))); digest != legacyDigest {
			t.Errorf("%s PDF has %d bytes and digest %s, want legacy digest %s", name, len(pdf), digest, legacyDigest)
		}
	}
	check(t, "standalone", string(RenderTextPDF(input, now, producerString())))
	for _, tc := range []struct{ name, api, call string }{
		{"anonymous API 61", "61.0", "Blob.toPdf"},
		{"anonymous API 49", "49.0", "Blob.toPdf"},
		{"anonymous API 69", "69.0", "Blob.toPdf"},
		{"instance API 62", "62.0", "Blob.valueOf('receiver').toPdf"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expr := tc.call + "('" + input + "')"
			machine := New(nil)
			machine.fakeNow = now
			result := executeBlobPDF(t, machine, "Blob first = "+expr+"; Blob second = "+expr+";", tc.api)
			want := string(machine.RenderTextPDF(input))
			if len(want) != 945 {
				t.Fatalf("ordinary writer length = %d, want 945", len(want))
			}
			for _, name := range []string{"first", "second"} {
				got := result.Vars[name].Fields["value"].Text
				if name == "second" && tc.api == "61.0" {
					// NATIVE plain internal/apextest/testdata/conformance/g2p_pdf/org.tsv:156 anonymous 61.0
					// The ordinary writer repeats the first 16 bytes of the sequence-1 digest.
					digest := sha256.Sum256([]byte(input))
					want = strings.ReplaceAll(want, fmt.Sprintf("<%x>", digest[:16]), "<1597153e15f351c7dc6e910a4aba204b>")
				} else {
					check(t, name, got)
				}
				if got != want {
					t.Errorf("%s length %d differs from expected ordinary bytes (%d)", name, len(got), len(want))
				}
			}
		})
	}
}

// Pin the rolling fallback sizes through the public text writer.
func TestBlobPDFLegacyFallbackSizes(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		size        int
	}{
		{"not_html", "<<<<not html >>>> & stuff", 956},
		{"landscape_css", "<html><head><style>@page{size:landscape;margin:0}</style></head><body><p>wide</p></body></html>", 945},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pdf := RenderTextPDF(tc.input, time.Time{}, producerString())
			if len(pdf) != tc.size {
				t.Errorf("legacy fallback size=%d, want %d", len(pdf), tc.size)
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

// The rich saved rows call Blob.toPdf from a static Apex helper. Compare
// the same markup from an instance method with the ordinary writer.
func TestBlobPDFSavedLayoutKeyedOnCapturedMarkup(t *testing.T) {
	id := regexp.MustCompile(`/ID \[<[0-9a-f]{32}><[0-9a-f]{32}>\]`)
	render := func(api, input string) []byte {
		machine := New(nil)
		machine.EnableTestContext()
		machine.currentMethod = Method{ClassName: "PDFShapeTest", APIVersion: api}
		machine.fakeNow = time.Time{}
		pdf, err := machine.renderStaticBlobPDF(input)
		if err != nil {
			t.Fatal(err)
		}
		return pdf
	}
	for _, input := range []string{
		"Hello PDF world", "", "   ", "<p>same</p>",
		`<html><body><script>document.write("js")</script><p>after script</p></body></html>`,
	} {
		if !bytes.Contains(render("62.0", input), []byte("/Producer(iText 2.0.8 \\(by lowagie.com\\))")) {
			t.Errorf("%q: missing the captured saved layout", input)
		}
	}
	for _, tc := range []struct {
		input string
		size  int
	}{
		{`<html><head><style>@page{size:A4}</style></head><body><p>a4</p></body></html>`, 968},
		{`<html><head><style>body{font-family:Arial;color:#f00} p{margin:40px}</style></head><body><p>styled</p></body></html>`, 958},
		{`<html><head><style>@page{size:landscape;margin:0}</style></head><body><p>wide</p></body></html>`, 951},
		{`<html><body><p>unclosed <b>bold<p>next</body>`, 1111},
		{`<html><body><p>café naïve € 日本語 Здравствуй</p></body></html>`, 968},
		{`<<<<not html >>>> & stuff`, 962},
		{`<html><body><h1>Title</h1><p>Hello <b>bold</b> world</p></body></html>`, 1120},
		{`<html><body><table border="1"><tr><th>A</th><th>B</th></tr><tr><td>1</td><td>2</td></tr></table></body></html>`, 1381},
		{`<html><head><style>.pb{page-break-before:always}</style></head><body><p>one</p><div class="pb"></div><p>two</p></body></html>`, 1354},
	} {
		input := tc.input
		if got := len(renderSavedTestPDF(t, "62.0", input)); got != tc.size {
			t.Errorf("%q: saved PDF length = %d, native %d", input, got, tc.size)
		}
		want := id.ReplaceAll(RenderTextPDF(input, time.Time{}, producerString()), nil)
		for _, api := range []string{"49.0", "62.0"} {
			if got := id.ReplaceAll(render(api, input), nil); !bytes.Equal(got, want) {
				t.Errorf("API %s, %q: saved render left the text writer", api, input)
			}
		}
	}
}

// parseBlobPDF checks classic xref offsets and direct stream lengths, then
// extracts escaped literal strings from Flate content streams.
func parseBlobPDF(t *testing.T, data []byte) (int, string) {
	t.Helper()
	pages, runs := parseBlobPDFRuns(t, data)
	return pages, strings.Join(runs, " ")
}

func parseBlobPDFRuns(t *testing.T, data []byte) (int, []string) {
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
	return pages, text
}

func checkPDFTrailerIDs(t *testing.T, name string, pdf []byte, wantEqual bool) [][]byte {
	t.Helper()
	ids := regexp.MustCompile(`/ID \[<([0-9a-f]{32})><([0-9a-f]{32})>\]`).FindSubmatch(pdf)
	if ids == nil || bytes.Equal(ids[1], ids[2]) != wantEqual {
		t.Fatalf("%s: expected file and revision ID equality %t", name, wantEqual)
	}
	return ids
}

func TestBlobPDFSampleTrailerIdentifiers(t *testing.T) {
	native, err := os.ReadFile("../apextest/testdata/conformance/blob_pdf_rendering/sample62.0_TEST.pdf")
	if err != nil {
		t.Fatal(err)
	}
	const input = "<html><body><p>Hello PDF world</p></body></html>"
	// The same input had distinct file and revision IDs at these native render times
	// in grid-retriage-int6/chunks/chunk-03.jsonl lines 531 and 532.
	firstTime := time.Date(2026, 11, 25, 15, 34, 24, 0, time.UTC)
	secondTime := time.Date(2026, 11, 25, 15, 34, 35, 0, time.UTC)
	checkPDFTrailerIDs(t, "native", native, false)
	first := checkPDFTrailerIDs(t, "first render", SavedBlobPDFForTest(t, "62.0", firstTime, "return Blob.toPdf('"+input+"');"), false)
	second := checkPDFTrailerIDs(t, "second render", SavedBlobPDFForTest(t, "62.0", secondTime, "return Blob.toPdf('"+input+"');"), false)
	if bytes.Equal(first[1], second[1]) || bytes.Equal(first[2], second[2]) {
		t.Error("expected both document identifiers to change across render times")
	}
}

func TestTextPDFNewDocumentTrailerIdentifiers(t *testing.T) {
	const input = "<p>fresh</p>"
	now := time.Unix(0, 0)
	checkPDFTrailerIDs(t, "standalone", RenderTextPDF(input, now, producerString()), true)
	checkPDFTrailerIDs(t, "instance", blobPDFThroughRoute(t, input, "instance", now, "62.0"), true)
	checkPDFTrailerIDs(t, "static", SavedBlobPDFForTest(t, "62.0", now, "return Blob.toPdf('"+input+"');"), false)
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
	pdf, native := renderCapturedPDFSample(t)
	assertCapturedPDFBytes(t, pdf, native)
}

func renderCapturedPDFSample(t *testing.T) ([]byte, []byte) {
	t.Helper()
	native, err := os.ReadFile("../apextest/testdata/conformance/blob_pdf_rendering/sample62.0_TEST.pdf")
	if err != nil {
		t.Fatal(err)
	}
	pdf := SavedBlobPDFForTest(t, "62.0", capturedPDFTime(t, native), "return Blob.toPdf('<html><body><p>Hello PDF world</p></body></html>');")
	return pdf, native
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

func TestBlobPDFFontChangesWithinLine(t *testing.T) {
	const input = `<style>body{font-family:Helvetica,sans-serif}</style><p>first<b>bold</b><span style="font-family:Times">last</span></p>`
	data := RenderTextPDF(input, time.Time{}, "Glade")
	_, text := parseBlobPDF(t, data)
	if text != "first bold last" {
		t.Fatalf("rendered text runs = %q", text)
	}
	for _, want := range []string{"/F1 2 0 R", "/F2 3 0 R", "/F3 4 0 R", "/BaseFont/Times-Roman/", "/BaseFont/Helvetica/", "/BaseFont/Helvetica-Bold/"} {
		if !bytes.Contains(data, []byte(want)) {
			t.Fatalf("missing font resource %q", want)
		}
	}
	start := bytes.Index(data, []byte("stream\n")) + len("stream\n")
	reader, err := zlib.NewReader(bytes.NewReader(data[start:]))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	stream, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	const want = "/F2 12 Tf\n1 0 0 1 42 739.24 Tm\n(first)Tj\n/F3 12 Tf\n(bold)Tj\n/F1 12 Tf\n(last)Tj"
	if !bytes.Contains(stream, []byte(want)) {
		t.Fatalf("mixed-font content stream = %q", stream)
	}
}

// The first /Pages dictionary of the large paragraph capture has Count 10
// and a Parent reference (blob_pdf_rendering/org.tsv, isTest/one_mb_paras).
func TestBlobPDFPageTree(t *testing.T) {
	const page = "<div style='page-break-before:always'>page</div>"
	for _, pages := range []int{1, 10, 11, 100, 101} {
		t.Run(strconv.Itoa(pages), func(t *testing.T) {
			data := RenderTextPDF(strings.Repeat(page, pages), time.Time{}, "test")
			pageCount, _ := parseBlobPDF(t, data)
			if pageCount != pages {
				t.Fatalf("rendered %d pages, want %d", pageCount, pages)
			}
			countPattern := regexp.MustCompile(`/Type/Pages/Count (\d+)`)
			first := countPattern.FindSubmatch(data)
			if first == nil || string(first[1]) != strconv.Itoa(min(pages, 10)) {
				t.Fatalf("first page-tree node count = %q", first)
			}
			kidsPattern := regexp.MustCompile(`/Kids\[([^\]]+)\]`)
			referencePattern := regexp.MustCompile(`(\d+) 0 R`)
			objects := map[string]string{}
			for _, m := range regexp.MustCompile(`(?m)^(\d+) 0 obj\s*(<<[^\n]+>>)$`).FindAllStringSubmatch(string(data), -1) {
				objects[m[1]] = m[2]
			}
			root := regexp.MustCompile(`/Type/Catalog/Pages (\d+) 0 R`).FindSubmatch(data)
			if root == nil {
				t.Fatal("missing catalog page tree")
			}
			seen := map[string]bool{}
			var visit func(id, parent string) int
			visit = func(id, parent string) int {
				body := objects[id]
				if seen[id] || body == "" {
					t.Fatalf("invalid or repeated page tree reference %s", id)
				}
				seen[id] = true
				if parent != "" && !strings.Contains(body, "/Parent "+parent+" 0 R") {
					t.Fatalf("object %s does not reference parent %s", id, parent)
				}
				if strings.Contains(body, "/Type/Page/") {
					return 1
				}
				kids := kidsPattern.FindStringSubmatch(body)
				if kids == nil {
					t.Fatalf("missing children for node %s", id)
				}
				children := referencePattern.FindAllStringSubmatch(kids[1], -1)
				if len(children) == 0 || len(children) > 10 {
					t.Fatalf("node %s has %d children", id, len(children))
				}
				total := 0
				for _, child := range children {
					total += visit(child[1], id)
				}
				count := countPattern.FindStringSubmatch(body)
				if count == nil || count[1] != strconv.Itoa(total) {
					t.Fatalf("node %s count differs from its %d pages", id, total)
				}
				return total
			}
			if total := visit(string(root[1]), ""); total != pages {
				t.Fatalf("page tree contains %d pages, want %d", total, pages)
			}
		})
	}
}

// Compare the drawing commands independently of compression and trailer metadata.
func TestBlobPDFPlainTextNativeContentStream(t *testing.T) {
	got, sample := renderCapturedPDFSample(t)
	if inflatePDFResources(t, got) != inflatePDFResources(t, sample) {
		t.Fatal("drawing commands differ from captured native PDF")
	}
}

// Blob.size() and convertToHex() expose the exact bytes of indirect objects.
func TestBlobPDFPlainTextObjectSerialization(t *testing.T) {
	got, sample := renderCapturedPDFSample(t)
	// Everything before the two per-render trailer identifiers, including the
	// compressed stream and its xref offsets, is stable in the native sample.
	beforeID, _, found := bytes.Cut(sample, []byte("/ID ["))
	if !found || len(got) != len(sample) || !bytes.HasPrefix(got, beforeID) {
		t.Fatalf("PDF bytes differ before the trailer IDs or in length: got %d bytes, want %d", len(got), len(sample))
	}
	dictionaries := regexp.MustCompile(`(?m)^[0-9]+ 0 obj[^\n]*\nendobj\n`).FindAll(sample, -1)
	if len(dictionaries) != 5 {
		t.Fatalf("native PDF has %d ordinary dictionaries, want 5", len(dictionaries))
	}
	for _, dictionary := range dictionaries {
		if !bytes.Contains(got, dictionary) {
			t.Errorf("missing native PDF dictionary %q", dictionary)
		}
	}
	streamHeader := regexp.MustCompile(`(?m)^[0-9]+ 0 obj [^\n]+/FlateDecode/Length `).Find(sample)
	if len(streamHeader) == 0 || !bytes.Contains(got, streamHeader) {
		t.Fatal("content stream object header differs from native PDF")
	}
}

func TestBlobPDFWideFontWrapsBeforeClip(t *testing.T) {
	first, second := strings.Repeat("m", 26), strings.Repeat("m", 30)
	for _, route := range []string{"static", "instance"} {
		t.Run(route, func(t *testing.T) {
			for _, tc := range []struct {
				font string
				wrap bool
			}{{"Times-Roman", false}, {"Helvetica", true}} {
				input := `<p style="font-family:` + tc.font + `">` + first + " " + second + "</p>"
				_, text := parseBlobPDFRuns(t, blobPDFThroughRoute(t, input, route, time.Time{}))
				if joined := len(text) == 1; joined == tc.wrap {
					t.Errorf("%s text = %q, expected wrap = %v", tc.font, text, tc.wrap)
				}
				if strings.Join(text, " ") != first+" "+second {
					t.Errorf("%s lost a word: %q", tc.font, text)
				}
			}
		})
	}
}

func TestBlobPDFKeepsUnbrokenWords(t *testing.T) {
	for _, fixture := range []struct {
		name  string
		glyph rune
		count int
	}{
		{"wider than the content box", 'm', 55},
		{"wider than the sheet after font selection", 'a', 90},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			word := strings.Repeat(string(fixture.glyph), fixture.count)
			input := `<p style="font-family:Helvetica">` + word + "</p>"
			machine := New(nil)
			for _, tc := range []struct {
				name string
				data []byte
			}{
				{"static", blobPDFThroughRoute(t, input, "static", time.Time{})},
				{"instance", blobPDFThroughRoute(t, input, "instance", time.Time{})},
				{"built-in Visualforce", machine.RenderTextPDF(input)},
				{"PageReference", machine.RenderVisualforcePDF(input, "67.0")},
			} {
				t.Run(tc.name, func(t *testing.T) {
					_, runs := parseBlobPDFRuns(t, tc.data)
					if len(runs) != 1 || runs[0] != word {
						t.Fatalf("expected one uninterrupted word, got %q", runs)
					}
					font := "Helvetica"
					if tc.name == "PageReference" {
						font = "Times-Roman"
					}
					if !bytes.Contains(tc.data, []byte("/BaseFont/"+font+"/")) {
						t.Fatalf("missing %s font resource", font)
					}
					face := pdfHelvetica
					if font == "Times-Roman" {
						face = pdfTimes
					}
					checkPDFWordExtent(t, tc.data, word, face, 12)
				})
			}
		})
	}
}

func TestPageReferencePDFLongHeadingFitsClip(t *testing.T) {
	word := strings.Repeat("a", 70)
	data := New(nil).RenderVisualforcePDF("<h1>"+word+"</h1>", "67.0")
	checkPDFWordExtent(t, data, word, pdfBold, 24)
}

func checkPDFWordExtent(t *testing.T, data []byte, word string, font pdfFont, size int) {
	t.Helper()
	stream := inflatePDFResources(t, data)
	draw := regexp.MustCompile(`([0-9.]+) 0 0 1 ([0-9.]+) [0-9.]+ Tm\n\(` + regexp.QuoteMeta(word) + `\)Tj`).FindStringSubmatch(stream)
	if draw == nil {
		t.Fatalf("missing uninterrupted word draw in %q", stream)
	}
	scale, _ := strconv.ParseFloat(draw[1], 64)
	left, _ := strconv.ParseFloat(draw[2], 64)
	width := 0
	for i := range len(word) {
		width += int(pdfWinAnsiWidths[font][word[i]-32]) * size
	}
	if end := left + scale*float64(width)/1000; scale <= 0 || end > 576 {
		t.Errorf("word at %.2f ends at %.2f with right clip 576", left, end)
	}
}

func TestBlobPDFRejectsEmptyPageBox(t *testing.T) {
	const html = `<style>@page{margin:400pt}</style><p>Invoice Total</p>`
	const source = `try { Blob.toPdf('` + html + `'); } catch (Exception e) {}`
	const nativeMessage = "Page style attributes result in invalid (negative) page size."
	for _, api := range []string{"49.0", "50.0", "62.0", "67.0", "68.0", "69.0"} {
		t.Run(api, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			reject := api != "49.0" && api != "69.0"
			machine := New(nil)
			if _, err := machine.Execute(program); (err != nil) != reject || err != nil && !strings.Contains(err.Error(), nativeMessage) {
				t.Fatalf("anonymous Blob.toPdf error = %v", err)
			}
			machine.EnableTestContext()
			machine.currentMethod = Method{ClassName: "PdfMarginCapture", APIVersion: api, IsStatic: true}
			if data, err := machine.renderStaticBlobPDF(html); (len(data) == 0) != reject || (err != nil) != reject || err != nil && !strings.Contains(err.Error(), nativeMessage) {
				t.Fatalf("saved-test Blob.toPdf returned %d bytes, error = %v", len(data), err)
			}
		})
	}
}

func TestBlobPDFValidPageMarginTakesEffect(t *testing.T) {
	const html = `<style>@page{margin:10pt}</style><p>Invoice Total</p>`
	for _, route := range []string{"static", "instance"} {
		t.Run(route, func(t *testing.T) {
			stream := inflatePDFResources(t, blobPDFThroughRoute(t, html, route, time.Time{}))
			if !strings.Contains(stream, "10.01 781.99 m") || !strings.Contains(stream, "16.01 765.22 Tm") {
				t.Fatalf("10-point margin did not move the clip and the text: %s", stream)
			}
		})
	}
}

func TestBlobPDFRepeatedPageMargins(t *testing.T) {
	for _, declarations := range []string{"margin:10pt;margin:299pt", "margin:299pt;margin:10pt"} {
		t.Run(declarations, func(t *testing.T) {
			html := "<style>@page{" + declarations + "}</style><p>Invoice Total</p>"
			data := blobPDFThroughRoute(t, html, "static", time.Time{})
			stream := inflatePDFResources(t, data)
			if !strings.Contains(stream, "10.01 781.99 m") || !strings.Contains(stream, "(Invoice Total)Tj") {
				t.Fatalf("expected visible invoice at the 10-point margin: %s", stream)
			}
		})
	}
}

func TestBlobPDFPageSizeChangeRejectsUnusableMargin(t *testing.T) {
	const input = `<style>@page{margin:10pt}@page{margin:295pt}@page{size:A4}</style><p>Invoice Total</p>`
	data := blobPDFThroughRoute(t, input, "instance", time.Time{})
	if !bytes.Contains(data, []byte("/MediaBox[0 0 595.28 841.88]")) {
		t.Fatal("expected the final A4 page size")
	}
	stream := inflatePDFResources(t, data)
	if !strings.Contains(stream, "10.01 831.86 m") || !strings.Contains(stream, "16.01 815.1 Tm") {
		t.Fatalf("expected the 10-point fallback margin and visible text: %s", stream)
	}
}

func newBlobPDFClassVM(t *testing.T, api, source string) *VM {
	t.Helper()
	body, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: api})
	if err != nil {
		t.Fatal(err)
	}
	machine := New(nil)
	if err := machine.RegisterMethod(Method{
		Name: "PdfProbe.run", ClassName: "PdfProbe", APIVersion: api,
		IsStatic: true, ReturnType: "Blob", Program: body,
	}); err != nil {
		t.Fatal(err)
	}
	return machine
}

// SavedBlobPDFForTest runs the helper method from a named test invocation.
func SavedBlobPDFForTest(t *testing.T, api string, now time.Time, body string) []byte {
	t.Helper()
	machine := newBlobPDFClassVM(t, api, body)
	machine.fakeNow = now
	machine.EnableTestContext()
	program, err := CompileAnonymous("Blob pdf = PdfProbe.run();")
	if err != nil {
		t.Fatal(err)
	}
	result, err := machine.ExecuteTestInClass(program, "PdfProbeTest")
	if err != nil {
		t.Fatal(err)
	}
	return []byte(result.Vars["pdf"].Fields["value"].Text)
}

func TestBlobPDFClassRenderPreservesFallbackSequence(t *testing.T) {
	const landscape = "<html><head><style>@page{size:landscape;margin:0}</style></head><body><p>wide</p></body></html>"
	const fallback = "Blob.toPdf('" + landscape + "')"
	const plain = "Blob.toPdf('<p>same</p>')"
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			render := func(prefix, middle string) Result {
				t.Helper()
				machine := newBlobPDFClassVM(t, api, "return "+plain+";")
				source := prefix + "Blob first = " + fallback + "; " + middle + "; Blob last = " + fallback + ";"
				return executeBlobPDF(t, machine, source, api)
			}
			// Match the document positions while varying the intervening render routes.
			control := render("Blob before = "+plain+"; ", fallback)
			if control.Vars["first"].Fields["value"].Text == control.Vars["last"].Fields["value"].Text {
				t.Fatal("repeated anonymous fallback renders reused the same PDF")
			}
			mixed := render("Blob classPDF = PdfProbe.run(); ", plain)
			classPDF := mixed.Vars["classPDF"].Fields["value"].Text
			if len(classPDF) != 956 || !strings.Contains(classPDF, "/Producer("+pdfLiteral(nativeBlobPDFProducer)+")") {
				t.Errorf("anonymous saved helper returned %d bytes without the captured 956-byte layout and producer", len(classPDF))
			}
			machine := newBlobPDFClassVM(t, api, "return "+plain+";")
			ordinary, err := machine.CallStatic("PdfProbe.run", nil)
			if err != nil {
				t.Fatal(err)
			}
			if ordinary.Fields["value"].Text != string(machine.RenderTextPDF("<p>same</p>")) {
				t.Error("ordinary class PDF differs from the original renderer")
			}
			for _, name := range []string{"first", "last"} {
				if mixed.Vars[name].Fields["value"].Text != control.Vars[name].Fields["value"].Text {
					t.Errorf("%s anonymous landscape PDF differs from the fallback-only sequence", name)
				}
			}
		})
	}
}

func TestStaticBlobPDFVersionedClassNativeConformance(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			pdf := SavedBlobPDFForTest(t, api, time.Unix(0, 0), `
Blob first = Blob.toPdf('<p>same</p>');
Blob second = Blob.toPdf('<p>same</p>');
System.assertEquals(956, first.size());
System.assertEquals(first.size(), second.size());
System.assertNotEquals(EncodingUtil.convertToHex(first), EncodingUtil.convertToHex(second));
return first;`)
			if !strings.Contains(string(pdf), `/Producer(iText 2.0.8 \(by lowagie.com\))`) {
				t.Fatal("saved test did not return the captured static PDF producer")
			}
			checkPDFTrailerIDs(t, "saved class render", pdf, false)
		})
	}
}
