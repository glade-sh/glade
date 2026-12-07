package storage

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"io"
	"strings"
	"sync"
)

// Each row comes from one V2 describe member. Keep references in catalog
// order and check target availability against the installed schema when
// building the plan. Other field metadata still comes from the member. Each row carries its source
// member's SHA-256 so a separately refreshed catalog can use the V2 fallback.
//
//go:generate python3 ../../scripts/generate-standard-overlay-facets.py
//go:embed standard_overlay_facets.tsv.gz
var packedOverlayFacets []byte

type overlayFacets struct {
	References []Field
	Currency   []string
}

// Index the rows once. Decode only the objects whose overlay is checked.
var overlayFacetRows = sync.OnceValue(func() map[string]string {
	stream, err := gzip.NewReader(bytes.NewReader(packedOverlayFacets))
	if err != nil {
		return nil
	}
	defer stream.Close()
	data, err := io.ReadAll(stream)
	if err != nil {
		return nil
	}
	rows := make(map[string]string)
	for line := range strings.Lines(string(data)) {
		name, value, ok := strings.Cut(line, "\t")
		if !ok {
			return nil
		}
		rows[name] = value
	}
	return rows
})

func catalogOverlayFacets(object string) (overlayFacets, bool) {
	if !standardDescribeCatalogV2RawProductionCache.packedOverlayFacets {
		return overlayFacets{}, false
	}
	entry, ok := lookupStandardDescribeCatalogV2Index(standardDescribeCatalogV2Index, object)
	if !ok {
		return overlayFacets{}, false
	}
	row, ok := overlayFacetRows()[entry.Name]
	if !ok {
		return overlayFacets{}, false
	}
	digest, payload, ok := strings.Cut(row, "\t")
	var expected [2 * len(entry.SHA256)]byte
	hex.Encode(expected[:], entry.SHA256[:])
	if !ok || digest != string(expected[:]) {
		return overlayFacets{}, false
	}
	var facets overlayFacets
	if err := json.Unmarshal([]byte(payload), &facets); err != nil {
		return overlayFacets{}, false
	}
	return facets, true
}
