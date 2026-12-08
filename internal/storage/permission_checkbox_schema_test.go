package storage

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestPermissionSetCheckboxSchemaPreservesDescribeDefaults(t *testing.T) {
	describe, found, err := lookupStandardDescribeCatalogV2("PermissionSet")
	if err != nil || !found {
		t.Fatalf("PermissionSet describe: found=%v error=%v", found, err)
	}
	definition, found := StandardObjectDefinition("PermissionSet")
	if !found {
		t.Fatal("PermissionSet definition missing")
	}
	nonDefaultedCount := 0
	checked := 0
	for _, raw := range describe.Fields {
		if raw.Type != "boolean" || !strings.HasPrefix(raw.Name, "Permissions") || raw.Createable == nil || !*raw.Createable {
			continue
		}
		if raw.Nillable != nil && !*raw.Nillable && raw.DefaultedOnCreate != nil && !*raw.DefaultedOnCreate && raw.DefaultValue == nil {
			nonDefaultedCount++
		}
		field, found := definition.Fields[raw.Name]
		// This check does not broaden the runtime's field availability.
		if !found {
			continue
		}
		checked++
		if field.Type != FieldBoolean {
			t.Fatalf("writable checkbox missing: %s", raw.Name)
		}
		if field.Required {
			t.Fatalf("omitted checkbox is not a required input: %s", raw.Name)
		}
		if field.DefaultValue != describeField(raw).DefaultValue {
			t.Errorf("%s changed its native describe default value", raw.Name)
		}
		for _, facet := range []struct {
			name          string
			native, local *bool
		}{
			{"nillable", raw.Nillable, field.Nillable},
			{"createable", raw.Createable, field.Createable},
			{"defaultedOnCreate", raw.DefaultedOnCreate, field.DefaultedOnCreate},
		} {
			if (facet.native == nil) != (facet.local == nil) || facet.native != nil && *facet.native != *facet.local {
				t.Errorf("%s.%s changed native describe facet", raw.Name, facet.name)
			}
		}
		if raw.Nillable != nil && !*raw.Nillable && raw.DefaultedOnCreate != nil && !*raw.DefaultedOnCreate && raw.DefaultValue == nil {
			if field.DefaultValue != "" {
				t.Errorf("%s acquired an invented describe default: %q", raw.Name, field.DefaultValue)
			}
		}
	}
	if checked == 0 {
		t.Fatal("no visible writable checkbox metadata checked")
	}
	// 571 rows before the feature-enabled and baseline permission fields joined
	// the catalog (testdata/standard_feature_fields).
	if nonDefaultedCount != 718 {
		t.Fatalf("owned non-defaulted writable checkbox rows: %d, want 718", nonDefaultedCount)
	}
	name, found := definition.Fields["Name"]
	if !found || !name.Required {
		t.Fatal("PermissionSet.Name must remain required")
	}
	checkbox := definition.Fields["PermissionsApiEnabled"]
	checkbox.Required = true
	checkbox.Nillable = nil
	checkbox.DefaultedOnCreate = nil
	definition.Fields["PermissionsApiEnabled"] = checkbox
	if !RefreshStandardObjectFieldOverlay(&definition) {
		t.Fatal("stale permission checkbox metadata was not refreshed")
	}
	checkbox = definition.Fields["PermissionsApiEnabled"]
	if checkbox.Required || checkbox.Nillable == nil || *checkbox.Nillable || checkbox.DefaultedOnCreate == nil || *checkbox.DefaultedOnCreate {
		t.Fatalf("refreshed checkbox metadata = %#v", checkbox)
	}
	if RefreshStandardObjectFieldOverlay(&definition) {
		t.Fatal("unchanged permission checkbox metadata needs another refresh")
	}
	activation := definition.Fields["HasActivationRequired"]
	value, hasDefault := DefaultValueForField(activation)
	if !hasDefault || value.Kind != ValueBoolean || value.Boolean {
		t.Fatalf("generic captured activation default changed: %+v", activation)
	}
}

