package dwgo

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/textproto"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/dataweave"
)

const (
	multipartMaxParts   = 1000
	multipartMaxHeaders = 10000 // Match the standard MIME reader's default per-part limit.
)

func multipartBoundary(f format, reading bool) (string, error) {
	for name := range f.options {
		if name != "boundary" && !(reading && name == "defaultContentType") {
			return "", gapf("unsupported multipart option %q", name)
		}
	}
	// The caller resolves the boundary so the MIME metadata and wire body agree.
	boundary := f.options["boundary"]
	if boundary.kind != "string" || boundary.text == "" {
		return "", fmt.Errorf("multipart boundary must be a nonempty String")
	}
	if err := new(multipart.Writer).SetBoundary(boundary.text); err != nil {
		return "", err
	}
	return boundary.text, nil
}

func readMultipart(data []byte, f format) (value, error) {
	if len(data) > dataweave.MaxPayloadBytes {
		return value{}, gapf("multipart input exceeds byte limit")
	}
	boundary, err := multipartBoundary(f, true)
	if err != nil {
		return value{}, err
	}
	defaultType := "application/octet-stream"
	if option, ok := f.options["defaultContentType"]; ok {
		if option.kind != "string" {
			return value{}, fmt.Errorf("multipart defaultContentType must be a MIME type String")
		}
		defaultType = option.text
		if _, err := multipartPartFormat(defaultType); err != nil {
			return value{}, fmt.Errorf("multipart defaultContentType: %w", err)
		}
	}
	result := value{kind: "map"}
	if start := multipartBoundaryLine(data, boundary, true); start > 0 {
		preamble := bytes.TrimSuffix(bytes.TrimSuffix(data[:start], []byte("\n")), []byte("\r"))
		if !utf8.Valid(preamble) {
			return value{}, fmt.Errorf("multipart preamble is not valid UTF-8")
		}
		if len(preamble) != 0 {
			result.fields = append(result.fields, field{name: "preamble", value: evalText(string(preamble))})
		}
	}
	reader := multipart.NewReader(bytes.NewReader(data), boundary)
	parts := value{kind: "map"}
	remaining := maxNodes - 2 - len(result.fields)
	for {
		part, err := reader.NextRawPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return value{}, fmt.Errorf("read multipart: %w", err)
		}
		if len(parts.fields) == multipartMaxParts {
			return value{}, gapf("multipart part limit exceeded (%d)", multipartMaxParts)
		}
		item, err := readMultipartPart(part, defaultType)
		if err != nil {
			return value{}, fmt.Errorf("multipart part %d: %w", len(parts.fields)+1, err)
		}
		if !multipartCountNodes(item.value, 2, &remaining) {
			return value{}, gapf("multipart input exceeds structure limit")
		}
		parts.fields = append(parts.fields, item)
	}
	result.fields = append(result.fields, field{name: "parts", value: parts})
	return result, nil
}

