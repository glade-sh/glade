package testutil

import (
	"bytes"
	"fmt"
	"os"
)

// ReadNativeTSVForAPI selects an API from a native capture. It preserves
// the remaining columns byte for byte, including observation payloads.
func ReadNativeTSVForAPI(path, api string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	header, body, ok := bytes.Cut(data, []byte("\n"))
	columns, found := bytes.CutPrefix(header, []byte("source_api\t"))
	if !ok || !found {
		return nil, fmt.Errorf("%s: missing source_api header", path)
	}
	var result bytes.Buffer
	result.Write(columns)
	result.WriteByte('\n')
	count := 0
	for line := range bytes.SplitSeq(bytes.TrimSuffix(body, []byte("\n")), []byte("\n")) {
		version, fields, ok := bytes.Cut(line, []byte("\t"))
		if !ok {
			return nil, fmt.Errorf("%s: missing versioned row columns", path)
		}
		if string(version) == api {
			result.Write(fields)
			result.WriteByte('\n')
			count++
		}
	}
	if count == 0 {
		return nil, fmt.Errorf("%s: no observations for source API %s", path, api)
	}
	return result.Bytes(), nil
}
