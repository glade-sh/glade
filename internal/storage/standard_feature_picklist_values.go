package storage

import (
	_ "embed"
	"slices"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/project"
)

// standardFeaturePicklistValue records an entity entry on one of the seven
// picklists that agree across the captured Developer shapes and APIs 50-68.
// Other fields have route-specific or variable observations; see
// docs/native-evidence/knowledge_entity_picklists/native-run.md.
type standardFeaturePicklistValue struct {
	object, field, value, label string
	// nullLabel marks an entry whose captured label is null. The stored label
	// stays empty; StandardPicklistLabelIsNull reports the null to describe.
	nullLabel bool
	// legacy marks an entry the generated schema listed in every shape before
	// the gate existed. An unspecified shape keeps exactly those entries.
	legacy bool
}

//go:embed standard_feature_picklist_values.tsv
var standardFeaturePicklistValueData string

func parseStandardFeaturePicklistValues(data string) []standardFeaturePicklistValue {
	var rules []standardFeaturePicklistValue
	for _, line := range strings.Split(data, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cells := strings.Split(line, "\t")
		if len(cells) != 6 {
			panic("malformed standard feature picklist row: " + line)
		}
		rules = append(rules, standardFeaturePicklistValue{object: cells[0], field: cells[1], value: cells[2], label: cells[3], nullLabel: cells[4] == "null", legacy: cells[5] == "legacy"})
	}
	return rules
}

// StandardPicklistLabelIsNull reports whether Salesforce returns a null label
// for the standard feature-gated picklist entry. Entries without a captured
// null label keep the describe fallback of using the value.
func StandardPicklistLabelIsNull(definition ObjectDefinition, field Field, value string) bool {
	signature := definition.Metadata[standardFieldsOverlayMarker]
	if field.PicklistValuesConfigured || !standardFeaturePicklistValuesApply(signature) || !standardFeaturePicklistValuesEnabled(signature) {
		return false
	}
	for _, rule := range standardFeaturePicklists().values {
		if rule.nullLabel && stringsEqualFold(rule.object, definition.APIName) && stringsEqualFold(rule.field, field.APIName) && rule.value == value {
			return true
		}
	}
	return false
}

// StandardKnowledgeRESTOnlyLabelIsNull reports the captured null label of a
// REST-only Knowledge entry. Only the REST describe route uses it; the Apex
// routes keep StandardPicklistLabelIsNull.
func StandardKnowledgeRESTOnlyLabelIsNull(definition ObjectDefinition, field Field, value string, apiMajor int) bool {
	signature, marked := definition.Metadata[standardFieldsOverlayMarker]
	if field.PicklistValuesConfigured || !marked || !standardKnowledgeRESTOnlyValuesApply(definition, field, signature, apiMajor) {
		return false
	}
	for _, rule := range standardKnowledgeRESTOnlyValues {
		if rule.nullLabel && stringsEqualFold(rule.object, definition.APIName) && stringsEqualFold(rule.field, field.APIName) && rule.value == value {
			return true
		}
	}
	return false
}

// standardKnowledgeRESTOnlyValues are Knowledge entity entries captured only on
// the REST describe route (testdata/knowledge_entity_picklist_rest/org.tsv,
// APIs 50-68). The Knowledge-enabled Developer shape lists them and the control
// and currency shapes do not. These fields have no Apex capture, so the Apex
// routes do not project these rows. Name.Type is handled separately by the
// server because anonymous Apex omits it in every shape.
var standardKnowledgeRESTOnlyValues = []standardFeaturePicklistValue{
	{object: "Name", field: "Type", value: "Knowledge__ka", nullLabel: true},
	{object: "Name", field: "Type", value: "Knowledge__kav", nullLabel: true},
	{object: "RecentlyViewed", field: "Type", value: "Knowledge__ka", nullLabel: true},
	{object: "RecentlyViewed", field: "Type", value: "Knowledge__kav", nullLabel: true},
	{object: "FieldPermissions", field: "SobjectType", value: "Knowledge__kav", label: "Knowledge"},
	{object: "KnowledgeArticleVersion", field: "ArticleType", value: "Knowledge__kav", nullLabel: true},
}

