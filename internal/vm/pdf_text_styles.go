package vm

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	nethtml "golang.org/x/net/html"
	"golang.org/x/text/encoding/charmap"
)

type pdfDrawRun struct {
	image             *pdfPlacedImage
	text, font, color string
	x, y, size        float64
}

type pdfInlineStyle struct {
	family, color        string
	size, indent, margin float64
	bold                 bool
}

// Keep CSS lengths within the PDF real-number range supported by Acrobat.
// Larger lengths are ignored before they can enter layout calculations.
const maxPDFCSSLength = 32767

func pdfCSSLength(value string) (float64, bool) {
	value = strings.TrimSpace(value)
	scale := .75
	if strings.HasSuffix(value, "pt") {
		scale = 1
	}
	n, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSuffix(value, "px"), "pt"), 64)
	n *= scale
	return n, err == nil && math.Abs(n) <= maxPDFCSSLength
}

func pdfCSSColor(s string) string {
	s, ok := strings.CutPrefix(s, "#")
	if !ok {
		return ""
	}
	if len(s) == 3 {
		s = strings.Repeat(s[:1], 2) + strings.Repeat(s[1:2], 2) + strings.Repeat(s[2:], 2)
	}
	rgb, err := strconv.ParseUint(s, 16, 24)
	if len(s) != 6 || err != nil {
		return ""
	}
	return pdfScalar(float64(rgb>>16)/255) + " " + pdfScalar(float64(rgb>>8&255)/255) + " " + pdfScalar(float64(rgb&255)/255)
}

func (style *pdfInlineStyle) apply(props map[string]string) bool {
	family, _, _ := strings.Cut(props["font-family"], ",")
	helvetica := strings.Trim(family, "'\" ") == "helvetica"
	if helvetica {
		style.family = "Helvetica"
	}
	color := pdfCSSColor(props["color"])
	if color != "" {
		style.color = color
	}
	margin, ok := pdfCSSLength(props["margin"])
	// Unsupported negative margins keep the base text inset.
	hasMargin := ok && margin >= 0
	if hasMargin {
		style.margin = margin
		style.indent = margin
	}
	return helvetica || color != "" || hasMargin
}

func (layout *pdfStyledLayout) textStyle(node *nethtml.Node, cache map[*nethtml.Node]pdfInlineStyle) pdfInlineStyle {
	if style, ok := cache[node]; ok {
		return style
	}
	if node == nil {
		return pdfInlineStyle{family: "Times", size: 12, color: "0 0 0"}
	}
	style := layout.textStyle(node.Parent, cache)
	switch node.Data {
	case "p":
		style.margin = 1.12 * style.size
	case "h1":
		style.size = 24
		style.margin = .67 * style.size
		style.bold = true
	case "strong", "b", "th":
		style.bold = true
	}
	style.apply(layout.sheet[node.Data])
	for _, attr := range node.Attr {
		if attr.Key == "style" {
			style.apply(pdfProperties(attr.Val))
		}
	}
	cache[node] = style
	return style
}

func (s pdfInlineStyle) font() string {
	if s.bold {
		return s.family + "-Bold"
	}
	if s.family == "Helvetica" {
		return s.family
	}
	return "Times-Roman"
}

func pdfScalar(n float64) string {
	return strconv.FormatFloat(pdfRoundedScalar(n), 'f', -1, 64)
}

func pdfRoundedScalar(n float64) float64 {
	value := float64(float32(n))
	scale := 100.
	if math.Abs(value) < 1 {
		scale = 100000
	}
	return math.Floor(value*scale+.5) / scale
}

func (p *pdfStyledLayout) clipBottom(height float64) float64 {
	return pdfRoundedScalar(float64(float32(height) - float32(height-p.margin-1/float64(pdfDotsPerPoint))))
}

func (p *pdfStyledLayout) writeClip(b *bytes.Buffer) {
	height := math.Round(p.height*float64(pdfDotsPerPoint)) / float64(pdfDotsPerPoint)
	left, right, top := pdfScalar(p.margin), pdfScalar(p.width-p.margin), pdfScalar(height-p.margin)
	bottom := strconv.FormatFloat(p.clipBottom(height), 'f', -1, 64)
	fmt.Fprintf(b, "q\nBT\n0 %s Td\nET\nQ\nq\n0.0375 w\n2 J\n0 j\n10 M\n[]0 d\n%s %s m\n%s %s l\n%s %s l\n%s %s l\n%s %s l\nh\nW\nn\n", pdfScalar(height), left, top, right, top, right, bottom, left, bottom, left, top)
}

