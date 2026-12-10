package vm

import (
	"crypto/rand"
	_ "embed"
	"fmt"
	"slices"
	"strings"
	"sync"
	"unicode/utf16"

	"github.com/tdewolff/font"
	"golang.org/x/text/encoding/charmap"
)

//go:embed pdfassets/unicode.woff2
var pdfUnicodeWOFF []byte

var pdfUnicodeTypeface = sync.OnceValue(func() *font.SFNT {
	typeface, err := font.ParseSFNT(pdfUnicodeWOFF, 0)
	if err != nil {
		panic("invalid bundled PDF font: " + err.Error())
	}
	return typeface
})

// Use a built-in font for WinAnsi characters missing from the embedded face.
func pdfUnicodeGlyph(ch rune, face pdfTextFace) pdfGlyph {
	if pdfUnicodeTypeface().GlyphIndex(ch) == 0 {
		if encoded, ok := charmap.Windows1252.EncodeRune(ch); ok && encoded >= 32 && encoded != 127 {
			face.font = pdfTimes
			ch = rune(encoded)
		}
	}
	return pdfGlyph{ch, face}
}

func pdfUnicodeAdvance(ch rune) int {
	typeface := pdfUnicodeTypeface()
	index := typeface.GlyphIndex(ch)
	return (int(typeface.GlyphAdvance(index))*1000 + int(typeface.UnitsPerEm())/2) / int(typeface.UnitsPerEm())
}

type pdfUnicodeSubset struct {
	codes  map[rune]uint16
	glyphs []uint16
	runes  []rune
}

func makePDFUnicodeSubset(pages [][]pdfPageLine) pdfUnicodeSubset {
	subset := pdfUnicodeSubset{codes: map[rune]uint16{}, glyphs: []uint16{0}, runes: []rune{0}}
	typeface := pdfUnicodeTypeface()
	for _, page := range pages {
		for _, line := range page {
			for _, glyph := range line.pdfLine {
				if glyph.font != pdfUnicode {
					continue
				}
				if _, exists := subset.codes[glyph.char]; exists {
					continue
				}
				index := typeface.GlyphIndex(glyph.char)
				if index == 0 {
					continue
				}
				subset.codes[glyph.char] = uint16(len(subset.glyphs))
				subset.glyphs = append(subset.glyphs, index)
				subset.runes = append(subset.runes, glyph.char)
			}
		}
	}
	return subset
}

func (subset pdfUnicodeSubset) textOperand(text string) string {
	var hex strings.Builder
	hex.WriteByte('<')
	for _, ch := range text {
		fmt.Fprintf(&hex, "%04X", subset.codes[ch])
	}
	hex.WriteByte('>')
	return hex.String()
}

func (subset pdfUnicodeSubset) objects(type0, next int) ([]pdfObject, error) {
	typeface, err := pdfUnicodeTypeface().Subset(slices.Clone(subset.glyphs), font.SubsetOptions{Tables: font.KeepPDFTables})
	if err != nil {
		return nil, err
	}
	data := typeface.Write()
	tag := make([]byte, 6)
	rand.Read(tag)
	for i := range tag {
		tag[i] = 'A' + tag[i]%26
	}
	name := string(tag) + "+GladePDFUnicode"
	descendant, descriptor, program, unicodeMap := next, next+1, next+2, next+3
	var widths strings.Builder
	for i, ch := range subset.runes {
		if i > 0 {
			widths.WriteByte(' ')
		}
		fmt.Fprintf(&widths, "%d", pdfUnicodeAdvance(ch))
	}
	type0Body := fmt.Sprintf("<</Type/Font/Subtype/Type0/BaseFont/%s/Encoding/Identity-H/DescendantFonts[%d 0 R]/ToUnicode %d 0 R>>", name, descendant, unicodeMap)
	descendantBody := fmt.Sprintf("<</Type/Font/Subtype/CIDFontType2/BaseFont/%s/CIDSystemInfo<</Registry(Adobe)/Ordering(Identity)/Supplement 0>>/CIDToGIDMap/Identity/FontDescriptor %d 0 R/W[0 [%s]]>>", name, descriptor, widths.String())
	descriptorBody := fmt.Sprintf("<</Type/FontDescriptor/FontName/%s/Flags 4/ItalicAngle 0/FontBBox[-991 -1050 2930 1810]/Ascent 1160/Descent -288/CapHeight 733/StemV 80/FontFile2 %d 0 R>>", name, program)
	return []pdfObject{
		{type0, []byte(type0Body)},
		{descendant, []byte(descendantBody)},
		{descriptor, []byte(descriptorBody)},
		pdfFlateObject(program, fmt.Sprintf("/Length1 %d", len(data)), data),
		pdfFlateObject(unicodeMap, "", subset.toUnicode()),
	}, nil
}

func (subset pdfUnicodeSubset) toUnicode() []byte {
	var cmap strings.Builder
	cmap.WriteString("/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n/CMapName /GladePDFUnicode def\n/CMapType 2 def\n1 begincodespacerange\n<0000> <FFFF>\nendcodespacerange\n")
	// PDF CMaps allow at most 100 entries per mapping block.
	for start := 1; start < len(subset.runes); start += 100 {
		end := min(start+100, len(subset.runes))
		fmt.Fprintf(&cmap, "%d beginbfchar\n", end-start)
		for i := start; i < end; i++ {
			ch := subset.runes[i]
			if ch <= 0xffff {
				fmt.Fprintf(&cmap, "<%04X> <%04X>\n", i, ch)
			} else {
				hi, lo := utf16.EncodeRune(ch)
				fmt.Fprintf(&cmap, "<%04X> <%04X%04X>\n", i, hi, lo)
			}
		}
		cmap.WriteString("endbfchar\n")
	}
	cmap.WriteString("endcmap\nCMapName currentdict /CMap defineresource pop\nend\nend\n")
	return []byte(cmap.String())
}
