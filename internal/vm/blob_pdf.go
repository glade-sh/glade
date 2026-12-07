package vm

import (
	"bytes"
	"compress/zlib"
	"crypto/rand"
	"crypto/sha256"
	byteorder "encoding/binary"
	"fmt"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"modernc.org/libc"
	"modernc.org/libz"

	"github.com/glade-sh/glade/internal/apexversion"

	nethtml "golang.org/x/net/html"
	"golang.org/x/text/encoding/charmap"
)

// PDFVersion is set by the executable to its release version.
var PDFVersion = "0.0.0-dev"

func producerString() string { return "glade " + PDFVersion }

// RenderTextPDF renders a deterministic text-only PDF. CSS support is limited
// to page size and explicit page breaks; images and embedded fonts are omitted.
func RenderTextPDF(input string, now time.Time, producer string) []byte {
	return renderTextPDF(input, now, producer, pdfRepeatedID(sha256.Sum256([]byte(input))), false)
}

// Routes without a trailer identity capture repeat the first half of the digest.
func pdfRepeatedID(sum [sha256.Size]byte) [2][16]byte {
	var ids [2][16]byte
	copy(ids[0][:], sum[:16])
	copy(ids[1][:], sum[:16])
	return ids
}

// RenderTextPDF uses the machine's deterministic clock and the Glade version.
func (vm *VM) RenderTextPDF(input string) []byte {
	return RenderTextPDF(input, vm.fakeNow, producerString())
}

func (vm *VM) renderStaticBlobPDF(input string) []byte {
	version := vm.currentMethod.APIVersion
	savedTest := vm.testContext != nil && !vm.testContext.Draining && vm.currentMethod.ClassName != "" &&
		(apexversion.Range{Since: 50, Until: 69}).Allows(version)
	anonymous := vm.testContext == nil && vm.currentClass == "" && vm.currentMethod.ClassName == "" &&
		(version == "62.0" || version == "67.0")
	if vm.currentTrigger || vm.currentAsyncKind != "" || (!savedTest && !anonymous) {
		return vm.RenderTextPDF(input)
	}
	if savedTest {
		// Captured saved renders carry two fresh trailer identifiers.
		var id [2][16]byte
		rand.Read(id[0][:])
		rand.Read(id[1][:])
		if !pdfSavedLayoutCaptured(input) {
			return renderTextPDF(input, vm.fakeNow, producerString(), id, false)
		}
		return renderTextPDF(input, vm.fakeNow, "iText 2.0.8 (by lowagie.com)", id, true)
	}

	// Anonymous executions replay their document sequence from the same input.
	id := sha256.Sum256([]byte(input))
	if vm.blobPDFSequence != 0 {
		var identity [sha256.Size + 8]byte
		copy(identity[:sha256.Size], id[:])
		byteorder.BigEndian.PutUint64(identity[sha256.Size:], vm.blobPDFSequence)
		id = sha256.Sum256(identity[:])
	}
	vm.blobPDFSequence++
	return renderTextPDF(input, vm.fakeNow, producerString(), pdfRepeatedID(id), false)
}

var pdfCSSRule = regexp.MustCompile(`(?s)([^{}]+)\{([^{}]*)\}`)