func TestPermissionSetCheckboxSchemaLeavesOtherBooleanInputs(t *testing.T) {
	field := Field{APIName: "HasActivationRequired", Type: FieldBoolean, Required: true, DefaultValue: "true"}
	definition := ObjectDefinition{APIName: "PermissionSet", Fields: map[string]Field{"HasActivationRequired": field}}
	applyPermissionSetCheckboxSchema(&definition)
	if !reflect.DeepEqual(definition.Fields["HasActivationRequired"], field) || permissionSetCheckboxSchemaNeedsRepair(definition) {
		t.Fatal("permission checkbox repair changed another Boolean input")
	}
}

func TestObjectPermissionCheckboxFacetsPreserveSparseInputs(t *testing.T) {
	definition, found := StandardObjectDefinition("ObjectPermissions")
	if !found {
		t.Fatal("ObjectPermissions definition missing")
	}
	describe, found, err := lookupStandardDescribeCatalogV2("ObjectPermissions")
	if err != nil || !found {
		t.Fatalf("ObjectPermissions describe: found=%v error=%v", found, err)
	}
	checked := 0
	for _, captured := range describe.Fields {
		if captured.Type != "boolean" {
			continue
		}
		field, exists := definition.Fields[captured.Name]
		if !exists || field.Required || !reflect.DeepEqual(field.Nillable, captured.Nillable) || !reflect.DeepEqual(field.Createable, captured.Createable) {
			t.Fatalf("sparse checkbox facets changed: %s %+v", captured.Name, field)
		}
		checked++
	}
	if checked != 7 {
		t.Fatalf("owned ObjectPermissions checkbox shapes: %d, want 7", checked)
	}
	field := definition.Fields["PermissionsEdit"]
	field.Nillable = nil
	definition.Fields["PermissionsEdit"] = field
	if !RefreshStandardObjectFieldOverlay(&definition) {
		t.Fatal("stale object permission checkbox metadata was not refreshed")
	}
	field = definition.Fields["PermissionsEdit"]
	if field.Required || field.Nillable == nil || *field.Nillable || RefreshStandardObjectFieldOverlay(&definition) {
		t.Fatal("object permission checkbox repair did not stabilize")
	}
	field.Required = true
	definition.Fields["PermissionsEdit"] = field
	applyObjectPermissionCheckboxFacets(&definition)
	if !definition.Fields["PermissionsEdit"].Required || objectPermissionCheckboxSchemaNeedsRepair(definition) {
		t.Fatal("explicit object permission requiredness was changed or marked stale")
	}
}

// A partial PermissionSet still probes the full checkbox catalog. Compare the
// enrichment pass to scanning for each checkbox on the same runner.
func TestPermissionSetCheckboxEnrichmentAvoidsRepeatedFieldScans(t *testing.T) {
	const permissionName = "PermissionsApiEnabled"
	definition := ObjectDefinition{
		APIName: "PermissionSet",
		Fields: map[string]Field{
			permissionName: {APIName: permissionName, Type: FieldBoolean, Required: true},
		},
	}
	for i := range 2048 {
		name := fmt.Sprintf("SYNTHETIC%04d__C", i)
		definition.Fields[name] = Field{APIName: name, Type: FieldString}
	}
	describe, found, err := lookupStandardDescribeFieldsV2(definition.APIName)
	if err != nil || !found {
		t.Fatalf("PermissionSet describe: found=%v error=%v", found, err)
	}
	var names []string
	for _, captured := range describe.Fields {
		if captured.Type == "boolean" && strings.HasPrefix(captured.Name, "Permissions") {
			names = append(names, captured.Name)
		}
	}
	if len(names) < 32 {
		t.Fatalf("fixture needs repeated missing-field probes, got %d checkbox names", len(names))
	}
	applyPermissionSetCheckboxSchema(&definition)
	if checkbox := definition.Fields[permissionName]; checkbox.Required || checkbox.Nillable == nil || checkbox.DefaultedOnCreate == nil {
		t.Fatalf("permission checkbox was not enriched: %+v", checkbox)
	}

	reference := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			for _, name := range names {
				ResolveFieldName(definition, "", name)
			}
		}
	})
	actual := testing.Benchmark(func(b *testing.B) {
		for b.Loop() {
			applyPermissionSetCheckboxSchema(&definition)
		}
	})
	t.Logf("enrichment %d ns, field-by-field scan %d ns", actual.NsPerOp(), reference.NsPerOp())
	if actual.NsPerOp()*2 >= reference.NsPerOp() {
		t.Fatalf("enrichment still repeats missing-field scans: %d ns vs %d ns", actual.NsPerOp(), reference.NsPerOp())
	}
}

