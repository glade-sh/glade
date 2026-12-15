package vm

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	byteorder "encoding/binary"
	"fmt"
	"iter"
	"maps"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/glade-sh/glade/internal/apexversion"

	libz "github.com/pgaskin/go-libz"
	nethtml "golang.org/x/net/html"
	"golang.org/x/text/encoding/charmap"
)

// PDFVersion is set by the executable to its release version.
var PDFVersion = "0.0.0-dev"

func producerString() string { return "glade " + PDFVersion }

// RenderTextPDF renders a deterministic text-only PDF. CSS support is limited
// to page size, page breaks and built-in font families.
func RenderTextPDF(input string, now time.Time, producer string) []byte {
	layout := pdfLayout(input, pdfLayoutOptions{})
	return layout.render(input, now, producer, pdfRepeatedID(sha256.Sum256([]byte(input))))
}

// RenderTextPDF uses the machine's deterministic clock and the Glade version.
func (vm *VM) RenderTextPDF(input string) []byte {
	return RenderTextPDF(input, vm.fakeNow, producerString())
}

// RenderVisualforcePDF renders the HTML returned by a Visualforce page.
func (vm *VM) RenderVisualforcePDF(input, pageAPI string) []byte {
	// The linked invoice captures separate option draws at these page source versions.
	layout := pdfLayout(input, pdfLayoutOptions{paragraphLayout: true, separateOptions: pageAPI == "62.0" || pageAPI == "67.0"})
	return layout.render(input, vm.fakeNow, nativeBlobPDFProducer, pdfRepeatedID(sha256.Sum256([]byte(input))))
}

const (
	nativeBlobPDFProducer = "iText 2.0.8 (by lowagie.com)"
	pdfInvalidPageSize    = "Page style attributes result in invalid (negative) page size."
)

func (vm *VM) renderStaticBlobPDF(input string) ([]byte, error) {
	version := vm.currentMethod.APIVersion
	capturedAPI := (apexversion.Range{Since: 50, Until: 69}).Allows(version)
	synchronous := !vm.currentTrigger && vm.currentAsyncKind == "" && (vm.testContext == nil || !vm.testContext.Draining)
	savedTest := vm.testContext != nil && vm.currentMethod.ClassName != ""
	savedHelper := vm.currentMethod.ClassName != "" && !vm.currentMethod.anonymousLocal
	anonymous := synchronous && vm.anonymousEntry && vm.triggerDepth == 0
	versionedDirect := anonymous && version != "" && vm.currentClass == "" && vm.currentMethod.ClassName == ""
	toolingDirect := versionedDirect && capturedAPI && vm.toolingExecuteAnonymous
	// The saved-helper matrix captures the rich layout at APIs 50–67.
	helperLayout := anonymous && savedHelper && (apexversion.Range{Since: 50, Until: 68}).Allows(version)
	saved := capturedAPI && synchronous && savedTest
	savedTooling := saved && vm.Org != nil && vm.Org.TestToolingAPIVersion() != ""
	// The rich saved documents were rendered from static Apex methods.
	savedLayout := saved && (vm.currentMethod.IsStatic || savedTooling || pdfSavedLayoutCaptured(input))
	// Direct image, clipping, word and table controls were captured at these versions.
	directLayout := versionedDirect && (version == "50.0" || version == "62.0" || version == "67.0" || version == "68.0")
	nativeLayout := savedLayout || helperLayout || directLayout
	layout := pdfLayout(input, pdfLayoutOptions{
		paragraphLayout:   nativeLayout,
		nativeBlobLayout:  nativeLayout,
		rejectInvalidPage: savedLayout || directLayout || toolingDirect,
	})
	if layout.invalidPage {
		return nil, NewUncatchablePlatformFault(pdfInvalidPageSize)
	}
	// Tooling captures record a separate byte layout and two fresh IDs.
	if savedTooling {
		return renderTextPDF(input, vm.fakeNow, nativeBlobPDFProducer, true, &vm.blobPDF), nil
	}
	if toolingDirect {
		return renderTextPDF(input, vm.fakeNow, nativeBlobPDFProducer, true, nil), nil
	}
	// The rich size captures came through a helper called by the named test.
	modifiers := vm.currentMethod.Modifiers
	directTest := saved && (methodHasModifier(modifiers, "isTest") || methodHasModifier(modifiers, "testmethod"))
	forceSavedWriter := savedLayout && (!directTest || pdfSavedLayoutCaptured(input))
	layout.useStyledWriter = forceSavedWriter || helperLayout || layout.useStyledWriter && (!versionedDirect || directLayout)
	producer := producerString()
	if nativeLayout && layout.useStyledWriter || versionedDirect && version == "68.0" {
		producer = nativeBlobPDFProducer
	}
	if savedLayout || helperLayout {
		layout.orderTimesFonts = !savedTest || version != "52.0"
		if savedTest && version == "63.0" {
			layout.firstTimesFont = pdfBold
		}
	}
	if saved {
		var ids [sha256.Size]byte
		rand.Read(ids[:])
		return layout.render(input, vm.fakeNow, producer, ids), nil
	}
	digest := sha256.Sum256([]byte(input))
	if capturedAPI && synchronous {
		if vm.blobPDFSequence != 0 {
			var identity [sha256.Size + 8]byte
			copy(identity[:], digest[:])
			byteorder.BigEndian.PutUint64(identity[sha256.Size:], vm.blobPDFSequence)
			digest = sha256.Sum256(identity[:])
		}
		vm.blobPDFSequence++
	}
	return layout.render(input, vm.fakeNow, producer, pdfRepeatedID(digest)), nil
}

