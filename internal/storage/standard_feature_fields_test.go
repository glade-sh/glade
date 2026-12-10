package storage

import (
	"encoding/csv"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
)

type featureFieldRow struct {
	object, field string
	groups        [][]string
	since, until  string
	bits          string
	developer     string
}

func loadFeatureFieldRows(t *testing.T) []featureFieldRow {
	t.Helper()
	file, err := os.Open("testdata/standard_feature_fields/feature_fields.tsv")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true
	records, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var rows []featureFieldRow
	for _, record := range records[1:] {
		row := featureFieldRow{object: record[0], field: record[1], since: record[3], until: record[4], bits: record[6], developer: record[7]}
		if record[2] != "-" {
			for _, group := range strings.Split(record[2], "|") {
				row.groups = append(row.groups, strings.Split(group, "+"))
			}
		}
		rows = append(rows, row)
	}
	return rows
}

func definitionHasField(definition ObjectDefinition, field string) bool {
	_, ok := ResolveFieldName(definition, "", field)
	return ok
}

// NATIVE the fields are described only by scratch orgs with the listed feature groups
// internal/storage/testdata/standard_feature_fields/feature_fields.tsv anonymous 62.0 67.0
// Fields in the "-" group are described by an Enterprise org with no feature.
// The per-API membership is TestStandardFeatureFieldVersionsFollowCaptures.
func TestStandardFeatureFieldsFollowOrgFeatures(t *testing.T) {
	rows := loadFeatureFieldRows(t)
	if len(rows) < 500 {
		t.Fatalf("evidence has %d rows", len(rows))
	}
	byObject := map[string][]featureFieldRow{}
	for _, row := range rows {
		byObject[row.object] = append(byObject[row.object], row)
	}
	objects := make([]string, 0, len(byObject))
	for object := range byObject {
		objects = append(objects, object)
	}
	sort.Strings(objects)
	gated := 0
	for _, object := range objects {
		group := byObject[object]
		definition := ObjectDefinition{APIName: object}
		EnsureStandardObjectFieldsForFeatures(&definition, nil)
		seen := map[string]bool{}
		var featureSets [][]string
		for _, row := range group {
			if len(row.groups) == 0 {
				if !definitionHasField(definition, row.field) {
					t.Errorf("%s.%s is described with no feature but is missing from the baseline", object, row.field)
				}
				continue
			}
			gated++
			if definitionHasField(definition, row.field) {
				t.Errorf("%s.%s is feature-enabled but present in the no-feature baseline", object, row.field)
			}
			for _, features := range row.groups {
				key := strings.Join(features, "+")
				if !seen[key] {
					seen[key] = true
					featureSets = append(featureSets, features)
				}
			}
		}
		for _, features := range featureSets {
			definition := ObjectDefinition{APIName: object}
			EnsureStandardObjectFieldsForFeatures(&definition, features)
			for _, row := range group {
				present := definitionHasField(definition, row.field)
				want := len(row.groups) == 0
				for _, enabling := range row.groups {
					if strings.Join(enabling, "+") == strings.Join(features, "+") {
						want = true
					}
				}
				if want && !present {
					t.Errorf("%s.%s is missing with features %v", object, row.field, features)
				}
			}
		}
		// Returning to the baseline removes the generated fields again.
		for _, features := range featureSets {
			EnsureStandardObjectFieldsForFeatures(&definition, features)
		}
		EnsureStandardObjectFieldsForFeatures(&definition, nil)
		for _, row := range group {
			if len(row.groups) != 0 && definitionHasField(definition, row.field) {
				t.Errorf("%s.%s stays after returning to the baseline", object, row.field)
			}
		}
		if StandardObjectFieldsNeedWrite(definition) {
			t.Errorf("%s: steady-state overlay requests repair", object)
		}
	}
	if gated < 500 {
		t.Fatalf("only %d feature-enabled rows", gated)
	}
}

