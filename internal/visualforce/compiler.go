package visualforce

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

var selfClosingVFTagRE = regexp.MustCompile(`<([A-Za-z][A-Za-z0-9:.-]*)([^>]*)/>`)

// Check source tag balance before the HTML parser can repair mismatched markup.
// The tokenizer preserves script/style raw text and Visualforce expressions.
func validateSourceTagBalance(source string) error {
	masked, _ := maskMarkupProcessingInstructions(source, false)
	z := html.NewTokenizer(strings.NewReader(masked))
	// Native root_page_cdata/root_component_cdata accept CDATA markup as text.
	z.AllowCDATA(true)
	var stack []string
	for {
		switch z.Next() {
		case html.ErrorToken:
			if err := z.Err(); err != io.EOF {
				return err
			}
			if len(stack) != 0 {
				return fmt.Errorf("unclosed Visualforce markup tag <%s>", stack[len(stack)-1])
			}
			return nil
		case html.SelfClosingTagToken:
			// A self-closing Visualforce element has no raw text body, even
			// when the HTML tokenizer recognizes its name as a raw text element.
			z.NextIsNotRawText()
		case html.StartTagToken:
			name, _ := z.TagName()
			stack = append(stack, string(name))
		case html.EndTagToken:
			name, _ := z.TagName()
			if len(stack) == 0 {
				return fmt.Errorf("unmatched Visualforce markup end tag </%s>", name)
			}
			if stack[len(stack)-1] != string(name) {
				// Native root_{page,component}_{unclosed,mismatched}_html
				// identifies the open element, rather than the closing token.
				open := stack[len(stack)-1]
				return mismatchedEndTagError(fmt.Sprintf("The element type %q must be terminated by the matching end-tag %q.", open, "</"+open+">"))
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// The HTML fragment parser moves or drops table-structure elements that sit
// outside a table: <apex:repeat> inside <table>/<tr> is foster-parented out of
// its table and a <tr> inside <apex:repeat> is ignored, which put row variables
// out of scope. Visualforce markup is well-formed XML, so these elements are
// renamed to plain custom elements while parsing and restored afterwards.
var htmlTableTagRE = regexp.MustCompile(`(?i)<(/?)(table|thead|tbody|tfoot|tr|td|th|caption|colgroup|col)([\s>/])`)

const htmlTableTagPrefix = "vftable-"

func hideHTMLTableTags(source string) string {
	return htmlTableTagRE.ReplaceAllString(source, "<${1}"+htmlTableTagPrefix+"${2}${3}")
}

var htmlTableTagRestoreRE = regexp.MustCompile(`(?i)<(/?)` + htmlTableTagPrefix)

func restoreHTMLTableTags(value string) string {
	if !strings.Contains(value, htmlTableTagPrefix) {
		return value
	}
	return htmlTableTagRestoreRE.ReplaceAllString(value, "<$1")
}

func normalizeSelfClosingVFTags(source string) string {
	return selfClosingVFTagRE.ReplaceAllString(source, "<$1$2></$1>")
}

// Skip the portion of an XML processing instruction after the first '>',
// where the HTML tokenizer stops. The caller has already consumed a comment.
// Offsets advance monotonically, so cache a failed terminator search for
// the rest of this scan. Successful searches advance past the bytes scanned.
func skipMarkupProcessingInstruction(z **html.Tokenizer, source string, offset int, noTerminator *bool) int {
	if *noTerminator {
		return offset
	}
	raw := (*z).Raw()
	if !bytes.HasPrefix(raw, []byte("<?")) || bytes.HasSuffix(raw, []byte("?>")) {
		return offset
	}
	if end := strings.Index(source[offset:], "?>"); end >= 0 {
		offset += end + len("?>")
		*z = html.NewTokenizer(strings.NewReader(source[offset:]))
		(*z).AllowCDATA(true)
	} else {
		*noTerminator = true
	}
	return offset
}

// Keep complete XML instructions opaque to the HTML parser, which would
// otherwise end the comment at the first '>'. Restore them as text nodes
// after parsing so neither their payload nor its entities create HTML tokens.
func maskMarkupProcessingInstructions(source string, preserveOffsets bool) (string, map[string]*MarkupNode) {
	if !strings.Contains(source, "<?") {
		return source, nil
	}
	// Tokenize with expression quotes escaped so a '>' inside an attribute
	// cannot end its start tag. Copy the original spelling for the entity passes.
	var quoteOffsets []int
	markup := normalizeExpressionQuotesWithOffsets(source, &quoteOffsets)
	quoteGrowth := 0
	originalOffset := func(offset int) int {
		for len(quoteOffsets) > 0 && quoteOffsets[0] < offset {
			quoteGrowth += len(expressionQuoteEntity) - 1
			quoteOffsets = quoteOffsets[1:]
		}
		return offset - quoteGrowth
	}
	z := html.NewTokenizer(strings.NewReader(markup))
	z.AllowCDATA(true)
	var out strings.Builder
	var svgPath sourceSVGPath
	var instructions map[string]*MarkupNode
	var marker string
	positions := sourcePositionCursor{source: source, line: 1, column: 1}
	offset, copied := 0, 0
	var noTerminator bool
	for kind := z.Next(); kind != html.ErrorToken; kind = z.Next() {
		start := offset
		offset += len(z.Raw())
		switch kind {
		case html.SelfClosingTagToken:
			z.NextIsNotRawText()
		case html.StartTagToken:
			name, _ := z.TagName()
			if svgPath.open(string(name), false) {
				// The fragment parser keeps tokenizing markup in foreign content.
				z.NextIsNotRawText()
			}
		case html.EndTagToken:
			name, _ := z.TagName()
			svgPath.close(string(name))
		case html.CommentToken:
			if !strings.HasPrefix(markup[start:offset], "<?") {
				continue
			}
			offset = skipMarkupProcessingInstruction(&z, markup, offset, &noTerminator)
			sourceStart, sourceEnd := originalOffset(start), originalOffset(offset)
			out.WriteString(source[copied:sourceStart])
			raw := source[sourceStart:sourceEnd]
			if preserveOffsets {
				out.WriteString(hideOpaqueMarkup(raw))
			} else if !strings.HasSuffix(raw, "?>") {
				out.WriteString("<!-- -->")
			} else {
				if instructions == nil {
					instructions = make(map[string]*MarkupNode)
					marker = cdataTextMarker(source)
				}
				key := marker + strconv.Itoa(len(instructions))
				line, column := positions.at(sourceStart)
				// HTML scripts already reached the tokenizer as raw text.
				// A foreign script reaches this branch as ordinary tokens.
				foreignScript := len(svgPath) > 0 && svgPath[len(svgPath)-1].name == "script"
				instructions[key] = &MarkupNode{
					Type: MarkupNodeText, Text: raw, Line: line, Column: column,
					processingInstruction: !foreignScript,
				}
				out.WriteString("<!--" + key + "-->")
			}
			copied = sourceEnd
		}
	}
	if copied == 0 {
		return source, nil
	}
	out.WriteString(source[copied:])
	return out.String(), instructions
}

// Hide tag openers while preserving byte and rune offsets, newlines, and
// ampersands used by source validators when they report diagnostic locations.
func hideOpaqueMarkup(raw string) string {
	return strings.ReplaceAll(raw, "<", " ")
}

type processingInstructionError struct{ error }

func (e processingInstructionError) Unwrap() error { return e.error }

func isProcessingInstructionError(err error) bool {
	var instructionErr processingInstructionError
	return errors.As(err, &instructionErr)
}

// Native lowers an ordinary PI into relaxed text after checking component
// structure. Process it at that same stage so surrounding diagnostics win.
func prepareMarkupProcessingInstructions(node *MarkupNode, sourceName string) error {
	if node.processingInstruction {
		if len(node.Text) < len("<?")+len("?>") {
			return relaxedContentParsingError(sourceName, node.Line, "Malformed processing instruction.")
		}
		body := node.Text[len("<?") : len(node.Text)-len("?>")]
		target, payload := body, ""
		if i := strings.IndexAny(body, " \t\r\n"); i >= 0 {
			target, payload = body[:i], strings.TrimLeft(body[i:], " \t\r\n")
		}
		if strings.EqualFold(target, "xml") {
			return fmt.Errorf("The processing instruction target matching \"[xX][mM][lL]\" is not allowed.")
		}
		if strings.Contains(body, "<") {
			return relaxedContentParsingError(sourceName, node.Line, relaxedContentAngleError)
		}
		if err := textEntityError(payload); err != nil {
			return relaxedContentParsingError(sourceName, node.Line, err.Error())
		}
		if err := entityInExpressionError(payload); err != nil {
			return err
		}
		node.Text = "<?" + target + " " + html.UnescapeString(protectNativeEntities(payload)) + "?>"
	}
	for _, child := range node.Children {
		if err := prepareMarkupProcessingInstructions(child, sourceName); err != nil {
			return err
		}
	}
	return nil
}

// nextRawTextProcessingInstruction finds a complete instruction in a raw-text
// body. Comments and CDATA in the body keep their contents opaque.
func nextRawTextProcessingInstruction(raw string) (start, end int) {
	for offset := 0; offset < len(raw); {
		next := strings.IndexByte(raw[offset:], '<')
		if next < 0 {
			break
		}
		start = offset + next
		rest := raw[start:]
		switch {
		case strings.HasPrefix(rest, "<?"):
			if end := strings.Index(rest[2:], "?>"); end >= 0 {
				return start, start + end + 4
			}
			return -1, -1
		case strings.HasPrefix(rest, "<!--"):
			if end := strings.Index(rest[4:], "-->"); end >= 0 {
				offset = start + end + 7
				continue
			}
			return -1, -1
		case strings.HasPrefix(rest, "<![CDATA["):
			if end := strings.Index(rest[9:], "]]>"); end >= 0 {
				offset = start + end + 12
				continue
			}
			return -1, -1
		}
		offset = start + 1
	}
	return -1, -1
}

type markupSpan struct {
	start, end int
}

// scriptInstructionComponents finds Visualforce components in the literal
// payload of a script instruction. The surrounding text stays raw script.
func scriptInstructionComponents(raw string) []markupSpan {
	z := html.NewTokenizer(strings.NewReader(raw))
	z.AllowCDATA(true)
	var spans []markupSpan
	offset, start, depth := 0, 0, 0
	for kind := z.Next(); kind != html.ErrorToken; kind = z.Next() {
		tokenStart := offset
		offset += len(z.Raw())
		switch kind {
		case html.StartTagToken, html.SelfClosingTagToken:
			name, _ := z.TagName()
			if kind == html.SelfClosingTagToken {
				z.NextIsNotRawText()
			}
			if depth == 0 {
				component, apex := strings.CutPrefix(string(name), "apex:")
				if _, known := StandardComponentSpec("apex", component); !apex || !known {
					continue
				}
				start = tokenStart
			}
			if kind == html.StartTagToken && !isVoidHTMLElement(string(name)) {
				depth++
				continue
			}
		case html.EndTagToken:
			if depth == 0 {
				continue
			}
			depth--
		default:
			continue
		}
		if depth == 0 {
			spans = append(spans, markupSpan{start: start, end: offset})
		}
	}
	return spans
}

const markupCDATAOpen, markupCDATAClose = "<![CDATA[", "]]>"

// Keep the direct HTML page section's ampersands out of the markup entity
// passes. Visualforce writes known HTML names as decimal references here, as
// it does in attributes, and accepts a bare ampersand.
func protectPageCDATAEntities(source string) (string, string) {
	if !strings.Contains(source, "&") {
		return source, ""
	}
	var marker string
	protected := rewriteMarkupCDATA(source, func(raw string, _, htmlPageBody bool) string {
		if !htmlPageBody || !strings.Contains(raw, "&") {
			return raw
		}
		if marker == "" {
			marker = cdataTextMarker(source)
		}
		return strings.ReplaceAll(protectEntityText(raw), "&amp;", marker+"A")
	})
	return protected, marker
}

// Feed CDATA sections to the HTML fragment parser as ordinary text while
// recording the markup that the renderer must restore or escape.
func protectMarkupCDATA(source, marker string) (string, string) {
	var angles *strings.Replacer
	protected := rewriteMarkupCDATA(source, func(raw string, pageBody, _ bool) string {
		value := raw[len(markupCDATAOpen) : len(raw)-len(markupCDATAClose)]
		escaped := html.EscapeString(value)
		if marker == "" {
			marker = cdataTextMarker(source)
		}
		if strings.ContainsAny(value, "<>") {
			if angles == nil {
				angles = strings.NewReplacer("&lt;", marker+"L", "&gt;", marker+"G")
			}
			// Keep literal tag spellings opaque to table-tag restoration.
			escaped = angles.Replace(escaped)
		}
		if pageBody {
			// Native HTML keeps each section directly in the page body.
			escaped = marker + "[" + escaped + marker + "]"
		}
		return escaped
	})
	return protected, marker
}

func rewriteMarkupCDATA(source string, rewrite func(raw string, pageBody, htmlPageBody bool) string) string {
	if !strings.Contains(source, markupCDATAOpen) {
		return source
	}
	z := html.NewTokenizer(strings.NewReader(source))
	z.AllowCDATA(true)
	var out strings.Builder
	offset, copied := 0, 0
	rawText := false
	htmlPage := false
	var elements []string
	for kind := z.Next(); kind != html.ErrorToken; kind = z.Next() {
		start := offset
		offset += len(z.Raw())
		inRawText := rawText
		rawText = false
		switch kind {
		case html.SelfClosingTagToken:
			z.NextIsNotRawText()
			continue
		case html.StartTagToken:
			name, more := z.TagName()
			tag := string(name)
			if tag == "apex:page" {
				htmlPage = hasLiteralHTMLPageProfile(z, more)
			}
			rawText = isHTMLTokenizerRawTextElement(tag)
			if !isVoidHTMLElement(tag) {
				elements = append(elements, tag)
			}
			continue
		case html.EndTagToken:
			name, _ := z.TagName()
			if len(elements) > 0 && elements[len(elements)-1] == string(name) {
				elements = elements[:len(elements)-1]
			}
			continue
		case html.TextToken:
			if inRawText {
				continue
			}
		default:
			continue
		}
		raw := source[start:offset]
		if !strings.HasPrefix(raw, markupCDATAOpen) || !strings.HasSuffix(raw, markupCDATAClose) {
			continue
		}
		pageBody := len(elements) > 0 && elements[len(elements)-1] == "apex:page"
		replacement := rewrite(raw, pageBody, pageBody && htmlPage)
		if replacement != raw {
			out.WriteString(source[copied:start])
			out.WriteString(replacement)
			copied = offset
		}
	}
	if copied == 0 {
		return source
	}
	out.WriteString(source[copied:])
	return out.String()
}

func hasLiteralHTMLPageProfile(z *html.Tokenizer, more bool) bool {
	var options VisualforcePageHeaderOptions
	for more {
		key, value, next := z.TagAttr()
		switch string(key) {
		case "contenttype":
			options.ContentType, _ = splitVisualforceContentType(string(value))
		case "renderas":
			if strings.TrimSpace(string(value)) != "" {
				return false
			}
		}
		more = next
	}
	return pageEscapesLiteralAmpersands(options, "")
}

// Use a private-use character that cannot come from source text or entity
// decoding. The fallback uses more copies than the source contains, even if
// the HTML parser concatenates source text across token boundaries.
func cdataTextMarker(source string) string {
	const first, last = '\ue000', '\uf8ff'
	decoded := html.UnescapeString(source)
	if !strings.ContainsRune(decoded, first) {
		return string(first) + ":"
	}
	var counts [last - first + 1]int
	for _, r := range decoded {
		if first <= r && r <= last {
			counts[r-first]++
		}
	}
	least := first
	for r := first + 1; r <= last; r++ {
		if counts[r-first] < counts[least-first] {
			least = r
		}
	}
	return strings.Repeat(string(least), counts[least-first]+1) + ":"
}

// These elements put the HTML tokenizer into raw text or RCDATA mode.
func isHTMLTokenizerRawTextElement(name string) bool {
	switch name {
	case "iframe", "noembed", "noframes", "noscript", "plaintext", "script", "style", "textarea", "title", "xmp":
		return true
	default:
		return false
	}
}

// Read from the opening tag so the tokenizer uses the element's raw text
// or RCDATA state to find the end of its body.
func markupRawTextLength(source, name string) int {
	if !isHTMLTokenizerRawTextElement(strings.ToLower(name)) {
		return 0
	}
	z := html.NewTokenizer(strings.NewReader(source))
	if z.Next() == html.StartTagToken && z.Next() == html.TextToken {
		return len(z.Raw())
	}
	return 0
}

// MarkupNodeType enumerates parsed Visualforce node kinds used by the renderer.
type MarkupNodeType int

const (
	MarkupNodeElement MarkupNodeType = iota
	MarkupNodeText
)

type MarkupNode struct {
	Type          MarkupNodeType
	Namespace     string
	Name          string
	RawName       string
	Attributes    map[string]string
	RawAttributes map[string]string
	Text          string
	Children      []*MarkupNode
	Line          int
	Column        int
	NameEndLine   int
	NameEndColumn int
	tagEndLine    int
	tagEndColumn  int
	selfClosing   bool
	cdataEdits    []cdataTextEdit

	processingInstruction bool
}

func ParseMarkupTree(source string) (*MarkupNode, error) {
	return parseMarkupTree(source, "")
}

func parseMarkupTree(source, sourceName string) (*MarkupNode, error) {
	parserSource, instructions := maskMarkupProcessingInstructions(source, false)
	parserSource, cdataMarker := protectPageCDATAEntities(parserSource)
	if err := textEntityError(parserSource); err != nil {
		return nil, err
	}
	entityErr := entityInExpressionError(parserSource)
	tokenizerSource := normalizeExpressionQuotes(protectNativeEntities(parserSource))
	var quoteOffsets []int
	source = normalizeExpressionQuotesWithOffsets(source, &quoteOffsets)
	if err := validateRepetitionSource(source, sourceName); err != nil {
		return nil, err
	}
	sourceTags := scanSourceTags(source, quoteOffsets...)
	protected, cdataMarker := protectMarkupCDATA(tokenizerSource, cdataMarker)
	normalized := hideHTMLTableTags(normalizeSelfClosingVFTags(protected))
	nodes, err := html.ParseFragment(bytes.NewReader([]byte(normalized)), &html.Node{
		Type:     html.ElementNode,
		DataAtom: atom.Body,
		Data:     "body",
	})
	if err != nil {
		return nil, err
	}
	tagIndex := 0
	var filtered []*html.Node
	for _, node := range nodes {
		if isSkippableNode(node) {
			continue
		}
		filtered = append(filtered, node)
	}
	if len(filtered) == 0 {
		return nil, fmt.Errorf("no Visualforce markup to parse")
	}
	root := &MarkupNode{
		Type:       MarkupNodeElement,
		Name:       "_vfroot",
		Attributes: map[string]string{},
	}
	for _, node := range filtered {
		parsed := convertHTMLNode(node, sourceTags, &tagIndex, cdataMarker, instructions)
		if parsed == nil {
			continue
		}
		root.Children = append(root.Children, parsed)
	}
	if len(root.Children) == 0 {
		return nil, fmt.Errorf("no renderable Visualforce markup")
	}
	if err := validateMarkupStructure(root, sourceName); err != nil {
		return nil, err
	}
	if len(instructions) > 0 {
		if err := prepareMarkupProcessingInstructions(root, sourceName); err != nil {
			return nil, processingInstructionError{err}
		}
	}
	if entityErr != nil {
		return nil, entityErr
	}
	return root, nil
}

func isSkippableNode(node *html.Node) bool {
	if node == nil {
		return true
	}
	switch node.Type {
	case html.CommentNode, html.DoctypeNode:
		return true
	}
	if node.Type == html.TextNode {
		return strings.TrimSpace(node.Data) == ""
	}
	return false
}

func convertHTMLNode(node *html.Node, sourceTags []sourceTag, tagIndex *int, cdataMarker string, instructions map[string]*MarkupNode) *MarkupNode {
	if node == nil {
		return nil
	}
	switch node.Type {
	case html.CommentNode:
		return instructions[node.Data]
	case html.TextNode:
		return convertMarkupText(restoreHTMLTableTags(node.Data), cdataMarker)
	case html.ElementNode:
		rawName := strings.TrimSpace(node.Data)
		if strings.HasPrefix(strings.ToLower(rawName), htmlTableTagPrefix) {
			rawName = rawName[len(htmlTableTagPrefix):]
		}
		if rawName == "" {
			return nil
		}
		ns := ""
		name := strings.ToLower(rawName)
		if idx := strings.Index(name, ":"); idx >= 0 {
			ns = name[:idx]
			name = name[idx+1:]
		}
		out := &MarkupNode{
			Type:          MarkupNodeElement,
			Namespace:     ns,
			Name:          name,
			RawName:       rawName,
			Attributes:    make(map[string]string),
			RawAttributes: make(map[string]string),
		}
		if tag, ok := nextSourceTag(sourceTags, tagIndex, rawName); ok {
			out.RawName = tag.name
			out.RawAttributes = tag.attrs
			out.Line = tag.line
			out.Column = tag.column
			out.NameEndLine = tag.nameEndLine
			out.NameEndColumn = tag.nameEndColumn
			out.tagEndLine = tag.tagEndLine
			out.tagEndColumn = tag.tagEndColumn
			out.selfClosing = tag.selfClosing
		}
		for _, attr := range node.Attr {
			key := strings.ToLower(strings.TrimSpace(attr.Key))
			if key == "" {
				continue
			}
			out.Attributes[key] = restoreHTMLTableTags(attr.Val)
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			parsed := convertHTMLNode(child, sourceTags, tagIndex, cdataMarker, instructions)
			if parsed == nil {
				continue
			}
			out.Children = append(out.Children, parsed)
		}
		return out
	}
	return nil
}

// cdataTextEdit changes literal output at a byte offset in the decoded text.
type cdataTextEdit struct {
	offset, width int
	replacement   string
}

func convertMarkupText(text, cdataMarker string) *MarkupNode {
	node := &MarkupNode{Type: MarkupNodeText, Text: text}
	if cdataMarker == "" || !strings.Contains(text, cdataMarker) {
		return node
	}
	var decoded strings.Builder
	preserveSection := false
	for before, after, found := strings.Cut(text, cdataMarker); found; before, after, found = strings.Cut(text, cdataMarker) {
		decoded.WriteString(before)
		if after == "" || !strings.ContainsRune("LGA[]", rune(after[0])) {
			decoded.WriteString(cdataMarker)
			text = after
			continue
		}
		edit := cdataTextEdit{offset: decoded.Len()}
		switch after[0] {
		case 'L':
			edit.width, edit.replacement = 1, "&lt;"
			decoded.WriteByte('<')
		case 'G':
			edit.width, edit.replacement = 1, "&gt;"
			decoded.WriteByte('>')
		case 'A':
			edit.width, edit.replacement = 1, "&"
			decoded.WriteByte('&')
		case '[':
			edit.replacement = markupCDATAOpen
		case ']':
			edit.replacement = markupCDATAClose
		}
		if !preserveSection || edit.width == 0 || after[0] == 'A' {
			node.cdataEdits = append(node.cdataEdits, edit)
		}
		switch after[0] {
		case '[':
			preserveSection = true
		case ']':
			preserveSection = false
		}
		text = after[1:]
	}
	decoded.WriteString(text)
	node.Text = decoded.String()
	return node
}

func nextSourceTag(sourceTags []sourceTag, tagIndex *int, rawName string) (sourceTag, bool) {
	if tagIndex == nil {
		return sourceTag{}, false
	}
	want := strings.ToLower(strings.TrimSpace(rawName))
	for i := *tagIndex; i < len(sourceTags); i++ {
		tag := sourceTags[i]
		if strings.EqualFold(tag.name, want) {
			*tagIndex = i + 1
			return tag, true
		}
	}
	return sourceTag{}, false
}

type sourceTag struct {
	name          string
	attrs         map[string]string
	line          int
	column        int
	nameEndLine   int
	nameEndColumn int
	tagEndLine    int
	tagEndColumn  int
	selfClosing   bool
}

func scanSourceTags(source string, quoteOffsets ...int) []sourceTag {
	var tags []sourceTag
	var svgPath sourceSVGPath
	positions := sourcePositionCursor{source: source, line: 1, column: 1, quoteOffsets: quoteOffsets}
	for i := 0; i < len(source); {
		if source[i] != '<' {
			i++
			continue
		}
		if i+1 >= len(source) {
			break
		}
		var delimiter string
		switch {
		case strings.HasPrefix(source[i:], "<!--"):
			delimiter = "-->"
		case strings.HasPrefix(source[i:], "<![CDATA["):
			delimiter = "]]>"
		case strings.HasPrefix(source[i:], "<?"):
			delimiter = "?>"
		}
		if delimiter != "" {
			end := strings.Index(source[i:], delimiter)
			if end < 0 {
				break
			}
			i += end + len(delimiter)
			continue
		}
		next := source[i+1]
		if next == '/' {
			if len(svgPath) > 0 {
				name := source[i+2:]
				end := strings.IndexFunc(name, func(r rune) bool { return r == '>' || unicode.IsSpace(r) })
				if end >= 0 {
					svgPath.close(name[:end])
				}
			}
			i++
			continue
		}
		if next == '!' {
			i++
			continue
		}
		if !isTagNameByte(next) {
			i++
			continue
		}
		end := findStartTagEnd(source, i+1)
		if end < 0 {
			break
		}
		raw := source[i : end+1]
		line, column := positions.at(i)
		name, attrs := parseRawStartTag(raw)
		nameEndLine, nameEndColumn := positions.at(i + 1 + len(name))
		tagEndLine, tagEndColumn := positions.at(end + 1)
		selfClosing := strings.HasSuffix(raw, "/>")
		tags = append(tags, sourceTag{
			name: name, attrs: attrs, line: line, column: column,
			nameEndLine: nameEndLine, nameEndColumn: nameEndColumn,
			tagEndLine: tagEndLine, tagEndColumn: tagEndColumn, selfClosing: selfClosing,
		})
		inSVG := svgPath.open(strings.ToLower(name), selfClosing)
		rawTextLength := 0
		if !inSVG {
			rawTextLength = markupRawTextLength(source[i:], name)
		}
		i = end + 1 + rawTextLength
	}
	return tags
}

type sourceTagContext struct {
	name        string
	svgChildren bool
}

// sourceSVGPath tracks SVG elements and their HTML integration points.
type sourceSVGPath []sourceTagContext

// open reports whether the element is parsed as foreign content.
func (path *sourceSVGPath) open(name string, selfClosing bool) bool {
	inSVG := len(*path) > 0 && (*path)[len(*path)-1].svgChildren
	if (len(*path) > 0 || name == "svg") && !selfClosing && (inSVG || !isVoidHTMLElement(name)) {
		// SVG integration points switch their children back to HTML.
		svgChildren := (inSVG || name == "svg") && name != "foreignobject" && name != "desc" && name != "title"
		*path = append(*path, sourceTagContext{name: name, svgChildren: svgChildren})
	}
	return inSVG
}

func (path *sourceSVGPath) close(name string) {
	for i := len(*path) - 1; i >= 0; i-- {
		if strings.EqualFold((*path)[i].name, name) {
			*path = (*path)[:i]
			return
		}
	}
}

// Source tag offsets advance monotonically. Count runes using the same byte
// boundary semantics as lineColumnAt, counting rewritten quotes as one rune.
type sourcePositionCursor struct {
	source       string
	offset       int
	line         int
	column       int
	quoteOffsets []int
}

func (p *sourcePositionCursor) at(offset int) (int, int) {
	for p.offset < offset && p.offset < len(p.source) {
		r, size := utf8.DecodeRuneInString(p.source[p.offset:])
		if len(p.quoteOffsets) > 0 && p.offset == p.quoteOffsets[0] {
			r, size = '"', len(expressionQuoteEntity)
			p.quoteOffsets = p.quoteOffsets[1:]
		}
		p.offset += size
		if r == '\n' {
			p.line++
			p.column = 1
		} else {
			p.column++
		}
	}
	return p.line, p.column
}

func findStartTagEnd(source string, offset int) int {
	var quote byte
	for i := offset; i < len(source); i++ {
		ch := source[i]
		if quote != 0 {
			if ch == quote {
				quote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		if ch == '>' {
			return i
		}
	}
	return -1
}

func isTagNameByte(ch byte) bool {
	return ch == ':' || ch == '_' || ch == '-' || ch == '.' ||
		ch >= 'A' && ch <= 'Z' ||
		ch >= 'a' && ch <= 'z' ||
		ch >= '0' && ch <= '9'
}

func lineColumnAt(source string, offset int) (int, int) {
	line, column := 1, 1
	for i, r := range source {
		if i >= offset {
			break
		}
		if r == '\n' {
			line++
			column = 1
			continue
		}
		column++
	}
	return line, column
}

func parseRawStartTag(raw string) (string, map[string]string) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "<")
	raw = strings.TrimSuffix(raw, ">")
	raw = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(raw), "/"))
	nameEnd := 0
	for nameEnd < len(raw) && !unicode.IsSpace(rune(raw[nameEnd])) {
		nameEnd++
	}
	name := raw[:nameEnd]
	attrs := map[string]string{}
	parseRawAttributes(raw[nameEnd:], attrs)
	return name, attrs
}

func parseRawAttributes(raw string, attrs map[string]string) {
	for i := 0; i < len(raw); {
		for i < len(raw) && unicode.IsSpace(rune(raw[i])) {
			i++
		}
		if i >= len(raw) {
			return
		}
		keyStart := i
		for i < len(raw) && !unicode.IsSpace(rune(raw[i])) && raw[i] != '=' {
			i++
		}
		key := strings.TrimSpace(raw[keyStart:i])
		for i < len(raw) && unicode.IsSpace(rune(raw[i])) {
			i++
		}
		if i >= len(raw) || raw[i] != '=' {
			if key != "" {
				attrs[key] = ""
			}
			continue
		}
		i++
		for i < len(raw) && unicode.IsSpace(rune(raw[i])) {
			i++
		}
		if i >= len(raw) {
			attrs[key] = ""
			return
		}
		value := ""
		if raw[i] == '"' || raw[i] == '\'' {
			quote := raw[i]
			i++
			valueStart := i
			for i < len(raw) && raw[i] != quote {
				i++
			}
			value = raw[valueStart:i]
			if i < len(raw) {
				i++
			}
		} else {
			valueStart := i
			for i < len(raw) && !unicode.IsSpace(rune(raw[i])) {
				i++
			}
			value = raw[valueStart:i]
		}
		if key != "" {
			attrs[key] = value
		}
	}
}

func (node *MarkupNode) HasAttribute(name string) bool {
	if node == nil || node.Attributes == nil {
		return false
	}
	_, ok := node.Attributes[strings.ToLower(strings.TrimSpace(name))]
	return ok
}

func (node *MarkupNode) Attribute(name string) string {
	if node == nil || node.Attributes == nil {
		return ""
	}
	return strings.TrimSpace(node.Attributes[strings.ToLower(strings.TrimSpace(name))])
}