// StandardKnowledgeRESTOnlyField reports whether the REST describe route
// projects captured Knowledge entries onto the field.
func StandardKnowledgeRESTOnlyField(object, field string) bool {
	for _, rule := range standardKnowledgeRESTOnlyValues {
		if stringsEqualFold(rule.object, object) && stringsEqualFold(rule.field, field) {
			return true
		}
	}
	return false
}

// StandardKnowledgeRESTOnlyDescribeValues adds the captured entries to the REST
// describe values of a field listed in standardKnowledgeRESTOnlyValues in the
// captured REST shape. It never removes or changes an existing entry and
// does not modify the shared object definition.
func StandardKnowledgeRESTOnlyDescribeValues(definition ObjectDefinition, field Field, values []PicklistValue, apiMajor int) []PicklistValue {
	if field.PicklistValuesConfigured {
		return values
	}
	signature, marked := definition.Metadata[standardFieldsOverlayMarker]
	if !marked || !standardKnowledgeRESTOnlyValuesApply(definition, field, signature, apiMajor) {
		return values
	}
	next := values
	for _, rule := range standardKnowledgeRESTOnlyValues {
		if !stringsEqualFold(rule.object, definition.APIName) || !stringsEqualFold(rule.field, field.APIName) {
			continue
		}
		if slices.ContainsFunc(next, func(v PicklistValue) bool { return v.Value == rule.value }) {
			continue
		}
		at := len(next)
		for i, existing := range next {
			if strings.ToLower(existing.Value) > strings.ToLower(rule.value) {
				at = i
				break
			}
		}
		next = slices.Insert(slices.Clone(next), at, PicklistValue{Value: rule.value, Label: rule.label, Active: true})
	}
	return next
}

func standardKnowledgeRESTOnlyValuesApply(definition ObjectDefinition, field Field, signature string, apiMajor int) bool {
	if standardFeaturePicklistValuesApply(signature) && standardFeaturePicklistValuesEnabled(signature) {
		return true
	}
	// The P11 default and granted REST captures at 62.0 and 67.0 list
	// Knowledge__kav on ArticleType even without the Knowledge setting.
	// Match the captured profile's full feature signature.
	return (apiMajor == 62 || apiMajor == 67) &&
		stringsEqualFold(definition.APIName, "KnowledgeArticleVersion") &&
		stringsEqualFold(field.APIName, "ArticleType") &&
		standardAPI68GeneratedSignatures()[signature] == "P11"
}

func standardFeaturePicklistValuesEnabled(signature string) bool {
	return featureSignatureHas(signature, "KnowledgeEnabled")
}

// Apply only to the captured Developer shapes. Internal markers describe the
// same shape; extra org capabilities leave the catalog behavior unchanged.
func standardFeaturePicklistValuesApply(signature string) bool {
	var knowledge, license, currency, orders, ordersShape bool
	for signature != "" {
		feature, rest, found := strings.Cut(signature, ",")
		feature = canonicalFeatureName(feature)
		if stringsEqualFold(feature, "Knowledge") {
			feature = "Knowledge"
		}
		switch feature {
		case project.StandardFieldEditionDeveloper, project.PlainDeveloperObjectShape, project.PlainDeveloperDescribeShape,
			project.DeveloperWithoutPortalFieldsShape:
		case project.DeveloperOrdersShape:
			ordersShape = true
		case "OrdersEnabled":
			orders = true
		case "KnowledgeEnabled":
			knowledge = true
		case "Knowledge":
			license = true
		case "MultiCurrency":
			currency = true
		default:
			return false
		}
		if !found {
			break
		}
		signature = rest
	}
	return (!orders || ordersShape) && !(knowledge && currency) && license == knowledge
}

