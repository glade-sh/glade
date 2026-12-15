package dwgo

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/dataweave"
)

// URL encoded and Java properties have no DataWeave reader options.
func simpleReaderOptions(f format, name string) error {
	options := slices.Sorted(maps.Keys(f.options))
	if len(options) > 0 {
		return gapf("unsupported %s reader option %q", name, options[0])
	}
	return nil
}

// Both writers use UTF-8 and eager output. They admit encoding="UTF-8"
// (also "UTF8"), deferred=false, and an integral bufferSize in [9, MaxPayloadBytes].
// The default writer buffer is 8192 bytes.
func simpleWriter(out io.Writer, v value, f format, name string) (*bufio.Writer, error) {
	size := 8192
	for _, key := range slices.Sorted(maps.Keys(f.options)) {
		option := f.options[key]
		switch key {
		case "encoding":
			if option.kind != "string" || !(strings.EqualFold(option.text, "UTF-8") || strings.EqualFold(option.text, "UTF8")) {
				return nil, fmt.Errorf("%s encoding must be UTF-8", name)
			}
		case "deferred":
			if option.kind != "boolean" || option.flag {
				return nil, fmt.Errorf("%s deferred must be false", name)
			}
		case "bufferSize":
			n, err := evalIndex(option)
			if err != nil || !evalIsNumber(option) || n < 9 || n > dataweave.MaxPayloadBytes {
				return nil, fmt.Errorf("%s bufferSize must be an integer from 9 to %d", name, dataweave.MaxPayloadBytes)
			}
			size = int(n)
		default:
			return nil, gapf("unsupported %s writer option %q", name, key)
		}
	}
	if v.kind != "map" && v.kind != "object" {
		return nil, fmt.Errorf("%s output requires an Object", name)
	}
	if len(v.fields) >= maxNodes {
		return nil, simpleNodeLimit(name)
	}
	return bufio.NewWriterSize(struct{ io.Writer }{out}, size), nil
}

func simpleNodeLimit(name string) error {
	return gapf("%s node limit exceeded (%d)", name, maxNodes)
}

func simpleFieldText(f field, allowNull bool) (string, error) {
	if len(f.attrs) > 0 {
		return "", gapf("attributes are unsupported")
	}
	if !utf8.ValidString(f.name) {
		return "", fmt.Errorf("key is not valid UTF-8")
	}
	switch f.value.kind {
	case "null":
		if !allowNull {
			return "", gapf("Null values are unsupported")
		}
	case "string", "key", "type", "integer", "long", "decimal", "boolean":
	default:
		return "", gapf("unsupported value type %s", f.value.kind)
	}
	text, err := scalarText(f.value)
	if err == nil && !utf8.ValidString(text) {
		err = fmt.Errorf("value is not valid UTF-8")
	}
	return text, err
}

func readURLEncoded(data []byte, f format) (value, error) {
	if err := simpleReaderOptions(f, "urlencoded"); err != nil {
		return value{}, err
	}
	if !utf8.Valid(data) {
		return value{}, fmt.Errorf("urlencoded input is not valid UTF-8")
	}
	result := value{kind: "map"}
	for input := string(data); input != ""; {
		var pair string
		pair, input, _ = strings.Cut(input, "&")
		if pair == "" {
			continue
		}
		if len(result.fields) >= maxNodes-1 {
			return value{}, simpleNodeLimit("urlencoded")
		}
		key, text, _ := strings.Cut(pair, "=")
		key, err := decodeURLComponent(key)
		if err != nil {
			return value{}, fmt.Errorf("urlencoded field %d key: %w", len(result.fields)+1, err)
		}
		text, err = decodeURLComponent(text)
		if err != nil {
			return value{}, fmt.Errorf("urlencoded field %d value: %w", len(result.fields)+1, err)
		}
		result.fields = append(result.fields, field{name: key, value: value{kind: "string", text: text}})
	}
	return result, nil
}