func pdfRepeatedID(digest [sha256.Size]byte) [sha256.Size]byte {
	copy(digest[16:], digest[:16])
	return digest
}

// The saved plain-text capture also permits an unattributed script and ignores its text.
func pdfSavedLayoutCaptured(input string) bool {
	root, err := nethtml.Parse(strings.NewReader(input))
	if err != nil || root == nil {
		return false
	}
	for node := range root.Descendants() {
		switch node.Type {
		case nethtml.TextNode:
			if node.Parent.Data == "script" {
				continue
			}
			if strings.IndexFunc(node.Data, func(c rune) bool {
				return (c < ' ' || c > '~') && c != '\t' && c != '\n' && c != '\r'
			}) >= 0 {
				return false
			}
		case nethtml.ElementNode:
			if len(node.Attr) != 0 {
				return false
			}
			switch node.Data {
			case "html", "head", "body", "p", "script":
			default:
				return false
			}
		default:
			return false
		}
	}
	return true
}

var pdfCSSRule = regexp.MustCompile(`(?s)([^{}]+)\{([^{}]*)\}`)

func pdfDeclarations(style string) iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for declaration := range strings.SplitSeq(strings.ToLower(style), ";") {
			key, value, ok := strings.Cut(declaration, ":")
			if ok && !yield(strings.TrimSpace(key), strings.TrimSpace(value)) {
				return
			}
		}
	}
}

func pdfProperties(style string) map[string]string {
	return maps.Collect(pdfDeclarations(style))
}

type pdfFont uint8

const (
	pdfTimes     pdfFont = 0
	pdfBold      pdfFont = 1
	pdfHelvetica pdfFont = 2
	pdfUnicode   pdfFont = 4
)

var pdfFontNames = [...]string{"Times-Roman", "Times-Bold", "Helvetica", "Helvetica-Bold", "GladePDFUnicode"}

func (p *pdfTextLayout) selectFont(font pdfFont, families string, inline bool) pdfFont {
	for _, family := range strings.Split(families, ",") {
		switch strings.Trim(strings.TrimSpace(family), "'\"") {
		case "arial unicode ms":
			if p.nativeBlobLayout {
				return pdfUnicode
			}
		case "helvetica":
			p.useStyledWriter = true
			// Blob captures and linked inline styles select Helvetica from a fallback list.
			requiresFallback := p.nativeBlobLayout || (inline && p.paragraphLayout)
			if !requiresFallback || strings.Contains(families, ",") {
				return font&pdfBold | pdfHelvetica
			}
		case "times", "times-roman", "times new roman", "serif":
			return font & pdfBold
		}
	}
	return font & pdfBold
}

type pdfColor uint32

