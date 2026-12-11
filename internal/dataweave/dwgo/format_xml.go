package dwgo

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	xmlMaxDepth = 64
	xmlMaxNodes = 100000
	xmlTextKey  = "#text" // Ordered character data among an element's children.
)

type xmlBudget struct{ nodes int }

func (b *xmlBudget) add(count int) error {
	b.nodes += count
	if b.nodes > xmlMaxNodes {
		return gapf("XML node limit exceeded (%d)", xmlMaxNodes)
	}
	return nil
}

func readXML(data []byte, f format) (value, error) {
	for key, v := range f.options {
		if key != "encoding" {
			return value{}, gapf("unsupported XML reader option %q", key)
		}
		if err := xmlCheckEncoding(v); err != nil {
			return value{}, err
		}
	}
	if !utf8.Valid(data) {
		return value{}, fmt.Errorf("XML input is not valid UTF-8")
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	// Keep the decoder strict with no custom entity map or charset reader.
	r := xmlInput{decoder: xml.NewDecoder(bytes.NewReader(data))}
	var root field
	for {
		token, err := r.next()
		if err == io.EOF {
			if root.name == "" {
				return value{}, fmt.Errorf("XML document has no root element")
			}
			return value{kind: "map", fields: []field{root}}, nil
		}
		if err != nil {
			return value{}, err
		}
		switch t := token.(type) {
		case xml.StartElement:
			if root.name != "" {
				return value{}, fmt.Errorf("XML document has multiple root elements")
			}
			root, err = r.element(t, 1)
			if err != nil {
				return value{}, err
			}
		case xml.CharData:
			if !xmlWhitespace(string(t)) {
				return value{}, fmt.Errorf("XML text outside the root element")
			}
		}
	}
}

type xmlInput struct {
	decoder *xml.Decoder
	budget  xmlBudget
}

func (r *xmlInput) next() (xml.Token, error) {
	offset := r.decoder.InputOffset()
	token, err := r.decoder.Token()
	if err != nil {
		return nil, err
	}
	switch t := token.(type) {
	case xml.Directive:
		return nil, gapf("XML directives and DTDs are unsupported")
	case xml.EndElement, xml.CharData:
		return token, nil
	case xml.ProcInst:
		if strings.EqualFold(t.Target, "xml") {
			if t.Target != "xml" || offset != 0 {
				return nil, fmt.Errorf("invalid XML declaration")
			}
			return token, nil
		}
	case xml.StartElement:
		return token, r.budget.add(1 + len(t.Attr))
	}
	return token, r.budget.add(1)
}

func (r *xmlInput) element(start xml.StartElement, depth int) (field, error) {
	if depth > xmlMaxDepth {
		return field{}, gapf("XML depth limit exceeded (%d)", xmlMaxDepth)
	}
	if xmlQualifiedName(start.Name) {
		return field{}, gapf("XML namespaces are unsupported")
	}
	element := field{name: start.Name.Local}
	seen := make(map[string]struct{}, len(start.Attr))
	for _, a := range start.Attr {
		if xmlQualifiedName(a.Name) || a.Name.Local == "xmlns" {
			return field{}, gapf("XML namespaces are unsupported")
		}
		if _, exists := seen[a.Name.Local]; exists {
			return field{}, fmt.Errorf("duplicate XML attribute %q", a.Name.Local)
		}
		seen[a.Name.Local] = struct{}{}
		element.attrs = append(element.attrs, field{name: a.Name.Local, value: value{kind: "string", text: a.Value}})
	}

	var text strings.Builder
	var children []field
	mixed := false
	appendText := func() {
		if text.Len() == 0 {
			return
		}
		content := text.String()
		// A space between inline elements can carry meaning even if it is
		// the only direct text. Treat newline-only layout as indentation.
		mixed = mixed || !xmlWhitespace(content) || !strings.ContainsRune(content, '\n')
		children = append(children, field{name: xmlTextKey, value: value{kind: "string", text: content}})
		text.Reset()
	}
	for {
		token, err := r.next()
		if err != nil {
			return field{}, err
		}
		switch t := token.(type) {
		case xml.CharData:
			if err := r.budget.add(1); err != nil {
				return field{}, err
			}
			text.Write(t)
		case xml.StartElement:
			appendText()
			child, err := r.element(t, depth+1)
			if err != nil {
				return field{}, err
			}
			children = append(children, child)
		case xml.EndElement:
			if len(children) == 0 {
				element.value = value{kind: "null"}
				if text.Len() != 0 {
					element.value = value{kind: "string", text: text.String()}
				}
				return element, nil
			}
			appendText()
			if !mixed {
				children = slices.DeleteFunc(children, func(child field) bool { return child.name == xmlTextKey })
			}
			element.value = value{kind: "map", fields: children}
			return element, nil
		}
	}
}

func xmlQualifiedName(name xml.Name) bool {
	return name.Space != "" || strings.ContainsRune(name.Local, ':')
}

func xmlWhitespace(s string) bool {
	return strings.Trim(s, " \t\r\n") == ""
}

func xmlCheckEncoding(v value) error {
	if v.kind != "string" || !(strings.EqualFold(v.text, "UTF-8") || strings.EqualFold(v.text, "UTF8")) {
		return fmt.Errorf("XML encoding must be UTF-8")
	}
	return nil
}

func writeXML(out io.Writer, v value, f format) error {
	w := xmlOutput{encoder: xml.NewEncoder(out)}
	declaration := true
	for key, option := range f.options {
		switch key {
		case "encoding":
			if err := xmlCheckEncoding(option); err != nil {
				return err
			}
		case "indent", "writeDeclaration":
			if option.kind != "boolean" {
				return fmt.Errorf("XML writer option %q requires a Boolean", key)
			}
			if key == "indent" {
				w.indent = option.flag
			} else {
				declaration = option.flag
			}
		default:
			return gapf("unsupported XML writer option %q", key)
		}
	}
	if (v.kind != "map" && v.kind != "object") || len(v.fields) != 1 {
		return fmt.Errorf("XML output requires an object with one root element")
	}
	if declaration {
		if err := w.encoder.EncodeToken(xml.ProcInst{Target: "xml", Inst: []byte(`version="1.0" encoding="UTF-8"`)}); err != nil {
			return err
		}
		if err := w.encoder.EncodeToken(xml.CharData("\n")); err != nil {
			return err
		}
	}
	if err := w.element(v.fields[0], 1); err != nil {
		return err
	}
	return w.encoder.Flush()
}

type xmlOutput struct {
	encoder *xml.Encoder
	indent  bool
	budget  xmlBudget
}

func (w *xmlOutput) element(f field, depth int) error {
	if depth > xmlMaxDepth {
		return gapf("XML depth limit exceeded (%d)", xmlMaxDepth)
	}
	if err := w.budget.add(1 + len(f.attrs)); err != nil {
		return err
	}
	if !xmlValidName(f.name) {
		return gapf("invalid or unsupported XML element name %q", f.name)
	}
	start := xml.StartElement{Name: xml.Name{Local: f.name}}
	seen := make(map[string]struct{}, len(f.attrs))
	for _, a := range f.attrs {
		if !xmlValidName(a.name) || a.name == "xmlns" || len(a.attrs) != 0 {
			return gapf("invalid or unsupported XML attribute %q name or shape", a.name)
		}
		if _, exists := seen[a.name]; exists {
			return fmt.Errorf("duplicate XML attribute %q", a.name)
		}
		seen[a.name] = struct{}{}
		text, err := xmlScalarText(a.value)
		if err != nil {
			return err
		}
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: a.name}, Value: text})
	}
	if err := w.encoder.EncodeToken(start); err != nil {
		return err
	}
	var err error
	switch f.value.kind {
	case "map", "object":
		err = w.children(f.value.fields, depth)
	default:
		err = w.text(f.value)
	}
	if err != nil {
		return err
	}
	return w.encoder.EncodeToken(start.End())
}