// A select control lays out its option labels together as one text run.
func pdfSelectLabels(nodes []*nethtml.Node) []*nethtml.Node {
	var collapsed []*nethtml.Node
	var current *nethtml.Node
	var labels strings.Builder
	finish := func() {
		if current != nil {
			current.Data = labels.String()
			labels.Reset()
			current = nil
		}
	}
	for i, node := range nodes {
		parent := node.Parent
		for parent != nil && parent.Data != "select" {
			parent = parent.Parent
		}
		if parent != nil {
			if collapsed == nil {
				collapsed = append(make([]*nethtml.Node, 0, len(nodes)), nodes[:i]...)
			}
			if current == nil || current.Parent != parent {
				finish()
				current = &nethtml.Node{Type: nethtml.TextNode, Parent: parent}
				collapsed = append(collapsed, current)
			}
			if node.Type == nethtml.TextNode {
				labels.WriteString(node.Data)
			}
		} else {
			finish()
			if collapsed != nil {
				collapsed = append(collapsed, node)
			}
		}
	}
	finish()
	if collapsed == nil {
		return nodes
	}
	return collapsed
}

type pdfInlineBox struct {
	parent *nethtml.Node
	style  pdfInlineStyle
	text   string
	image  *pdfPlacedImage
}

func (p *pdfStyledLayout) inlineBoxes(nodes []*nethtml.Node, cache map[*nethtml.Node]pdfInlineStyle) []pdfInlineBox {
	var boxes []pdfInlineBox
	space := true
	nodes = pdfSelectLabels(nodes)
	// The WinAnsi stream retains separators between missing glyphs after the
	// last printable character. They cannot advance any painted text.
	last, end := len(nodes)-1, -1
	for ; last >= 0 && p.imageNodes[nodes[last]] == nil; last-- {
		end = strings.LastIndexFunc(nodes[last].Data, func(ch rune) bool {
			b, ok := charmap.Windows1252.EncodeRune(ch)
			return ok && b > ' ' && b != 127 && ch != '\u00a0'
		})
		if end >= 0 {
			break
		}
	}
	if last < 0 {
		return nil
	}
	for i, node := range nodes {
		box := pdfInlineBox{parent: node.Parent, image: p.imageNodes[node]}
		if box.image != nil {
			space = false
		} else {
			var text strings.Builder
			for offset, ch := range node.Data {
				switch ch {
				case ' ', '\t', '\r', '\n', '\f', '\u00a0':
					if !space {
						text.WriteByte(' ')
					}
					space = true
				default:
					if v, ok := charmap.Windows1252.EncodeRune(ch); ok && v >= 32 && v != 127 {
						text.WriteByte(v)
						space = false
					} else if i > last || i == last && offset > end {
						space = false
					}
				}
			}
			box.text = text.String()
			if box.text == "" {
				continue
			}
		}
		box.style = p.textStyle(box.parent, cache)
		boxes = append(boxes, box)
	}
	if space && len(boxes) > 0 {
		last := &boxes[len(boxes)-1]
		last.text = strings.TrimSuffix(last.text, " ")
		if last.text == "" && last.image == nil {
			boxes = boxes[:len(boxes)-1]
		}
	}
	return boxes
}

// Measure each word through the next space or image, even across style runs.
func pdfWordContinuationDots(boxes []pdfInlineBox) float64 {
	dots := float64(pdfDotsPerPoint)
	width := 0.
	for _, box := range boxes {
		if box.image != nil {
			break
		}
		word, _, space := strings.Cut(box.text, " ")
		width += math.Ceil(pdfInlineWidth(word, box.style.font(), box.style.size)*dots - 1e-5)
		if space {
			break
		}
	}
	return width
}

