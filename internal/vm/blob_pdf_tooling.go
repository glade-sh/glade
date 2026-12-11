package vm

import (
	"bytes"
	"cmp"
	"compress/zlib"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"hash/maphash"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
	"unsafe"

	nethtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"golang.org/x/text/encoding/charmap"
	"modernc.org/libc"
	nativeZlib "modernc.org/z/lib"
)

type pdfStyledLayout struct {
	width, height     float64
	pages             [][]string
	line              strings.Builder
	margin, bodyInset float64
	images            []*pdfImage
	imagePaths        map[string]*pdfImage
	imageNodes        map[*nethtml.Node]*pdfPlacedImage
	table             *pdfTable
	tableRows         []*nethtml.Node
	tableCells        map[*nethtml.Node][]*nethtml.Node
	sheet             map[string]map[string]string
	nodes             []*nethtml.Node
	lineNodes         map[[2]int][]*nethtml.Node
}

func (p *pdfStyledLayout) flush() {
	page := len(p.pages) - 1
	if p.lineNodes != nil {
		p.flushStyledBlock(page)
		return
	}
	// WinAnsi byte pairs can resemble UTF-8 whitespace; only ASCII spaces split words.
	words := strings.FieldsFunc(p.line.String(), func(r rune) bool { return r == ' ' })
	p.line.Reset()
	var line strings.Builder
	for _, word := range words {
		if line.Len() > 0 && float64(line.Len()+1+len(word))*5.4 > p.width-84 {
			p.addLine(line.String())
			line.Reset()
		}
		if line.Len() > 0 {
			line.WriteByte(' ')
		}
		line.WriteString(word)
	}
	if line.Len() > 0 {
		p.addLine(line.String())
	}
}

func (p *pdfStyledLayout) flushStyledBlock(page int) {
	nodes := p.nodes
	p.nodes = nil
	text := strings.Trim(p.line.String(), " ")
	p.line.Reset()
	if text == "" && !slices.ContainsFunc(nodes, func(node *nethtml.Node) bool {
		return p.imageNodes[node] != nil
	}) {
		return
	}
	p.lineNodes[[2]int{page, len(p.pages[page])}] = nodes
	p.pages[page] = append(p.pages[page], text)
}

func (p *pdfStyledLayout) addLine(line string) {
	last := len(p.pages) - 1
	if len(p.pages[last]) >= int((p.height-52.76-36.04)/13.8) {
		p.pages = append(p.pages, nil)
		last++
	}
	p.pages[last] = append(p.pages[last], line)
}

func (p *pdfStyledLayout) layoutDOM(root *nethtml.Node, styled bool) {
	if styled {
		p.sheet = map[string]map[string]string{}
		p.lineNodes = map[[2]int][]*nethtml.Node{}
	}
	if root == nil {
		return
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
				if styled {
					for _, selector := range strings.Split(rule[1], ",") {
						selector = strings.TrimSpace(selector)
						if p.sheet[selector] == nil {
							p.sheet[selector] = make(map[string]string)
						}
						for name, value := range props {
							p.sheet[selector][name] = value
						}
					}
				}
				if strings.EqualFold(strings.TrimSpace(rule[1]), "@page") {
					if margin, ok := pdfCSSLength(props["margin"]); styled && ok && margin == 0 {
						p.margin = 0
					}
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
			if forced && len(p.pages[len(p.pages)-1]) > 0 {
				p.pages = append(p.pages, nil)
			}
		}
		if styled && n.Type == nethtml.ElementNode {
			switch n.Data {
			case "img":
				p.loadImage(n)
			case "tr":
				p.tableRows = append(p.tableRows, n)
			case "td", "th":
				if p.tableCells == nil {
					p.tableCells = make(map[*nethtml.Node][]*nethtml.Node)
				}
				p.tableCells[n.Parent] = append(p.tableCells[n.Parent], n)
			}
		}
		option := n.Type == nethtml.ElementNode && n.Data == "option"
		var optionSpace *nethtml.Node
		if option {
			p.line.WriteByte(' ')
			if styled {
				optionSpace = &nethtml.Node{Type: nethtml.TextNode, Data: " ", Parent: n.Parent}
				p.nodes = append(p.nodes, optionSpace)
			}
		}
		if n.Type == nethtml.TextNode {
			if styled {
				p.nodes = append(p.nodes, n)
			}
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
			if optionSpace != nil {
				p.nodes = append(p.nodes, optionSpace)
			}
		}
		if block {
			p.flush()
		}
	}
	walk(root)
	p.flush()
}

