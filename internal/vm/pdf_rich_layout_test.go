package vm

import (
	"bytes"
	"fmt"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	nethtml "golang.org/x/net/html"
)

func TestRichBlobPDFDropsUnpaintedPrefix(t *testing.T) {
	paint := func(markup string) string {
		doc := renderTextPDF("<p><b>"+markup+"</b></p>", time.Time{}, producerString(), true, &pdfRenderState{})
		return strings.Join(richPDFPageStreams(t, doc), "")
	}
	for _, markup := range []string{"!Visible", "A !Visible", "A <i>!</i>Visible"} {
		for _, prefix := range []string{"🙂 ", "\u00a0"} {
			got := paint(strings.ReplaceAll(markup, "!", strings.Repeat(prefix, 200)))
			if want := paint(strings.ReplaceAll(markup, "!", "")); got != want {
				t.Errorf("%q with prefix %q moved the surrounding text: %s", markup, prefix, got)
			}
		}
	}
}

func TestRichBlobPDFWrapsWholeWinAnsiWords(t *testing.T) {
	paint := func(markup string) string {
		doc := renderTextPDF(`<p style="margin:470pt">`+markup+"</p>", time.Time{}, producerString(), true, &pdfRenderState{})
		return richPDFPageStreams(t, doc)[0]
	}
	page := paint("<b>AAAAA </b>V<i>isible</i>")
	y := assertRichPDFBaseline(t, page, "V")
	if y >= assertRichPDFBaseline(t, page, "AAAAA") || y != assertRichPDFBaseline(t, page, "isible") {
		t.Error("expected Visible together on the second line")
	}
	if !strings.Contains(paint("<b>ŒŒŒŒŒŒŒ</b>"), "1 0 0 1 42 ") {
		t.Error("the seven Times-Bold OE glyphs need the full line width")
	}
}

func TestRichBlobPDFFitsOverlongStyledWords(t *testing.T) {
	runs := regexp.MustCompile(`1 0 0 1 ([0-9.]+) [0-9.]+ Tm
\((W+)\)Tj`)
	for _, tc := range []struct {
		markup string
		count  int
		size   float64
		runs   int
	}{
		{"<h1>%s</h1>", 30, 24, 2},
		{"<h1>%s</h1>", 22, 24, 1},
		{"<b>%s</b>", 46, 12, 2},
		{"<b>%s</b>", 44, 12, 1},
		{"<table><tr><th>%s</th></tr></table>", 46, 12, 2},
	} {
		page := richPDFPageStreams(t, renderTextPDF(fmt.Sprintf(tc.markup, strings.Repeat("W", tc.count)), time.Time{}, nativeBlobPDFProducer, true, &pdfRenderState{}))[0]
		clip := richPDFCoordinates(t, richPDFClip.FindStringSubmatch(page)[1:])
		painted := runs.FindAllStringSubmatch(page, -1)
		count := 0
		for _, run := range painted {
			x := richPDFCoordinates(t, run[1:2])[0]
			count += len(run[2])
			if right := x + float64(len(run[2]))*tc.size; right > clip[2] {
				t.Errorf("%s: glyphs reach x=%g past clip x=%g", tc.markup, right, clip[2])
			}
		}
		if count != tc.count || len(painted) != tc.runs {
			t.Errorf("%s: got %d glyphs in %d runs, want %d in %d", tc.markup, count, len(painted), tc.count, tc.runs)
		}
	}
}

func TestRichBlobPDFKeepsParagraphsInsidePage(t *testing.T) {
	var html strings.Builder
	for n := 0; n < 30; n++ {
		fmt.Fprintf(&html, "<p><b>row %02d</b></p>", n)
	}
	doc := renderTextPDF(html.String(), time.Time{}, producerString(), true, &pdfRenderState{})
	pages := richPDFPageStreams(t, doc)
	baseline := regexp.MustCompile(`1 0 0 1 [0-9.]+ (-?[0-9.]+) Tm\n\(row (\d+)\)Tj`)
	seen := 0
	for _, page := range pages {
		for _, row := range baseline.FindAllStringSubmatch(page, -1) {
			y, _ := strconv.ParseFloat(row[1], 64)
			if row[2] != fmt.Sprintf("%02d", seen) || y < 36.04 {
				t.Errorf("row %s at y=%v, expected row %02d within the clipping box", row[2], y, seen)
			}
			seen++
		}
	}
	if seen != 30 || len(pages) < 2 {
		t.Errorf("found %d rows across %d pages, expected all 30 rows across multiple pages", seen, len(pages))
	}
}