func decodeURLComponent(text string) (string, error) {
	decoded, err := url.QueryUnescape(text)
	if err != nil {
		return "", err
	}
	if !utf8.ValidString(decoded) {
		return "", fmt.Errorf("decoded text is not valid UTF-8")
	}
	return decoded, nil
}

func writeURLEncoded(out io.Writer, v value, f format) error {
	w, err := simpleWriter(out, v, f, "urlencoded")
	if err != nil {
		return err
	}
	for i, item := range v.fields {
		text, err := simpleFieldText(item, true)
		if err != nil {
			return fmt.Errorf("urlencoded field %d: %w", i+1, err)
		}
		if item.value.kind == "null" && item.name == "" {
			return fmt.Errorf("urlencoded field %d: Null requires a nonempty key", i+1)
		}
		if i > 0 {
			if err := w.WriteByte('&'); err != nil {
				return err
			}
		}
		if err := writeURLComponent(w, item.name); err != nil {
			return err
		}
		// DataWeave serializes a Null field as a bare key.
		if item.value.kind != "null" {
			if err := w.WriteByte('='); err != nil {
				return err
			}
			if err := writeURLComponent(w, text); err != nil {
				return err
			}
		}
	}
	return w.Flush()
}

func writeURLComponent(w *bufio.Writer, text string) error {
	const hex = "0123456789ABCDEF"
	for i := range len(text) {
		b := text[i]
		switch {
		case b >= 'a' && b <= 'z', b >= 'A' && b <= 'Z', b >= '0' && b <= '9',
			b == '*', b == '-', b == '.', b == '_':
			if err := w.WriteByte(b); err != nil {
				return err
			}
		case b == ' ':
			if err := w.WriteByte('+'); err != nil {
				return err
			}
		default:
			escaped := [3]byte{'%', hex[b>>4], hex[b&15]}
			if _, err := w.Write(escaped[:]); err != nil {
				return err
			}
		}
	}
	return nil
}

func readProperties(data []byte, f format) (value, error) {
	if err := simpleReaderOptions(f, "properties"); err != nil {
		return value{}, err
	}
	if !utf8.Valid(data) {
		return value{}, fmt.Errorf("properties input is not valid UTF-8")
	}
	result := value{kind: "map"}
	var joined strings.Builder
	startLine := 1
	continued := false
	for input, lineNumber := string(data), 1; input != ""; lineNumber++ {
		line, rest := cutPropertiesLine(input)
		input = rest
		line = strings.TrimLeft(line, " \t\f")
		if !continued {
			if line == "" || line[0] == '#' || line[0] == '!' {
				continue
			}
			startLine = lineNumber
			if len(result.fields) >= maxNodes-1 {
				return value{}, simpleNodeLimit("properties")
			}
		}
		backslashes := len(line) - len(strings.TrimRight(line, "\\"))
		if backslashes%2 != 0 {
			if input == "" {
				return value{}, fmt.Errorf("properties line %d: unfinished continuation", lineNumber)
			}
			joined.WriteString(line[:len(line)-1])
			continued = true
			continue
		}
		if continued {
			joined.WriteString(line)
			line = joined.String()
			joined.Reset()
			continued = false
		}
		key, text := splitPropertiesField(line)
		key, err := decodePropertiesComponent(key)
		if err != nil {
			return value{}, fmt.Errorf("properties line %d key: %w", startLine, err)
		}
		text, err = decodePropertiesComponent(text)
		if err != nil {
			return value{}, fmt.Errorf("properties line %d value: %w", startLine, err)
		}
		result.fields = append(result.fields, field{name: key, value: value{kind: "string", text: text}})
	}
	return result, nil
}

func cutPropertiesLine(input string) (line, rest string) {
	i := strings.IndexAny(input, "\r\n")
	if i < 0 {
		return input, ""
	}
	rest = input[i+1:]
	if input[i] == '\r' {
		rest, _ = strings.CutPrefix(rest, "\n")
	}
	return input[:i], rest
}

