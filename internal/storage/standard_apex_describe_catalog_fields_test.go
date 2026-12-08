package storage

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"reflect"
	"strings"
	"testing"
	"unicode"
)

// The lazy per-object decode must answer exactly what one eager decode of the
// whole catalog-field sidecar answers, and loading the feature describe
// sidecar must not carry the catalog fields any more.
func TestApexDescribeCatalogFieldsLazyDecodeMatchesEagerDecode(t *testing.T) {
	stream, err := gzip.NewReader(bytes.NewReader(apexDescribeCatalogFieldData))
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(stream)
	if err != nil {
		t.Fatal(err)
	}
	var eager map[string]map[string]standardDescribeField
	if err := json.Unmarshal(data, &eager); err != nil {
		t.Fatal(err)
	}
	if len(eager) == 0 {
		t.Fatal("catalog-field sidecar is empty")
	}
	for object, fields := range eager {
		if strings.IndexFunc(object, unicode.IsUpper) >= 0 {
			t.Fatalf("object key %q is not lowercase", object)
		}
		if got := apexDescribeCatalogFields(object); !reflect.DeepEqual(got, fields) {
			t.Fatalf("lazy catalog fields for %q differ from the eager decode", object)
		}
		for name, field := range fields {
			got, ok := CapturedApexDescribeField(strings.ToUpper(object), strings.ToUpper(name))
			if _, supplemented := loadStandardFeatureDescribes().ApexDescribeSupplements[object][name]; supplemented {
				continue
			}
			if !ok || !reflect.DeepEqual(got, describeField(field)) {
				t.Fatalf("CapturedApexDescribeField(%q, %q) differs from the catalog field", object, name)
			}
		}
	}
	if fields := apexDescribeCatalogFields("no such object"); fields != nil {
		t.Fatalf("unknown object returned %d fields", len(fields))
	}

	var retained int
	for _, raw := range apexDescribeCatalogFieldCache.objects {
		retained += len(raw)
	}
	if retained != 0 {
		t.Errorf("retained %d raw JSON bytes after decoding all %d objects, want 0", retained, len(eager))
	} else {
		t.Logf("retained %d raw JSON bytes after decoding all %d objects", retained, len(eager))
	}

	sidecar, err := gzip.NewReader(bytes.NewReader(standardFeatureDescribeData))
	if err != nil {
		t.Fatal(err)
	}
	var sections map[string]json.RawMessage
	if err := json.NewDecoder(sidecar).Decode(&sections); err != nil {
		t.Fatal(err)
	}
	if _, ok := sections["apexDescribeCatalogFields"]; ok {
		t.Fatal("feature describe sidecar still carries apexDescribeCatalogFields; every process would decode it at startup")
	}
}