func TestRichBlobPDFKeepsParagraphAfterOversizedGapVisible(t *testing.T) {
	for _, tc := range []struct {
		margin, pages int
	}{{1000, 2}, {20, 1}} {
		t.Run(strconv.Itoa(tc.margin), func(t *testing.T) {
			input := fmt.Sprintf(`<p style="margin:%dpx;margin-left:0">first</p><p>second</p>`, tc.margin)
			doc := renderTextPDF(input, time.Time{}, producerString(), true, &pdfRenderState{})
			pages := richPDFPageStreams(t, doc)
			if len(pages) != tc.pages {
				t.Fatalf("got %d pages, want %d", len(pages), tc.pages)
			}
			assertRichPDFBaseline(t, pages[0], "first")
			assertRichPDFBaseline(t, pages[len(pages)-1], "second")
		})
	}
}

func TestRichBlobPDFKeepsEmptyTableColumns(t *testing.T) {
	const input = `<table border="1"><tr><th></th><td>A</td></tr><tr><td></td><td> </td></tr><tr><td>B</td><td></td></tr></table>`
	doc := renderTextPDF(input, time.Time{}, producerString(), true, &pdfRenderState{})
	pages := richPDFPageStreams(t, doc)
	if len(pages) != 1 {
		t.Fatalf("got %d pages, want one", len(pages))
	}
	baseline := regexp.MustCompile(`1 0 0 1 ([0-9.]+) [0-9.]+ Tm\n\(([AB])\)Tj`)
	runs := baseline.FindAllStringSubmatch(pages[0], -1)
	if len(runs) != 2 || runs[0][2] != "A" || runs[1][2] != "B" {
		t.Fatalf("expected exactly the two cell labels, got %v", runs)
	}
	x := richPDFCoordinates(t, []string{runs[0][1], runs[1][1]})
	if x[0] <= x[1] {
		t.Errorf("second-column A at x=%g must be right of first-column B at x=%g", x[0], x[1])
	}
}

func TestPDFSelectLabelsUsesLinearSpace(t *testing.T) {
	const count = 8000
	parent := &nethtml.Node{Type: nethtml.ElementNode, Data: "select"}
	option := &nethtml.Node{Type: nethtml.ElementNode, Data: "option", Parent: parent}
	label := &nethtml.Node{Type: nethtml.TextNode, Data: "A", Parent: option}
	space := &nethtml.Node{Type: nethtml.TextNode, Data: " ", Parent: parent}
	nodes := make([]*nethtml.Node, 0, 4*count)
	for range count {
		nodes = append(nodes, space, label, label, space)
	}
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	got := pdfSelectLabels(nodes)
	runtime.ReadMemStats(&after)
	if allocated := after.TotalAlloc - before.TotalAlloc; allocated > 32<<20 {
		t.Errorf("allocated %d bytes to collect %d one-character labels", allocated, count)
	}
	if len(got) != 1 || got[0].Parent != parent || got[0].Data != strings.Repeat(" AA ", count) {
		t.Fatal("expected the select labels together with their original spacing")
	}
}

var richPDFClip = regexp.MustCompile(`(?m)^(-?[0-9.]+) (-?[0-9.]+) m\n(-?[0-9.]+) -?[0-9.]+ l\n-?[0-9.]+ (-?[0-9.]+) l\n`)
var richPDFImageDraw = regexp.MustCompile(`q (\S+) 0 0 (\S+) (\S+) (\S+) cm /img\d+ Do Q`)

func richPDFCoordinates(t *testing.T, values []string) []float64 {
	t.Helper()
	coords := make([]float64, len(values))
	for i, value := range values {
		n, err := strconv.ParseFloat(value, 64)
		if err != nil {
			t.Fatal(err)
		}
		coords[i] = n
	}
	return coords
}

