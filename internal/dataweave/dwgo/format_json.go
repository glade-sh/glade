package dwgo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
)

func readJSON(data []byte) (value, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	nodes := 0
	var read func(int) (value, error)
	read = func(depth int) (value, error) {
		nodes++
		if depth > maxDepth || nodes > maxNodes {
			return value{}, gapf("DataWeave JSON input exceeds structure limit")
		}
		token, err := decoder.Token()
		if err != nil {
			return value{}, err
		}
		switch item := token.(type) {
		case nil:
			return value{kind: "null"}, nil
		case string:
			return value{kind: "string", text: item}, nil
		case bool:
			return value{kind: "boolean", flag: item}, nil
		case json.Number:
			return value{kind: "decimal", text: string(item)}, nil
		case json.Delim:
			switch item {
			case '{':
				record := value{kind: "map"}
				for decoder.More() {
					key, err := decoder.Token()
					if err != nil {
						return value{}, err
					}
					name, ok := key.(string)
					if !ok {
						return value{}, fmt.Errorf("invalid JSON object key")
					}
					item, err := read(depth + 1)
					if err != nil {
						return value{}, err
					}
					record.fields = append(record.fields, field{name: name, value: item})
				}
				_, err := decoder.Token()
				return record, err
			case '[':
				list := value{kind: "list"}
				for decoder.More() {
					item, err := read(depth + 1)
					if err != nil {
						return value{}, err
					}
					list.items = append(list.items, item)
				}
				_, err := decoder.Token()
				return list, err
			}
		}
		return value{}, fmt.Errorf("invalid JSON value at byte %d", decoder.InputOffset())
	}
	result, err := read(0)
	if err != nil {
		return value{}, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		if err != nil {
			return value{}, err
		}
		return value{}, fmt.Errorf("trailing JSON value")
	}
	return result, nil
}

type jsonFormatting struct {
	indent, skipObjectNulls, skipListNulls bool
}

func jsonOptions(f format) (jsonFormatting, error) {
	options := jsonFormatting{indent: true}
	for k, v := range f.options {
		switch k {
		case "indent":
			if v.kind != "boolean" {
				return options, fmt.Errorf("JSON indent must be a Boolean")
			}
			options.indent = v.flag
		case "skipNullOn":
			switch v.text {
			case "objects":
				options.skipObjectNulls = true
			case "arrays":
				options.skipListNulls = true
			case "everywhere":
				options.skipObjectNulls, options.skipListNulls = true, true
			default:
				return options, gapf("unsupported JSON skipNullOn value %q", v.text)
			}
		case "encoding":
		default:
			return options, gapf("unsupported JSON writer option %q", k)
		}
	}
	return options, nil
}

func writeJSON(out *limitedOutput, v value, f format) error {
	config, err := jsonOptions(f)
	if err != nil {
		return err
	}
	writer := jsonValueWriter{out: out, config: config}
	return writer.write(v, 0)
}

type jsonValueWriter struct {
	dw     bool
	out    *limitedOutput
	config jsonFormatting
	nodes  int
}

func (w *jsonValueWriter) put(text string) error {
	_, err := w.out.WriteString(text)
	return err
}

func (w *jsonValueWriter) quoted(text string) error {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(text); err != nil {
		return err
	}
	quoted := bytes.TrimSuffix(buf.Bytes(), []byte{'\n'})
	if w.dw {
		// Both keys and values are DataWeave source literals.
		quoted = bytes.ReplaceAll(quoted, []byte("$"), []byte(`\$`))
	}
	_, err := w.out.Write(quoted)
	return err
}

func (w *jsonValueWriter) separator(depth, count int, list bool) error {
	if count > 0 {
		comma := ","
		if list && w.dw {
			comma = ", "
		}
		if err := w.put(comma); err != nil {
			return err
		}
	}
	if w.config.indent {
		return w.put("\n" + strings.Repeat("  ", depth))
	}
	return nil
}

func (w *jsonValueWriter) close(depth, count int, token string) error {
	if w.config.indent && (count > 0 || !w.dw) {
		if count == 0 {
			if err := w.separator(depth+1, 0, false); err != nil {
				return err
			}
		}
		if err := w.put("\n" + strings.Repeat("  ", depth)); err != nil {
			return err
		}
	}
	return w.put(token)
}

func (w *jsonValueWriter) write(v value, depth int) error {
	w.nodes++
	if depth > maxDepth || w.nodes > maxNodes {
		return outputLimit()
	}
	switch v.kind {
	case "null":
		return w.put("null")
	case "boolean":
		if v.flag {
			return w.put("true")
		}
		return w.put("false")
	case "integer", "long", "decimal":
		text, err := jsonNumber(v.text)
		if err != nil {
			return err
		}
		return w.put(text)
	case "string", "key", "type", "date", "datetime", "time", "period", "blob":
		if w.dw && (evalIsTemporal(v) || v.kind == "period") {
			return w.put("|" + v.text + "|")
		}
		return w.quoted(v.text)
	case "list", "query-list":
		if err := w.put("["); err != nil {
			return err
		}
		count := 0
		for _, item := range v.items {
			if item.kind == "null" && w.config.skipListNulls {
				continue
			}
			if err := w.separator(depth+1, count, true); err != nil {
				return err
			}
			if err := w.write(item, depth+1); err != nil {
				return err
			}
			count++
		}
		return w.close(depth, count, "]")
	case "map", "object":
		if err := w.put("{"); err != nil {
			return err
		}
		count := 0
		for _, item := range v.fields {
			if item.value.kind == "null" && w.config.skipObjectNulls {
				continue
			}
			if err := w.separator(depth+1, count, false); err != nil {
				return err
			}
			if w.dw && dwIdentifier.MatchString(item.name) {
				if err := w.put(item.name); err != nil {
					return err
				}
			} else if err := w.quoted(item.name); err != nil {
				return err
			}
			if err := w.put(": "); err != nil {
				return err
			}
			if err := w.write(item.value, depth+1); err != nil {
				return err
			}
			count++
		}
		return w.close(depth, count, "}")
	default:
		return fmt.Errorf("cannot write %s as JSON", v.kind)
	}
}

var dwIdentifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

var decimalJSONPattern = regexp.MustCompile(`^([+-]?)([0-9]*)(\.[0-9]*)?([eE][+-]?[0-9]+)?$`)

func jsonNumber(text string) (string, error) {
	match := decimalJSONPattern.FindStringSubmatch(text)
	if match == nil || match[2] == "" && len(match[3]) < 2 {
		return "", fmt.Errorf("invalid DataWeave number for JSON output")
	}
	integral := strings.TrimLeft(match[2], "0")
	if integral == "" {
		integral = "0"
	}
	sign := ""
	if match[1] == "-" {
		sign = "-"
	}
	fraction := match[3]
	if fraction == "." {
		fraction = ""
	}
	return sign + integral + fraction + match[4], nil
}