// pdfFlate uses the zlib compressor used by the native PDF writer. The exact
// DEFLATE representation affects Blob.size() and the page object's xref offset.
func pdfFlate(data []byte, native bool) []byte {
	if native {
		if compressed := nativePDFFlate(data); compressed != nil {
			return compressed
		}
	}
	var buffer bytes.Buffer
	writer := zlib.NewWriter(&buffer)
	_, _ = writer.Write(data)
	_ = writer.Close()
	return buffer.Bytes()
}

func nativePDFFlate(data []byte) []byte {
	tls := libc.NewTLS()
	defer tls.Close()
	size := nativeZlib.ULong(len(data))
	capacity := nativeZlib.XcompressBound(tls, size)
	out := make([]byte, capacity)
	// zlib holds the two buffers only for the duration of this synchronous call.
	// Pinning also keeps the in/out length address stable during stack growth.
	var pinned runtime.Pinner
	defer pinned.Unpin()
	pinned.Pin(&data[0])
	pinned.Pin(&out[0])
	pinned.Pin(&capacity)
	rc := nativeZlib.Xcompress2(tls, uintptr(unsafe.Pointer(&out[0])), uintptr(unsafe.Pointer(&capacity)),
		uintptr(unsafe.Pointer(&data[0])), size, nativeZlib.Z_DEFAULT_COMPRESSION)
	if rc != nativeZlib.Z_OK {
		return nil
	}
	return out[:capacity]
}

type pdfRenderState struct {
	fontOrder maphash.Seed
}

// Font objects in saved Apex PDFs have a consistent order across documents
// in one execution, even when the text encounters the fonts in reverse order.
// Native repeats observe both orders. Keep the first-use resource numbers
// used by page streams while independently ordering their definitions.
func (s *pdfRenderState) orderFontObjects(objects []pdfObject) {
	if len(objects) < 2 {
		return
	}
	if s.fontOrder == (maphash.Seed{}) {
		s.fontOrder = maphash.MakeSeed()
	}
	slices.SortFunc(objects, func(a, b pdfObject) int {
		return cmp.Or(cmp.Compare(maphash.Bytes(s.fontOrder, a.body), maphash.Bytes(s.fontOrder, b.body)), bytes.Compare(a.body, b.body))
	})
}

// The captured malformed phrase uses four opening and closing brackets.
var pdfBracketedPhrase = regexp.MustCompile(`^<<<<([[:alpha:]][[:alnum:]]*)(?:[[:space:]]+[[:alpha:]]+)+[[:space:]]+>>>>(?:[[:space:]]+[^<>]*)?$`)

func renderTextPDF(input string, now time.Time, producer string, native bool, state *pdfRenderState) []byte {
	ids := pdfRepeatedID(sha256.Sum256([]byte(input)))
	if native {
		rand.Read(ids[:])
	}
	return renderTextPDFWithIDs(input, now, producer, native, state, ids)
}

