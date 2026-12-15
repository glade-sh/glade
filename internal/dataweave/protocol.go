package dataweave

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"unicode/utf8"
)

const protocolVersion uint32 = 6
const responseUnsupportedEngineError byte = 3

// Serve reads one length-bounded request from the host and writes one response.
// All engine state is scoped to that request.
func Serve(ctx context.Context, input io.Reader, output io.Writer, execute func(context.Context, Request) (Result, error)) error {
	raw, err := io.ReadAll(io.LimitReader(input, maxFieldBytes+1))
	if err != nil {
		return err
	}
	if len(raw) > maxFieldBytes {
		return errors.New("DataWeave request exceeds byte limit")
	}
	request, err := decodeRequest(raw)
	if err != nil {
		return err
	}
	result, engineError := execute(ctx, request)
	return writeResult(output, result, engineError)
}

func decodeRequest(raw []byte) (Request, error) {
	var req Request
	in := bytes.NewReader(raw)
	var version uint32
	if err := binary.Read(in, binary.BigEndian, &version); err != nil || version != protocolVersion {
		return req, errors.New("invalid DataWeave request protocol version")
	}
	readText := func() (string, error) {
		data, err := readField(in)
		if err != nil {
			return "", err
		}
		if !utf8.Valid(data) {
			return "", errors.New("invalid UTF-8 DataWeave request metadata")
		}
		return string(data), nil
	}
	readCount := func() (int, error) {
		var n uint32
		if err := binary.Read(in, binary.BigEndian, &n); err != nil || n > 1024 {
			return 0, errors.New("invalid DataWeave request item count")
		}
		return int(n), nil
	}
	readMetadata := func(fields ...*string) error {
		for _, field := range fields {
			text, err := readText()
			if err != nil {
				return err
			}
			*field = text
		}
		return nil
	}
	if err := readMetadata(&req.Name, &req.Source, &req.APIVersion); err != nil {
		return req, err
	}
	n, err := readCount()
	if err != nil {
		return req, err
	}
	req.Inputs = make(map[string]Input, n)
	for range n {
		var name string
		var input Input
		if err := readMetadata(&name, &input.MIMEType); err != nil {
			return req, err
		}
		if _, duplicate := req.Inputs[name]; name == "" || duplicate {
			return req, errors.New("invalid or duplicate DataWeave input name")
		}
		mode, err := in.ReadByte()
		if err != nil || mode > 2 {
			return req, errors.New("invalid DataWeave input mode")
		}
		data, err := readField(in)
		if err != nil {
			return req, err
		}
		if mode != 1 {
			input.Blob = mode == 2
			if input.Blob && input.MIMEType != "" {
				return req, errors.New("Blob input cannot specify MIME metadata")
			}
			input.Data = data
		} else {
			if input.MIMEType != "" {
				return req, errors.New("typed DataWeave input has raw MIME metadata")
			}
			typed, err := decodeTyped(data)
			if err != nil {
				return req, err
			}
			input.Typed = &typed
		}
		req.Inputs[name] = input
	}
	n, err = readCount()
	if err != nil {
		return req, err
	}
	req.Modules = make(map[string]Module, n)
	for range n {
		var name string
		var module Module
		if err := readMetadata(&name, &module.Name, &module.Namespace, &module.APIVersion, &module.Source); err != nil {
			return req, err
		}
		if _, duplicate := req.Modules[name]; name == "" || module.Name == "" || duplicate {
			return req, errors.New("invalid or duplicate DataWeave project module")
		}
		req.Modules[name] = module
	}
	if in.Len() != 0 {
		return req, errors.New("trailing DataWeave request bytes")
	}
	return req, nil
}

func writeResult(out io.Writer, result Result, err error) error {
	var status byte
	var fields [][]byte
	var engine *EngineError
	var host *HostError
	switch {
	case errors.As(err, &host):
		status, fields = 2, [][]byte{[]byte(host.Kind), []byte(host.Detail)}
	case errors.As(err, &engine):
		status = 1
		if engine.Unsupported {
			status = responseUnsupportedEngineError
		}
		fields = [][]byte{[]byte(engine.Phase), []byte(engine.Type), []byte(engine.Message)}
	case err != nil:
		return err
	default:
		data := result.Data
		if result.Typed != nil {
			data, err = encodeTyped(*result.Typed)
			if err != nil {
				return writeResult(out, Result{}, &HostError{Kind: "typed-output", Detail: "DataWeave typed output could not be encoded"})
			}
		}
		if len(data) > maxFieldBytes {
			return writeResult(out, Result{}, &HostError{Kind: "output-limit", Detail: "DataWeave result exceeds byte limit"})
		}
		fields = [][]byte{[]byte(result.MIMEType), []byte(result.Charset), data}
	}
	if _, err := out.Write([]byte{status}); err != nil {
		return err
	}
	for _, field := range fields {
		if err := writeField(out, field); err != nil {
			return fmt.Errorf("write DataWeave response: %w", err)
		}
	}
	return nil
}