func readMultipartPart(part *multipart.Part, defaultType string) (field, error) {
	var name string
	headers := value{kind: "map"}
	keys := make([]string, 0, len(part.Header))
	for key := range part.Header {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	contentType := defaultType
	for _, key := range keys {
		values := part.Header[key]
		if multipartSingletonHeader(key) && len(values) != 1 {
			return field{}, fmt.Errorf("multipart header %s must appear once", key)
		}
		for _, text := range values {
			header := evalText(text)
			switch key {
			case "Content-Disposition":
				subtype, params, err := mime.ParseMediaType(text)
				if err != nil || strings.Contains(subtype, "/") {
					return field{}, fmt.Errorf("invalid multipart Content-Disposition")
				}
				if _, exists := params["subtype"]; exists {
					return field{}, fmt.Errorf("multipart Content-Disposition parameter subtype is reserved")
				}
				name = params["name"]
				header = value{kind: "map"}
				for _, key := range []string{"name", "filename"} {
					if parameter, exists := params[key]; exists {
						header.fields = append(header.fields, field{name: key, value: evalText(parameter)})
						delete(params, key)
					}
				}
				header.fields = append(header.fields, field{name: "subtype", value: evalText(subtype)})
				paramKeys := make([]string, 0, len(params))
				for param := range params {
					paramKeys = append(paramKeys, param)
				}
				sort.Strings(paramKeys)
				for _, param := range paramKeys {
					header.fields = append(header.fields, field{name: param, value: evalText(params[param])})
				}
			case "Content-Type":
				contentType = text
			}
			headers.fields = append(headers.fields, field{name: key, value: header})
		}
	}
	partFormat, err := multipartPartFormat(contentType)
	if err != nil {
		return field{}, err
	}
	body, err := io.ReadAll(part)
	if err != nil {
		return field{}, err
	}
	var content value
	if partFormat.mime == "" || multipartEncoded(part.Header) {
		content = value{kind: "blob", text: base64.StdEncoding.EncodeToString(body)}
	} else {
		content, err = readFormat(body, partFormat)
		if err != nil {
			return field{}, err
		}
	}
	return field{name: name, value: value{kind: "map", fields: []field{
		{name: "headers", value: headers}, {name: "content", value: content},
	}}}, nil
}

// An empty format means the media type remains opaque Binary, including nested multipart bodies.
func multipartPartFormat(contentType string) (format, error) {
	if len(contentType) > dataweave.MaxPayloadBytes {
		return format{}, gapf("multipart Content-Type exceeds byte limit")
	}
	media, params, err := mime.ParseMediaType(contentType)
	if err != nil || !strings.Contains(media, "/") {
		return format{}, fmt.Errorf("invalid multipart Content-Type")
	}
	switch media {
	case "application/json", "application/xml", "text/xml", "text/plain":
		return format{mime: contentType}, nil
	case "application/csv", "text/csv":
		f := format{mime: contentType}
		if separator, ok := params["separator"]; ok {
			f.options = map[string]value{"separator": evalText(separator)}
		}
		return f, nil
	default:
		return format{}, nil
	}
}

func multipartSingletonHeader(name string) bool {
	return name == "Content-Disposition" || name == "Content-Type" || name == "Content-Transfer-Encoding"
}

func multipartEncoded(headers textproto.MIMEHeader) bool {
	switch strings.ToLower(headers.Get("Content-Transfer-Encoding")) {
	case "", "7bit", "8bit", "binary":
		return false
	default:
		return true
	}
}

func multipartCountNodes(v value, depth int, remaining *int) bool {
	if depth > maxDepth || *remaining <= 0 {
		return false
	}
	*remaining -= 1
	for _, item := range v.items {
		if !multipartCountNodes(item, depth+1, remaining) {
			return false
		}
	}
	for _, member := range v.fields {
		if !multipartCountNodes(member.value, depth+1, remaining) || len(member.attrs) > *remaining {
			return false
		}
		*remaining -= len(member.attrs)
	}
	return true
}

func writeMultipart(out io.Writer, v value, f format) error {
	boundary, err := multipartBoundary(f, false)
	if err != nil {
		return err
	}
	document, err := multipartObject(v, "parts", "preamble")
	if err != nil {
		return err
	}
	parts := document["parts"]
	if !evalIsObject(parts) {
		return fmt.Errorf("multipart output requires a parts Object")
	}
	if len(parts.fields) > multipartMaxParts {
		return gapf("multipart part limit exceeded (%d)", multipartMaxParts)
	}
	bounded := &multipartOutput{out: out, remaining: dataweave.MaxPayloadBytes}
	writer := multipart.NewWriter(bounded)
	if err := writer.SetBoundary(boundary); err != nil {
		return err
	}
	if preamble, exists := document["preamble"]; exists {
		if preamble.kind != "string" || !utf8.ValidString(preamble.text) {
			return fmt.Errorf("multipart preamble must be a UTF-8 String")
		}
		if len(preamble.text) > bounded.remaining {
			return outputLimit()
		}
		if multipartBoundaryLine([]byte(preamble.text), boundary, true) >= 0 {
			return fmt.Errorf("multipart preamble contains the boundary")
		}
		if preamble.text != "" {
			if _, err := io.WriteString(bounded, preamble.text); err != nil {
				return err
			}
			// Close supplies the leading CRLF itself when there are no parts.
			if len(parts.fields) != 0 {
				if _, err := io.WriteString(bounded, "\r\n"); err != nil {
					return err
				}
			}
		}
	}
	for index, part := range parts.fields {
		if err := writeMultipartPart(writer, part, bounded.remaining); err != nil {
			return fmt.Errorf("multipart part %d: %w", index+1, err)
		}
	}
	return writer.Close()
}

func writeMultipartPart(writer *multipart.Writer, part field, remaining int) error {
	members, err := multipartObject(part.value, "content", "headers")
	if err != nil {
		return err
	}
	content, exists := members["content"]
	if !exists {
		return fmt.Errorf("multipart part requires content")
	}
	headers, err := writeMultipartHeaders(members["headers"], part.name, remaining)
	if err != nil {
		return err
	}
	body, err := multipartPartBytes(content, headers, remaining)
	if err != nil {
		return err
	}
	if len(body) > remaining {
		return outputLimit()
	}
	if multipartBoundaryLine(body, writer.Boundary(), false) >= 0 {
		return fmt.Errorf("multipart content contains the boundary")
	}
	partWriter, err := writer.CreatePart(headers)
	if err != nil {
		return err
	}
	_, err = partWriter.Write(body)
	return err
}

func multipartObject(v value, first, second string) (map[string]value, error) {
	if !evalIsObject(v) {
		return nil, fmt.Errorf("multipart output expects an Object with %s and optional %s", first, second)
	}
	result := make(map[string]value, 2)
	for _, member := range v.fields {
		if member.name != first && member.name != second {
			return nil, gapf("unsupported multipart member %q", member.name)
		}
		if _, exists := result[member.name]; exists {
			return nil, fmt.Errorf("duplicate multipart member %q", member.name)
		}
		result[member.name] = member.value
	}
	return result, nil
}

func writeMultipartHeaders(v value, partName string, remaining int) (textproto.MIMEHeader, error) {
	if v.kind != "" && !evalIsObject(v) {
		return nil, fmt.Errorf("multipart headers must be an Object")
	}
	if len(v.fields) > multipartMaxHeaders {
		return nil, gapf("multipart header limit exceeded (%d)", multipartMaxHeaders)
	}
	headers := make(textproto.MIMEHeader)
	for _, header := range v.fields {
		key := textproto.CanonicalMIMEHeaderKey(header.name)
		if !multipartToken(key) {
			return nil, fmt.Errorf("invalid multipart header name")
		}
		if multipartSingletonHeader(key) && len(headers[key]) != 0 {
			return nil, fmt.Errorf("multipart header %s must appear once", key)
		}
		text := header.value.text
		if key == "Content-Disposition" {
			var err error
			text, err = writeMultipartDisposition(header.value, partName, remaining)
			if err != nil {
				return nil, err
			}
		} else if header.value.kind != "string" || !multipartHeaderText(text) {
			return nil, fmt.Errorf("invalid multipart header value for %s", key)
		}
		remaining -= len(key) + len(text) + len(": \r\n")
		if remaining < 0 {
			return nil, outputLimit()
		}
		headers.Add(key, text)
	}
	if len(headers["Content-Disposition"]) == 0 && partName != "" {
		if len(v.fields) == multipartMaxHeaders {
			return nil, gapf("multipart header limit exceeded (%d)", multipartMaxHeaders)
		}
		text, err := writeMultipartDisposition(value{kind: "map"}, partName, remaining)
		if err != nil {
			return nil, err
		}
		if len("Content-Disposition: \r\n")+len(text) > remaining {
			return nil, outputLimit()
		}
		headers.Set("Content-Disposition", text)
	}
	return headers, nil
}

func writeMultipartDisposition(v value, partName string, remaining int) (string, error) {
	if !evalIsObject(v) {
		return "", fmt.Errorf("multipart Content-Disposition must be an Object")
	}
	if len(v.fields) > maxNodes {
		return "", gapf("multipart Content-Disposition exceeds structure limit")
	}
	subtype := "form-data"
	params := make(map[string]string)
	seenSubtype := false
	for _, member := range v.fields {
		key := strings.ToLower(member.name)
		if !multipartToken(key) || strings.Contains(key, "*") || member.value.kind != "string" || !multipartHeaderText(member.value.text) {
			return "", fmt.Errorf("invalid multipart Content-Disposition member")
		}
		remaining -= len(key) + len(member.value.text)
		if remaining < 0 {
			return "", outputLimit()
		}
		if key == "subtype" {
			if seenSubtype || !multipartToken(member.value.text) {
				return "", fmt.Errorf("invalid multipart Content-Disposition subtype")
			}
			seenSubtype = true
			subtype = member.value.text
			continue
		}
		if _, exists := params[key]; exists {
			return "", fmt.Errorf("duplicate multipart Content-Disposition parameter %q", key)
		}
		params[key] = member.value.text
	}
	if _, exists := params["name"]; !exists && partName != "" {
		if len(partName) > remaining {
			return "", outputLimit()
		}
		if !multipartHeaderText(partName) {
			return "", fmt.Errorf("invalid multipart part name")
		}
		params["name"] = partName
	}
	return mime.FormatMediaType(subtype, params), nil
}

func multipartPartBytes(v value, headers textproto.MIMEHeader, remaining int) ([]byte, error) {
	var partFormat format
	if len(headers["Content-Type"]) != 0 {
		var err error
		partFormat, err = multipartPartFormat(headers.Get("Content-Type"))
		if err != nil {
			return nil, err
		}
	}
	if v.kind == "blob" {
		// Bound the allocation before decoding the shared base64 representation.
		if len(v.text) > base64.StdEncoding.EncodedLen(remaining) {
			return nil, outputLimit()
		}
		return base64.StdEncoding.Strict().DecodeString(v.text)
	}
	if multipartEncoded(headers) {
		return nil, fmt.Errorf("multipart transfer-encoded content must be Binary")
	}
	if partFormat.mime != "" {
		body, err := writeFormat(v, partFormat)
		if err == nil && !utf8.Valid(body) {
			return nil, fmt.Errorf("multipart content is not valid UTF-8")
		}
		return body, err
	}
	if len(headers["Content-Type"]) != 0 || v.kind != "string" || !utf8.ValidString(v.text) {
		return nil, fmt.Errorf("multipart content needs Binary or a supported Content-Type, or a UTF-8 String without Content-Type")
	}
	if len(v.text) > remaining {
		return nil, outputLimit()
	}
	return []byte(v.text), nil
}

func multipartToken(text string) bool {
	if text == "" {
		return false
	}
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c <= ' ' || c >= 127 || strings.ContainsRune(`()<>@,;:\"/[]?={}`, rune(c)) {
			return false
		}
	}
	return true
}