func assertRichPDFBaseline(t *testing.T, page, text string) float64 {
	t.Helper()
	clip := richPDFClip.FindStringSubmatch(page)
	baseline := regexp.MustCompile(`1 0 0 1 (-?[0-9.]+) (-?[0-9.]+) Tm\n\(` + regexp.QuoteMeta(text) + `\)Tj`).FindStringSubmatch(page)
	if clip == nil || baseline == nil {
		t.Fatalf("missing clipping box or text %q: %s", text, page)
	}
	box := richPDFCoordinates(t, clip[1:])
	xy := richPDFCoordinates(t, baseline[1:])
	if xy[0] < box[0] || xy[0] >= box[2] || xy[1] <= box[3] || xy[1] >= box[1] {
		t.Errorf("%q at %v lies outside the clipping box %v", text, xy, box)
	}
	return xy[1]
}

func TestRichBlobPDFKeepsWrappedImageOnPage(t *testing.T) {
	input := strings.Repeat("<p><b>above</b></p>", 27) + "<p><b>" + strings.Repeat("before ", 60) +
		`</b><img src="/img/logo190.png">after</p>`
	doc := renderTextPDF(input, time.Time{}, producerString(), true, &pdfRenderState{})
	pages := richPDFPageStreams(t, doc)
	var draws, after int
	for _, page := range pages {
		for _, draw := range richPDFImageDraw.FindAllStringSubmatch(page, -1) {
			draws++
			clip := richPDFClip.FindStringSubmatch(page)
			if clip == nil {
				t.Fatal("missing image page clipping box")
			}
			box := richPDFCoordinates(t, clip[1:])
			rect := richPDFCoordinates(t, draw[1:])
			w, h, x, y := rect[0], rect[1], rect[2], rect[3]
			if w <= 0 || h <= 0 || x < box[0] || x+w > box[2] || y < box[3] || y+h > box[1] {
				t.Errorf("image rectangle %v lies outside the clipping box %v", rect, box)
			}
		}
		if strings.Contains(page, "(after)Tj") {
			after++
			assertRichPDFBaseline(t, page, "after")
		}
	}
	_, text := parseBlobPDF(t, doc)
	if draws != 1 || after != 1 || bytes.Count(doc, []byte("/XObject<</img1")) != 1 ||
		strings.Count(text, "before") != 60 || !strings.Contains(text, "after") ||
		!bytes.Contains(doc, []byte("/BaseFont/Times-Bold")) {
		t.Fatalf("logo draws=%d and after baselines=%d across %d pages, extracted text=%q", draws, after, len(pages), text)
	}
}

func TestRichBlobPDFKeepsTextBesideTallImageVisible(t *testing.T) {
	machine := newSavedToolingPDFMachine("62.0")
	const content = `before<img src="/img/logo190.png" width="20" height="2000">after`
	baselines := func(input string, wantPages int) (float64, float64) {
		t.Helper()
		doc, err := machine.renderStaticBlobPDF(input)
		if err != nil {
			t.Fatal(err)
		}
		pages := richPDFPageStreams(t, doc)
		if len(pages) != wantPages {
			t.Fatalf("got %d pages, want %d", len(pages), wantPages)
		}
		page := pages[wantPages-1]
		if got := len(richPDFImageDraw.FindAllStringSubmatch(page, -1)); got != 1 {
			t.Fatalf("got %d image draws, want one", got)
		}
		return assertRichPDFBaseline(t, page, "before"), assertRichPDFBaseline(t, page, "after")
	}
	for _, margin := range []string{"706.575", "706.6", "709.2"} {
		input := `<p style="margin:` + margin + `pt">first</p><p><img src="/img/logo190.png" width="20" height="2000">gypq</p>`
		doc, err := machine.renderStaticBlobPDF(input)
		if err != nil {
			t.Fatal(err)
		}
		pages := richPDFPageStreams(t, doc)
		if len(pages) != 2 {
			t.Fatalf("margin %s: got %d pages, want two", margin, len(pages))
		}
		y := assertRichPDFBaseline(t, pages[1], "gypq")
		clip := richPDFCoordinates(t, richPDFClip.FindStringSubmatch(pages[1])[1:])
		if y-12*.218 < clip[3] {
			t.Errorf("margin %s: baseline y=%g clips descenders at y=%g", margin, y, clip[3])
		}
		if margin == "706.575" && y != 38.66 {
			t.Errorf("fitting margin: baseline y=%g, want 38.66", y)
		}
	}
	baselines("<p>"+content+"</p>", 1)
	const lead = `<p style="margin:0">first page</p>`
	before, after := baselines(lead+`<p style="margin:0">`+content+"</p>", 2)
	insetBefore, insetAfter := baselines(lead+`<p style="margin:15pt;margin-left:0">`+content+"</p>", 2)
	if before-insetBefore != 15 || after-insetAfter != 15 {
		t.Errorf("15pt margin moved adjacent baselines by %g and %g points", before-insetBefore, after-insetAfter)
	}
}

