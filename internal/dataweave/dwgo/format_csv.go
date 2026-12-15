package dwgo

import (
	"bufio"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

type csvDialect struct {
	separator, quote, escape string
	header                   bool
}

func csvBoolOption(f format, name string, fallback bool) (bool, error) {
	option, exists := f.options[name]
	if !exists {
		return fallback, nil
	}
	if option.kind != "boolean" {
		return false, fmt.Errorf("CSV %s must be a Boolean", name)
	}
	return option.flag, nil
}

func csvFormatDialect(f format) (csvDialect, error) {
	dialect := csvDialect{separator: ",", quote: `"`, escape: `\`}
	for _, property := range []struct {
		name string
		dest *string
	}{{"separator", &dialect.separator}, {"quote", &dialect.quote}, {"escape", &dialect.escape}} {
		option, exists := f.options[property.name]
		if !exists {
			continue
		}
		if option.kind != "string" || !utf8.ValidString(option.text) ||
			utf8.RuneCountInString(option.text) != 1 || strings.ContainsAny(option.text, "\x00\r\n") {
			return csvDialect{}, fmt.Errorf("CSV %s must be one character other than NUL or a line break", property.name)
		}
		*property.dest = option.text
	}
	if dialect.separator == dialect.quote || dialect.separator == dialect.escape {
		return csvDialect{}, fmt.Errorf("CSV separator must differ from quote and escape")
	}
	var err error
	dialect.header, err = csvBoolOption(f, "header", true)
	return dialect, err
}

func readCSV(data []byte, f format) (value, error) {
	dialect, err := csvFormatDialect(f)
	if err != nil {
		return value{}, err
	}
	ignoreEmptyLine, err := csvBoolOption(f, "ignoreEmptyLine", true)
	if err != nil {
		return value{}, err
	}
	input := strings.TrimPrefix(string(data), "\uFEFF")
	result := value{kind: "list"}
	var header []string
	nodes := 1 // The result list.
	for rowNumber := 1; input != ""; rowNumber++ {
		if rowNumber > maxNodes {
			return value{}, csvInputLimit()
		}
		if newline := csvNewlineSize(input); newline != 0 && ignoreEmptyLine {
			input = input[newline:]
			continue
		}
		cells, rest, err := dialect.readRow(input, maxNodes-nodes-1)
		if err != nil {
			return value{}, fmt.Errorf("CSV row %d: %w", rowNumber, err)
		}
		input = rest
		width := len(cells)
		if dialect.header && header != nil {
			if width > len(header) {
				return value{}, fmt.Errorf("CSV row %d has %d fields, header has %d", rowNumber, width, len(header))
			}
			width = len(header)
		}
		nodes += 1 + width
		if nodes > maxNodes {
			return value{}, csvInputLimit()
		}
		if !dialect.header {
			row := value{kind: "list", items: make([]value, width)}
			for i, cell := range cells {
				row.items[i] = value{kind: "string", text: cell}
			}
			result.items = append(result.items, row)
		} else if header == nil {
			header = cells
		} else {
			row := value{kind: "map", fields: make([]field, width)}
			for i, name := range header {
				cell := value{kind: "string"}
				if i < len(cells) {
					cell.text = cells[i]
				}
				row.fields[i] = field{name: name, value: cell}
			}
			result.items = append(result.items, row)
		}
	}
	return result, nil
}

func csvInputLimit() error {
	return gapf("CSV input exceeds %d rows or nodes", maxNodes)
}

func csvNewlineSize(input string) int {
	if strings.HasPrefix(input, "\r\n") {
		return 2
	}
	if input != "" && (input[0] == '\r' || input[0] == '\n') {
		return 1
	}
	return 0
}

func (d csvDialect) readRow(input string, remaining int) ([]string, string, error) {
	var cells []string
	for len(cells) < remaining {
		cell, rest, err := d.readCell(input)
		if err != nil {
			return nil, "", err
		}
		cells = append(cells, cell)
		if next, ok := strings.CutPrefix(rest, d.separator); ok {
			input = next
			continue
		}
		if size := csvNewlineSize(rest); size != 0 || rest == "" {
			return cells, rest[size:], nil
		}
		return nil, "", fmt.Errorf("unexpected text after closing quote")
	}
	return nil, "", csvInputLimit()
}

func (d csvDialect) readCell(input string) (string, string, error) {
	input, quoted := strings.CutPrefix(input, d.quote)
	var cell strings.Builder
	for input != "" {
		if !quoted && (strings.HasPrefix(input, d.separator) || csvNewlineSize(input) != 0) {
			break
		}
		if rest, ok := strings.CutPrefix(input, d.escape); ok && d.escape != d.quote {
			_, size := utf8.DecodeRuneInString(rest)
			escaped := rest[:size]
			if escaped == d.quote || escaped == d.separator || escaped == d.escape {
				cell.WriteString(escaped)
				input = rest[size:]
				continue
			}
		}
		if rest, ok := strings.CutPrefix(input, d.quote); ok {
			if !quoted {
				return "", "", fmt.Errorf("quote inside an unquoted field")
			}
			if afterQuote, doubled := strings.CutPrefix(rest, d.quote); doubled {
				cell.WriteString(d.quote)
				input = afterQuote
				continue
			}
			return cell.String(), rest, nil
		}
		cell.WriteByte(input[0])
		input = input[1:]
	}
	if quoted {
		return "", "", fmt.Errorf("unterminated quoted field")
	}
	return cell.String(), input, nil
}

func writeCSV(out io.Writer, v value, f format) error {
	dialect, err := csvFormatDialect(f)
	if err != nil {
		return err
	}
	lineSeparator := "\n"
	if option, exists := f.options["lineSeparator"]; exists {
		if option.kind != "string" || option.text == "" {
			return fmt.Errorf("CSV lineSeparator must be a nonempty String")
		}
		lineSeparator = option.text
	}
	quoteHeader, err := csvBoolOption(f, "quoteHeader", false)
	if err != nil {
		return err
	}
	quoteValues, err := csvBoolOption(f, "quoteValues", false)
	if err != nil {
		return err
	}
	if v.kind != "list" && v.kind != "query-list" {
		return fmt.Errorf("CSV output requires an Array of rows")
	}
	if len(v.items) == 0 {
		return nil
	}

	// Route all writes through the caller's Write method and its output limit.
	writer := bufio.NewWriter(struct{ io.Writer }{out})
	var columns map[string][]int
	var header []string
	if dialect.header {
		first := v.items[0]
		if first.kind != "map" && first.kind != "object" {
			return fmt.Errorf("CSV output with a header requires Object rows")
		}
		columns = make(map[string][]int, len(first.fields))
		header = make([]string, len(first.fields))
		for i, item := range first.fields {
			columns[item.name] = append(columns[item.name], i)
			header[i] = item.name
		}
		if err := dialect.writeRow(writer, header, lineSeparator, quoteHeader); err != nil {
			return err
		}
	}
	for index, row := range v.items {
		cells, err := csvOutputCells(row, columns, len(header))
		if err != nil {
			return fmt.Errorf("CSV output row %d: %w", index+1, err)
		}
		if err := dialect.writeRow(writer, cells, lineSeparator, quoteValues); err != nil {
			return err
		}
	}
	return writer.Flush()
}

func csvOutputCells(row value, columns map[string][]int, width int) ([]string, error) {
	switch row.kind {
	case "list", "query-list":
		if columns != nil {
			return nil, fmt.Errorf("expected an Object row")
		}
		cells := make([]string, len(row.items))
		for i, item := range row.items {
			text, err := scalarText(item)
			if err != nil {
				return nil, err
			}
			cells[i] = text
		}
		return cells, nil
	case "map", "object":
		if columns == nil {
			width = len(row.fields)
		}
		cells := make([]string, width)
		used := make(map[string]int)
		for i, item := range row.fields {
			if columns != nil {
				positions, occurrence := columns[item.name], used[item.name]
				if occurrence >= len(positions) {
					return nil, fmt.Errorf("field %q has no matching header column", item.name)
				}
				i = positions[occurrence]
				used[item.name]++
			}
			text, err := scalarText(item.value)
			if err != nil {
				return nil, err
			}
			cells[i] = text
		}
		return cells, nil
	default:
		return nil, fmt.Errorf("expected an Object or Array row, got %s", row.kind)
	}
}

func (d csvDialect) writeRow(out *bufio.Writer, cells []string, lineSeparator string, quoteAll bool) error {
	for i, text := range cells {
		if i != 0 {
			if _, err := out.WriteString(d.separator); err != nil {
				return err
			}
		}
		quote := quoteAll || (len(cells) == 1 && text == "") ||
			strings.ContainsAny(text, d.separator+d.quote+d.escape+"\r\n") || strings.Contains(text, lineSeparator)
		if err := d.writeCell(out, text, quote); err != nil {
			return err
		}
	}
	_, err := out.WriteString(lineSeparator)
	return err
}

func (d csvDialect) writeCell(out *bufio.Writer, text string, quote bool) error {
	if !quote {
		_, err := out.WriteString(text)
		return err
	}
	if _, err := out.WriteString(d.quote); err != nil {
		return err
	}
	for {
		i := strings.IndexAny(text, d.quote+d.escape)
		if i < 0 {
			break
		}
		_, size := utf8.DecodeRuneInString(text[i:])
		if _, err := out.WriteString(text[:i]); err != nil {
			return err
		}
		if _, err := out.WriteString(d.escape); err != nil {
			return err
		}
		if _, err := out.WriteString(text[i : i+size]); err != nil {
			return err
		}
		text = text[i+size:]
	}
	if _, err := out.WriteString(text); err != nil {
		return err
	}
	_, err := out.WriteString(d.quote)
	return err
}