// An unknown org shape (no scratch definition) keeps the earlier field list: a
// feature-enabled field is not added, but a constructor still accepts its name.
// A feature that does not enable the field does not add it.
func TestStandardFeatureFieldsUnknownShapeAndOtherFeatures(t *testing.T) {
	rows := loadFeatureFieldRows(t)
	var sample featureFieldRow
	for _, row := range rows {
		if len(row.groups) == 1 && len(row.groups[0]) == 1 && row.groups[0][0] == "OrderManagement" && row.object == "ShippingCarrierMethod" {
			sample = row
			break
		}
	}
	if sample.field == "" {
		t.Fatal("no ShippingCarrierMethod OrderManagement row in the evidence")
	}
	definition := ObjectDefinition{APIName: sample.object}
	EnsureStandardObjectFieldsForFeatures(&definition, []string{"LiveAgent"})
	if definitionHasField(definition, sample.field) {
		t.Fatalf("%s.%s must stay absent with an unrelated feature", sample.object, sample.field)
	}
	unknown := ObjectDefinition{APIName: sample.object}
	EnsureStandardObjectFieldsForFeatures(&unknown, []string{project.UnspecifiedStandardFieldShape})
	if definitionHasField(unknown, sample.field) {
		t.Fatalf("%s.%s must stay out of an unknown org shape", sample.object, sample.field)
	}
	if !StandardObjectConstructorFieldAllowedForFeatures(sample.object, sample.field, []string{project.UnspecifiedStandardFieldShape}, ObjectDefinition{APIName: sample.object, Fields: map[string]Field{}}) {
		t.Fatalf("%s.%s must stay constructible for an unknown org shape", sample.object, sample.field)
	}
	if !StandardObjectConstructorFieldAllowedForFeatures(sample.object, sample.field, []string{"OrderManagement"}, ObjectDefinition{APIName: sample.object, Fields: map[string]Field{}}) {
		t.Fatal("constructor must accept the field with its feature")
	}
	if StandardObjectConstructorFieldAllowedForFeatures(sample.object, sample.field, []string{"LiveAgent"}, ObjectDefinition{APIName: sample.object, Fields: map[string]Field{}}) {
		t.Fatal("constructor must reject the field without its feature")
	}
}

// The REST fixture records 19 version bits per field. These rows describe
// REST membership and are not a source of Apex field-version behavior.
func TestStandardFeatureFieldVersionEvidenceIsWellFormed(t *testing.T) {
	for _, row := range loadFeatureFieldRows(t) {
		if len(row.bits) != 19 || strings.Trim(row.bits, "01") != "" {
			t.Fatalf("%s.%s: invalid version bits %q", row.object, row.field, row.bits)
		}
		first := strings.IndexByte(row.bits, '1')
		if first < 0 || strconv.Itoa(50+first)+".0" != row.since {
			t.Fatalf("%s.%s: since %s does not match %s", row.object, row.field, row.since, row.bits)
		}
	}
}

// NATIVE each alternative-group field is described at an API version by at least one of its groups exactly where its union bit is set
// internal/storage/testdata/standard_feature_fields/feature_fields.tsv anonymous 50.0 68.0
// The capture kept only the union, so every enabling group follows it: a set
// bit must never be omitted and a clear bit is absence in every group.
func TestRESTDescribeAlternativeFeatureFieldMatrix(t *testing.T) {
	type shape struct{ object, group string }
	definitions := map[shape]ObjectDefinition{}
	fields, present, absent := 0, 0, 0
	for _, row := range loadFeatureFieldRows(t) {
		if len(row.groups) < 2 {
			continue
		}
		fields++
		present += strings.Count(row.bits, "1")
		absent += strings.Count(row.bits, "0")
		if !strings.HasSuffix(row.bits, "1") {
			t.Errorf("%s.%s has no v68.0 presence", row.object, row.field)
		}
		for _, features := range row.groups {
			key := shape{row.object, strings.Join(features, "+")}
			def, ok := definitions[key]
			if !ok {
				def = ObjectDefinition{APIName: row.object}
				EnsureStandardObjectFieldsForFeatures(&def, features)
				definitions[key] = def
			}
			if !definitionHasField(def, row.field) {
				t.Errorf("%s.%s is missing from the %s definition", row.object, row.field, key.group)
				continue
			}
			for offset, bit := range row.bits {
				api := strconv.Itoa(50+offset) + ".0"
				visible := StandardRESTDescribeFieldVisible(row.object, row.field, api)
				if want := bit == '1'; visible != want {
					t.Errorf("%s.%s %s v%s visible = %v, want native union %v", row.object, row.field, key.group, api, visible, want)
				}
			}
		}
	}
	// Pin the evidence totals so a dropped row or mask cannot pass silently.
	if fields != 106 || present != 1393 || absent != 621 {
		t.Errorf("alternative-group evidence = %d fields, %d present, %d absent; want 106, 1393, 621", fields, present, absent)
	}
}

func firstGroup(row featureFieldRow) []string {
	if len(row.groups) == 0 {
		return []string{"no feature"}
	}
	return row.groups[0]
}