func TestRichBlobPDFKeepsNegativeMarginFromClippingText(t *testing.T) {
	doc := renderTextPDF(`<p style="margin:-6pt">j</p>`, time.Time{}, producerString(), true, &pdfRenderState{})
	page := richPDFPageStreams(t, doc)[0]
	clip := richPDFCoordinates(t, richPDFClip.FindStringSubmatch(page)[1:])
	run := regexp.MustCompile(`1 0 0 1 ([0-9.]+) [0-9.]+ Tm
\(j\)Tj`).FindStringSubmatch(page)
	if run == nil || richPDFCoordinates(t, run[1:])[0]-.84 < clip[0] {
		t.Fatalf("Times-Roman j overhang crosses the clip at x=%g: %s", clip[0], page)
	}
}

func TestRichBlobPDFIgnoresUnsupportedStyles(t *testing.T) {
	render := func(markup string) []byte {
		pdf := renderTextPDF(markup, time.Time{}, producerString(), true, &pdfRenderState{})
		return blobPDFTrailerIDs.ReplaceAllLiteral(pdf, nil)
	}
	rest := strings.Repeat("<p>Visible</p>", 27)
	for _, attr := range []string{`color:red`, `font-weight:700`, `font-weight:bold`, `margin-left:41pt`, `font-family:sans-serif`, `font-style:italic`, `font-style:oblique`} {
		if !bytes.Equal(render(`<p style="`+attr+`">Visible</p>`+rest), render("<p>Visible</p>"+rest)) {
			t.Errorf("unsupported style %q changed paragraph layout", attr)
		}
	}
	const helv = `<body style="font-family:Helvetica">`
	if !bytes.Equal(render(helv+`<p style="font-family:sans-serif">Visible</p></body>`), render(helv+`<p>Visible</p></body>`)) {
		t.Error("unsupported font family replaced inherited Helvetica")
	}
	for _, attr := range []string{`id="sample"`, `class="sample"`} {
		const sheet = "<style>#sample{color:#f00}.sample{color:#f00}</style>"
		if !bytes.Equal(render(sheet+"<p "+attr+">Visible</p>"), render(sheet+"<p>Visible</p>")) {
			t.Errorf("unexpected text style for %s", attr)
		}
	}
	for _, attr := range []string{`cellspacing="20"`, `cellpadding="20"`} {
		const cells = "><tr><td>Visible</td></tr></table>"
		if !bytes.Equal(render(`<table border="1" `+attr+cells), render(`<table border="1"`+cells)) {
			t.Errorf("unexpected table dimensions for %s", attr)
		}
	}
}

func TestRichBlobPDFDecorativeImageDoesNotChangeOptionLabel(t *testing.T) {
	input := `<select><option>Can<img src="/img/logo190.png" alt="">ada</option><option>Japan</option></select>`
	doc := renderTextPDF(input, time.Time{}, producerString(), true, &pdfRenderState{})
	pages, text := parseBlobPDF(t, doc)
	if pages != 1 || !strings.Contains(text, "Canada Japan") || strings.Contains(text, "Canimgada") {
		t.Fatalf("pages=%d, option text=%q", pages, text)
	}
}

func TestRichBlobPDFKeepsForegroundFromEarlierRule(t *testing.T) {
	input := `<style>p{color:#f00} p{margin:0}</style><p>colored</p><div>plain</div>`
	doc := renderTextPDF(input, time.Time{}, producerString(), true, &pdfRenderState{})
	page := richPDFPageStreams(t, doc)[0]
	runs := regexp.MustCompile(`(?m)^([01] [01] [01]) rg
BT
[^
]+ Tf
[^
]+ Tm
\((colored|plain)\)Tj`).FindAllStringSubmatch(page, -1)
	if len(runs) != 2 || runs[0][1] != "1 0 0" || runs[0][2] != "colored" || runs[1][1] != "0 0 0" || runs[1][2] != "plain" {
		t.Fatalf("expected red paragraph and black following text, got %v", runs)
	}
}