func splitPropertiesField(line string) (key, text string) {
	for i := 0; i < len(line); i++ {
		switch line[i] {
		case '\\':
			i++
		case ' ', '\t', '\f', '=', ':':
			text = strings.TrimLeft(line[i:], " \t\f")
			if len(text) > 0 && (text[0] == '=' || text[0] == ':') {
				text = strings.TrimLeft(text[1:], " \t\f")
			}
			return line[:i], text
		}
	}
	return line, ""
}

func decodePropertiesComponent(text string) (string, error) {
	if !strings.ContainsRune(text, '\\') {
		return text, nil
	}
	var decoded strings.Builder
	for {
		literal, escape, found := strings.Cut(text, "\\")
		decoded.WriteString(literal)
		if !found {
			return decoded.String(), nil
		}
		if escape == "" {
			return "", fmt.Errorf("unfinished escape")
		}
		text = escape[1:]
		switch escape[0] {
		case 't':
			decoded.WriteByte('\t')
		case 'r':
			decoded.WriteByte('\r')
		case 'n':
			decoded.WriteByte('\n')
		case 'f':
			decoded.WriteByte('\f')
		case 'u':
			r, rest, err := decodePropertiesUnicode(text)
			if err != nil {
				return "", err
			}
			if utf16.IsSurrogate(r) {
				nextEscape, found := strings.CutPrefix(rest, "\\u")
				if !found {
					return "", fmt.Errorf("unpaired Unicode surrogate")
				}
				next, pair, err := decodePropertiesUnicode(nextEscape)
				if err != nil {
					return "", err
				}
				r = utf16.DecodeRune(r, next)
				if r == utf8.RuneError {
					return "", fmt.Errorf("invalid Unicode surrogate pair")
				}
				rest = pair
			}
			decoded.WriteRune(r)
			text = rest
		default:
			// Java properties defines a backslash before any other character as quoting it.
			decoded.WriteByte(escape[0])
		}
	}
}

func decodePropertiesUnicode(escape string) (rune, string, error) {
	if len(escape) < 4 {
		return 0, "", fmt.Errorf("malformed Unicode escape")
	}
	n, err := strconv.ParseUint(escape[:4], 16, 16)
	if err != nil {
		return 0, "", fmt.Errorf("malformed Unicode escape")
	}
	return rune(n), escape[4:], nil
}

func writeProperties(out io.Writer, v value, f format) error {
	w, err := simpleWriter(out, v, f, "properties")
	if err != nil {
		return err
	}
	for i, item := range v.fields {
		text, err := simpleFieldText(item, false)
		if err != nil {
			return fmt.Errorf("properties field %d: %w", i+1, err)
		}
		if err := writePropertiesComponent(w, item.name, true); err != nil {
			return err
		}
		if err := w.WriteByte('='); err != nil {
			return err
		}
		if err := writePropertiesComponent(w, text, false); err != nil {
			return err
		}
		if err := w.WriteByte('\n'); err != nil {
			return err
		}
	}
	return w.Flush()
}

func writePropertiesComponent(w *bufio.Writer, text string, key bool) error {
	start := 0
	leading := true
	for i := range len(text) {
		b := text[i]
		var escape byte
		switch b {
		case '\t':
			escape = 't'
		case '\n':
			escape = 'n'
		case '\r':
			escape = 'r'
		case '\f':
			escape = 'f'
		case '\\', '=', ':', '#', '!':
			escape = b
		case ' ':
			if key || leading {
				escape = ' '
			}
		}
		leading = leading && b == ' '
		if escape != 0 {
			if _, err := w.WriteString(text[start:i]); err != nil {
				return err
			}
			if err := w.WriteByte('\\'); err != nil {
				return err
			}
			if err := w.WriteByte(escape); err != nil {
				return err
			}
			start = i + 1
		}
	}
	_, err := w.WriteString(text[start:])
	return err
}
