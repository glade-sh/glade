package storage

import "testing"

// An existing persisted overlay must be repaired even when its feature marker
// already matches. Rows: testdata/knowledge_entity_picklists/org.tsv:5,9.
func TestKnowledgePicklistPersistedOverlayRepair(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		t.Run(map[bool]string{false: "disabled", true: "enabled"}[enabled], func(t *testing.T) {
			var features []string
			if enabled {
				features = []string{"Knowledge", "KnowledgeEnabled"}
			}
			d := ObjectDefinition{APIName: "RecordType"}
			ensureKnowledgePicklistTestProjection(&d, features)
			d = d.Clone()
			name, ok := ResolveFieldName(d, "", "SobjectType")
			if !ok {
				t.Fatal("missing SobjectType")
			}
			field := d.Fields[name]
			var entries []PicklistValue
			for _, e := range field.PicklistValues {
				if e.Value != "Knowledge__kav" {
					entries = append(entries, e)
				}
			}
			if !enabled {
				entries = append(entries, PicklistValue{Value: "Knowledge__kav", Active: true})
			}
			field.PicklistValues = entries
			d.Fields[name] = field
			ensureKnowledgePicklistTestProjection(&d, features)
			found := false
			for _, e := range d.Fields[name].PicklistValues {
				if e.Value == "Knowledge__kav" {
					found = true
				}
			}
			if found != enabled {
				t.Fatalf("stale overlay: present=%t, want %t", found, enabled)
			}
		})
	}
}

// A license alone is not the enableKnowledge setting; the existing object
// availability contract requires KnowledgeEnabled.
func TestKnowledgePicklistLicenseAloneDoesNotEnable(t *testing.T) {
	d := ObjectDefinition{APIName: "ListView"}
	ensureKnowledgePicklistTestProjection(&d, []string{"Knowledge"})
	name, ok := ResolveFieldName(d, "", "SobjectType")
	if !ok {
		t.Fatal("missing SobjectType")
	}
	for _, e := range d.Fields[name].PicklistValues {
		if e.Value == "Knowledge__ka" || e.Value == "Knowledge__kav" {
			t.Fatalf("license-only shape lists %s", e.Value)
		}
	}
}

// The captured entry occurs once and is not the default (org.tsv:5).
func TestKnowledgePicklistStaleFacetsAndDuplicatesRepair(t *testing.T) {
	for _, mode := range []string{"default", "duplicate"} {
		t.Run(mode, func(t *testing.T) {
			d := ObjectDefinition{APIName: "RecordType"}
			ensureKnowledgePicklistTestProjection(&d, []string{"Knowledge", "KnowledgeEnabled"})
			d = d.Clone()
			name, ok := ResolveFieldName(d, "", "SobjectType")
			if !ok {
				t.Fatal("missing field")
			}
			field := d.Fields[name]
			for i, e := range field.PicklistValues {
				if e.Value == "Knowledge__kav" {
					if mode == "default" {
						field.PicklistValues[i].Default = true
					} else {
						field.PicklistValues = append(field.PicklistValues, e)
					}
					break
				}
			}
			d.Fields[name] = field
			ensureKnowledgePicklistTestProjection(&d, []string{"Knowledge", "KnowledgeEnabled"})
			seen := 0
			for _, e := range d.Fields[name].PicklistValues {
				if e.Value == "Knowledge__kav" {
					seen++
					if e.Default {
						t.Error("entry is default")
					}
				}
			}
			if seen != 1 {
				t.Fatalf("entries=%d, want 1", seen)
			}
		})
	}
}

// Feature names use the existing case-insensitive signature contract.
func TestKnowledgePicklistFeatureNamesIgnoreCase(t *testing.T) {
	d := ObjectDefinition{APIName: "ListView"}
	ensureKnowledgePicklistTestProjection(&d, []string{"knowledge", "knowledgeenabled"})
	name, ok := ResolveFieldName(d, "", "SobjectType")
	if !ok {
		t.Fatal("missing SobjectType")
	}
	for _, e := range d.Fields[name].PicklistValues {
		if e.Value == "Knowledge__kav" {
			return
		}
	}
	t.Fatal("enabled Knowledge entry missing for lower-case feature names")
}

func TestKnowledgePicklistFieldLookupAliases(t *testing.T) {
	for _, tc := range []struct {
		object, field string
		want          bool
	}{
		{"ListView", "SobjectType", true},
		{"listview", "sobjecttype", true},
		{"LISTVIEW", "ListView.SOBJECTTYPE", true},
		{"Macro", "StartingContext", true},
		{"ListView", "StartingContext", false},
		{"Other", "SobjectType", false},
		{"ListView", "ns__SobjectType", false},
	} {
		if got := StandardFeaturePicklistField(tc.object, tc.field); got != tc.want {
			t.Errorf("%q.%q: got %t, want %t", tc.object, tc.field, got, tc.want)
		}
	}
}