func (color pdfColor) withCSS(value string) pdfColor {
	if !strings.HasPrefix(value, "#") {
		return color
	}
	hex := value[1:]
	if len(hex) == 3 {
		hex = strings.Repeat(hex[:1], 2) + strings.Repeat(hex[1:2], 2) + strings.Repeat(hex[2:], 2)
	}
	rgb, err := strconv.ParseUint(hex, 16, 24)
	if len(hex) != 6 || err != nil {
		return color
	}
	return pdfColor(rgb)
}

func (color pdfColor) writeFill(content *bytes.Buffer) {
	channel := func(value pdfColor) string { return pdfCoord(float32(value&255) / 255) }
	fmt.Fprintf(content, "%s %s %s rg\n", channel(color>>16), channel(color>>8), channel(color))
}

type pdfGlyph struct {
	char rune
	pdfTextFace
}

type pdfLine []pdfGlyph

func (line pdfLine) ascent() int {
	// Measured on single-face, 12-point lines in the saved Apex controls.
	for _, glyph := range line {
		if glyph.font != pdfHelvetica {
			return 287
		}
	}
	return 298
}

// Layout coordinates use twentieths of a CSS pixel. The PDF content stream
// converts them to points, reversing the top-down Y axis.
const (
	pdfDotPoints     = 0.0375
	pdfDefaultMargin = 960
)

type pdfPageBox struct {
	width, height int
	margin        int
}

func pdfPoints(dots int) float32 {
	return float32(dots) * pdfDotPoints
}

func pdfCoord(points float32) string {
	scale := 100.0
	if math.Abs(float64(points)) < 1 {
		scale = 100000
	}
	return strconv.FormatFloat(math.Round(float64(points)*scale)/scale, 'f', -1, 64)
}

func (b pdfPageBox) y(offset int) string {
	pageHeight := float32(float64(b.height) * pdfDotPoints)
	// Round the offset before subtraction so fused multiply-subtract
	// does not change the native clip coordinates.
	return pdfCoord(pageHeight - float32(pdfPoints(offset)))
}

// Text is positioned through the page transform before rounding its final
// coordinate to PDF precision.
func (b pdfPageBox) textY(offset int) string {
	const dotsPerPoint float32 = 1 / pdfDotPoints
	y := float64(b.height)*pdfDotPoints - float64(offset)/float64(dotsPerPoint)
	return pdfCoord(float32(y))
}

func pdfMarginDots(value string) (int, bool) {
	if value == "0" {
		return 0, true
	}
	scale := 1.0 / pdfDotPoints
	switch {
	case strings.HasSuffix(value, "pt"):
		value = strings.TrimSuffix(value, "pt")
	case strings.HasSuffix(value, "px"):
		value = strings.TrimSuffix(value, "px")
		scale = 20
	default:
		return 0, false
	}
	length, err := strconv.ParseFloat(value, 64)
	if err != nil || !(length >= 0 && length*scale <= math.MaxInt32) {
		return 0, false
	}
	return int(math.Round(length * scale)), true
}

type pdfPageLine struct {
	pdfLine
	top     int // dots below the top page margin
	left    int // extra inset from body left
	borders []pdfTableBorder
}

// Keep formerly visible text inside the clip when local font selection or
// heading sizing makes a single line wider than its base 12-point Times draw.
func (p *pdfTextLayout) horizontalTextScale(line pdfPageLine) float32 {
	if p.nativeBlobLayout {
		return 1
	}
	room := (p.width - 2*p.margin - p.bodyInset - line.left) * 375 / 10
	width := line.width()
	// A narrower CSS content box deliberately clips full-size linked headings.
	// Fit only text that would also overrun the original page's right edge.
	originalRoom := (p.width - 2*pdfDefaultMargin - pdfBodyInset) * 375 / 10
	if width <= max(room, originalRoom) || room <= 0 {
		return 1
	}
	baseWidth := 0
	for _, glyph := range line.pdfLine {
		if glyph.char >= 32 && glyph.char <= 255 {
			baseWidth += int(pdfWinAnsiWidths[pdfTimes][glyph.char-32]) * pdfBodyFontSize
		}
	}
	if baseWidth > min(room, originalRoom) {
		return 1
	}
	return float32(math.Floor(float64(room)*100000/float64(width)) / 100000)
}

// Distances in layout dots for a 12-point Times line and its paragraph box.
const pdfBodyFontSize = 12

