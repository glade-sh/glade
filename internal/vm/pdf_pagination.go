package vm

import (
	"fmt"
	"math"
	"strings"

	nethtml "golang.org/x/net/html"
	"golang.org/x/text/encoding/charmap"
)

// pdfParagraphPages lays out normal-flow paragraphs with the PDF base font.
// Elements with other layout, font, or style requirements use the rich layout.
func pdfParagraphPages(layout pdfStyledLayout, doc *nethtml.Node) ([][]string, [][]float64, bool) {
	flow := newPDFParagraphFlow(layout.height)
	var paragraph strings.Builder
	flush := func() {
		words := strings.FieldsFunc(paragraph.String(), func(r rune) bool { return r == ' ' })
		paragraph.Reset()
		if len(words) == 0 {
			return
		}
		start := 0
		width := 0.
		for i, word := range words {
			wordWidth := pdfInlineWidth(word, "Times-Roman", 12)
			if i != start && width+3+wordWidth > layout.width-84 {
				flow.lines = append(flow.lines, strings.Join(words[start:i], " "))
				start, width = i, 0
			}
			if i != start {
				width += 3
			}
			width += wordWidth
		}
		flow.lines = append(flow.lines, strings.Join(words[start:], " "))
		flow.placeParagraph()
	}
	var walk func(*nethtml.Node) bool
	walk = func(n *nethtml.Node) bool {
		switch n.Type {
		case nethtml.ElementNode:
			switch n.Data {
			case "p", "html", "head", "body":
			default:
				return false
			}
			for _, attr := range n.Attr {
				switch attr.Key {
				case "style":
					props := pdfProperties(attr.Val)
					var style pdfInlineStyle
					if style.apply(props) || props["display"] == "none" || props["page-break-before"] == "always" {
						return false
					}
				case "class", "align", "dir":
					return false
				}
			}
			if n.Data == "p" {
				flush()
			}
		case nethtml.TextNode:
			for _, r := range n.Data {
				switch r {
				case '\n', '\r', '\t', '\u00a0':
					paragraph.WriteByte(' ')
				default:
					if b, ok := charmap.Windows1252.EncodeRune(r); ok && b >= 32 && b != 127 {
						paragraph.WriteByte(b)
					} else {
						return false
					}
				}
			}
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			if !walk(child) {
				return false
			}
		}
		if n.Type == nethtml.ElementNode && n.Data == "p" {
			flush()
		}
		return true
	}
	if !walk(doc) {
		return nil, nil, false
	}
	flush()
	return flow.pages, flow.baselines, true
}

type pdfParagraphFlow struct {
	height     float64
	y, bottom  int
	paragraphs int
	lines      []string
	pages      [][]string
	baselines  [][]float64
}

// The renderer lays text out in twentieths of a CSS pixel, converting the
// integer layout coordinates to PDF points when writing each text matrix.
const (
	pdfDotsPerPoint = float32(20 * 96 / 72.)
	pdfPageTop      = 960 // half-inch margin
	pdfBodyInset    = 160 // 8 CSS pixels
	pdfLineHeight   = 357
	pdfParagraphGap = 358
	pdfFontAscent   = 287
)

func newPDFParagraphFlow(height float64) pdfParagraphFlow {
	return pdfParagraphFlow{
		height: height, y: pdfPageTop + pdfBodyInset,
		bottom: int(math.Round(height*float64(pdfDotsPerPoint))) - pdfPageTop,
		pages:  [][]string{nil}, baselines: [][]float64{nil},
	}
}

func (f *pdfParagraphFlow) newPage(y int) {
	f.pages = append(f.pages, nil)
	f.baselines = append(f.baselines, nil)
	f.y = y
}

func (f *pdfParagraphFlow) placeParagraph() {
	if f.paragraphs > 0 {
		f.y += pdfParagraphGap
	}
	f.paragraphs++
	if f.y >= f.bottom {
		f.newPage(pdfPageTop + f.y - f.bottom)
	}
	lines := f.lines
	for len(lines) > 0 {
		free := (f.bottom - f.y) / pdfLineHeight
		take := min(free, len(lines))
		if len(lines)-take == 1 {
			// A dangling final line carries its two preceding lines.
			take = max(0, take-2)
		}
		if take < len(lines) && take < min(2, len(lines)) {
			// Keep the opening pair together. If any of its lines fit
			// here, the block's margin moves with it to the next page.
			top := pdfPageTop
			if free > 0 && len(lines) == len(f.lines) {
				top += pdfParagraphGap
			}
			f.newPage(top)
			continue
		}
		page := len(f.pages) - 1
		for _, line := range lines[:take] {
			y := float32(f.height - float64(f.y+pdfFontAscent)/float64(pdfDotsPerPoint))
			baseline := pdfTextBaseline(math.Round(float64(y)*100)/100, f.height-36, 36.04, line, "Times-Roman", 12)
			f.baselines[page] = append(f.baselines[page], baseline)
			f.pages[page] = append(f.pages[page], line)
			f.y += pdfLineHeight
		}
		lines = lines[take:]
		if len(lines) > 0 {
			f.newPage(pdfPageTop)
		}
	}
	f.lines = f.lines[:0]
}

