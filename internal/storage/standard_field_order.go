package storage

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"io"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/project"
)

// The packed describe catalog sorts fields for deterministic hashing. Keep the
// original describe sequence separately so FIELDS(STANDARD) can preserve it
// without decoding the broad catalog or loading unrelated field metadata.
//
//go:generate python3 ../../scripts/generate-standard-field-order.py
//go:embed standard_field_order.tsv.gz
var standardFieldOrderGZIP []byte

//go:embed standard_rest_field_order.tsv.gz
var standardRESTFieldOrderGZIP []byte

var standardFieldOrder = sync.OnceValue(func() map[string]string {
	return loadStandardFieldOrder(standardFieldOrderGZIP)
})

var standardRESTFieldOrder = sync.OnceValue(func() map[string]string {
	return loadStandardFieldOrder(standardRESTFieldOrderGZIP)
})

// VisitStandardFields preserves the field sequence in the owned describe
// catalog. Query FIELDS(STANDARD) JSON uses that sequence, filtered to fields
// available in the active schema; no additional catalog fields are selected.
func VisitStandardFields(objectName string, visit func(string)) bool {
	canonical, ok := standardDescribeCatalogCanonicalName(objectName)
	if !ok {
		return false
	}
	fields, found := standardFieldOrder()[canonical]
	visitFieldOrder(fields, visit)
	return found
}

// AppendOrderedStandardFields appends the selected schema fields in describe
// order, followed by any fields absent from the catalog in their input order.
func AppendOrderedStandardFields(dst []string, objectName string, selected []string) []string {
	remaining := make(map[string]bool, len(selected))
	for _, name := range selected {
		remaining[name] = true
	}
	VisitStandardFields(objectName, func(name string) {
		if remaining[name] {
			dst = append(dst, name)
			delete(remaining, name)
		}
	})
	for _, name := range selected {
		if remaining[name] {
			dst = append(dst, name)
		}
	}
	return dst
}

// VisitStandardRESTDescribeFields visits the versioned REST sequence for the
// captured org profile, falling back to the default REST sequence if present.
func VisitStandardRESTDescribeFields(objectName, api string, features []string, visit func(string)) {
	features = project.WithoutDeveloperOrdersShape(features)
	orders := standardRESTFieldOrder()
	profile := "P0"
	if len(features) != 0 {
		profile = orders["profile/"+canonicalFeatureSignature(features)]
		if profile == "" {
			profile, _ = StandardAPI68DescribeProfile(features)
			if profile == "" && hasCanonicalFeature(features, "OrdersEnabled") {
				// The captured PU order can use the legacy signature.
				profile, _ = StandardDescribeCaptureProfile(features)
			}
		}
	}
	key := api + "/" + objectName
	fields, found := orders[profile+"/"+key]
	if !found {
		fields = orders[key]
	}
	visitFieldOrder(fields, visit)
}

func visitFieldOrder(fields string, visit func(string)) {
	for fields != "" {
		var field string
		field, fields, _ = strings.Cut(fields, ",")
		visit(field)
	}
}

func loadStandardFieldOrder(compressed []byte) map[string]string {
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil
	}
	defer reader.Close()
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil
	}
	remaining := string(data)
	orders := make(map[string]string, strings.Count(remaining, "\n"))
	for remaining != "" {
		var line string
		line, remaining, _ = strings.Cut(remaining, "\n")
		object, fields, found := strings.Cut(line, "\t")
		if !found || object == "" {
			return nil
		}
		orders[object] = fields
	}
	return orders
}
