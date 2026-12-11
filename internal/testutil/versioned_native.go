package testutil

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
)

// NativeCaptureAPIs lists the source versions of the post-launch recaptures.
func NativeCaptureAPIs() []string {
	apis := make([]string, 0, 19)
	for major := 50; major <= 68; major++ {
		apis = append(apis, fmt.Sprintf("%d.0", major))
	}
	return apis
}

// ReadVersionedNativeTable validates individual captures and, for the listed
// routes, also reads the independently collected source_api matrix. Where both
// collections observed a case, they must agree on every field.
func ReadVersionedNativeTable(nativeDir, api, route, header string, matrixRoutes ...string) ([]byte, error) {
	dir := "api" + strings.TrimSuffix(api, ".0")
	path := filepath.Join(nativeDir, "versioned", dir, route+".tsv")
	raw, err := os.ReadFile(path)
	var separate, matrix []string
	if err == nil {
		lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
		if len(lines) < 2 || lines[0] != "api\t"+header {
			return nil, fmt.Errorf("%s: invalid versioned header or empty capture", path)
		}
		separate = make([]string, 0, len(lines)-1)
		for i, line := range lines[1:] {
			version, row, ok := strings.Cut(line, "\t")
			if !ok || version != api {
				return nil, fmt.Errorf("%s:%d: incorrect API", path, i+2)
			}
			separate = append(separate, row)
		}
	} else {
		if !os.IsNotExist(err) || !slices.Contains(matrixRoutes, route) {
			return nil, err
		}
		// A per-API capture directory commits to supplying this route.
		if _, dirErr := os.Stat(filepath.Dir(path)); !os.IsNotExist(dirErr) {
			return nil, err
		}
	}
	if slices.Contains(matrixRoutes, route) {
		matrixPath := filepath.Join(nativeDir, route+"-versioned.tsv")
		capture, err := ReadNativeTSVForAPI(matrixPath, api)
		if err != nil {
			return nil, err
		}
		lines := strings.Split(strings.TrimSuffix(string(capture), "\n"), "\n")
		if len(lines) < 2 || lines[0] != header {
			return nil, fmt.Errorf("%s: unexpected capture header", matrixPath)
		}
		matrix = lines[1:]
	}
	rows := separate
	if rows == nil {
		rows = matrix
	}
	values, err := nativeTableValues(rows, header)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if separate != nil && matrix != nil {
		other, err := nativeTableValues(matrix, header)
		if err != nil || !reflect.DeepEqual(values, other) {
			return nil, fmt.Errorf("%s: independent native captures disagree", path)
		}
	}
	if api == "62.0" || api == "67.0" {
		legacy, err := os.ReadFile(filepath.Join(nativeDir, dir, route, "org.tsv"))
		if err != nil {
			return nil, err
		}
		baseline := strings.Split(strings.TrimSuffix(string(legacy), "\n"), "\n")
		if len(baseline) < 2 || baseline[0] != header {
			return nil, fmt.Errorf("%s: missing native control", path)
		}
		if separate != nil {
			current := slices.Clone(separate)
			slices.Sort(current)
			slices.Sort(baseline[1:])
			if !slices.Equal(baseline[1:], current) {
				return nil, fmt.Errorf("%s: recapture differs from original native observations", path)
			}
		}
		original, err := nativeTableValues(baseline[1:], header)
		if err != nil || !reflect.DeepEqual(values, original) {
			return nil, fmt.Errorf("%s: native control differs", path)
		}
	}
	return []byte(header + "\n" + strings.Join(rows, "\n") + "\n"), nil
}

func nativeTableValues(rows []string, header string) (map[string]string, error) {
	result := make(map[string]string, len(rows))
	columns := strings.Count(header, "\t") + 1
	for i, row := range rows {
		fields := strings.Split(row, "\t")
		if len(fields) != columns || len(fields) < 2 || fields[0] == "" {
			return nil, fmt.Errorf("row %d has incorrect width or case identifier", i+2)
		}
		if _, exists := result[fields[0]]; exists {
			return nil, fmt.Errorf("row %d repeats a case", i+2)
		}
		if strings.HasSuffix(header, "\tobservation") {
			last := len(fields) - 1
			if !json.Valid([]byte(fields[last])) {
				return nil, fmt.Errorf("row %d has invalid JSON", i+2)
			}
			var value any
			decoder := json.NewDecoder(strings.NewReader(fields[last]))
			decoder.UseNumber()
			if err := decoder.Decode(&value); err != nil {
				return nil, err
			}
			normalized, err := json.Marshal(value)
			if err != nil {
				return nil, err
			}
			fields[last] = string(normalized)
		}
		result[fields[0]] = strings.Join(fields[1:], "\t")
	}
	return result, nil
}

// ReadFlowRuntimeRecapture checks an anchored Flow table against its recapture
// at the same API. It returns the observed runtime rows in the original schema.
func ReadFlowRuntimeRecapture(originalPath string) ([]byte, error) {
	dir := filepath.Dir(originalPath)
	api := strings.TrimPrefix(filepath.Base(dir), "api") + ".0"
	original, err := os.ReadFile(originalPath)
	if err != nil {
		return nil, err
	}
	raw, err := ReadFlowCaptureObservations(filepath.Dir(dir), api)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(dir, "deployment-rejection.json")); !os.IsNotExist(err) {
		return nil, fmt.Errorf("%s: expected a successful deployment", dir)
	}
	const header = "context\tid\tobservation"
	before := strings.Split(strings.TrimSuffix(string(original), "\n"), "\n")
	after := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if before[0] != header || after[0] != "api\tcontext\tid\toutcome\tobservation" || len(before) != len(after) || len(after) < 2 {
		return nil, fmt.Errorf("%s: incomplete Flow recapture", dir)
	}
	legacy := make(map[string]any, len(before)-1)
	for _, line := range before[1:] {
		f := strings.Split(line, "\t")
		if len(f) != 3 {
			return nil, fmt.Errorf("%s: invalid original Flow row", originalPath)
		}
		key := f[0] + "\t" + f[1]
		if _, duplicate := legacy[key]; duplicate {
			return nil, fmt.Errorf("%s: repeated original row %s", originalPath, key)
		}
		var value any
		if err := json.Unmarshal([]byte(f[2]), &value); err != nil {
			return nil, err
		}
		legacy[key] = value
	}
	after[0] = header
	for i, line := range after[1:] {
		f := strings.Split(line, "\t")
		if len(f) != 5 || f[0] != api || f[3] != "runtime" {
			return nil, fmt.Errorf("%s: expected a runtime observation at %s", dir, api)
		}
		key := f[1] + "\t" + f[2]
		want, found := legacy[key]
		var value any
		if !found || json.Unmarshal([]byte(f[4]), &value) != nil || !reflect.DeepEqual(value, want) {
			return nil, fmt.Errorf("%s: Flow recapture differs for %s", dir, key)
		}
		delete(legacy, key)
		after[i+1] = key + "\t" + f[4]
	}
	return []byte(strings.Join(after, "\n") + "\n"), nil
}