// NATIVE a plain Developer-edition org describes 148 of the 153 baseline fields and
// lacks the five PermissionsViewProductLimits fields
// internal/storage/testdata/standard_feature_fields/feature_fields.tsv anonymous 50.0 51.0 52.0 53.0 54.0 55.0 56.0 57.0 58.0 59.0 60.0 61.0 62.0 63.0 64.0 65.0 66.0 67.0 68.0
// The developer column is "1" or "0" for the no-feature rows.
func TestStandardFeatureFieldsFollowEdition(t *testing.T) {
	shape := []string{project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape}
	present, absent := 0, 0
	byObject := map[string][]featureFieldRow{}
	for _, row := range loadFeatureFieldRows(t) {
		if len(row.groups) == 0 {
			byObject[row.object] = append(byObject[row.object], row)
		}
	}
	for object, rows := range byObject {
		developer := ObjectDefinition{APIName: object}
		EnsureStandardObjectFieldsForFeatures(&developer, shape)
		enterprise := ObjectDefinition{APIName: object}
		EnsureStandardObjectFieldsForFeatures(&enterprise, nil)
		for _, row := range rows {
			if !definitionHasField(enterprise, row.field) {
				t.Errorf("%s.%s missing from the Enterprise shape", object, row.field)
			}
			has := definitionHasField(developer, row.field)
			switch row.developer {
			case "1":
				present++
				if !has {
					t.Errorf("%s.%s must be in the plain Developer shape", object, row.field)
				}
			case "0":
				absent++
				if has {
					t.Errorf("%s.%s must stay out of the plain Developer shape", object, row.field)
				}
			default:
				t.Errorf("%s.%s has developer=%q", object, row.field, row.developer)
			}
		}
	}
	if present != 148 || absent != 5 {
		t.Fatalf("Developer split %d present, %d absent; want 148 and 5", present, absent)
	}
}

// NATIVE these nine picklists return their full value lists, bound to the slot by the
// reviewed-labels pairs, from their first API version
// internal/storage/testdata/standard_feature_fields/reviewed_labels/DigitalLending.json.gz anonymous 67.0
// The value counts are the native describe's.
func TestStandardFeatureFieldPicklistsKeepFullValueLists(t *testing.T) {
	var native struct {
		Describes map[string]standardDescribeObject `json:"describes"`
	}
	readGzipJSONFile(t, "testdata/standard_feature_fields/describes.json.gz", &native)
	rows := map[string]featureFieldRow{}
	for _, row := range loadFeatureFieldRows(t) {
		rows[row.object+"."+row.field] = row
	}
	cases := []struct {
		object, field string
		values        int
		features      []string
	}{
		{"Asset", "ConsequenceOfFailure", 5, []string{"DigitalLending"}},
		{"Asset", "DigitalAssetStatus", 4, []string{"DigitalLending"}},
		{"AuthSession", "LoginSubType", 24, nil},
		{"FlowRecordVersion", "AccessType", 2, nil},
		{"ListEmail", "SentVia", 4, []string{"Pardot"}},
		{"LoginAsEvent", "PolicyOutcome", 23, []string{"EventLogFile"}},
		{"Product2", "ConfigureDuringSale", 2, []string{"DigitalLending"}},
		{"ProductCatalog", "CatalogType", 2, []string{"DigitalLending"}},
		{"Waitlist", "Type", 2, []string{"HealthCloud"}},
	}
	for _, c := range cases {
		_, ok := rows[c.object+"."+c.field]
		if !ok {
			t.Fatalf("%s.%s has no evidence row", c.object, c.field)
		}
		var captured []standardDescribePicklistValue
		for _, field := range native.Describes[c.object].Fields {
			if field.Name == c.field {
				captured = field.PicklistValues
			}
		}
		if len(captured) != c.values {
			t.Fatalf("%s.%s stores %d captured values, want %d", c.object, c.field, len(captured), c.values)
		}
		definition := ObjectDefinition{APIName: c.object}
		EnsureStandardObjectFieldsForFeatures(&definition, c.features)
		name, found := ResolveFieldName(definition, "", c.field)
		if !found {
			t.Fatalf("%s.%s missing with features %v", c.object, c.field, c.features)
		}
		got := definition.Fields[name].PicklistValues
		if len(got) != c.values {
			t.Errorf("%s.%s has %d picklist values, want %d", c.object, c.field, len(got), c.values)
			continue
		}
		// Compare the ordered values, labels and active flags recorded by the feature describe.
		for i, want := range captured {
			entry := got[i]
			if entry.Value != want.Value || entry.Label != want.Label || entry.Active != want.Active {
				t.Errorf("%s.%s[%d] = (%q, %q, %t), want (%q, %q, %t)",
					c.object, c.field, i, entry.Value, entry.Label, entry.Active, want.Value, want.Label, want.Active)
			}
		}
	}
}