func (p *pdfStyledLayout) wrapInlineBoxes(boxes []pdfInlineBox, indent float64) ([][]pdfInlineBox, float64) {
	dots := float64(pdfDotsPerPoint)
	limit := math.Round((p.width-p.margin-p.bodyInset)*dots) - math.Round((p.margin+p.bodyInset+indent)*dots)
	var lines [][]pdfInlineBox
	var line []pdfInlineBox
	width := 0.
	wrap := func() {
		if last := &line[len(line)-1]; last.image == nil {
			last.text = strings.TrimRight(last.text, " ")
			if last.text == "" {
				line = line[:len(line)-1]
			}
		}
		if len(line) != 0 {
			lines = append(lines, line)
		}
		line, width = nil, 0
	}
	for i, box := range boxes {
		if box.image != nil {
			advance := math.Round(box.image.width * dots)
			if indent > 0 && advance > limit {
				return p.wrapInlineBoxes(boxes, 0)
			}
			if len(line) != 0 && width+advance > limit {
				wrap()
			}
			line = append(line, box)
			width += advance
			continue
		}
		start := 0
		runWidth := 0.
		font := box.style.font()
		for offset := 0; offset < len(box.text); {
			if box.text[offset] == ' ' {
				runWidth += pdfInlineWidth(" ", font, box.style.size) * dots
				offset++
				continue
			}
			word, _, space := strings.Cut(box.text[offset:], " ")
			advance := pdfInlineWidth(word, font, box.style.size) * dots
			if offset > 0 || i == 0 || boxes[i-1].image != nil || strings.HasSuffix(boxes[i-1].text, " ") {
				continuation := 0.
				if !space {
					continuation = pdfWordContinuationDots(boxes[i+1:])
				}
				if indent > 0 && math.Ceil(advance-1e-5)+continuation > limit {
					return p.wrapInlineBoxes(boxes, 0)
				}
				if width+math.Ceil(runWidth+advance-1e-5)+continuation > limit && (len(line) > 0 || offset > start) {
					if offset > start {
						part := box
						part.text = box.text[start:offset]
						line = append(line, part)
					}
					wrap()
					start, runWidth = offset, 0
				}
			}
			if width+math.Ceil(runWidth+advance-1e-5) > limit {
				// Only split a word after giving it a fresh line. The text is
				// already WinAnsi, so each byte is one glyph.
				widths := pdfFontWidths[font]
				for j := range len(word) {
					glyph := float64(widths[word[j]]) * box.style.size * dots / 1000
					if width+math.Ceil(runWidth+glyph-1e-5) > limit {
						end := offset + j
						if end > start {
							part := box
							part.text = box.text[start:end]
							line = append(line, part)
						}
						wrap()
						start, runWidth = end, 0
					}
					runWidth += glyph
				}
			} else {
				runWidth += advance
			}
			offset += len(word)
		}
		box.text = box.text[start:]
		line = append(line, box)
		width += math.Ceil(runWidth - 1e-5)
	}
	if len(line) != 0 {
		lines = append(lines, line)
	}
	return lines, indent
}

// Inline boxes paint in parent order. Measure horizontal positions in logical
// order, then collect the runs that share a parent.
func (p *pdfStyledLayout) measureInlineLine(boxes []pdfInlineBox, indent float64) (runs []pdfDrawRun, ascent, textAscent, textHeight, height, textDepth float64) {
	dots := float64(pdfDotsPerPoint)
	x := math.Round((p.margin + p.bodyInset + indent) * dots)
	var groups []*nethtml.Node
	byParent := make(map[*nethtml.Node][]pdfDrawRun)
	var images []pdfDrawRun
	depth := 0.
	for _, box := range boxes {
		if img := box.image; img != nil {
			ascent = math.Max(ascent, math.Round(img.height*dots))
			images = append(images, pdfDrawRun{x: x / dots, image: img})
			x += math.Round(img.width * dots)
			continue
		}
		font := box.style.font()
		a, d := pdfFontBox(font)
		textAscent = math.Max(textAscent, math.Round(a*box.style.size/1000*dots))
		textDepth = math.Max(textDepth, d*box.style.size/1000)
		depth = math.Max(depth, math.Round(d*box.style.size/1000*dots))
		height = math.Max(height, math.Round((a+d)*box.style.size/1000*dots))
		if _, ok := byParent[box.parent]; !ok {
			groups = append(groups, box.parent)
		}
		byParent[box.parent] = append(byParent[box.parent], pdfDrawRun{
			text: box.text, x: x / dots, font: font, color: box.style.color, size: box.style.size,
		})
		x += math.Ceil(pdfInlineWidth(box.text, font, box.style.size)*dots - 1e-5)
	}
	for _, parent := range groups {
		runs = append(runs, byParent[parent]...)
	}
	ascent = math.Max(ascent, textAscent)
	return append(runs, images...), ascent, textAscent, math.Max(height, textAscent+depth), math.Max(height, ascent+depth), textDepth
}