func multipartHeaderText(text string) bool {
	for i := 0; i < len(text); i++ {
		c := text[i]
		if (c < ' ' && c != '\t') || c == 127 {
			return false
		}
	}
	return true
}

// The standard reader consumes the preamble without exposing it. For input,
// find its first delimiter. For output, check prefixes that the reader could
// mistake for a delimiter in a body written with CRLF separators.
func multipartBoundaryLine(data []byte, boundary string, reading bool) int {
	marker := []byte("--" + boundary)
	for offset := 0; offset < len(data); {
		line, rest, found := bytes.Cut(data[offset:], []byte("\n"))
		if suffix, ok := bytes.CutPrefix(line, marker); ok {
			if reading {
				suffix, _ = bytes.CutPrefix(suffix, []byte("--"))
				suffix = bytes.TrimSuffix(suffix, []byte("\r"))
				if len(bytes.TrimRight(suffix, " \t")) == 0 {
					return offset
				}
			} else if (offset == 0 || offset > 1 && data[offset-2] == '\r') &&
				(len(suffix) == 0 || strings.ContainsRune("\r \t\n", rune(suffix[0])) || bytes.HasPrefix(suffix, []byte("--"))) {
				return offset
			}
		}
		if !found {
			break
		}
		offset = len(data) - len(rest)
	}
	return -1
}

type multipartOutput struct {
	out       io.Writer
	remaining int
}

func (w *multipartOutput) Write(data []byte) (int, error) {
	if len(data) > w.remaining {
		return 0, outputLimit()
	}
	n, err := w.out.Write(data)
	w.remaining -= n
	if n != len(data) && err == nil {
		return n, io.ErrShortWrite
	}
	return n, err
}