// StandardNameTypeKnowledgePicklist reports the captured Developer shape and
// whether Knowledge is enabled. REST lists the two article types only in the
// enabled shape; anonymous Apex omits them in all three captured shapes.
func StandardNameTypeKnowledgePicklist(definition ObjectDefinition, field Field) (captured, enabled bool) {
	if field.PicklistValuesConfigured || !stringsEqualFold(definition.APIName, "Name") || !stringsEqualFold(field.APIName, "Type") {
		return false, false
	}
	signature, marked := definition.Metadata[standardFieldsOverlayMarker]
	if !marked || !standardFeaturePicklistValuesApply(signature) {
		return false, false
	}
	return true, standardFeaturePicklistValuesEnabled(signature)
}

// IsKnowledgeArticleTypePicklistValue identifies the two values observed on Name.Type.
func IsKnowledgeArticleTypePicklistValue(value string) bool {
	return value == "Knowledge__ka" || value == "Knowledge__kav"
}

// CatalogKnowledgeArticleTypeEntry reports whether a Name.Type entry is one
// the standard describe catalog supplied: it carries the catalog's provenance
// marker and still has exactly the catalog's content. An entry an org stores,
// and a catalog entry an org has since relabeled or changed, are stored state.
func CatalogKnowledgeArticleTypeEntry(entry PicklistValue) bool {
	return IsKnowledgeArticleTypePicklistValue(entry.Value) &&
		entry == PicklistValue{Value: entry.Value, Active: true, CatalogSynthesized: true}
}

// StandardFeaturePicklistDescribeValues projects the captured shape onto a
// describe result without modifying the shared object definition.
func StandardFeaturePicklistDescribeValues(definition ObjectDefinition, field Field, values []PicklistValue) []PicklistValue {
	if field.PicklistValuesConfigured {
		return values
	}
	signature, marked := definition.Metadata[standardFieldsOverlayMarker]
	if !marked || !standardFeaturePicklistValuesApply(signature) {
		return values
	}
	for name, rules := range standardFeaturePicklistRulesByField(definition.APIName) {
		if stringsEqualFold(name, field.APIName) {
			result, _ := standardFeaturePicklistValuesWanted(values, rules, standardFeaturePicklistValuesEnabled(signature), false)
			return result
		}
	}
	return values
}

// StandardFeaturePicklistTestValueCaptured identifies the values asserted by
// the enabled-org @IsTest probes at APIs 50.0–68.0.
func StandardFeaturePicklistTestValueCaptured(definition ObjectDefinition, field Field, value string) bool {
	if field.PicklistValuesConfigured {
		return false
	}
	signature := definition.Metadata[standardFieldsOverlayMarker]
	if !standardFeaturePicklistValuesApply(signature) || !standardFeaturePicklistValuesEnabled(signature) {
		return false
	}
	switch {
	case stringsEqualFold(definition.APIName, "ListView") && stringsEqualFold(field.APIName, "SobjectType"):
		return value == "Knowledge__ka" || value == "Knowledge__kav"
	case stringsEqualFold(definition.APIName, "RecordType") && stringsEqualFold(field.APIName, "SobjectType"):
		return value == "Knowledge__kav"
	case stringsEqualFold(definition.APIName, "ObjectPermissions") && stringsEqualFold(field.APIName, "SobjectType"):
		return value == "Knowledge__kav"
	}
	return false
}

// StandardFeaturePicklistTestDescribeValues projects only entries asserted on
// the captured test route. All other entries retain their catalog values.
func StandardFeaturePicklistTestDescribeValues(definition ObjectDefinition, field Field, values []PicklistValue) []PicklistValue {
	var captured []standardFeaturePicklistValue
	for name, rules := range standardFeaturePicklistRulesByField(definition.APIName) {
		if !stringsEqualFold(name, field.APIName) {
			continue
		}
		for _, rule := range rules {
			if StandardFeaturePicklistTestValueCaptured(definition, field, rule.value) {
				captured = append(captured, rule)
			}
		}
	}
	if len(captured) == 0 {
		return values
	}
	result, _ := standardFeaturePicklistValuesWanted(values, captured, true, false)
	return result
}

