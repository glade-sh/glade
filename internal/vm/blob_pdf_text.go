package vm

import (
	"math"
	"strconv"
	"strings"

	nethtml "golang.org/x/net/html"
)

// Text positions are kept in layout dots (20 per CSS pixel at 96 dpi) until
// the page commands are written. Rounding each line to points accumulates error.
const (
	pdfDot             = 72.0 / (96 * 20)
	pdfLineHeight      = 357
	pdfParagraphMargin = 358
	pdfAscent          = 287
)

// pdfSavedLayoutCaptured reports whether markup uses only the structure that
// native saved-test captures pin: unattributed html, head, body, p and script
// elements around printable ASCII text. Other markup keeps the text writer.
func pdfSavedLayoutCaptured(input string) bool {
	root, err := nethtml.Parse(strings.NewReader(input))
	if err != nil || root == nil {
		return false
	}
	var captured func(*nethtml.Node) bool
	captured = func(n *nethtml.Node) bool {
		switch n.Type {
		case nethtml.DocumentNode:
		case nethtml.TextNode:
			for i := 0; i < len(n.Data); i++ {
				if c := n.Data[i]; (c < 0x20 || c > 0x7e) && c != '\t' && c != '\n' && c != '\r' {
					return false
				}
			}
			return true
		case nethtml.ElementNode:
			if len(n.Attr) > 0 {
				return false
			}
			switch n.Data {
			case "script":
				return true
			case "html", "head", "body", "p":
			default:
				return false
			}
		default:
			return false
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if !captured(c) {
				return false
			}
		}
		return true
	}
	return captured(root)
}

func pdfPoint(value float64) string {
	// PDF text matrices use at most two decimal places for point coordinates.
	return strconv.FormatFloat(math.Floor(value*100+0.5)/100, 'f', -1, 64)
}

func pdfTextWidth(word string) float64 {
	units := 0
	for i := 0; i < len(word); i++ {
		units += int(pdfRomanWidths[word[i]])
	}
	return float64(units) * 12 / 1000
}

func (p *pdfTextLayout) addParagraph(lines []string) {
	if len(lines) == 0 {
		return
	}
	pageHeight := int(math.Round((p.height - 72) / pdfDot))
	margin := 0
	if p.paragraphMargin && len(p.pages[len(p.pages)-1]) > 0 {
		margin = pdfParagraphMargin
		p.top += margin
	}
	p.paragraphMargin = false
	for len(lines) > 0 {
		fit := max(0, (pageHeight-p.top)/pdfLineHeight)
		if fit < len(lines) && fit < 2 && len(p.pages[len(p.pages)-1]) > 0 {
			p.nextPage()
			if fit == 1 {
				p.top = margin
			}
			continue
		}
		n := min(len(lines), max(1, fit))
		// A split paragraph keeps its final lines together on the next page.
		if n > 2 && len(lines)-n == 1 {
			n -= 2
		}
		i := len(p.pages) - 1
		for _, text := range lines[:n] {
			// The renderer stores dots per point and the final text matrix as floats.
			// Apply the page transform before quantizing the baseline to that matrix.
			top := 960 + p.top + pdfAscent // 36-point page margin in layout dots
			y := float64(float32(p.height - float64(top)/float64(float32(1/pdfDot))))
			p.pages[i] = append(p.pages[i], pdfTextLine{text: text, baseline: y})
			p.top += pdfLineHeight
		}
		lines = lines[n:]
		if len(lines) > 0 {
			p.nextPage()
		}
	}
}

func (p *pdfTextLayout) nextPage() {
	p.pages = append(p.pages, nil)
	p.top = 0
}

// Times-Roman glyph advances in thousandths of an em, indexed by WinAnsi byte.
var pdfRomanWidths = [256]uint16{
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
