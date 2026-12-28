package dwgo

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"maps"
	"mime"
	"mime/multipart"
	"strings"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/dataweave"
)

func formatMediaType(f format) (string, error) {
	media, params, err := mime.ParseMediaType(f.mime)
	if err != nil {
		return "", fmt.Errorf("invalid DataWeave format %q", f.mime)
	}
	for _, charset := range []string{params["charset"], f.options["encoding"].text} {
		if charset != "" && !strings.EqualFold(charset, "UTF-8") && !strings.EqualFold(charset, "UTF8") {
			return "", gapf("unsupported DataWeave charset %q", charset)
		}
	}
	return media, nil
}

func readBoundInput(input dataweave.Input, f format) (value, error) {
	if input.Typed != nil {
		return readBoundTyped(*input.Typed, f)
	}
	if input.Blob {
		media := ""
		if f.mime != "" {
			var err error
			media, err = formatMediaType(f)
			if err != nil {
				return value{}, err
			}
		}
		switch media {
		case "", "application/apex", "application/java", "application/octet-stream":
			return value{kind: "blob", class: "Blob", text: base64.StdEncoding.EncodeToString(input.Data)}, nil
		}
	}
	if input.MIMEType != "" {
		f.mime = input.MIMEType
	}
	return readFormatValue(input.Data, f, true)
}

func readBoundTyped(input dataweave.TypedValue, f format) (value, error) {
	if input.Kind != "blob" || f.mime == "" {
		return fromTyped(input), nil
	}
	media, err := formatMediaType(f)
	if err != nil {
		return value{}, err
	}
	switch media {
	case "application/apex", "application/java", "application/octet-stream":
		return fromTyped(input), nil
	}
	// Blob inputs can hold serialized documents such as CSV and JSON.
	// An explicit format still reads the original bytes as that document.
	data, err := base64.StdEncoding.Strict().DecodeString(input.Text)
	if err != nil {
		return value{}, fmt.Errorf("invalid DataWeave Blob: %w", err)
	}
	return readFormatValue(data, f, true)
}

func readFormat(data []byte, f format) (value, error) {
	return readFormatValue(data, f, false)
}

func readFormatValue(data []byte, f format, bound bool) (value, error) {
	if len(data) > dataweave.MaxPayloadBytes {
		return value{}, gapf("DataWeave input exceeds byte limit")
	}
	if f.mime == "" {
		f.mime = "text/plain"
	}
	media, err := formatMediaType(f)
	if err != nil {
		return value{}, err
	}
	if media == "application/apex" || media == "application/java" {
		if !bound {
			return value{}, &dataweave.HostError{Kind: "typed-input", Detail: "Apex reader requires an explicitly bound host input"}
		}
		// Raw host bindings carry text. The Apex protocol handles typed values.
		return value{kind: "string", text: strings.ToValidUTF8(string(data), "\uFFFD")}, nil
	}
	if media == "application/octet-stream" {
		return value{kind: "blob", text: base64.StdEncoding.EncodeToString(data)}, nil
	}
	if media == "multipart/form-data" {
		f, err = multipartFormat(f, false)
		if err != nil {
			return value{}, err
		}
		return readMultipart(data, f)
	}
	if !utf8.Valid(data) {
		return value{}, fmt.Errorf("DataWeave input is not valid UTF-8")
	}
	switch media {
	case "application/json":
		return readJSON(data)
	case "application/x-www-form-urlencoded":
		return readURLEncoded(data, f)
	case "text/x-java-properties":
		return readProperties(data, f)
	case "application/csv", "text/csv":
		return readCSV(data, f)
	case "application/xml", "text/xml":
		return readXML(data, f)
	case "text/plain":
		return value{kind: "string", text: string(data)}, nil
	default:
		return value{}, &gapError{err: fmt.Errorf("unsupported DataWeave input format %s", media), recoverable: !bound}
	}
}