func renderTextPDFWithIDs(input string, now time.Time, producer string, native bool, state *pdfRenderState, ids [sha256.Size]byte) []byte {
	layout := pdfStyledLayout{width: 612, height: 792, margin: 36, bodyInset: 6, pages: [][]string{nil}}
	if candidate := strings.TrimLeft(input, " \t\r\n"); native && strings.HasPrefix(candidate, "<<<<") {
		phrase := pdfBracketedPhrase.FindStringSubmatch(candidate)
		if phrase != nil && atom.Lookup(bytes.ToLower([]byte(phrase[1]))) == 0 {
			input = strings.TrimPrefix(candidate, "<<<")
			layout.bodyInset = 0
		}
	}
	root, _ := nethtml.Parse(strings.NewReader(input))
	var objects []pdfObject
	var baselines [][]float64
	fonts := []string{}
	var styled map[[2]int][]pdfDrawRun
	if native && root != nil {
		if pages, y, ok := pdfParagraphPages(layout, root); ok {
			layout.pages, baselines = pages, y
		} else {
			layout.layoutDOM(root, true)
			styled, fonts = layout.styleText()
		}
	}
	if !native {
		layout.layoutDOM(root, false)
	}
	if len(fonts) == 0 && len(layout.images) == 0 {
		for _, lines := range layout.pages {
			if len(lines) > 0 {
				fonts = []string{"Times-Roman"}
				break
			}
		}
	}
	firstContent := len(fonts) + 2
	for _, img := range layout.images {
		resources := img.objects(firstContent, len(objects))
		objects = append(objects, resources...)
		firstContent += len(resources)
	}
	pageTree, next := firstContent+1, firstContent+2
	tree := newPDFPageTree(len(layout.pages), firstContent, pageTree, next, native)
	for i, lines := range layout.pages {
		page := tree.pages[i]
		contentNum, pageNum := page.stream, page.number
		var content bytes.Buffer
		if native {
			layout.writeClip(&content)
		} else {
			fmt.Fprintf(&content, "q\nBT\n0 %g Td\nET\nQ\nq\n0.0375 w\n2 J\n0 j\n10 M\n[]0 d\n36 %g m\n%g %g l\n%g 36.04 l\n36 36.04 l\nh\nW\nn\n", layout.height, layout.height-36, layout.width-36, layout.height-36, layout.width-36)
		}
		if len(lines) > 0 && baselines != nil {
			content.WriteString("0 0 0 rg\n")
			for j, line := range lines {
				fmt.Fprintf(&content, "BT\n/F1 12 Tf\n1 0 0 1 42 %g Tm\n(%s)Tj\nET\n", baselines[i][j], pdfLiteral(line))
			}
		} else if native && len(lines) > 0 {
			layout.writeStyledPage(&content, i, styled, fonts)
		} else if len(lines) > 0 {
			content.WriteString("0 0 0 rg\nBT\n/F1 12 Tf\n")
			for j, line := range lines {
				fmt.Fprintf(&content, "1 0 0 1 42 %.2f Tm\n(%s)Tj\n", layout.height-52.76-float64(float64(j)*13.8), pdfLiteral(line))
			}
			content.WriteString("ET\n")
		}
		content.WriteString("Q\nq\nQ\n")
		compressed := pdfFlate(content.Bytes(), native)
		body := []byte(fmt.Sprintf("<</Filter/FlateDecode/Length %d>>stream\n", len(compressed)))
		body = append(body, compressed...)
		body = append(body, []byte("\nendstream")...)
		objects = append(objects, pdfObject{contentNum, body})
		resources := "<</ProcSet [/PDF /Text /ImageB /ImageC /ImageI]"
		if len(lines) > 0 && len(fonts) > 0 {
			resources += "/Font<<"
			for k := range fonts {
				resources += fmt.Sprintf("/F%d %d 0 R", k+1, k+2)
			}
			resources += ">>"
		}
		resources += layout.imageResources(i, styled) + ">>"
		objects = append(objects, pdfObject{pageNum, []byte(fmt.Sprintf("<</Contents %d 0 R/Type/Page/Resources%s/Parent %d 0 R/MediaBox[0 0 %g %g]>>", contentNum, resources, page.parent, layout.width, layout.height))})
	}
	fontStart := len(objects)
	for k, font := range fonts {
		objects = append(objects, pdfObject{k + 2, []byte("<</Subtype/Type1/Type/Font/BaseFont/" + font + "/Encoding/WinAnsiEncoding>>")})
	}
	if native && state != nil {
		state.orderFontObjects(objects[fontStart:])
	} else if native && len(fonts) == 2 && fonts[0] == "Times-Bold" && fonts[1] == "Times-Roman" {
		// Direct Tooling captures at the ordered checkpoints write Roman first.
		objects[fontStart], objects[fontStart+1] = objects[fontStart+1], objects[fontStart]
	}
	for _, node := range tree.nodes {
		objects = append(objects, pdfObject{node.number, node.body()})
	}
	catalog, info := tree.next, tree.next+1
	objects = append(objects, pdfObject{catalog, []byte(fmt.Sprintf("<</Type/Catalog/Pages %d 0 R>>", tree.root))})
	date := now.UTC().Format("20060102150405") + "Z"
	objects = append(objects, pdfObject{info, []byte(fmt.Sprintf("<</ModDate(D:%s)/CreationDate(D:%s)/Producer(%s)>>", date, date, pdfLiteral(producer)))})
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	offsets := make([]int, info+1)
	for _, o := range objects {
		offsets[o.num] = out.Len()
		space := " "
		if native && !bytes.Contains(o.body, []byte(">>stream\n")) {
			space = ""
		}
		fmt.Fprintf(&out, "%d 0 obj%s%s\nendobj\n", o.num, space, o.body)
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, off := range offsets[1:] {
		fmt.Fprintf(&out, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&out, "trailer\n<</Info %d 0 R/ID [<%x><%x>]/Root %d 0 R/Size %d>>\nstartxref\n%d\n%%%%EOF\n", info, ids[:16], ids[16:], catalog, len(offsets), xref)
	return out.Bytes()
}