// Omit only the requested checkboxes and warm the remaining facets.
func almostCompletePermissionSet(tb testing.TB, missing int) ObjectDefinition {
	tb.Helper()
	describe, found, err := lookupStandardDescribeFieldsV2("PermissionSet")
	if err != nil || !found {
		tb.Fatalf("PermissionSet describe: found=%v error=%v", found, err)
	}
	definition := ObjectDefinition{APIName: "PermissionSet", Fields: make(map[string]Field)}
	omitted := 0
	for _, captured := range describe.Fields {
		if omitted < missing && captured.Type == "boolean" && strings.HasPrefix(captured.Name, "Permissions") {
			omitted++
			continue
		}
		definition.Fields[captured.Name] = describeField(captured)
	}
	applyPermissionSetCheckboxSchema(&definition)
	if omitted != missing || len(definition.Fields) != len(describe.Fields)-missing || permissionSetCheckboxSchemaNeedsRepair(definition) {
		tb.Fatalf("expected an up-to-date definition with %d omitted checkboxes", missing)
	}
	return definition
}

func TestNearlyCompletePermissionSetLookupAllocations(t *testing.T) {
	definition := almostCompletePermissionSet(t, 4)
	if n := testing.AllocsPerRun(10, func() { permissionSetCheckboxSchemaNeedsRepair(definition) }); n != 0 {
		t.Errorf("repair check allocated %g times", n)
	}
	if n := testing.AllocsPerRun(10, func() { applyPermissionSetCheckboxSchema(&definition) }); n != 0 {
		t.Errorf("enrichment allocated %g times", n)
	}
}

// Time the two-miss pass against the cost of a complete pass plus two
// direct scans on the same runner. Both routes use warmed checkbox facets.
func TestNearlyCompletePermissionSetTwoMissCost(t *testing.T) {
	partial := almostCompletePermissionSet(t, 2)
	complete := almostCompletePermissionSet(t, 0)
	var missing []string
	for name := range complete.Fields {
		if _, ok := partial.Fields[name]; !ok {
			missing = append(missing, name)
		}
	}
	for _, tc := range []struct {
		name string
		run  func(*ObjectDefinition)
	}{
		{"repair", func(d *ObjectDefinition) { permissionSetCheckboxSchemaNeedsRepair(*d) }},
		{"enrich", applyPermissionSetCheckboxSchema},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reference := func() {
				tc.run(&complete)
				for _, name := range missing {
					ResolveFieldName(partial, "", name)
				}
			}
			actual := func() { tc.run(&partial) }
			measure := func(run func()) time.Duration {
				start := time.Now()
				for range 64 {
					run()
				}
				return time.Since(start)
			}

			// Pair nearby batches to sample the same load, alternating which
			// runs first. A scheduling delay in one pair cannot set the median.
			var ratios [21]float64
			for i := range ratios {
				var actualTime, referenceTime time.Duration
				if i%2 == 0 {
					actualTime = measure(actual)
					referenceTime = measure(reference)
				} else {
					referenceTime = measure(reference)
					actualTime = measure(actual)
				}
				ratios[i] = float64(actualTime) / float64(referenceTime)
			}
			slices.Sort(ratios[:])
			if median := ratios[len(ratios)/2]; median > 1.10 {
				t.Errorf("two-miss pass took %.1f%% of the complete pass plus two scans, budget 110%%", 100*median)
			}
		})
	}
}

func BenchmarkNearlyCompletePermissionSetCheckboxSchema(b *testing.B) {
	for _, missing := range []int{2, 4} {
		definition := almostCompletePermissionSet(b, missing)
		b.Run(fmt.Sprintf("missing=%d", missing), func(b *testing.B) {
			b.Run("repair", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					permissionSetCheckboxSchemaNeedsRepair(definition)
				}
			})
			b.Run("enrich", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					applyPermissionSetCheckboxSchema(&definition)
				}
			})
		})
	}
}