func (p *pdfStyledLayout) styleText() (map[[2]int][]pdfDrawRun, []string) {
	if table, fonts := p.measureTable(); table != nil {
		p.table = table
		return nil, fonts
	}
	styled := make(map[[2]int][]pdfDrawRun)
	cache := make(map[*nethtml.Node]pdfInlineStyle)
	var fonts []string
	dots := float64(pdfDotsPerPoint)
	height := math.Round(p.height * dots)
	pageTop := math.Round(p.margin * dots)
	bottom := height - pageTop
	clipTop := pdfRoundedScalar(height/dots - p.margin)
	clipBottom := p.clipBottom(height / dots)
	blocks := p.pages
	p.pages = [][]string{nil}
	top := math.Round((p.margin + p.bodyInset) * dots)
	newPage := func() {
		p.pages = append(p.pages, nil)
		top = pageTop
	}
	for sourcePage, rows := range blocks {
		prevMargin := 0.
		if sourcePage > 0 {
			newPage()
		}
		for i := range rows {
			boxes := p.inlineBoxes(p.lineNodes[[2]int{sourcePage, i}], cache)
			if len(boxes) == 0 {
				continue
			}
			margin := 0.
			for _, box := range boxes {
				margin = math.Max(margin, box.style.margin)
			}
			gap := math.Round(math.Max(margin, prevMargin) * dots)
			if len(p.pages) == 1 && len(p.pages[0]) == 0 {
				gap = 0
			}
			lines, indent := p.wrapInlineBoxes(boxes, boxes[0].style.indent)
			for _, line := range lines {
				runs, ascent, textAscent, textHeight, lineHeight, textDepth := p.measureInlineLine(line, indent)
				fitsText := func(ascent float64) bool {
					return textAscent == 0 || pdfRoundedScalar((height-top-gap-ascent)/dots)-textDepth >= clipBottom
				}
				page := len(p.pages) - 1
				if (top+gap+lineHeight > bottom || !fitsText(ascent)) && len(p.pages[page]) > 0 {
					newPage()
					page++
				}
				required := lineHeight
				if lineHeight > bottom-top {
					// Let oversized images overflow, but reserve the whole text box.
					required = textHeight
				}
				gapAscent := ascent
				if top+gap+lineHeight > bottom {
					gapAscent = textAscent
				}
				if gap+required > bottom-top || !fitsText(gapAscent) {
					gap = 0
				}
				top += gap
				key := [2]int{page, len(p.pages[page])}
				p.pages[page] = append(p.pages[page], "")
				// A line taller than the remaining space after pagination cannot
				// move anywhere else. Keep text near the top and let the page
				// clip the oversized image at its original scale.
				overflow := top+lineHeight > bottom
				if overflow {
					ascent = textAscent
				}
				y := (height - top - ascent) / dots
				for i := range runs {
					runs[i].y = y
					if img := runs[i].image; overflow && img != nil {
						runs[i].y = math.Min(y, (height-top)/dots-img.height)
					}
					run := &runs[i]
					if run.image == nil {
						run.y = pdfTextBaseline(run.y, clipTop, clipBottom, run.text, run.font, run.size)
						if !slices.Contains(fonts, run.font) {
							fonts = append(fonts, run.font)
						}
					}
				}
				styled[key] = runs
				top += lineHeight
				gap = 0
			}
			prevMargin = margin
		}
	}
	return styled, fonts
}

