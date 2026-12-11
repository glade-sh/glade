package vm

import (
	"bytes"
	"fmt"
	"math"
	"slices"
	"strings"
)

type pdfTextFace struct {
	image    *pdfInlineImage
	color    pdfColor
	font     pdfFont
	size     uint8 // points
	inline   int32 // layout box paint order
	fragment int32 // separates text on either side of an empty inline box
}

// Widths are in thousandths of a point, the unit of the built-in font
// advances after applying the font size.
func (glyph pdfGlyph) width() int {
	if glyph.image != nil {
		return glyph.image.width * 375 / 10
	}
	if glyph.char < 32 {
		return 0
	}
	if glyph.font == pdfUnicode {
		return pdfUnicodeAdvance(glyph.char) * int(glyph.size)
	}
	return int(pdfWinAnsiWidths[glyph.font][glyph.char-32]) * int(glyph.size)
}

func (line pdfLine) width() int {
	width := 0
	for _, glyph := range line {
		width += glyph.width()
	}
	return width
}

// Native line boxes use the tallest face on a line, including inline children.
func (line pdfLine) nativeMetrics() (ascent, height int) {
	if len(line) == 0 {
		return 287, pdfLineHeight
	}
	var imageHeight int
	for _, glyph := range line {
		if glyph.image != nil {
			imageHeight = max(imageHeight, glyph.image.height)
			continue
		}
		a, h := 287, pdfLineHeight
		switch {
		case glyph.font == pdfHelvetica:
			a, h = 298, 370
		case glyph.font&pdfBold != 0:
			a, h = 299, 369
		}
		ascent = max(ascent, a*int(glyph.size)/12)
		height = max(height, h*int(glyph.size)/12)
	}
	// An inline image sits on the baseline. Keep the text descent below it.
	return max(ascent, imageHeight), height + max(0, imageHeight-ascent)
}

func (line pdfLine) nativeHeight() int {
	_, height := line.nativeMetrics()
	return height
}

func (line pdfLine) nativeAscent() int {
	ascent, _ := line.nativeMetrics()
	return ascent
}

type pdfTextRun struct {
	face pdfTextFace
	x    int
	text string
}

func (line pdfPageLine) writeNativeRuns(content *bytes.Buffer, layout *pdfTextLayout, left int, fontNumber [len(pdfFontNames)]int, pageFonts *[len(pdfFontNames)]bool, color *pdfColor, unicode pdfUnicodeSubset, pageImage, pagePlatformImage *bool) {
	offset := layout.margin + line.top + line.nativeAscent()
	baseline := layout.textY(offset)
	scale := layout.horizontalTextScale(line)
	// Inline children are painted after their parent's own text. Measure
	// in logical order first so their positions on the page are preserved.
	var runs []pdfTextRun
	x := left
	for start := 0; start < len(line.pdfLine); {
		face := line.pdfLine[start].pdfTextFace
		if face.image != nil {
			runs = append(runs, pdfTextRun{face: face, x: x})
			x += face.image.width
			start++
			continue
		}
		var text strings.Builder
		for start < len(line.pdfLine) && line.pdfLine[start].pdfTextFace == face {
			ch := line.pdfLine[start].char
			if face.font == pdfUnicode {
				text.WriteRune(ch)
			} else if ch != 0 {
				text.WriteByte(byte(ch))
			}
			start++
		}
		run := pdfTextRun{face, x, text.String()}
		runs = append(runs, run)
		if start < len(line.pdfLine) {
			x += face.advance(run.text)
		}
	}
	slices.SortStableFunc(runs, func(a, b pdfTextRun) int { return int(a.face.inline - b.face.inline) })
	for _, run := range runs {
		if image := run.face.image; image != nil {
			if image.width > 0 {
				index := 0
				if image.platform {
					*pagePlatformImage = true
					index = layout.platformImage.index
				} else {
					*pageImage = true
				}
				fmt.Fprintf(content, "q %s 0 0 %s %s %s cm /img%d Do Q\n",
					pdfCoord(pdfPoints(image.width)), pdfCoord(pdfPoints(image.height)), pdfCoord(pdfPoints(run.x)), layout.y(offset), index)
			}
			continue
		}
		if run.face.color != *color {
			*color = run.face.color
			color.writeFill(content)
		}
		font := run.face.font
		pageFonts[font] = true
		operand := "(" + pdfLiteral(run.text) + ")"
		if font == pdfUnicode {
			operand = unicode.textOperand(run.text)
		}
		x := pdfPoints(run.x) + pdfPoints(run.x-left)*(scale-1)
		fmt.Fprintf(content, "BT\n/F%d %d Tf\n%s 0 0 1 %s %s Tm\n%sTj\nET\n",
			fontNumber[font], run.face.size, pdfCoord(scale), pdfCoord(x), baseline, operand)
	}
}

// Layout rounds each word and its trailing space to whole dots. Both the
// font-unit conversion and the text scale use single precision.
func (face pdfTextFace) advance(text string) int {
	if face.font == pdfUnicode {
		width := 0
		for _, ch := range text {
			width += pdfUnicodeAdvance(ch) * int(face.size)
		}
		return int(math.Ceil(float64(width) / (pdfDotPoints * 1000)))
	}
	dotsPerEm := float32(face.size) * 80 / 3
	dots := 0
	for len(text) > 0 {
		word, rest, space := strings.Cut(text, " ")
		var units int
		for i := 0; i < len(word); i++ {
			units += int(pdfWinAnsiWidths[face.font][word[i]-32])
		}
		if space {
			units += int(pdfWinAnsiWidths[face.font][0])
		}
		em := float32(units) * float32(0.001)
		dots += int(math.Ceil(float64(em * dotsPerEm)))
		text = rest
	}
	return dots
}

// Built-in PDF font advance widths for bytes 32 through 255 in WinAnsiEncoding.
// ReportLab 4.4.9 supplies these advances in 1/1000 em (see THIRD_PARTY_NOTICES.md).
var pdfWinAnsiWidths = [4][224]uint16{
	{ // Times-Roman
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
	},
	{ // Times-Bold
		250, 333, 555, 500, 500, 1000, 833, 278, 333, 333, 500, 570, 250, 333, 250, 278,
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
	{ // Helvetica
		278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278,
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
	{ // Helvetica-Bold
		278, 333, 474, 556, 556, 889, 722, 238, 333, 333, 389, 584, 278, 333, 278, 278,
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
