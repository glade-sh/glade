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

type pdfStyledTableCell struct {
	style pdfInlineStyle
	text  string
	head  bool
}

type pdfTable struct {
	rows                     [][]pdfStyledTableCell
	widths, heights          []float64
	left, top, width, height float64
	border                   float64
}

const pdfTableSpacing, pdfTablePadding = 1.5, .75

func pdfNumericAttribute(n *nethtml.Node, key string, defaultValue float64) float64 {
	for _, a := range n.Attr {
		if a.Key == key {
			value, err := strconv.ParseFloat(a.Val, 64)
			value *= .75
			if err == nil && value >= 0 && value <= maxPDFCSSLength {
				return value
			}
		}
	}
	return defaultValue
}

// Lay out an unspanned table whose cells each fit on one line. Wider and more
// complex tables retain the text layout until they can be measured accurately.
func (p *pdfStyledLayout) measureTable() (*pdfTable, []string) {
	if len(p.images) > 0 || len(p.pages) != 1 || len(p.lineNodes) == 0 || len(p.tableRows) == 0 {
		return nil, nil
	}
	// Text comes from the visible blocks, but row and column positions come
	// from the elements so empty cells and rows still occupy their slots.
	var table *nethtml.Node
	texts := make(map[*nethtml.Node]string)
	seenRows := make(map[*nethtml.Node]bool)
	for line := range p.pages[0] {
		var row *nethtml.Node
		for _, n := range p.lineNodes[[2]int{0, line}] {
			text := strings.Join(strings.Fields(n.Data), " ")
			if text == "" {
				continue
			}
			cell := n.Parent
			if cell == nil || (cell.Data != "th" && cell.Data != "td") || texts[cell] != "" ||
				cell.Parent == nil || cell.Parent.Data != "tr" || row != nil && row != cell.Parent {
				return nil, nil
			}
			row = cell.Parent
			buf, err := charmap.Windows1252.NewEncoder().String(text)
			if err != nil {
				return nil, nil
			}
			texts[cell] = buf
		}
		if row == nil || seenRows[row] {
			return nil, nil
		}
		t := pdfTableForRow(row)
		if t == nil || table != nil && table != t {
			return nil, nil
		}
		table = t
		seenRows[row] = true
	}

	var rows [][]pdfStyledTableCell
	cache := map[*nethtml.Node]pdfInlineStyle{}
	var fonts []string
	var widths, heights []float64
	for _, row := range p.tableRows {
		if pdfTableForRow(row) != table || len(p.tableCells[row]) == 0 {
			continue
		}
		var cells []pdfStyledTableCell
		for _, cell := range p.tableCells[row] {
			for _, a := range cell.Attr {
				if (a.Key == "colspan" || a.Key == "rowspan") && a.Val != "1" {
					return nil, nil
				}
			}
			style := p.textStyle(cell, cache)
			text := texts[cell]
			cells = append(cells, pdfStyledTableCell{style, text, cell.Data == "th"})
			if font := style.font(); text != "" && !slices.Contains(fonts, font) {
				fonts = append(fonts, font)
			}
		}
		if len(cells) == 0 || len(widths) > 0 && len(cells) != len(widths) {
			return nil, nil
		}
		if widths == nil {
			widths = make([]float64, len(cells))
		}
		height := 0.
		for i, cell := range cells {
			font := cell.style.font()
			advance := pdfInlineWidth(cell.text, font, cell.style.size)
			widths[i] = math.Max(widths[i], math.Ceil(advance*float64(pdfDotsPerPoint)-1e-5)/float64(pdfDotsPerPoint))
			a, d := pdfFontBox(font)
			height = math.Max(height, math.Round((a+d)*cell.style.size/1000*float64(pdfDotsPerPoint))/float64(pdfDotsPerPoint))
		}
		heights = append(heights, height)
		rows = append(rows, cells)
	}
	border := pdfNumericAttribute(table, "border", 0)
	cellBorder := math.Min(border, .75)
	t := &pdfTable{rows: rows, widths: widths, heights: heights, border: border, left: p.margin + p.bodyInset, top: p.height - p.margin - p.bodyInset, width: 2*border + pdfTableSpacing, height: 2*border + pdfTableSpacing}
	for i := range widths {
		widths[i] += 2 * (pdfTablePadding + cellBorder)
		t.width += widths[i] + pdfTableSpacing
	}
	for i := range heights {
		heights[i] += 2 * (pdfTablePadding + cellBorder)
		t.height += heights[i] + pdfTableSpacing
	}
	if t.left+t.width > p.width-p.margin || t.top-t.height < p.margin {
		return nil, nil
	}
	return t, fonts
}