func (layout *pdfStyledLayout) writeStyledPage(out *bytes.Buffer, page int, styled map[[2]int][]pdfDrawRun, fonts []string) {
	if layout.table != nil {
		layout.table.draw(out, fonts)
		return
	}
	color := ""
	for line := range layout.pages[page] {
		for _, run := range styled[[2]int{page, line}] {
			if img := run.image; img != nil {
				fmt.Fprintf(out, "q %s 0 0 %s %s %s cm /img%d Do Q\n", pdfScalar(img.width), pdfScalar(img.height), pdfScalar(run.x), pdfScalar(run.y), img.resource.index)
				continue
			}
			if color != run.color {
				fmt.Fprintf(out, "%s rg\n", run.color)
				color = run.color
			}
			fmt.Fprintf(out, "BT\n/F%d %s Tf\n1 0 0 1 %s %s Tm\n(%s)Tj\nET\n", slices.Index(fonts, run.font)+1, pdfScalar(run.size), pdfScalar(run.x), pdfScalar(run.y), pdfLiteral(run.text))
		}
	}
}

func pdfFontBox(font string) (ascent, depth float64) {
	switch font {
	case "Times-Bold":
		return 935, 218
	case "Helvetica":
		return 931, 225
	case "Helvetica-Bold":
		return 962, 228
	default:
		return 898, 218
	}
}

// Use the painted glyph bounds when serialization puts a run at a page edge.
func pdfTextBaseline(y, top, bottom float64, text, font string, size float64) float64 {
	baseline := pdfRoundedScalar(y)
	for _, edge := range pdfTallGlyphs[font] {
		limit := top - edge.units*size/1000
		if baseline > limit && edge.containsGlyph(text) {
			return math.Floor(limit*100) / 100
		}
	}
	for _, edge := range pdfDeepGlyphs[font] {
		limit := bottom + edge.units*size/1000
		if baseline < limit && edge.containsGlyph(text) {
			return math.Ceil(limit*100) / 100
		}
	}
	return y
}

type pdfGlyphExtent struct {
	units  float64
	glyphs string
}

func (e pdfGlyphExtent) containsGlyph(text string) bool {
	for i := range len(e.glyphs) {
		if strings.IndexByte(text, e.glyphs[i]) >= 0 {
			return true
		}
	}
	return false
}

// The standard faces are unembedded. The extents are the larger of the
// Adobe and Nimbus outlines and are ordered from largest to smallest.
var pdfTallGlyphs = map[string][]pdfGlyphExtent{
	"Times-Roman": {{915, "\xc5"}},
	"Times-Bold":  {{948, "\xc5"}},
	"Helvetica": {
		{953, "\xc5"},
		{940, "\x8a\x8e\xc2\xca\xce\xd4\xdb"},
		{939, "\xc0\xc1\xc8\xc9\xcc\xcd\xd2\xd3\xd9\xda\xdd"},
	},
	"Helvetica-Bold": {{962, "\xc5"}},
}

var pdfDeepGlyphs = map[string][]pdfGlyphExtent{
	"Times-Roman":    {{249, "|"}, {218, "gjy\xa1\xb5\xbf\xfd\xff"}, {217, "pq\xfe"}, {215, "\xb8\xc7\xe7"}},
	"Times-Bold":     {{250, "|"}, {218, "\xb8\xc7\xe7"}},
	"Helvetica":      {{225, "|\xb8\xc7\xe7"}, {220, "g\xb5"}},
	"Helvetica-Bold": {{228, "\xb8\xc7\xe7"}, {225, "|"}},
}

func pdfInlineWidth(text, font string, size float64) float64 {
	widths := pdfFontWidths[font]
	total := 0
	for i := range len(text) {
		total += int(widths[text[i]])
	}
	return float64(total) * size / 1000
}