// StandardFeaturePicklistObject reports whether an object has captured picklist rules.
func StandardFeaturePicklistObject(object string) bool {
	return standardFeaturePicklistRulesByField(object) != nil
}

// StandardFeaturePicklistField reports whether a field has captured rules.
func StandardFeaturePicklistField(object, field string) bool {
	field = strings.TrimSpace(field)
	if dot := strings.LastIndexByte(field, '.'); dot >= 0 {
		field = field[dot+1:]
	}
	// The catalog is built once on first use. Most callers use its exact spelling;
	// keep the case-insensitive fallback for other aliases.
	if _, ok := standardFeaturePicklists().byObject[object][field]; ok {
		return true
	}
	for name := range standardFeaturePicklistRulesByField(object) {
		if stringsEqualFold(name, field) {
			return true
		}
	}
	return false
}

// StandardFeaturePicklistCanonicalKey returns precomputed normalized cache key
// parts for exact catalog spellings. A miss must use the ordinary lookup.
func StandardFeaturePicklistCanonicalKey(object, field string) (string, string, bool) {
	key, ok := standardFeaturePicklists().canonicalKeys[featurePicklistKey{object, field}]
	return key.object, key.field, ok
}

// standardFeaturePicklistValuesWanted returns the picklist after applying the
// rules for the field, and whether it differs from the current list.
func standardFeaturePicklistValuesWanted(current []PicklistValue, rules []standardFeaturePicklistValue, enabled, unspecified bool) ([]PicklistValue, bool) {
	known := map[string]bool{}
	for _, rule := range rules {
		known[rule.value] = true
	}
	next := make([]PicklistValue, 0, len(current)+len(rules))
	for _, entry := range current {
		if !known[entry.Value] {
			next = append(next, entry)
		}
	}
	for _, rule := range rules {
		if !enabled && !(unspecified && rule.legacy) {
			continue
		}
		entry := PicklistValue{Value: rule.value, Label: rule.label, Active: true}
		at := len(next)
		for i, existing := range next {
			if strings.ToLower(existing.Value) > strings.ToLower(entry.Value) {
				at = i
				break
			}
		}
		next = append(next, PicklistValue{})
		copy(next[at+1:], next[at:])
		next[at] = entry
	}
	if len(next) == len(current) {
		same := true
		for i := range next {
			if next[i] != current[i] {
				same = false
				break
			}
		}
		if same {
			return current, false
		}
	}
	return next, true
}

type featurePicklistKey struct{ object, field string }

type featurePicklistCatalog struct {
	values        []standardFeaturePicklistValue
	objects       []string
	byObject      map[string]map[string][]standardFeaturePicklistValue
	canonicalKeys map[featurePicklistKey]featurePicklistKey
}

var standardFeaturePicklists = sync.OnceValue(func() featurePicklistCatalog {
	catalog := featurePicklistCatalog{
		values:        parseStandardFeaturePicklistValues(standardFeaturePicklistValueData),
		byObject:      make(map[string]map[string][]standardFeaturePicklistValue),
		canonicalKeys: make(map[featurePicklistKey]featurePicklistKey),
	}
	for _, rule := range catalog.values {
		if catalog.byObject[rule.object] == nil {
			catalog.byObject[rule.object] = make(map[string][]standardFeaturePicklistValue)
			catalog.objects = append(catalog.objects, rule.object)
		}
		fields := catalog.byObject[rule.object]
		fields[rule.field] = append(fields[rule.field], rule)
		canonical := featurePicklistKey{strings.ToLower(rule.object), strings.ToLower(rule.field)}
		catalog.canonicalKeys[featurePicklistKey{rule.object, rule.field}] = canonical
		catalog.canonicalKeys[canonical] = canonical
	}
	return catalog
})

func standardFeaturePicklistRulesByField(object string) map[string][]standardFeaturePicklistValue {
	catalog := standardFeaturePicklists()
	for _, name := range catalog.objects {
		if stringsEqualFold(name, object) {
			return catalog.byObject[name]
		}
	}
	return nil
}
