package vm

import (
	"bytes"
	"compress/zlib"
	byteorder "encoding/binary"
	"io"
	"strings"
	"testing"
	"unicode"

	"github.com/tdewolff/font"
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

// The font writer puts the time of the computer into a subset, so the length of
// a PDF with embedded text changed from one second to the next.
func TestBlobPDFUnicodeFontKeepsTheTimeOfTheBundledFont(t *testing.T) {
	layout := pdfLayout(`<p style="font-family:Arial Unicode MS">Šime Žižek</p>`, pdfLayoutOptions{paragraphLayout: true, nativeBlobLayout: true})
	objects, err := makePDFUnicodeSubset(layout.pages).objects(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	var data []byte
	for _, object := range objects {
		if bytes.Contains(object.body, []byte("/Length1 ")) {
			_, stream, _ := bytes.Cut(object.body, []byte("stream\n"))
			reader, err := zlib.NewReader(bytes.NewReader(stream))
			if err != nil {
				t.Fatal(err)
			}
			if data, err = io.ReadAll(reader); err != nil {
				t.Fatal(err)
			}
		}
	}
	subset, err := font.ParseEmbeddedSFNT(data, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := subset.Head.Modified, pdfUnicodeTypeface().Head.Modified; !got.Equal(want) {
		t.Errorf("modification time of the subset = %v, want the time of the bundled font, %v", got, want)
	}
	sum := func(words []byte) (sum uint32) {
		for i := 0; i < len(words); i += 4 {
			sum += byteorder.BigEndian.Uint32(words[i:])
		}
		return sum
	}
	if got := sum(data); got != 0xB1B0AFBA {
		t.Errorf("checksum of the subset = %#x, want 0xB1B0AFBA", got)
	}
	// Each table has a checksum of its own; that of head leaves out the
	// adjustment for the whole file.
	for i := range int(byteorder.BigEndian.Uint16(data[4:])) {
		record := data[12+i*16:]
		offset, length := byteorder.BigEndian.Uint32(record[8:]), byteorder.BigEndian.Uint32(record[12:])
		table := bytes.Clone(data[offset : offset+(length+3)&^3])
		if string(record[:4]) == "head" {
			clear(table[8:12])
		}
		if got, want := sum(table), byteorder.BigEndian.Uint32(record[4:]); got != want {
			t.Errorf("checksum of table %s = %#x, want %#x as in its record", record[:4], got, want)
		}
	}
}