// WinAnsi advances for the standard PDF faces, in thousandths of an em.
var pdfFontWidths = map[string]*[256]uint16{
	"Times-Roman": &pdfRomanAdvances,
	"Times-Bold": {
		32: 250, 333, 555, 500, 500, 1000, 833, 278, 333, 333, 500, 570, 250, 333, 250, 278,
		500, 500, 500, 500, 500, 500, 500, 500, 500, 500, 333, 333, 570, 570, 570, 500,
		930, 722, 667, 722, 722, 667, 611, 778, 778, 389, 500, 778, 667, 944, 722, 778,
		611, 778, 722, 556, 667, 722, 722, 1000, 722, 722, 667, 333, 278, 333, 581, 500,
		333, 500, 556, 444, 556, 444, 333, 500, 556, 278, 333, 556, 278, 833, 556, 500,
		556, 556, 444, 389, 333, 556, 500, 722, 500, 500, 444, 394, 220, 394, 520, 350,
		500, 350, 333, 500, 500, 1000, 500, 500, 333, 1000, 556, 333, 1000, 350, 667, 350,
		350, 333, 333, 500, 500, 350, 500, 1000, 333, 1000, 389, 333, 722, 350, 444, 722,
		250, 333, 500, 500, 500, 500, 220, 500, 333, 747, 300, 500, 570, 333, 747, 333,
		400, 570, 300, 300, 333, 556, 540, 250, 333, 300, 330, 500, 750, 750, 750, 500,
		722, 722, 722, 722, 722, 722, 1000, 722, 667, 667, 667, 667, 389, 389, 389, 389,
		722, 722, 778, 778, 778, 778, 778, 570, 778, 722, 722, 722, 722, 722, 611, 556,
		500, 500, 500, 500, 500, 500, 722, 444, 444, 444, 444, 444, 278, 278, 278, 278,
		500, 556, 500, 500, 500, 500, 500, 570, 500, 556, 556, 556, 556, 500, 556, 500,
	},
	"Helvetica": {
		32: 278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278,
		556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556,
		1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778,
		667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469, 556,
		333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556,
		556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584, 350,
		556, 350, 222, 556, 333, 1000, 556, 556, 333, 1000, 667, 333, 1000, 350, 611, 350,
		350, 222, 222, 333, 333, 350, 556, 1000, 333, 1000, 500, 333, 944, 350, 500, 667,
		278, 333, 556, 556, 556, 556, 260, 556, 333, 737, 370, 556, 584, 333, 737, 333,
		400, 584, 333, 333, 333, 556, 537, 278, 333, 333, 365, 556, 834, 834, 834, 611,
		667, 667, 667, 667, 667, 667, 1000, 722, 667, 667, 667, 667, 278, 278, 278, 278,
		722, 722, 778, 778, 778, 778, 778, 584, 778, 722, 722, 722, 722, 667, 667, 611,
		556, 556, 556, 556, 556, 556, 889, 500, 556, 556, 556, 556, 278, 278, 278, 278,
		556, 556, 556, 556, 556, 556, 556, 584, 611, 556, 556, 556, 556, 500, 556, 500,
	},
	"Helvetica-Bold": {
		32: 278, 333, 474, 556, 556, 889, 722, 238, 333, 333, 389, 584, 278, 333, 278, 278,
		556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 333, 333, 584, 584, 584, 611,
		975, 722, 722, 722, 722, 667, 611, 778, 722, 278, 556, 722, 611, 833, 722, 778,
		667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 333, 278, 333, 584, 556,
		333, 556, 611, 556, 611, 556, 333, 611, 611, 278, 278, 556, 278, 889, 611, 611,
		611, 611, 389, 556, 333, 611, 556, 778, 556, 556, 500, 389, 280, 389, 584, 350,
		556, 350, 278, 556, 500, 1000, 556, 556, 333, 1000, 667, 333, 1000, 350, 611, 350,
		350, 278, 278, 500, 500, 350, 556, 1000, 333, 1000, 556, 333, 944, 350, 500, 667,
		278, 333, 556, 556, 556, 556, 280, 556, 333, 737, 370, 556, 584, 333, 737, 333,
		400, 584, 333, 333, 333, 611, 556, 278, 333, 333, 365, 556, 834, 834, 834, 611,
		722, 722, 722, 722, 722, 722, 1000, 722, 667, 667, 667, 667, 278, 278, 278, 278,
		722, 722, 778, 778, 778, 778, 778, 584, 778, 722, 722, 722, 722, 667, 667, 611,
		556, 556, 556, 556, 556, 556, 889, 556, 556, 556, 556, 556, 278, 278, 278, 278,
		611, 611, 611, 611, 611, 611, 611, 584, 611, 611, 611, 611, 611, 556, 611, 556,
	},
}