func pdfTableForRow(row *nethtml.Node) *nethtml.Node {
	table := row.Parent
	if table != nil && (table.Data == "tbody" || table.Data == "thead" || table.Data == "tfoot") {
		table = table.Parent
	}
	if table != nil && table.Data == "table" {
		return table
	}
	return nil
}

type pdfBrush struct {
	buffer *bytes.Buffer
	color  string
}

func (p *pdfBrush) fillColor(color string) {
	if color != p.color {
		fmt.Fprintf(p.buffer, "%s rg\n", color)
		p.color = color
	}
}

func (p *pdfBrush) quad(points [8]float64) {
	fmt.Fprintf(p.buffer, "%s %s m\n%s %s l\n%s %s l\n%s %s l\nh\nf*\n", pdfScalar(points[0]), pdfScalar(points[1]), pdfScalar(points[2]), pdfScalar(points[3]), pdfScalar(points[4]), pdfScalar(points[5]), pdfScalar(points[6]), pdfScalar(points[7]))
}

func (p *pdfBrush) border(x, y, w, h, stroke float64, raised bool) {
	if stroke <= 0 {
		return
	}
	first, second := "0 0 0", "0.69804 0.69804 0.69804"
	if !raised {
		first, second = second, first
	}
	l, r, t, b := x, x+w, y, y-h
	li, ri, ti, bi := l+stroke, r-stroke, t-stroke, b+stroke
	p.fillColor(first)
	p.quad([8]float64{l, t, r, t, ri, ti, li, ti})
	p.quad([8]float64{l, t, li, ti, li, bi, l, b})
	p.fillColor(second)
	p.quad([8]float64{ri, bi, li, bi, l, b, r, b})
	p.quad([8]float64{r, t, ri, ti, ri, bi, r, b})
}

func (t *pdfTable) draw(out *bytes.Buffer, fonts []string) {
	p := pdfBrush{buffer: out}
	p.border(t.left, t.top, t.width, t.height, t.border, true)
	drawRow := func(row int, y float64, text bool) {
		x := t.left + t.border + pdfTableSpacing
		cellBorder := math.Min(t.border, .75)
		for col, c := range t.rows[row] {
			if text && c.text != "" {
				a, _ := pdfFontBox(c.style.font())
				ty := y - cellBorder - pdfTablePadding - math.Round(a*c.style.size/1000*float64(pdfDotsPerPoint))/float64(pdfDotsPerPoint)
				tx := x + cellBorder + pdfTablePadding
				if c.head {
					available := t.widths[col] - 2*(cellBorder+pdfTablePadding)
					advance := math.Ceil(pdfInlineWidth(c.text, c.style.font(), c.style.size)*float64(pdfDotsPerPoint)-1e-5) / float64(pdfDotsPerPoint)
					tx += math.Max(0, available-advance) / 2
				}
				p.fillColor(c.style.color)
				fmt.Fprintf(out, "BT\n/F%d %s Tf\n1 0 0 1 %s %s Tm\n(%s)Tj\nET\n", slices.Index(fonts, c.style.font())+1, pdfScalar(c.style.size), pdfScalar(tx), pdfScalar(ty), pdfLiteral(c.text))
			} else if !text {
				p.border(x, y, t.widths[col], t.heights[row], cellBorder, false)
			}
			x += t.widths[col] + pdfTableSpacing
		}
	}
	for _, text := range []bool{false, true} {
		y := t.top - t.border - pdfTableSpacing
		for row := range t.rows {
			drawRow(row, y, text)
			y -= t.heights[row] + pdfTableSpacing
		}
	}
}
