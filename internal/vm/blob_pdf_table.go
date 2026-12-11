package vm

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"

	nethtml "golang.org/x/net/html"
	"golang.org/x/text/encoding/charmap"
)

const pdfPixelDots = 20

type pdfTableCell struct {
	text   string
	face   pdfTextFace
	width  int // text advance in layout dots
	header bool
}

type pdfTableBorder struct {
	left, top, right, bottom int // page coordinates in layout dots
	stroke                   int
}

// Read the numeric HTML presentational attributes in CSS pixels.
func pdfTableLength(node *nethtml.Node, name string, fallback int) int {
	for _, attr := range node.Attr {
		if attr.Key == name {
			if attr.Val == "" && name == "border" {
				return pdfPixelDots
			}
			if n, err := strconv.ParseUint(strings.TrimSpace(attr.Val), 10, 16); err == nil {
				return int(n) * pdfPixelDots
			}
			break
		}
	}
	return fallback
}

func pdfTableCells(row *nethtml.Node, face pdfTextFace, allowHeaderScope bool) ([]pdfTableCell, bool) {
	var cells []pdfTableCell
	for node := row.FirstChild; node != nil; node = node.NextSibling {
		if node.Type != nethtml.ElementNode {
			continue
		}
		if node.Data != "th" && node.Data != "td" {
			return nil, false
		}
		cell := pdfTableCell{face: face, header: node.Data == "th"}
		for _, attr := range node.Attr {
			if !allowHeaderScope || !cell.header || attr.Key != "scope" {
				return nil, false
			}
		}
		if cell.header {
			cell.face.font |= pdfBold
		}
		var text strings.Builder
		for n := node.FirstChild; n != nil; n = n.NextSibling {
			switch n.Type {
			case nethtml.ElementNode:
				return nil, false
			case nethtml.TextNode:
				text.WriteString(n.Data)
			}
		}
		var encoded strings.Builder
		for _, r := range strings.Join(strings.Fields(text.String()), " ") {
			if ch, ok := charmap.Windows1252.EncodeRune(r); ok && ch >= 32 && ch != 127 {
				encoded.WriteByte(ch)
			}
		}
		cell.text = encoded.String()
		cell.width = cell.face.advance(cell.text)
		cells = append(cells, cell)
	}
	return cells, len(cells) != 0
}

func pdfTableRows(table *nethtml.Node, face pdfTextFace, allowHeaderScope bool) ([][]pdfTableCell, bool) {
	var rows [][]pdfTableCell
	for group := table.FirstChild; group != nil; group = group.NextSibling {
		if group.Type != nethtml.ElementNode {
			continue
		}
		if len(group.Attr) != 0 || (group.Data != "thead" && group.Data != "tbody" && group.Data != "tfoot") {
			return nil, false
		}
		for row := group.FirstChild; row != nil; row = row.NextSibling {
			if row.Type != nethtml.ElementNode {
				continue
			}
			if row.Data != "tr" || len(row.Attr) != 0 {
				return nil, false
			}
			cells, ok := pdfTableCells(row, face, allowHeaderScope)
			if !ok {
				return nil, false
			}
			rows = append(rows, cells)
		}
	}

	return rows, len(rows) != 0
}

// Lay out single-line text cells with separate borders. Tables requiring
// wrapping, spanning or nested layout continue through the ordinary HTML walk.
func (p *pdfTextLayout) placeTable(table *nethtml.Node, face pdfTextFace, styles map[string]map[string]string) bool {
	for _, tag := range []string{"thead", "tbody", "tfoot", "tr", "th", "td"} {
		if len(styles[tag]) != 0 {
			return false
		}
	}
	if p.paragraphInset != 0 || face.font == pdfUnicode {
		return false
	}
	border := pdfTableLength(table, "border", 0)
	if border == 0 && p.nativeBlobLayout {
		return false
	}
	rows, ok := pdfTableRows(table, face, border == 0)
	if !ok {
		return false
	}
	spacing := pdfTableLength(table, "cellspacing", 2*pdfPixelDots)
	cellInset := pdfTableLength(table, "cellpadding", pdfPixelDots)
	if border > 0 {
		cellInset += pdfPixelDots
	}
	var columns []int
	heights := make([]int, len(rows))
	for i, row := range rows {
		for j, cell := range row {
			if j == len(columns) {
				columns = append(columns, 0)
			}
			columns[j] = max(columns[j], cell.width+2*cellInset)
			sample := pdfLine{{pdfTextFace: cell.face}}
			heights[i] = max(heights[i], sample.nativeHeight()+2*cellInset)
		}
	}
	p.useStyledWriter = p.useStyledWriter || border > 0 && len(columns) == 1
	width := 2*border + spacing
	for _, col := range columns {
		width += col + spacing
	}
	pageHeight := p.height - 2*p.margin
	frameHeight := 2*border + spacing
	tableHeight := frameHeight
	for _, h := range heights {
		tableHeight += h + spacing
	}
	if width > p.width-2*(p.margin+p.bodyInset) || tableHeight > pageHeight {
		return false
	}
	start := p.nextTop + p.blockGap
	pageHasContent := len(p.pages[len(p.pages)-1]) != 0
	if !pageHasContent && start+frameHeight+heights[0]+spacing > pageHeight {
		return false
	}
	p.nextTop = start
	p.blockGap = 0
	if border == 0 && pageHasContent && p.nextTop+tableHeight > pageHeight {
		p.newPage()
	}
	// Lay out one continuous table. When a cell line crosses a page break,
	// the line moves to the next page and the row grows across the break.
	textTops := make([]int, len(rows))
	top := p.nextTop
	y := top + border + spacing
	for i, h := range heights {
		textTop := y + cellInset
		pageEnd := (textTop/pageHeight + 1) * pageHeight
		if y+h-cellInset > pageEnd {
			heights[i] += pageEnd - textTop
			textTop = pageEnd
		}
		textTops[i] = textTop
		y += heights[i] + spacing
	}
	bottom := y + border
	for pageTop := 0; pageTop < bottom; pageTop += pageHeight {
		if pageTop > 0 {
			p.newPage()
		}
		p.placeTableRows(rows, columns, heights, textTops, width, top-pageTop, bottom-pageTop, border, spacing, cellInset, pageTop, pageHeight)
		p.nextTop = bottom - pageTop
	}
	return true
}

