package vm

import (
	"strings"
	"testing"
	"unicode"

	"golang.org/x/text/encoding/charmap"
)

func TestBlobPDFUnicodeFontRetainsWinAnsiFallback(t *testing.T) {
	// Choose a printable WinAnsi character outside the bundled cmap.
	var fallback rune
	var fallbackByte byte
	for code := 0x80; code <= 0xff; code++ {
		ch := charmap.Windows1252.DecodeByte(byte(code))
		if !unicode.IsPrint(ch) || ch == '\u00a0' || ch == '\ufffd' {
			continue
		}
		if pdfUnicodeTypeface().GlyphIndex(ch) == 0 {
			fallback, fallbackByte = ch, byte(code)
			break
		}
	}
	if fallback == 0 {
		t.Fatal("need a printable WinAnsi character missing from the bundled cmap")
	}
	text := "Šime Žižek" + string(fallback)
	input := `<p style="font-family:Arial Unicode MS">` + text + `</p>`
	layout := pdfLayout(input, pdfLayoutOptions{paragraphLayout: true, nativeBlobLayout: true})
	if len(layout.pages) != 1 || len(layout.pages[0]) != 1 {
		t.Fatalf("expected one line, got %#v", layout.pages)
	}
	line := layout.pages[0][0].pdfLine
	if len(line) < 3 {
		t.Fatalf("expected a line containing both font runs, got %v", line)
	}
	if glyph := line[1]; glyph.font != pdfUnicode || glyph.char != 'i' {
		t.Errorf("expected the supported i in the embedded font, got %+v", glyph)
	}
	if glyph := line[len(line)-1]; glyph.font != pdfTimes || glyph.char != rune(fallbackByte) {
		t.Errorf("expected %q as WinAnsi byte %#02x in Times-Roman, got %+v", fallback, fallbackByte, glyph)
	}
	subset := makePDFUnicodeSubset(layout.pages)
	var extracted strings.Builder
	for _, glyph := range line {
		if glyph.font == pdfUnicode {
			cid := subset.codes[glyph.char]
			if cid == 0 {
				t.Errorf("Unicode glyph for %q has no CID", glyph.char)
			}
			extracted.WriteRune(subset.runes[cid])
		} else {
			extracted.WriteRune(charmap.Windows1252.DecodeByte(byte(glyph.char)))
		}
	}
	if got := extracted.String(); got != text {
		t.Errorf("PDF text = %q, want %q", got, text)
	}
}