type pdfLayoutOptions struct {
	separateOptions   bool
	paragraphLayout   bool
	nativeBlobLayout  bool
	rejectInvalidPage bool
}

type pdfTextLayout struct {
	pdfPageBox
	pages            [][]pdfPageLine
	line             pdfLine
	paragraphLayout  bool
	nativeBlobLayout bool
	hasLocalImage    bool
	platformImage    *pdfImage
	useStyledWriter  bool
	orderTimesFonts  bool
	firstTimesFont   pdfFont
	invalidPage      bool
	nextTop          int
	blockGap         int
	paragraphInset   int
	bodyInset        int
}

func (p *pdfTextLayout) linkedVisualforce() bool {
	return p.paragraphLayout && !p.nativeBlobLayout
}

// A stylesheet or image boundary allows wrapping without painting a space.
const pdfSoftBreak rune = -1

func (p *pdfTextLayout) flush() {
	// WinAnsi byte pairs can resemble UTF-8 whitespace; only explicit separators split words.
	var lines []pdfLine
	var line pdfLine
	var space pdfGlyph
	lineWidth := 0
	available := (p.width - 2*(p.margin+p.paragraphInset+p.bodyInset)) * 375 / 10
	if available <= 0 && p.paragraphInset > 0 {
		// A paragraph with no content width paints no glyphs.
		p.useStyledWriter = true
		p.line = p.line[:0]
		return
	}
	for i := 0; i < len(p.line); {
		if p.line[i].char == '\n' {
			lines = append(lines, line)
			line = nil
			lineWidth = 0
			i++
			continue
		}
		if p.line[i].char == ' ' {
			space = p.line[i]
			i++
			continue
		}
		if p.line[i].char == pdfSoftBreak {
			i++
			continue
		}
		start := i
		for i < len(p.line) && p.line[i].char != ' ' && p.line[i].char != '\n' && p.line[i].char != pdfSoftBreak {
			i++
		}
		word := p.line[start:i]
		wordWidth := word.width()
		if len(line) > 0 {
			spaceWidth := space.width()
			if lineWidth+spaceWidth+wordWidth > available {
				lines = append(lines, line)
				line = nil
				lineWidth = 0
			} else if space.char == ' ' {
				line = append(line, space)
				lineWidth += spaceWidth
			}
		}
		line = append(line, word...)
		lineWidth += wordWidth
		space = pdfGlyph{}
	}
	if len(line) > 0 {
		lines = append(lines, line)
	}
	p.line = p.line[:0]
	if len(lines) == 0 {
		return
	}
	if p.paragraphLayout {
		p.placeBlock(lines)
		return
	}
	for _, line := range lines {
		p.addLine(line)
	}
}

func (p *pdfTextLayout) addLine(line pdfLine) {
	last := len(p.pages) - 1
	if len(p.pages[last]) >= max(1, int((float64(pdfPoints(p.height-2*p.margin))-16.8)/13.8)) {
		p.pages = append(p.pages, nil)
		last++
	}
	p.pages[last] = append(p.pages[last], pdfPageLine{pdfLine: line, top: pdfBodyInset + len(p.pages[last])*368})
}

// An unrecognized document element starts at the page margin. Recognized
// HTML fragments and leading text use the default body margin. Stray opening
// brackets immediately before a start tag do not form a leading text node.
func pdfDocumentRoot(input string) (string, int) {
	trimmed := strings.TrimLeft(input, " \t\r\n\f")
	angles := len(trimmed) - len(strings.TrimLeft(trimmed, "<"))
	if angles == 0 {
		return input, pdfBodyInset
	}
	candidate := trimmed[angles-1:]
	tokenizer := nethtml.NewTokenizer(strings.NewReader(candidate))
	switch tokenizer.Next() {
	case nethtml.StartTagToken, nethtml.SelfClosingTagToken:
		if tokenizer.Token().DataAtom == 0 {
			return candidate, 0
		}
		return candidate, pdfBodyInset
	}
	return input, pdfBodyInset
}