func (w *xmlOutput) children(fields []field, depth int) error {
	indent := w.indent && !slices.ContainsFunc(fields, func(f field) bool { return f.name == xmlTextKey })
	wroteElement := false
	for _, f := range fields {
		if f.name == xmlTextKey {
			if len(f.attrs) != 0 {
				return fmt.Errorf("XML text cannot have attributes")
			}
			if err := w.text(f.value); err != nil {
				return err
			}
			continue
		}
		items := []value{f.value}
		if f.value.kind == "list" {
			items = f.value.items
		}
		for _, item := range items {
			if indent {
				if err := w.newline(depth); err != nil {
					return err
				}
			}
			f.value = item
			if err := w.element(f, depth+1); err != nil {
				return err
			}
			wroteElement = true
		}
	}
	if indent && wroteElement {
		return w.newline(depth - 1)
	}
	return nil
}

func (w *xmlOutput) newline(depth int) error {
	if err := w.budget.add(1); err != nil {
		return err
	}
	return w.encoder.EncodeToken(xml.CharData("\n" + strings.Repeat("  ", depth)))
}

func (w *xmlOutput) text(v value) error {
	s, err := xmlScalarText(v)
	if err != nil || s == "" {
		return err
	}
	if err := w.budget.add(1); err != nil {
		return err
	}
	return w.encoder.EncodeToken(xml.CharData(s))
}

func xmlScalarText(v value) (string, error) {
	s, err := scalarText(v)
	if err != nil {
		return "", err
	}
	if !utf8.ValidString(s) || strings.ContainsFunc(s, func(r rune) bool {
		return r < 0x20 && r != '\t' && r != '\n' && r != '\r' || r == 0xfffe || r == 0xffff
	}) {
		return "", fmt.Errorf("invalid XML character in scalar value")
	}
	return s, nil
}

func xmlValidName(s string) bool {
	if s == "" || !utf8.ValidString(s) {
		return false
	}
	// XML 1.0 NameStartChar and NameChar, excluding namespace separators.
	for i, r := range s {
		switch {
		case r == '_', r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z',
			r >= 0xc0 && r <= 0xd6, r >= 0xd8 && r <= 0xf6, r >= 0xf8 && r <= 0x2ff,
			r >= 0x370 && r <= 0x37d, r >= 0x37f && r <= 0x1fff, r >= 0x200c && r <= 0x200d,
			r >= 0x2070 && r <= 0x218f, r >= 0x2c00 && r <= 0x2fef, r >= 0x3001 && r <= 0xd7ff,
			r >= 0xf900 && r <= 0xfdcf, r >= 0xfdf0 && r <= 0xfffd, r >= 0x10000 && r <= 0xeffff:
		case i > 0 && (r == '-' || r == '.' || r >= '0' && r <= '9' || r == 0xb7 ||
			r >= 0x300 && r <= 0x36f || r >= 0x203f && r <= 0x2040):
		default:
			return false
		}
	}
	return true
}