func (p *pdfTextLayout) placeTableRows(rows [][]pdfTableCell, columns, heights, textTops []int, width, top, bottom, border, spacing, cellInset, pageTop, pageHeight int) {
	left := p.margin + p.bodyInset
	var borders []pdfTableBorder
	if border > 0 {
		borders = append(borders, pdfTableBorder{left, top + p.margin, left + width, bottom + p.margin, border})
	}
	page := len(p.pages) - 1
	first := len(p.pages[page])
	y := top + border + spacing
	for i, row := range rows {
		rowTop := y
		y += heights[i] + spacing
		if rowTop >= pageHeight || rowTop+heights[i] <= 0 {
			continue
		}
		x := left + border + spacing
		for j, cell := range row {
			w := columns[j]
			if border > 0 {
				borders = append(borders, pdfTableBorder{x, rowTop + p.margin, x + w, rowTop + p.margin + heights[i], pdfPixelDots})
			}
			textTop := textTops[i] - pageTop
			if textTop >= 0 && textTop < pageHeight {
				offset := x + cellInset - left
				if cell.header && border > 0 {
					offset += (w - 2*cellInset - cell.width) / 2
				}
				var glyphs pdfLine
				for k := 0; k < len(cell.text); k++ {
					glyphs = append(glyphs, pdfGlyph{rune(cell.text[k]), cell.face})
				}
				p.pages[page] = append(p.pages[page], pdfPageLine{pdfLine: glyphs, top: textTop, left: offset})
			}
			x += w + spacing
		}
	}
	if len(borders) != 0 {
		if first == len(p.pages[page]) {
			p.pages[page] = append(p.pages[page], pdfPageLine{})
		}
		p.pages[page][first].borders = borders
	}
}

func writePDFTableBorders(out *bytes.Buffer, box pdfPageBox, borders []pdfTableBorder) {
	const gray = "0.69804 0.69804 0.69804 rg\n"
	xcoord := func(dots int) string { return pdfCoord(float32(float64(dots) * pdfDotPoints)) }
	// Border coordinates are transformed to points before the page-axis flip.
	pageHeight := float32(float64(box.height) * pdfDotPoints)
	ycoord := func(dots int) string { return pdfCoord(pageHeight - float32(dots)/float32(1/pdfDotPoints)) }
	for i, b := range borders {
		x1, x2, x3, x4 := xcoord(b.left), xcoord(b.left+b.stroke), xcoord(b.right-b.stroke), xcoord(b.right)
		y1, y2, y3, y4 := ycoord(b.top), ycoord(b.top+b.stroke), ycoord(b.bottom-b.stroke), ycoord(b.bottom)
		side := func(ax, ay, bx, by, cx, cy, dx, dy string) {
			fmt.Fprintf(out, "%s %s m\n%s %s l\n%s %s l\n%s %s l\nh\nf*\n", ax, ay, bx, by, cx, cy, dx, dy)
		}
		if i > 1 {
			out.WriteString(gray)
		}
		side(x1, y1, x4, y1, x3, y2, x2, y2)
		side(x1, y1, x2, y2, x2, y3, x1, y4)
		if i == 0 {
			out.WriteString(gray)
		} else {
			out.WriteString("0 0 0 rg\n")
		}
		side(x3, y3, x2, y3, x1, y4, x4, y4)
		side(x4, y1, x3, y2, x3, y3, x4, y4)
	}
}