func writeFormat(v value, f format) ([]byte, error) {
	media, err := formatMediaType(f)
	if err != nil {
		return nil, err
	}
	var out limitedOutput
	switch media {
	case "application/yaml", "application/dw":
		if len(f.options) != 0 {
			return nil, gapf("unsupported %s writer options", media)
		}
		if media == "application/yaml" {
			err = writeYAML(&out, v)
		} else {
			writer := jsonValueWriter{out: &out, config: jsonFormatting{indent: true}, dw: true}
			err = writer.write(v, 0)
		}
	case "application/json":
		err = writeJSON(&out, v, f)
	case "application/x-www-form-urlencoded":
		err = writeURLEncoded(&out, v, f)
	case "text/x-java-properties":
		err = writeProperties(&out, v, f)
	case "multipart/form-data":
		f, err = multipartFormat(f, true)
		if err == nil {
			err = writeMultipart(&out, v, f)
		}
	case "application/csv", "text/csv":
		err = writeCSV(&out, v, f)
	case "application/xml", "text/xml":
		err = writeXML(&out, v, f)
	case "text/plain":
		var text string
		text, err = scalarText(v)
		if err == nil {
			_, err = out.WriteString(text)
		}
	case "application/octet-stream":
		if v.kind != "blob" {
			return nil, fmt.Errorf("application/octet-stream output needs a Binary value")
		}
		decoder := base64.NewDecoder(base64.StdEncoding.Strict(), strings.NewReader(v.text))
		_, err = io.Copy(&out, decoder)
	case "application/java":
		return nil, unsupportedOutput()
	case "application/xlsx":
		// Salesforce exposes this writer rejection as a script error.
		return nil, fmt.Errorf("Unknown content type `%s`", media)
	default:
		return nil, gapf("Unknown content type `%s`", media)
	}
	if out.exceeded {
		return nil, outputLimit()
	}
	if err != nil {
		return nil, err
	}
	return out.buf.Bytes(), nil
}

// Supply the MIME parameter when the source or input media type carries one.
func multipartFormat(f format, writing bool) (format, error) {
	_, params, err := mime.ParseMediaType(f.mime)
	if err != nil {
		return f, fmt.Errorf("invalid multipart MIME type")
	}
	boundary := params["boundary"]
	if option, exists := f.options["boundary"]; exists {
		if boundary != "" && (option.kind != "string" || option.text != boundary) {
			return f, fmt.Errorf("conflicting multipart boundary values")
		}
		return f, nil
	}
	if boundary == "" && writing {
		boundary = multipart.NewWriter(io.Discard).Boundary()
	}
	if boundary != "" {
		f.options = maps.Clone(f.options)
		if f.options == nil {
			f.options = make(map[string]value, 1)
		}
		f.options["boundary"] = value{kind: "string", text: boundary}
	}
	return f, nil
}

func scalarText(v value) (string, error) {
	switch v.kind {
	case "null":
		return "", nil
	case "boolean":
		if v.flag {
			return "true", nil
		}
		return "false", nil
	case "integer", "long", "decimal", "string", "key", "type", "date", "datetime", "time", "period", "blob":
		return v.text, nil
	default:
		return "", fmt.Errorf("cannot write %s as a scalar value", v.kind)
	}
}

func unsupportedOutput() *dataweave.HostError {
	return &dataweave.HostError{Kind: "unsupported-output-format", Detail: "DataWeave application/java output is unavailable in Glade"}
}

func outputLimit() *dataweave.HostError {
	return &dataweave.HostError{Kind: "output-limit", Detail: "DataWeave result exceeds byte limit"}
}

type limitedOutput struct {
	buf      bytes.Buffer
	exceeded bool
}

func (w *limitedOutput) Write(data []byte) (int, error) {
	if len(data) > dataweave.MaxPayloadBytes-w.buf.Len() {
		w.exceeded = true
		return 0, outputLimit()
	}
	return w.buf.Write(data)
}

func (w *limitedOutput) WriteString(data string) (int, error) {
	if len(data) > dataweave.MaxPayloadBytes-w.buf.Len() {
		w.exceeded = true
		return 0, outputLimit()
	}
	return w.buf.WriteString(data)
}
