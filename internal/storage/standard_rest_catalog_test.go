package storage

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

func TestStandardRESTCatalogIsolation(t *testing.T) {
	reader, err := gzip.NewReader(bytes.NewReader(standardFeatureDescribeData))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	var sections map[string]json.RawMessage
	if err := json.NewDecoder(reader).Decode(&sections); err != nil {
		t.Fatal(err)
	}
	if _, exists := sections["restCatalogs"]; exists {
		t.Fatal("Apex startup still decodes REST discovery catalogs")
	}

	file, err := os.Open("standard_rest_catalogs.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := reader.Reset(file); err != nil {
		t.Fatal(err)
	}
	var all map[string]map[string]RESTCatalogEntry
	if err := json.NewDecoder(reader).Decode(&all); err != nil {
		t.Fatal(err)
	}
	profiles := map[string][]string{
		"P0":  {project.StandardFieldEditionDeveloper},
		"P11": {project.StandardFieldEditionEnterprise},
		"PU":  standardDescribeDefinitionFeatures["PU"],
	}
	for _, api := range []string{"62.0", "67.0"} {
		for name, features := range profiles {
			want := all[name+"/"+api]
			if got := StandardRESTCatalog(features, api); len(want) == 0 || !reflect.DeepEqual(got, want) {
				t.Fatalf("catalog mismatch for %s/%s", name, api)
			}
		}
		if StandardRESTCatalog(nil, api) != nil || StandardRESTCatalog(standardDescribeDefinitionFeatures["P4"], api) != nil {
			t.Fatalf("unexpected catalog for unsupported profile at %s", api)
		}
	}
	if StandardRESTCatalog(profiles["P0"], "63.0") != nil {
		t.Fatal("unexpected catalog for unsupported version")
	}
}

func BenchmarkFeatureDescribeDecode(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		reader, err := gzip.NewReader(bytes.NewReader(standardFeatureDescribeData))
		if err != nil {
			b.Fatal(err)
		}
		var bundle standardFeatureDescribeBundle
		if err := json.NewDecoder(reader).Decode(&bundle); err != nil {
			b.Fatal(err)
		}
		if err := reader.Close(); err != nil {
			b.Fatal(err)
		}
		if len(bundle.Objects) == 0 {
			b.Fatal("empty feature catalog")
		}
	}
}