func pdfProperties(style string) map[string]string {
	properties := map[string]string{}
	for _, declaration := range strings.Split(strings.ToLower(style), ";") {
		key, value, ok := strings.Cut(declaration, ":")
		if ok {
			properties[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return properties
}

type pdfTextLine struct {
	text     string
	baseline float64
}

type pdfTextLayout struct {
	savedBlob       bool
	top             int
	paragraphMargin bool
	width, height   float64
	pages           [][]pdfTextLine
	line            strings.Builder
}

func (p *pdfTextLayout) flush() {
	// WinAnsi byte pairs can resemble UTF-8 whitespace; only ASCII spaces split words.
	words := strings.FieldsFunc(p.line.String(), func(r rune) bool { return r == ' ' })
	p.line.Reset()
	var line strings.Builder
	var wrapped []string
	var width float64
	for _, word := range words {
		wordWidth := 0.0
		exceedsWidth := float64(line.Len()+1+len(word))*5.4 > p.width-84
		if p.savedBlob {
			wordWidth = pdfTextWidth(word)
			exceedsWidth = width+3+wordWidth > p.width-84
		}
		if line.Len() > 0 && exceedsWidth {
			wrapped = append(wrapped, line.String())
			line.Reset()
			width = 0
		}
		if line.Len() > 0 {
			line.WriteByte(' ')
			width += 3
		}
		line.WriteString(word)
		width += wordWidth
	}
	if line.Len() > 0 {
		wrapped = append(wrapped, line.String())
	}
	if p.savedBlob {
		p.addParagraph(wrapped)
		return
	}
	for _, text := range wrapped {
		p.addLine(text)
	}
}

func (p *pdfTextLayout) addLine(line string) {
	last := len(p.pages) - 1
	if len(p.pages[last]) >= int((p.height-52.76-36.04)/13.8) {
		p.pages = append(p.pages, nil)
		last++
	}
	p.pages[last] = append(p.pages[last], pdfTextLine{text: line, baseline: p.height - 52.76 - float64(len(p.pages[last]))*13.8})
}

func pdfLayout(input string, savedBlob bool) pdfTextLayout {
	p := pdfTextLayout{width: 612, height: 792, pages: [][]pdfTextLine{nil}, savedBlob: savedBlob, top: 160}
	root, _ := nethtml.Parse(strings.NewReader(input))
	if root == nil {
		return p
	}
	breaks := map[string]bool{}
	var styles func(*nethtml.Node)
	styles = func(n *nethtml.Node) {
		if n.Type == nethtml.ElementNode && n.Data == "style" {
			var css strings.Builder
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == nethtml.TextNode {
					css.WriteString(c.Data)
				}
			}
			for _, rule := range pdfCSSRule.FindAllStringSubmatch(css.String(), -1) {
				props := pdfProperties(rule[2])
				if strings.EqualFold(strings.TrimSpace(rule[1]), "@page") {
					size := strings.Fields(props["size"])
					if strings.Contains(props["size"], "a4") {
						p.width, p.height = 595.28, 841.88
					}
					for _, value := range size {
						if value == "landscape" && p.width < p.height {
							p.width, p.height = p.height, p.width
						}
					}
				}
				if props["page-break-before"] == "always" {
					for _, selector := range strings.Split(rule[1], ",") {
						breaks[strings.TrimSpace(selector)] = true
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			styles(c)
		}
	}
	styles(root)
	var walk func(*nethtml.Node)
	walk = func(n *nethtml.Node) {
		block, forced := false, false
		if n.Type == nethtml.ElementNode {
			switch n.Data {
			case "head", "style", "script", "input", "textarea":
				return
			}
			switch n.Data {
			case "p", "div", "br", "h1", "h2", "h3", "h4", "h5", "h6", "li", "tr", "table", "ul", "ol", "blockquote", "pre", "hr", "section", "article", "header", "footer":
				block = true
			}
			forced = breaks[n.Data]
			for _, attr := range n.Attr {
				switch attr.Key {
				case "style":
					props := pdfProperties(attr.Val)
					if props["display"] == "none" {
						return
					}
					forced = forced || props["page-break-before"] == "always"
				case "id":
					forced = forced || breaks["#"+attr.Val]
				case "class":
					for _, class := range strings.Fields(attr.Val) {
						if strings.EqualFold(class, "actionStatusStart") {
							return
						}
						forced = forced || breaks["."+class] || breaks[n.Data+"."+class]
					}
				}
			}
			if block || forced {
				p.flush()
			}
			if n.Data == "p" {
				p.paragraphMargin = true
			}
			if forced && len(p.pages[len(p.pages)-1]) > 0 {
				p.nextPage()
			}
		}
		option := n.Type == nethtml.ElementNode && n.Data == "option"
		if option {
			p.line.WriteByte(' ')
		}
		if n.Type == nethtml.TextNode {
			for _, r := range n.Data {
				if r == '\n' || r == '\r' || r == '\t' || r == '\u00a0' {
					p.line.WriteByte(' ')
					continue
				}
				if encoded, ok := charmap.Windows1252.EncodeRune(r); ok && encoded >= 32 && encoded != 127 {
					p.line.WriteByte(encoded)
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
		if option {
			p.line.WriteByte(' ')
		}
		if block {
			p.flush()
			if n.Data == "p" {
				p.paragraphMargin = true
			}
		}
	}
	walk(root)
	p.flush()
	return p
}

func pdfLiteral(text string) string {
	return strings.NewReplacer("\\", "\\\\", "(", "\\(", ")", "\\)", "\r", "\\r", "\n", "\\n").Replace(text)
}

func renderTextPDF(input string, now time.Time, producer string, id [2][16]byte, savedBlob bool) []byte {
	layout := pdfLayout(input, savedBlob)
	type object struct {
		num  int
		body []byte
	}
	var objects []object
	hasText := false
	for _, lines := range layout.pages {
		hasText = hasText || len(lines) > 0
	}
	pageRefs, pageTree, next := pdfPageReferences(len(layout.pages), hasText, savedBlob)
	for i, lines := range layout.pages {
		ref := pageRefs[i]
		var content bytes.Buffer
		fmt.Fprintf(&content, "q\nBT\n0 %g Td\nET\nQ\nq\n0.0375 w\n2 J\n0 j\n10 M\n[]0 d\n36 %g m\n%g %g l\n%g 36.04 l\n36 36.04 l\n", layout.height, layout.height-36, layout.width-36, layout.height-36, layout.width-36)
		if savedBlob {
			fmt.Fprintf(&content, "36 %g l\n", layout.height-36)
		}
		content.WriteString("h\nW\nn\n")
		if len(lines) > 0 {
			content.WriteString("0 0 0 rg\n")
			for j, line := range lines {
				if savedBlob || j == 0 {
					content.WriteString("BT\n/F1 12 Tf\n")
				}
				if savedBlob {
					fmt.Fprintf(&content, "1 0 0 1 42 %s Tm\n", pdfPoint(line.baseline))
				} else {
					fmt.Fprintf(&content, "1 0 0 1 42 %.2f Tm\n", line.baseline)
				}
				fmt.Fprintf(&content, "(%s)Tj\n", pdfLiteral(line.text))
				if savedBlob || j == len(lines)-1 {
					content.WriteString("ET\n")
				}
			}
		}
		content.WriteString("Q\nq\nQ\n")
		compressed := pdfDeflate(content.Bytes(), savedBlob)
		header := fmt.Sprintf("<</Filter/FlateDecode/Length %d>>stream\n", len(compressed))
		if savedBlob {
			header = " " + header
		}
		body := append([]byte(header), compressed...)
		body = append(body, []byte("\nendstream")...)
		objects = append(objects, object{ref.content, body})
		resources := "<</ProcSet [/PDF /Text /ImageB /ImageC /ImageI]"
		if len(lines) > 0 {
			resources += "/Font<</F1 2 0 R>>"
		}
		resources += ">>"
		objects = append(objects, object{ref.page, []byte(fmt.Sprintf("<</Contents %d 0 R/Type/Page/Resources%s/Parent %d 0 R/MediaBox[0 0 %g %g]>>", ref.content, resources, ref.parent, layout.width, layout.height))})
	}
	if hasText {
		objects = append(objects, object{2, []byte("<</Subtype/Type1/Type/Font/BaseFont/Times-Roman/Encoding/WinAnsiEncoding>>")})
	}
	for _, node := range pageTree {
		objects = append(objects, object{node.number, node.dictionary()})
	}
	catalog, info := next, next+1
	objects = append(objects, object{catalog, []byte(fmt.Sprintf("<</Type/Catalog/Pages %d 0 R>>", pageTree[len(pageTree)-1].number))})
	date := now.UTC().Format("20060102150405") + "Z"
	objects = append(objects, object{info, []byte(fmt.Sprintf("<</ModDate(D:%s)/CreationDate(D:%s)/Producer(%s)>>", date, date, pdfLiteral(producer)))})
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	offsets := make([]int, info+1)
	objectSpace := " "
	if savedBlob {
		objectSpace = ""
	}
	for _, o := range objects {
		offsets[o.num] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj%s%s\nendobj\n", o.num, objectSpace, o.body)
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, off := range offsets[1:] {
		fmt.Fprintf(&out, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&out, "trailer\n<</Info %d 0 R/ID [<%x><%x>]/Root %d 0 R/Size %d>>\nstartxref\n%d\n%%%%EOF\n", info, id[0][:], id[1][:], catalog, len(offsets), xref)
	return out.Bytes()
}

// The captured PDF uses the zlib encoder. Other Deflate implementations
// decode to the same page commands but can yield different Blob sizes.
func pdfDeflate(content []byte, savedBlob bool) []byte {
	if savedBlob {
		tls := libc.NewTLS()
		defer tls.Close()
		inputSize := libz.TuLong(len(content))
		size := libz.XcompressBound(tls, inputSize)
		output := make([]byte, size)
		// The translated zlib API stores pointers as uintptr during the call.
		var pinned runtime.Pinner
		pinned.Pin(&size)
		pinned.Pin(unsafe.SliceData(content))
		pinned.Pin(unsafe.SliceData(output))
		defer pinned.Unpin()
		status := libz.Xcompress(tls, uintptr(unsafe.Pointer(unsafe.SliceData(output))),
			uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(unsafe.SliceData(content))), inputSize)
		if status == 0 {
			return output[:size]
		}
	}
	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	_, _ = writer.Write(content)
	_ = writer.Close()
	return compressed.Bytes()
}