type pdfToolingPageRef struct {
	number, stream, parent int
}

type pdfToolingPagesNode struct {
	number, parent, count int
	kids                  []int
}

func (n pdfToolingPagesNode) body() []byte {
	var s strings.Builder
	s.WriteString("<</Kids[")
	for i, kid := range n.kids {
		if i > 0 {
			s.WriteByte(' ')
		}
		fmt.Fprintf(&s, "%d 0 R", kid)
	}
	fmt.Fprintf(&s, "]/Type/Pages/Count %d", n.count)
	if n.parent != 0 {
		fmt.Fprintf(&s, "/Parent %d 0 R", n.parent)
	}
	s.WriteString(">>")
	return []byte(s.String())
}

type pdfPageTree struct {
	pages []pdfToolingPageRef
	nodes []pdfToolingPagesNode
	root  int
	next  int
}

// The first page and its resources already have object numbers. Allocate
// each later stream before its leaf node and page, then build parent levels.
func newPDFPageTree(count, firstContent, firstLeaf, next int, nested bool) pdfPageTree {
	const fanout = 10
	t := pdfPageTree{nodes: []pdfToolingPagesNode{{number: firstLeaf}}}
	for i := range count {
		page, stream := 1, firstContent
		if i > 0 {
			stream = next
			next++
			if nested && i%fanout == 0 {
				t.nodes = append(t.nodes, pdfToolingPagesNode{number: next})
				next++
			}
			page = next
			next++
		}
		leaf := &t.nodes[len(t.nodes)-1]
		leaf.kids = append(leaf.kids, page)
		leaf.count++
		t.pages = append(t.pages, pdfToolingPageRef{page, stream, leaf.number})
	}
	start, end := 0, len(t.nodes)
	for end-start > 1 {
		for i := start; i < end; i += fanout {
			node := pdfToolingPagesNode{number: next}
			next++
			for j := i; j < min(i+fanout, end); j++ {
				child := &t.nodes[j]
				child.parent = node.number
				node.kids = append(node.kids, child.number)
				node.count += child.count
			}
			t.nodes = append(t.nodes, node)
		}
		start, end = end, len(t.nodes)
	}
	t.next, t.root = next, t.nodes[len(t.nodes)-1].number
	return t
}

var pdfRomanAdvances = [256]uint16{
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
	250, 333, 408, 500, 500, 833, 778, 180, 333, 333, 500, 564, 250, 333, 250, 278,
	500, 500, 500, 500, 500, 500, 500, 500, 500, 500, 278, 278, 564, 564, 564, 444,
	921, 722, 667, 667, 722, 611, 556, 722, 722, 333, 389, 722, 611, 889, 722, 722,
	556, 722, 667, 556, 611, 722, 722, 944, 722, 722, 611, 333, 278, 333, 469, 500,
	333, 444, 500, 444, 500, 444, 333, 500, 500, 278, 278, 500, 278, 778, 500, 500,
	500, 500, 333, 389, 278, 500, 500, 722, 500, 500, 444, 480, 200, 480, 541, 350,
	500, 350, 333, 500, 444, 1000, 500, 500, 333, 1000, 556, 333, 889, 350, 611, 350,
	350, 333, 333, 444, 444, 350, 500, 1000, 333, 980, 389, 333, 722, 350, 444, 722,
	250, 333, 500, 500, 500, 500, 200, 500, 333, 760, 276, 500, 564, 333, 760, 333,
	400, 564, 300, 300, 333, 500, 453, 250, 333, 300, 310, 500, 750, 750, 750, 444,
	722, 722, 722, 722, 722, 722, 889, 667, 611, 611, 611, 611, 333, 333, 333, 333,
	722, 722, 722, 722, 722, 722, 722, 564, 722, 722, 722, 722, 722, 722, 556, 500,
	444, 444, 444, 444, 444, 444, 667, 444, 444, 444, 444, 444, 278, 278, 278, 278,
	500, 500, 500, 500, 500, 500, 500, 564, 500, 500, 500, 500, 500, 500, 500, 500,
}