func pdfLayout(input string, options pdfLayoutOptions) pdfTextLayout {
	paragraphLayout := options.paragraphLayout
	bodyInset := pdfBodyInset
	if paragraphLayout {
		input, bodyInset = pdfDocumentRoot(input)
	}
	p := pdfTextLayout{pdfPageBox: pdfPageBox{width: 16320, height: 21120, margin: pdfDefaultMargin}, pages: [][]pdfPageLine{nil}, paragraphLayout: paragraphLayout, nativeBlobLayout: options.nativeBlobLayout, bodyInset: bodyInset, nextTop: bodyInset}
	root, _ := nethtml.Parse(strings.NewReader(input))
	if root == nil {
		return p
	}
	breaks := map[string]bool{}
	var pageMargins []int
	elementStyles := map[string]map[string]string{}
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
						p.width, p.height = 15874, 22450
					}
					for _, value := range size {
						if value == "landscape" && p.width < p.height {
							p.width, p.height = p.height, p.width
						}
					}
					// Keep margins in cascade order until the final page size is known.
					for key, value := range pdfDeclarations(rule[2]) {
						if key != "margin" {
							continue
						}
						if margin, ok := pdfMarginDots(value); ok {
							pageMargins = append(pageMargins, margin)
						}
					}
				}
				for _, selector := range strings.Split(rule[1], ",") {
					selector = strings.ToLower(strings.TrimSpace(selector))
					if elementStyles[selector] == nil {
						elementStyles[selector] = map[string]string{}
					}
					for key, value := range props {
						elementStyles[selector][key] = value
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
	if options.rejectInvalidPage && len(pageMargins) > 0 &&
		2*pageMargins[len(pageMargins)-1] >= min(p.width, p.height) {
		p.invalidPage = true
		return p
	}
	maxMargin := min(p.width-2*p.bodyInset, p.height-p.bodyInset-pdfLineHeight) / 2
	for i := len(pageMargins) - 1; i >= 0; i-- {
		margin := pageMargins[i]
		// Leave one em between the text origin and the right clip so a
		// single glyph in the default face can fit.
		visibleWidth := p.width - 2*margin - p.bodyInset
		if margin >= maxMargin || visibleWidth < pdfBodyFontSize/pdfDotPoints {
			continue
		}
		p.margin = margin
		p.useStyledWriter = margin > 0 && margin != pdfDefaultMargin
		break
	}
	p.layoutHTML(root, breaks, elementStyles, options.separateOptions)
	return p
}

func (p *pdfTextLayout) layoutHTML(root *nethtml.Node, breaks map[string]bool, elementStyles map[string]map[string]string, separateOptions bool) {
	p.pages = [][]pdfPageLine{nil}
	var nextInline int32
	var walk func(*nethtml.Node, pdfTextFace)
	walk = func(n *nethtml.Node, face pdfTextFace) {
		block, forced := false, false
		option := n.Type == nethtml.ElementNode && n.Data == "option"
		if n.Type == nethtml.ElementNode {
			parentFont := face.font
			switch n.Data {
			case "head", "script", "input", "textarea":
				return
			case "style":
				// Linked pages paint untyped style text in the body.
				if !p.linkedVisualforce() {
					return
				}
				for _, attr := range n.Attr {
					if attr.Key == "type" {
						return
					}
				}
			case "title":
				// Visualforce can wrap page metadata in a generated body.
				if p.linkedVisualforce() {
					return
				}
			}
			switch n.Data {
			case "p", "div", "br", "h1", "h2", "h3", "h4", "h5", "h6", "li", "tr", "table", "ul", "ol", "blockquote", "pre", "hr", "section", "article", "header", "footer":
				block = true
			}
			switch n.Data {
			case "b", "strong", "th", "h1", "h2", "h3", "h4", "h5", "h6":
				if face.font != pdfUnicode {
					face.font |= pdfBold
				}
			}
			sheet := elementStyles[n.Data]
			margin := sheet["margin"]
			if p.paragraphLayout {
				face.color = face.color.withCSS(sheet["color"])
			}
			if family := sheet["font-family"]; family != "" {
				face.font = p.selectFont(face.font, family, false)
			}
			forced = breaks[n.Data]
			for _, attr := range n.Attr {
				switch attr.Key {
				case "style":
					props := pdfProperties(attr.Val)
					if p.paragraphLayout {
						face.color = face.color.withCSS(props["color"])
						if value, ok := props["margin"]; ok {
							margin = value
						}
					}
					if family := props["font-family"]; family != "" {
						face.font = p.selectFont(face.font, family, true)
					}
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
			if p.paragraphLayout && n.Data == "h1" {
				face.size = 24
			}
			if !block && (parentFont != face.font || option && separateOptions || (p.paragraphLayout && (n.DataAtom == 0 || n.Data == "span"))) {
				nextInline++
				face.inline = nextInline
			}
			if p.paragraphLayout && n.Data == "br" && !forced {
				p.line = append(p.line, pdfGlyph{'\n', face})
				return
			}
			if block || forced {
				p.flush()
			}
			if p.paragraphLayout && n.Data == "table" && !forced && p.placeTable(n, face, elementStyles) {
				return
			}
			if p.paragraphLayout && n.Data == "p" {
				previousInset := p.paragraphInset
				if inset, ok := pdfMarginDots(margin); ok {
					p.paragraphInset += inset
				}
				defer func() { p.paragraphInset = previousInset }()
			}
			if n.Data == "p" && len(p.pages[len(p.pages)-1]) > 0 {
				p.blockGap = max(p.blockGap, pdfParagraphMargin)
			}
			if forced && len(p.pages[len(p.pages)-1]) > 0 {
				p.newPage()
				if len(p.pages) > pdfPageFanout {
					p.useStyledWriter = true
				}
			}
			if p.nativeBlobLayout && n.Data == "img" {
				if p.placeImage(n, nextInline+1) {
					nextInline++
				}
				return
			}
		}
		var boundary rune
		if n.Type == nethtml.ElementNode && n.Data == "style" {
			boundary = pdfSoftBreak
		} else if option {
			boundary = ' '
		}
		if boundary != 0 {
			p.line = append(p.line, pdfGlyph{boundary, face})
		}
		if n.Type == nethtml.TextNode {
			face.fragment = nextInline
			for _, r := range n.Data {
				if r == '\n' || r == '\r' || r == '\t' || r == '\u00a0' {
					p.line = append(p.line, pdfGlyph{' ', face})
					continue
				}
				if face.font == pdfUnicode {
					p.line = append(p.line, pdfUnicodeGlyph(r, face))
					continue
				}
				if encoded, ok := charmap.Windows1252.EncodeRune(r); ok && encoded >= 32 && encoded != 127 {
					p.line = append(p.line, pdfGlyph{rune(encoded), face})
				} else if !ok && p.paragraphLayout {
					// Keep the word through whitespace layout. Built-in
					// WinAnsi fonts omit the glyph when emitting text.
					p.line = append(p.line, pdfGlyph{0, face})
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, face)
		}
		if boundary != 0 {
			p.line = append(p.line, pdfGlyph{boundary, face})
		}
		if block {
			p.flush()
			if p.paragraphLayout && n.Data == "h1" {
				// The default h1 bottom margin is 0.67em, collapsed with
				// the following paragraph's top margin.
				p.blockGap = max(p.blockGap, int(math.Round(0.67*float64(face.size)/pdfDotPoints)))
			}
			if n.Data == "p" {
				p.blockGap = max(p.blockGap, pdfParagraphMargin)
			}
		}
	}
	walk(root, pdfTextFace{font: pdfTimes, size: pdfBodyFontSize})
	p.flush()
	if p.paragraphLayout && !p.nativeBlobLayout && p.nextTop+p.blockGap > p.height-2*p.margin {
		// A trailing block margin can extend onto the following sheet.
		p.newPage()
	}
}

func pdfLiteral(text string) string {
	return strings.NewReplacer("\\", "\\\\", "(", "\\(", ")", "\\)", "\r", "\\r", "\n", "\\n").Replace(text)
}

const pdfPageFanout = 10

// Blob.size() observes compression decisions as well as the page contents.
func compressPDFStream(content []byte) []byte {
	// libz allocates both input and output in a 32-bit address space.
	if len(content) <= math.MaxInt32/2 {
		if compressed, err := libz.Compress(nil, content, libz.Z_DEFAULT_COMPRESSION); err == nil {
			return compressed
		}
	}
	return pdfFlate(content, false)
}

func pdfFlateObject(number int, dictionary string, data []byte) pdfObject {
	compressed := compressPDFStream(data)
	body := fmt.Appendf(nil, " <<%s/Filter/FlateDecode/Length %d>>stream\n", dictionary, len(compressed))
	body = append(body, compressed...)
	body = append(body, "\nendstream"...)
	return pdfObject{number, body}
}

// The public text writer keeps its original bytes unless the caller needs a
// layout feature the text writer cannot draw.
func (layout pdfTextLayout) render(input string, now time.Time, producer string, id [sha256.Size]byte) []byte {
	if !layout.useStyledWriter && !layout.linkedVisualforce() {
		return renderTextPDFWithIDs(input, now, producer, false, nil, id)
	}
	paragraphLayout := layout.paragraphLayout
	var objects []pdfObject
	var used [len(pdfFontNames)]bool
	var fonts []pdfFont
	var hasImage, hasPlatformImage bool
	for _, lines := range layout.pages {
		for _, line := range lines {
			for _, glyph := range line.pdfLine {
				if glyph.image != nil {
					hasPlatformImage = hasPlatformImage || glyph.image.platform && glyph.image.width > 0
					hasImage = hasImage || !glyph.image.platform && glyph.image.width > 0
					continue
				}
				if paragraphLayout && !used[glyph.font] {
					fonts = append(fonts, glyph.font)
				}
				used[glyph.font] = true
			}
		}
	}
	// Image placeholders and the bundled Unicode face are Glade resources.
	if layout.hasLocalImage || used[pdfUnicode] {
		producer = producerString()
	}
	if !paragraphLayout {
		for i, found := range used {
			if found {
				fonts = append(fonts, pdfFont(i))
			}
		}
	}
	var fontNumber [len(pdfFontNames)]int
	for i, font := range fonts {
		fontNumber[font] = i + 1
	}
	var imageNumber int
	firstContent := 2 + len(fonts)
	var unicode pdfUnicodeSubset
	if used[pdfUnicode] {
		unicode = makePDFUnicodeSubset(layout.pages)
	}
	if hasImage {
		imageNumber = firstContent
		objects = append(objects, pdfMissingImageObject(imageNumber))
		firstContent++
	}
	if hasPlatformImage {
		resources := layout.platformImage.objects(firstContent, len(objects))
		for _, resource := range resources {
			resource.body = append([]byte{' '}, resource.body...)
			objects = append(objects, resource)
		}
		firstContent += len(resources)
	}
	pageRefs, pageTree, next := pdfPageReferences(len(layout.pages), firstContent, pdfPageFanout)
	for i, lines := range layout.pages {
		ref := pageRefs[i]
		var content bytes.Buffer
		left, right := pdfCoord(pdfPoints(layout.margin)), pdfCoord(pdfPoints(layout.width-layout.margin))
		top, bottom := layout.y(layout.margin), layout.y(layout.height-layout.margin-1)
		fmt.Fprintf(&content, "q\nBT\n0 %s Td\nET\nQ\nq\n0.0375 w\n2 J\n0 j\n10 M\n[]0 d\n%s %s m\n%s %s l\n%s %s l\n%s %s l\n", layout.y(0), left, top, right, top, right, bottom, left, bottom)
		fmt.Fprintf(&content, "%s %s l\n", left, top)
		content.WriteString("h\nW\nn\n")
		var pageFonts [len(pdfFontNames)]bool
		var pageImage, pagePlatformImage bool
		if paragraphLayout && len(lines) > 0 {
			var color pdfColor = 1 << 24 // no text fill has been set on this page
			// Block borders paint beneath the page's inline content.
			for _, placed := range lines {
				if len(placed.borders) > 0 {
					if color != 0 {
						color = 0
						color.writeFill(&content)
					}
					writePDFTableBorders(&content, layout.pdfPageBox, placed.borders)
				}
			}
			for _, placed := range lines {
				placed.writeNativeRuns(&content, &layout, layout.margin+layout.bodyInset+placed.left, fontNumber, &pageFonts, &color, unicode, &pageImage, &pagePlatformImage)
			}
		} else if len(lines) > 0 {
			content.WriteString("0 0 0 rg\nBT\n")
			active := 0
			for _, placed := range lines {
				line := placed.pdfLine
				for start := 0; start < len(line); {
					font := line[start].font
					pageFonts[font] = true
					if number := fontNumber[font]; number != active {
						fmt.Fprintf(&content, "/F%d 12 Tf\n", number)
						active = number
					}
					if start == 0 {
						baseline := layout.margin + placed.top + line.ascent()
						fmt.Fprintf(&content, "%s 0 0 1 %s %s Tm\n", pdfCoord(layout.horizontalTextScale(placed)), pdfCoord(pdfPoints(layout.margin+layout.bodyInset+placed.left)), layout.textY(baseline))
					}
					var text strings.Builder
					for start < len(line) && line[start].font == font {
						if char := line[start].char; char != 0 {
							text.WriteByte(byte(char))
						}
						start++
					}
					fmt.Fprintf(&content, "(%s)Tj\n", pdfLiteral(text.String()))
				}
			}
			content.WriteString("ET\n")
		}
		content.WriteString("Q\nq\nQ\n")
		objects = append(objects, pdfFlateObject(ref.content, "", content.Bytes()))
		resources := "<</ProcSet [/PDF /Text /ImageB /ImageC /ImageI]"
		if len(fonts) > 0 {
			resources += "/Font<<"
			for i, font := range fonts {
				if pageFonts[font] {
					resources += fmt.Sprintf("/F%d %d 0 R", i+1, i+2)
				}
			}
			resources += ">>"
		}
		if pageImage || pagePlatformImage {
			resources += "/XObject<<"
			if pageImage {
				resources += fmt.Sprintf("/img0 %d 0 R", imageNumber)
			}
			if pagePlatformImage {
				img := layout.platformImage
				resources += fmt.Sprintf("/img%d %d 0 R", img.index, img.number)
				if len(img.alpha) != 0 {
					resources += fmt.Sprintf("/img%d %d 0 R", img.index-1, img.number-1)
				}
			}
			resources += ">>"
		}
		resources += ">>"
		objects = append(objects, pdfObject{ref.page, []byte(fmt.Sprintf("<</Contents %d 0 R/Type/Page/Resources%s/Parent %d 0 R/MediaBox[0 0 %s %s]>>", ref.content, resources, ref.parent, pdfCoord(pdfPoints(layout.width)), layout.y(0)))})
	}
	if used[pdfUnicode] {
		fontObjects, err := unicode.objects(fontNumber[pdfUnicode]+1, next)
		if err != nil {
			panic("could not subset bundled PDF font: " + err.Error())
		}
		objects = append(objects, fontObjects...)
		next += len(fontObjects) - 1 // The Type 0 font is already numbered.
	}
	// Resource numbers follow painting order. The saved Apex captures with
	// the two Times faces serialize their dictionaries independently.
	if layout.orderTimesFonts && len(fonts) == 2 && used[pdfTimes] && used[pdfBold] {
		fonts[0], fonts[1] = layout.firstTimesFont, layout.firstTimesFont^pdfBold
	}
	for _, font := range fonts {
		if font == pdfUnicode {
			continue
		}
		objects = append(objects, pdfObject{fontNumber[font] + 1, []byte(fmt.Sprintf("<</Subtype/Type1/Type/Font/BaseFont/%s/Encoding/WinAnsiEncoding>>", pdfFontNames[font]))})
	}
	for _, node := range pageTree {
		objects = append(objects, pdfObject{node.number, node.dictionary()})
	}
	catalog, info := next, next+1
	objects = append(objects, pdfObject{catalog, []byte(fmt.Sprintf("<</Type/Catalog/Pages %d 0 R>>", pageTree[len(pageTree)-1].number))})
	date := now.UTC().Format("20060102150405") + "Z"
	objects = append(objects, pdfObject{info, []byte(fmt.Sprintf("<</ModDate(D:%s)/CreationDate(D:%s)/Producer(%s)>>", date, date, pdfLiteral(producer)))})
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	offsets := make([]int, info+1)
	for _, o := range objects {
		offsets[o.num] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj%s\nendobj\n", o.num, o.body)
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets))
	for _, off := range offsets[1:] {
		fmt.Fprintf(&out, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&out, "trailer\n<</Info %d 0 R/ID [<%x><%x>]/Root %d 0 R/Size %d>>\nstartxref\n%d\n%%%%EOF\n", info, id[:16], id[16:], catalog, len(offsets), xref)
	return out.Bytes()
}