func TestKnowledgePicklistCanonicalKeys(t *testing.T) {
	for _, tc := range []struct {
		object, field, objectKey, fieldKey string
		want                               bool
	}{
		{"ListView", "SobjectType", "listview", "sobjecttype", true},
		{"listview", "sobjecttype", "listview", "sobjecttype", true},
		{"Macro", "StartingContext", "macro", "startingcontext", true},
		{"LISTVIEW", "SobjectType", "", "", false},
		{"ListView", "ListView.SobjectType", "", "", false},
		{"ListView", "ns__SobjectType", "", "", false},
		{"Other", "SobjectType", "", "", false},
	} {
		o, f, ok := StandardFeaturePicklistCanonicalKey(tc.object, tc.field)
		if o != tc.objectKey || f != tc.fieldKey || ok != tc.want {
			t.Errorf("%q.%q: got %q, %q, %t", tc.object, tc.field, o, f, ok)
		}
	}
}

func TestKnowledgePicklistDescribeRequiresOverlayMarker(t *testing.T) {
	field := Field{APIName: "SobjectType"}
	values := []PicklistValue{{Value: "Account", Label: "Account", Active: true}, {Value: "Knowledge__kav", Label: "Existing label", Active: true, Default: true}}
	for _, tc := range []struct {
		name     string
		metadata map[string]string
		want     int
	}{
		{"nil metadata", nil, 2},
		{"missing marker", map[string]string{"other": "value"}, 2},
		{"empty marker", map[string]string{standardFieldsOverlayMarker: ""}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := ObjectDefinition{APIName: "RecordType", Metadata: tc.metadata}
			got := StandardFeaturePicklistDescribeValues(d, field, values)
			if len(got) != tc.want || got[0] != values[0] || (tc.want == 2 && got[1] != values[1]) {
				t.Fatalf("got %v, want %d original entries", got, tc.want)
			}
		})
	}
}

// Anonymous Apex omits the Name.Type Knowledge entries in every captured shape,
// so only the REST projection adds them (knowledge_entity_picklists/org.tsv).
func TestKnowledgeRESTOnlyPicklistsStayOffApexProjection(t *testing.T) {
	d := ObjectDefinition{APIName: "Name"}
	ensureKnowledgePicklistTestProjection(&d, []string{"Knowledge", "KnowledgeEnabled"})
	name, ok := ResolveFieldName(d, "", "Type")
	if !ok {
		t.Fatal("missing Name.Type")
	}
	field := d.Fields[name]
	// A stored catalog entry retains its provenance for the VM's route-specific
	// filter. Only the REST helper may add these entries to an empty result.
	for _, v := range field.PicklistValues {
		if IsKnowledgeRESTOnlyTestValue(v.Value) && !CatalogKnowledgeArticleTypeEntry(v) {
			t.Fatalf("catalog entry %s lost its provenance", v.Value)
		}
	}
	for _, v := range StandardFeaturePicklistDescribeValues(d, field, nil) {
		if IsKnowledgeRESTOnlyTestValue(v.Value) {
			t.Fatalf("Apex projection added %s", v.Value)
		}
	}
	got := StandardKnowledgeRESTOnlyDescribeValues(d, field, nil, 67)
	found := 0
	for _, v := range got {
		if IsKnowledgeRESTOnlyTestValue(v.Value) {
			found++
		}
	}
	if found != 2 {
		t.Fatalf("REST projection lists %d Knowledge entries, want 2", found)
	}
}

func IsKnowledgeRESTOnlyTestValue(v string) bool {
	return v == "Knowledge__ka" || v == "Knowledge__kav"
}

// The REST-only null labels must not reach the Apex label helper: a legacy
// Name.Type Knowledge__kav entry keeps its label in anonymous Apex.
func TestKnowledgeNameTypeRESTOnlyNullLabelsStayOffApexHelper(t *testing.T) {
	d := ObjectDefinition{APIName: "Name"}
	ensureKnowledgePicklistTestProjection(&d, []string{"Knowledge", "KnowledgeEnabled"})
	name, _ := ResolveFieldName(d, "", "Type")
	field := d.Fields[name]
	if StandardPicklistLabelIsNull(d, field, "Knowledge__kav") {
		t.Fatal("Apex label helper reports a null label for Name.Type Knowledge__kav")
	}
	if !StandardKnowledgeRESTOnlyLabelIsNull(d, field, "Knowledge__kav", 67) {
		t.Fatal("REST helper lacks the captured null label")
	}
	existing := []PicklistValue{{Value: "Knowledge__kav", Label: "Legacy", Active: true}}
	for _, features := range [][]string{{"Knowledge", "KnowledgeEnabled"}, nil} {
		e := ObjectDefinition{APIName: "Name"}
		ensureKnowledgePicklistTestProjection(&e, features)
		got := StandardKnowledgeRESTOnlyDescribeValues(e, field, existing, 67)
		found := false
		for _, v := range got {
			if v.Value == "Knowledge__kav" {
				found = v.Label == "Legacy"
			}
		}
		if !found {
			t.Fatalf("features %v changed the existing entry: %v", features, got)
		}
	}
}
