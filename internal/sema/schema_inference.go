package sema

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

func enrichIndexWithProjectReferencedSchemaFields(index typesys.Index) typesys.Index {
	return enrichIndexWithProjectReferencedSchemaFieldsWithSources(index, newSemaSources(nil, nil))
}

func enrichIndexWithProjectReferencedSchemaFieldsWithSources(index typesys.Index, sources *semaSources) typesys.Index {
	if len(index.Types) == 0 {
		// Schema-only indexes keep each definition's field inventory and
		// align only the metadata that generated objects depend on.
		index.Objects = semaAlignEquivalentSchemaMetadata(index.Objects)
		return index
	}
	// A visibility-only entry describes permissions on a catalog object.
	// Infer schema from the project's declarations and sources first.
	objects := semaMergeEquivalentSchemaObjects(index.Objects)
	objects = slices.DeleteFunc(objects, func(object schema.Object) bool { return object.WithheldFieldsOnly })
	ctx := newSemaProjectReferencedSchemaContext(objects, index.Project.Namespace)
	ctx.sourceNamespaces = index.SourceNamespaces
	ctx.orgShapeFeatures = index.OrgShapeFeatures
	ctx.customSchemaClosed = index.CustomSchemaClosed
	seenSources := make(map[string]bool)
	var first []typesys.TypeSymbol // one type of each source
	for _, typ := range index.Types {
		if skipProjectDiagnosticType(typ) || typ.File == "" {
			continue
		}
		sourceKey := semaSourceCacheKey(typ.File, typ.Namespace, typ.SourceNamespaceRemaps)
		if seenSources[sourceKey] {
			continue
		}
		seenSources[sourceKey] = true
		first = append(first, typ)
	}
	if ctx.inferObjectReferences {
		for _, typ := range first {
			if facts, ok := sources.factsForType(typ); ok {
				semaProjectReferencedSchemaFieldsFromFacts(ctx, facts)
			}
		}
	} else {
		for _, mentions := range semaSchemaMentionsOf(ctx, first, sources) {
			if mentions != nil {
				semaReplaySchemaMentions(ctx, mentions)
			}
		}
	}
	for _, mask := range index.Objects {
		if !mask.WithheldFieldsOnly {
			continue
		}
		if idx, ok := ctx.exactObjectIndexes[semaProjectReferencedSchemaNameKey(mask.Name)]; ok {
			ctx.objects[idx].WithheldFields = mask.WithheldFields
		} else {
			ctx.objects = append(ctx.objects, mask)
		}
	}
	index.Objects = ctx.objects
	return index
}

// The result is always a fresh slice: inference writes inferred fields into
// it, and the caller's index (shared with runtime org construction) must not
// observe source-inferred placeholders.
func semaMergeEquivalentSchemaObjects(objects []schema.Object) []schema.Object {
	if len(objects) < 2 {
		return append([]schema.Object(nil), objects...)
	}
	merged := make([]schema.Object, 0, len(objects))
	indexes := make(map[string]int, len(objects))
	for _, object := range objects {
		key := semaProjectReferencedSchemaNameKey(object.Name)
		if key == "" {
			merged = append(merged, object)
			continue
		}
		if idx, ok := indexes[key]; ok {
			merged[idx] = semaMergeSchemaObjectDefinitions(merged[idx], object)
			continue
		}
		indexes[key] = len(merged)
		merged = append(merged, object)
	}
	return merged
}

// semaAlignEquivalentSchemaMetadata gives each case-equivalent definition the
// sharing and history metadata a full merge would select. A verified complete
// snapshot also closes every equivalent inventory. Fields, field types, and
// event metadata stay per definition. The result is always a fresh slice.
func semaAlignEquivalentSchemaMetadata(objects []schema.Object) []schema.Object {
	out := append([]schema.Object(nil), objects...)
	for _, idxs := range semaEquivalentSchemaDefinitionGroups(out) {
		if len(idxs) < 2 {
			continue
		}
		aligned := out[idxs[0]]
		closed := aligned.HasCompleteFieldSnapshot()
		for _, idx := range idxs[1:] {
			aligned.ApplySharingOverlay(out[idx])
			aligned.EnableHistory = aligned.EnableHistory || out[idx].EnableHistory
			aligned.EnableFeeds = aligned.EnableFeeds || out[idx].EnableFeeds
			closed = closed || out[idx].HasCompleteFieldSnapshot()
		}
		for _, idx := range idxs {
			if closed {
				out[idx].Partial = false
			}
			out[idx].SharingModel = aligned.SharingModel
			out[idx].ExternalSharingModel = aligned.ExternalSharingModel
			out[idx].EnableSharing = aligned.EnableSharing
			out[idx].CustomSettingsType = aligned.CustomSettingsType
			out[idx].EnableHistory = aligned.EnableHistory
			out[idx].EnableFeeds = aligned.EnableFeeds
		}
	}
	return out
}

// semaEquivalentSchemaDefinitionGroups returns the indexes of each named
// object's case-equivalent definitions, in input order.
func semaEquivalentSchemaDefinitionGroups(objects []schema.Object) [][]int {
	var groups [][]int
	positions := make(map[string]int, len(objects))
	for i, object := range objects {
		key := semaProjectReferencedSchemaNameKey(object.Name)
		if key == "" {
			continue
		}
		position, ok := positions[key]
		if !ok {
			position = len(groups)
			positions[key] = position
			groups = append(groups, nil)
		}
		groups[position] = append(groups[position], i)
	}
	return groups
}

// semaMergedSharingDefinitions returns one object per case-equivalent group of
// declared definitions. It carries the sharing defaults that select the
// generated share table and every sharing reason the group declares.
func semaMergedSharingDefinitions(objects []schema.Object) []schema.Object {
	groups := semaEquivalentSchemaDefinitionGroups(objects)
	out := make([]schema.Object, 0, len(groups))
	for _, idxs := range groups {
		merged := objects[idxs[0]]
		merged.SharingReasons = append([]string(nil), merged.SharingReasons...)
		for _, idx := range idxs[1:] {
			merged.ApplySharingOverlay(objects[idx])
			for _, reason := range objects[idx].SharingReasons {
				if !slices.ContainsFunc(merged.SharingReasons, func(existing string) bool { return strings.EqualFold(existing, reason) }) {
					merged.SharingReasons = append(merged.SharingReasons, reason)
				}
			}
		}
		out = append(out, merged)
	}
	return out
}

func semaMergeSchemaObjectDefinitions(existing, incoming schema.Object) schema.Object {
	primary, supplemental := existing, incoming
	if existing.Partial && !incoming.Partial {
		primary, supplemental = incoming, existing
	}
	primary.Partial = existing.Partial && incoming.Partial
	primary.FieldsComplete = existing.FieldsComplete || incoming.FieldsComplete
	// Do not combine an old inferred marker with an unrelated assertion.
	primary.CompleteSnapshot = (existing.CompleteSnapshot && existing.FieldsComplete) || (incoming.CompleteSnapshot && incoming.FieldsComplete)
	if primary.Label == "" {
		primary.Label = supplemental.Label
	}
	if primary.PluralLabel == "" {
		primary.PluralLabel = supplemental.PluralLabel
	}
	// Sharing overrides follow input order, independent of the definition
	// selected for the primary field inventory.
	primary.SharingModel = existing.SharingModel
	primary.ExternalSharingModel = existing.ExternalSharingModel
	primary.EnableSharing = existing.EnableSharing
	primary.CustomSettingsType = existing.CustomSettingsType
	primary.ApplySharingOverlay(incoming)
	primary.EnableHistory = existing.EnableHistory || incoming.EnableHistory
	primary.EnableFeeds = existing.EnableFeeds || incoming.EnableFeeds
	if primary.Triggerable == nil {
		primary.Triggerable = supplemental.Triggerable
	}
	if primary.NameField.Label == "" {
		primary.NameField.Label = supplemental.NameField.Label
	}
	if primary.NameField.Type == "" {
		primary.NameField.Type = supplemental.NameField.Type
	}
	if primary.NameField.DisplayFormat == "" {
		primary.NameField.DisplayFormat = supplemental.NameField.DisplayFormat
	}
	if primary.NameField.Length == 0 {
		primary.NameField.Length = supplemental.NameField.Length
	}
	primary.Fields = semaMergeSchemaObjectFields(primary.Fields, supplemental.Fields)
	primary.RecordTypes = semaMergeSchemaRecordTypes(primary.RecordTypes, supplemental.RecordTypes)
	primary.ValidationRules = semaMergeSchemaValidationRules(primary.ValidationRules, supplemental.ValidationRules)
	return primary
}

func semaMergeSchemaObjectFields(primary, supplemental []schema.Field) []schema.Field {
	out := append([]schema.Field(nil), primary...)
	indexes := make(map[string]int, len(out))
	for i, field := range out {
		indexes[normalizeName(field.Name)] = i
	}
	for _, field := range supplemental {
		key := normalizeName(field.Name)
		if idx, ok := indexes[key]; ok {
			out[idx] = semaEnrichSObjectProviderField(out[idx], field)
			continue
		}
		indexes[key] = len(out)
		out = append(out, field)
	}
	return out
}

func semaMergeSchemaRecordTypes(primary, supplemental []schema.RecordType) []schema.RecordType {
	out := append([]schema.RecordType(nil), primary...)
	seen := make(map[string]bool, len(out))
	for _, recordType := range out {
		seen[normalizeName(recordType.DeveloperName)] = true
	}
	for _, recordType := range supplemental {
		key := normalizeName(recordType.DeveloperName)
		if !seen[key] {
			seen[key] = true
			out = append(out, recordType)
		}
	}
	return out
}

func semaMergeSchemaValidationRules(primary, supplemental []schema.ValidationRule) []schema.ValidationRule {
	out := append([]schema.ValidationRule(nil), primary...)
	seen := make(map[string]bool, len(out))
	for _, rule := range out {
		seen[normalizeName(rule.Name)] = true
	}
	for _, rule := range supplemental {
		key := normalizeName(rule.Name)
		if !seen[key] {
			seen[key] = true
			out = append(out, rule)
		}
	}
	return out
}

type semaProjectReferencedSchemaContext struct {
	sourceNamespaces           []string
	objects                    []schema.Object
	namespace                  string
	exactObjectIndexes         map[string]int
	equivalentObjectIndexes    map[string]int
	inferenceAllowedObjectKeys map[string]bool
	childRelationshipTargetSet map[string]map[string]struct{}
	inferObjectReferences      bool
	orgShapeFeatures           []string
	customSchemaClosed         bool
	// lookups remembers what a name found, until an object is added. The
	// variable scan asks for the word in front of every variable.
	lookups map[string]semaProjectReferencedSchemaLookup
	// settled holds the references that changed nothing, with the number of
	// objects at that time. A context only ever adds objects, behind the ones
	// it has, so a number stands for one list.
	settled map[semaProjectReferencedSchemaFieldReference]int
	// ownedFields marks objects whose Fields slice this context has copied.
	// The incoming index is shared, so the first write to an object clones it.
	ownedFields map[int]bool
}

func newSemaProjectReferencedSchemaContext(objects []schema.Object, namespace string) *semaProjectReferencedSchemaContext {
	ctx := &semaProjectReferencedSchemaContext{
		objects:                    objects,
		namespace:                  namespace,
		exactObjectIndexes:         make(map[string]int, len(objects)),
		equivalentObjectIndexes:    make(map[string]int, len(objects)),
		inferenceAllowedObjectKeys: make(map[string]bool, len(objects)),
		childRelationshipTargetSet: make(map[string]map[string]struct{}),
		inferObjectReferences:      len(objects) == 0,
	}
	for i := range objects {
		ctx.indexObject(i)
		if len(objects[i].Fields) == 0 && !objects[i].FieldsWithheld || objects[i].Partial {
			ctx.markObjectInferenceAllowed(objects[i].Name)
		}
	}
	ctx.indexChildRelationships()
	return ctx
}

// ownFields returns the object's Fields after copying them once, so upserts
// never write through to a slice shared with another analysis of the same index.
func (ctx *semaProjectReferencedSchemaContext) ownFields(idx int) []schema.Field {
	if !ctx.ownedFields[idx] {
		if ctx.ownedFields == nil {
			ctx.ownedFields = make(map[int]bool)
		}
		ctx.ownedFields[idx] = true
		ctx.objects[idx].Fields = append([]schema.Field(nil), ctx.objects[idx].Fields...)
	}
	return ctx.objects[idx].Fields
}

func (ctx *semaProjectReferencedSchemaContext) indexObject(idx int) {
	objectName := ctx.objects[idx].Name
	exactKey := semaProjectReferencedSchemaNameKey(objectName)
	if exactKey != "" {
		if _, exists := ctx.exactObjectIndexes[exactKey]; !exists {
			ctx.exactObjectIndexes[exactKey] = idx
		}
	}
	equivalentKey := semaProjectReferencedSchemaEquivalentNameKey(objectName)
	if equivalentKey != "" {
		if _, exists := ctx.equivalentObjectIndexes[equivalentKey]; !exists {
			ctx.equivalentObjectIndexes[equivalentKey] = idx
		}
	}
}

func (ctx *semaProjectReferencedSchemaContext) indexChildRelationships() {
	for _, object := range ctx.objects {
		for _, field := range object.Fields {
			if field.ChildRelationshipName == "" || len(field.ReferenceTo) == 0 {
				continue
			}
			for _, relationshipKey := range semaProjectReferencedSchemaNameKeys(ctx.namespace, field.ChildRelationshipName) {
				targetSet := ctx.childRelationshipTargetSet[relationshipKey]
				if targetSet == nil {
					targetSet = make(map[string]struct{})
					ctx.childRelationshipTargetSet[relationshipKey] = targetSet
				}
				for _, target := range field.ReferenceTo {
					for _, targetKey := range semaProjectReferencedSchemaNameKeys(ctx.namespace, target) {
						targetSet[targetKey] = struct{}{}
					}
				}
			}
		}
	}
}

// semaProjectReferencedSchemaLookup is the answer to a name while the context
// held that many objects.
type semaProjectReferencedSchemaLookup struct {
	index, objects int
	found          bool
}

// knownSchemaObjectIndex is schemaObjectIndex without creating an object.
func (ctx *semaProjectReferencedSchemaContext) knownSchemaObjectIndex(name string) (int, bool) {
	if known, ok := ctx.lookups[name]; ok && known.objects == len(ctx.objects) {
		return known.index, known.found
	}
	index, found := ctx.schemaObjectIndex(name, false)
	if ctx.lookups == nil {
		ctx.lookups = make(map[string]semaProjectReferencedSchemaLookup)
	}
	ctx.lookups[name] = semaProjectReferencedSchemaLookup{index: index, objects: len(ctx.objects), found: found}
	return index, found
}

func (ctx *semaProjectReferencedSchemaContext) schemaObjectIndex(name string, create bool) (int, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return 0, false
	}
	if idx, ok := ctx.exactObjectIndexes[semaProjectReferencedSchemaNameKey(name)]; ok {
		return idx, true
	}
	if namespaced, ok := semaProjectNamespacedAPIName(ctx.namespace, name); ok {
		if idx, found := ctx.exactObjectIndexes[semaProjectReferencedSchemaNameKey(namespaced)]; found {
			return idx, true
		}
	}
	if local, ok := semaProjectLocalAPIName(ctx.namespace, name); ok {
		if idx, found := ctx.exactObjectIndexes[semaProjectReferencedSchemaNameKey(local)]; found {
			return idx, true
		}
	}
	// Infer a separate placeholder for a source stub. A qualified use
	// must never add its fields to another package or a local table.
	if localSchemaPrefix(ctx.namespace, ctx.sourceNamespaces, name) {
		if idx, ok := ctx.exactObjectIndexes[semaProjectReferencedSchemaNameKey(semaSchemaLocalAPIName(name))]; ok {
			return idx, true
		}
	} else if !semaHasNamespaceToken(name) {
		if idx, ok := ctx.equivalentObjectIndexes[semaProjectReferencedSchemaEquivalentNameKey(name)]; ok {
			return idx, true
		}
	}
	if !create || !semaProjectReferencedSchemaObjectLikeName(name) {
		return 0, false
	}
	// Local custom metadata types must come from metadata, not Apex references.
	if semaHasAPISuffixFold(name, "__mdt") && !semaIsExternalManagedPackageAPIName(ctx.namespace, name) {
		return 0, false
	}
	if ctx.customSchemaClosed && strings.Contains(name, "__") {
		return 0, false
	}
	ctx.objects = append(ctx.objects, schema.Object{Name: name, Partial: true})
	idx := len(ctx.objects) - 1
	ctx.indexObject(idx)
	ctx.markObjectInferenceAllowed(name)
	return idx, true
}

// unsuppliedFieldRejects keeps source inference from inventing a standard field
// that no configured feature supplies (Case.Language, the Connection fields, a
// feature-gated Division). An unspecified shape keeps the open behavior.
func (ctx *semaProjectReferencedSchemaContext) unsuppliedFieldRejects(objectName, fieldName string) bool {
	canonical, standard := storage.ResolveKnownStandardObjectName(objectName)
	if !standard {
		return false
	}
	return storage.StandardObjectUnsuppliedFieldRejected(canonical, fieldName, ctx.orgShapeFeatures)
}

func (ctx *semaProjectReferencedSchemaContext) markObjectInferenceAllowed(name string) {
	for _, key := range semaProjectReferencedSchemaNameKeys(ctx.namespace, name) {
		ctx.inferenceAllowedObjectKeys[key] = true
	}
}

func (ctx *semaProjectReferencedSchemaContext) allowsFieldInference(objectName string) bool {
	if strings.EqualFold(objectName, "AuthSession") {
		return false
	}
	if semaIsExternalManagedPackageAPIName(ctx.namespace, objectName) {
		idx, ok := ctx.schemaObjectIndex(objectName, false)
		return ok && ctx.objects[idx].Partial
	}
	if semaHasAPISuffixFold(objectName, "__mdt") {
		idx, ok := ctx.schemaObjectIndex(objectName, false)
		return ok && ctx.objects[idx].Partial
	}
	if ctx.inferenceAllowedObjectKeys[semaProjectReferencedSchemaNameKey(objectName)] {
		return true
	}
	for _, key := range semaProjectReferencedSchemaNameKeys(ctx.namespace, objectName) {
		if ctx.inferenceAllowedObjectKeys[key] {
			return true
		}
	}
	return false
}

func (ctx *semaProjectReferencedSchemaContext) schemaNameIsChildRelationship(objectName, fieldName string) bool {
	if len(ctx.childRelationshipTargetSet) == 0 {
		return false
	}
	for _, relationshipKey := range semaProjectReferencedSchemaNameKeys(ctx.namespace, fieldName) {
		targetSet := ctx.childRelationshipTargetSet[relationshipKey]
		if len(targetSet) == 0 {
			continue
		}
		for _, objectKey := range semaProjectReferencedSchemaNameKeys(ctx.namespace, objectName) {
			if _, ok := targetSet[objectKey]; ok {
				return true
			}
		}
	}
	return false
}

func semaProjectReferencedSchemaNameKey(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func semaProjectReferencedSchemaEquivalentNameKey(name string) string {
	return strings.ToLower(semaSchemaLocalAPIName(strings.TrimSpace(name)))
}

func semaProjectReferencedSchemaNameKeys(namespace, name string) []string {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	keys := make([]string, 0, 4)
	add := func(candidate string) {
		key := semaProjectReferencedSchemaNameKey(candidate)
		if key == "" {
			return
		}
		for _, existing := range keys {
			if existing == key {
				return
			}
		}
		keys = append(keys, key)
	}
	add(name)
	if namespaced, ok := semaProjectNamespacedAPIName(namespace, name); ok {
		add(namespaced)
	}
	if local, ok := semaProjectLocalAPIName(namespace, name); ok {
		add(local)
	}
	return keys
}

func semaProjectReferencedSchemaFieldsFromSource(ctx *semaProjectReferencedSchemaContext, source string) {
	semaProjectReferencedSchemaFieldsFromFacts(ctx, newSourceFacts(source))
}

func semaProjectReferencedSchemaFieldsFromFacts(ctx *semaProjectReferencedSchemaContext, facts *sourceFacts) {
	scanSource := facts.schemaScanSource()
	for _, name := range PackageObjectDeclarations(scanSource) {
		ctx.schemaObjectIndex(name, true)
	}
	if ctx.inferObjectReferences {
		semaProjectReferencedSchemaObjectReferences(ctx, scanSource, semaProjectReferencedSchemaObjectReferenceOptions{
			includeFrom:     true,
			includeType:     true,
			includeGeneric:  true,
			includeForRange: true,
		})
	} else {
		semaProjectReferencedSchemaObjectReferences(ctx, scanSource, semaProjectReferencedSchemaObjectReferenceOptions{
			includeForRange: true,
		})
	}
	varTypes := semaProjectReferencedSchemaVariableTypes(ctx, scanSource)
	literalFields, memberFields := semaProjectReferencedSchemaFieldReferences(ctx, scanSource, varTypes)

	for _, field := range literalFields {
		semaRecordProjectReferencedSchemaFieldWithType(ctx, field.objectName, field.fieldName, field.fieldType)
	}
	for _, field := range memberFields {
		semaRecordProjectReferencedSchemaFieldWithType(ctx, field.objectName, field.fieldName, field.fieldType)
	}
}

type semaProjectReferencedSchemaObjectReferenceOptions struct {
	includeFrom     bool
	includeType     bool
	includeGeneric  bool
	includeForRange bool
}

func semaProjectReferencedSchemaObjectReferences(ctx *semaProjectReferencedSchemaContext, scanSource string, options semaProjectReferencedSchemaObjectReferenceOptions) {
	for i := 0; i < len(scanSource); {
		start, end, ok := semaProjectReferencedScanIdentifier(scanSource, i)
		if !ok {
			break
		}
		name := scanSource[start:end]
		if options.includeFrom && strings.EqualFold(name, "from") {
			objectStart := semaProjectReferencedSkipSpaces(scanSource, end)
			objectStart, objectEnd, objectOK := semaProjectReferencedScanIdentifierAt(scanSource, objectStart)
			if objectOK && semaProjectReferencedSchemaObjectLikeName(scanSource[objectStart:objectEnd]) {
				ctx.schemaObjectIndex(scanSource[objectStart:objectEnd], true)
				i = objectEnd
				continue
			}
		} else if semaProjectReferencedSchemaObjectLikeName(name) {
			switch {
			case options.includeType && semaProjectReferencedLooksLikeTypeReference(scanSource, start, end):
				ctx.schemaObjectIndex(name, true)
			case options.includeGeneric && semaProjectReferencedLooksLikeGenericTypeArgument(scanSource, start, end):
				ctx.schemaObjectIndex(name, true)
			case options.includeForRange && semaProjectReferencedLooksLikeForRangeTypeReference(scanSource, start, end):
				ctx.schemaObjectIndex(name, true)
			}
		}
		i = end
	}
}

func semaProjectReferencedContainsFold(source, needle string) bool {
	if needle == "" || len(source) < len(needle) {
		return false
	}
	for i := 0; i <= len(source)-len(needle); i++ {
		if strings.EqualFold(source[i:i+len(needle)], needle) {
			return true
		}
	}
	return false
}

func semaProjectReferencedLooksLikeTypeReference(source string, start, end int) bool {
	if start > 0 {
		prev := semaProjectReferencedPreviousNonSpace(source, start)
		if prev >= 0 && source[prev] == '.' {
			return false
		}
	}
	j := semaProjectReferencedSkipSpaces(source, end)
	if j+1 < len(source) && source[j] == '[' && source[j+1] == ']' {
		j = semaProjectReferencedSkipSpaces(source, j+2)
	}
	_, _, ok := semaProjectReferencedScanIdentifierAt(source, j)
	return ok
}

func semaProjectReferencedLooksLikeGenericTypeArgument(source string, start, end int) bool {
	prev := semaProjectReferencedPreviousNonSpace(source, start)
	if prev < 0 || (source[prev] != '<' && source[prev] != ',') {
		return false
	}
	next := semaProjectReferencedSkipSpaces(source, end)
	return next < len(source) && (source[next] == '>' || source[next] == ',')
}

func semaProjectReferencedLooksLikeForRangeTypeReference(source string, start, end int) bool {
	j := semaProjectReferencedSkipSpaces(source, end)
	_, varEnd, ok := semaProjectReferencedScanIdentifierAt(source, j)
	if !ok {
		return false
	}
	j = semaProjectReferencedSkipSpaces(source, varEnd)
	return j < len(source) && source[j] == ':'
}

func semaProjectReferencedPreviousNonSpace(source string, idx int) int {
	for i := idx - 1; i >= 0; i-- {
		if !isWhitespace(source[i]) {
			return i
		}
	}
	return -1
}

func semaProjectReferencedSchemaVariableTypes(ctx *semaProjectReferencedSchemaContext, scanSource string) map[string]string {
	varTypes := make(map[string]string)
	for i := 0; i < len(scanSource); {
		start, end, ok := semaProjectReferencedScanIdentifier(scanSource, i)
		if !ok {
			i++
			continue
		}
		typeName := scanSource[start:end]
		if strings.EqualFold(typeName, "new") {
			i = end
			continue
		}
		j := semaProjectReferencedSkipSpaces(scanSource, end)
		if j >= len(scanSource) || scanSource[j] == '.' {
			i = end
			continue
		}
		if j+1 < len(scanSource) && scanSource[j] == '[' && scanSource[j+1] == ']' {
			j = semaProjectReferencedSkipSpaces(scanSource, j+2)
		}
		varStart, varEnd, varOK := semaProjectReferencedScanIdentifier(scanSource, j)
		if !varOK {
			i = end
			continue
		}
		if idx, ok := ctx.knownSchemaObjectIndex(typeName); ok {
			varTypes[normalizeName(scanSource[varStart:varEnd])] = ctx.objects[idx].Name
			i = varEnd
			continue
		}
		if semaProjectReferencedSchemaObjectLikeName(typeName) {
			varTypes[normalizeName(scanSource[varStart:varEnd])] = typeName
			i = varEnd
			continue
		}
		i = end
	}
	return varTypes
}

type semaProjectReferencedSObjectLiteral struct {
	objectName string
	body       string
}

type semaProjectReferencedSchemaFieldReference struct {
	objectName string
	fieldName  string
	fieldType  string
}

type semaProjectReferencedLookupFieldReference struct {
	objectName       string
	fieldName        string
	parentObjectName string
}

func semaProjectReferencedSchemaFieldReferences(ctx *semaProjectReferencedSchemaContext, scanSource string, varTypes map[string]string) ([]semaProjectReferencedSchemaFieldReference, []semaProjectReferencedSchemaFieldReference) {
	literalFields := make([]semaProjectReferencedSchemaFieldReference, 0)
	memberFields := make([]semaProjectReferencedSchemaFieldReference, 0)
	literalFieldSeen := make(map[semaProjectReferencedSchemaFieldReference]struct{})
	memberFieldSeen := make(map[semaProjectReferencedSchemaFieldReference]struct{})
	lookupFieldSeen := make(map[semaProjectReferencedLookupFieldReference]struct{})
	for i := 0; i < len(scanSource); {
		start, end, ok := semaProjectReferencedScanIdentifier(scanSource, i)
		if !ok {
			break
		}
		next := end
		if literalEnd := semaCollectProjectReferencedSObjectLiteralAt(ctx, scanSource, varTypes, start, end, &literalFields, literalFieldSeen, lookupFieldSeen); literalEnd > next {
			next = literalEnd
		}
		if chainEnd := semaCollectProjectReferencedMemberFieldAt(ctx, scanSource, varTypes, start, end, &memberFields, memberFieldSeen); chainEnd > next {
			next = chainEnd
		}
		i = next
	}
	return literalFields, memberFields
}

func semaCollectProjectReferencedSObjectLiteralAt(ctx *semaProjectReferencedSchemaContext, scanSource string, varTypes map[string]string, start, end int, fields *[]semaProjectReferencedSchemaFieldReference, fieldSeen map[semaProjectReferencedSchemaFieldReference]struct{}, lookupSeen map[semaProjectReferencedLookupFieldReference]struct{}) int {
	objectName := scanSource[start:end]
	objectEnd := end
	j := semaProjectReferencedSkipSpaces(scanSource, end)
	if strings.EqualFold(objectName, "new") {
		objectStart, nextObjectEnd, objectOK := semaProjectReferencedScanIdentifier(scanSource, j)
		if !objectOK {
			return end
		}
		objectName = scanSource[objectStart:nextObjectEnd]
		objectEnd = nextObjectEnd
		j = semaProjectReferencedSkipSpaces(scanSource, objectEnd)
	}
	if j >= len(scanSource) || scanSource[j] != '(' {
		return end
	}
	if _, ok := ctx.schemaObjectIndex(objectName, false); !ok && !semaProjectReferencedSchemaObjectLikeName(objectName) {
		return end
	}
	closeParen, ok := semaProjectReferencedMatchingParen(scanSource, j)
	if !ok {
		return end
	}
	literal := semaProjectReferencedSObjectLiteral{
		objectName: objectName,
		body:       scanSource[j+1 : closeParen],
	}
	semaRecordProjectReferencedSObjectLiteralLookupAndCollectFields(ctx, literal, varTypes, fields, fieldSeen, lookupSeen)
	return objectEnd
}

func semaRecordProjectReferencedSObjectLiteralLookupAndCollectFields(ctx *semaProjectReferencedSchemaContext, literal semaProjectReferencedSObjectLiteral, varTypes map[string]string, fields *[]semaProjectReferencedSchemaFieldReference, fieldSeen map[semaProjectReferencedSchemaFieldReference]struct{}, lookupSeen map[semaProjectReferencedLookupFieldReference]struct{}) {
	semaProjectReferencedForEachSObjectLiteralNamedArg(literal.body, func(arg semaProjectReferencedNamedArg) {
		if parentVar := semaProjectReferencedSObjectIDValue(arg.value); parentVar != "" {
			if parentObjectName, ok := varTypes[normalizeName(parentVar)]; ok {
				lookup := semaProjectReferencedLookupFieldReference{
					objectName:       literal.objectName,
					fieldName:        arg.name,
					parentObjectName: parentObjectName,
				}
				if _, ok := lookupSeen[lookup]; !ok {
					lookupSeen[lookup] = struct{}{}
					semaRecordProjectReferencedLookupSchemaField(ctx, literal.objectName, arg.name, parentObjectName)
				}
			}
		}
		semaAppendProjectReferencedSchemaFieldReference(fields, fieldSeen, semaProjectReferencedSchemaFieldReference{
			objectName: literal.objectName,
			fieldName:  arg.name,
			fieldType:  semaProjectReferencedSchemaFieldTypeFromValue(arg.value),
		})
	})
}

func semaAppendProjectReferencedSchemaFieldReference(fields *[]semaProjectReferencedSchemaFieldReference, seen map[semaProjectReferencedSchemaFieldReference]struct{}, field semaProjectReferencedSchemaFieldReference) {
	if field.objectName == "" || field.fieldName == "" {
		return
	}
	if _, ok := seen[field]; ok {
		return
	}
	seen[field] = struct{}{}
	*fields = append(*fields, field)
}

func semaRecordProjectReferencedSObjectLiteralFields(ctx *semaProjectReferencedSchemaContext, literal semaProjectReferencedSObjectLiteral) {
	for _, arg := range semaProjectReferencedSObjectLiteralNamedArgs(literal.body) {
		fieldType := semaProjectReferencedSchemaFieldTypeFromValue(arg.value)
		semaRecordProjectReferencedSchemaFieldWithType(ctx, literal.objectName, arg.name, fieldType)
	}
}

func semaRecordProjectReferencedSObjectLiteralLookupFields(ctx *semaProjectReferencedSchemaContext, literal semaProjectReferencedSObjectLiteral, varTypes map[string]string) {
	for _, arg := range semaProjectReferencedSObjectLiteralNamedArgs(literal.body) {
		parentVar := semaProjectReferencedSObjectIDValue(arg.value)
		if parentVar == "" {
			continue
		}
		parentObjectName, ok := varTypes[normalizeName(parentVar)]
		if !ok {
			continue
		}
		semaRecordProjectReferencedLookupSchemaField(ctx, literal.objectName, arg.name, parentObjectName)
	}
}

type semaProjectReferencedNamedArg struct {
	name  string
	value string
}

func semaProjectReferencedSObjectLiteralNamedArgs(body string) []semaProjectReferencedNamedArg {
	var args []semaProjectReferencedNamedArg
	semaProjectReferencedForEachSObjectLiteralNamedArg(body, func(arg semaProjectReferencedNamedArg) {
		args = append(args, arg)
	})
	return args
}

func semaProjectReferencedForEachSObjectLiteralNamedArg(body string, fn func(semaProjectReferencedNamedArg)) {
	for i := 0; i < len(body); {
		i = semaProjectReferencedSkipDelimiters(body, i)
		nameStart, nameEnd, ok := semaProjectReferencedScanIdentifierAt(body, i)
		if !ok {
			i++
			continue
		}
		j := semaProjectReferencedSkipSpaces(body, nameEnd)
		if j >= len(body) || body[j] != '=' || semaAssignmentOperatorNeighbor(body, j) {
			i = nameEnd
			continue
		}
		valueStart := semaProjectReferencedSkipSpaces(body, j+1)
		valueEnd := semaProjectReferencedTopLevelValueEnd(body, valueStart)
		fn(semaProjectReferencedNamedArg{
			name:  body[nameStart:nameEnd],
			value: strings.TrimSpace(body[valueStart:valueEnd]),
		})
		i = valueEnd
		if i < len(body) && body[i] == ',' {
			i++
		}
	}
}

func semaProjectReferencedSkipDelimiters(source string, idx int) int {
	for idx < len(source) {
		switch source[idx] {
		case ' ', '\t', '\r', '\n', ',':
			idx++
		default:
			return idx
		}
	}
	return idx
}

func semaProjectReferencedTopLevelValueEnd(source string, start int) int {
	parens, brackets, braces, angles := 0, 0, 0, 0
	for i := start; i < len(source); i++ {
		switch source[i] {
		case '/':
			if end, ok := skipSemaComment(source, i); ok {
				i = end
			}
		case '\'':
			i = skipSemaString(source, i)
		case '(':
			parens++
		case ')':
			if parens > 0 {
				parens--
			}
		case '[':
			brackets++
		case ']':
			if brackets > 0 {
				brackets--
			}
		case '{':
			braces++
		case '}':
			if braces > 0 {
				braces--
			}
		case '<':
			if parens == 0 && brackets == 0 && braces == 0 && looksLikeSemaGenericOpen(source, i) {
				angles++
			}
		case '>':
			if parens == 0 && brackets == 0 && braces == 0 && angles > 0 {
				angles--
			}
		case ',':
			if parens == 0 && brackets == 0 && braces == 0 && angles == 0 {
				return i
			}
		}
	}
	return len(source)
}

func semaProjectReferencedSObjectIDValue(value string) string {
	value = strings.TrimSpace(value)
	varStart, varEnd, ok := semaProjectReferencedScanIdentifierAt(value, 0)
	if !ok {
		return ""
	}
	i := semaProjectReferencedSkipSpaces(value, varEnd)
	if i >= len(value) || value[i] != '.' {
		return ""
	}
	fieldStart := semaProjectReferencedSkipSpaces(value, i+1)
	fieldStart, fieldEnd, ok := semaProjectReferencedScanIdentifierAt(value, fieldStart)
	if !ok || !strings.EqualFold(value[fieldStart:fieldEnd], "Id") {
		return ""
	}
	if semaProjectReferencedSkipSpaces(value, fieldEnd) != len(value) {
		return ""
	}
	return value[varStart:varEnd]
}

func semaCollectProjectReferencedMemberFieldAt(ctx *semaProjectReferencedSchemaContext, scanSource string, varTypes map[string]string, start, end int, fields *[]semaProjectReferencedSchemaFieldReference, seen map[semaProjectReferencedSchemaFieldReference]struct{}) int {
	var parts [5]string
	partCount := 1
	parts[0] = scanSource[start:end]
	j := semaProjectReferencedSkipSpaces(scanSource, end)
	for j < len(scanSource) && scanSource[j] == '.' {
		nextStart := semaProjectReferencedSkipSpaces(scanSource, j+1)
		partStart, partEnd, partOK := semaProjectReferencedScanIdentifierAt(scanSource, nextStart)
		if !partOK {
			break
		}
		if partCount < len(parts) {
			parts[partCount] = scanSource[partStart:partEnd]
		}
		partCount++
		end = partEnd
		j = semaProjectReferencedSkipSpaces(scanSource, end)
	}
	if partCount < 2 {
		return end
	}
	if partCount >= 5 &&
		strings.EqualFold(parts[0], "Schema") &&
		strings.EqualFold(parts[1], "SObjectType") &&
		strings.EqualFold(parts[3], "fields") {
		semaAppendProjectReferencedSchemaFieldReference(fields, seen, semaProjectReferencedSchemaFieldReference{objectName: parts[2], fieldName: parts[4]})
		return end
	}
	if partCount >= 4 &&
		strings.EqualFold(parts[1], "SObjectType") &&
		strings.EqualFold(parts[2], "fields") {
		semaAppendProjectReferencedSchemaFieldReference(fields, seen, semaProjectReferencedSchemaFieldReference{objectName: parts[0], fieldName: parts[3]})
		return end
	}
	if j < len(scanSource) && scanSource[j] == '(' {
		return end
	}
	if objectName, ok := varTypes[normalizeName(parts[0])]; ok {
		semaAppendProjectReferencedSchemaFieldReference(fields, seen, semaProjectReferencedSchemaFieldReference{objectName: objectName, fieldName: parts[1]})
	}
	if _, ok := ctx.schemaObjectIndex(parts[0], false); ok || semaProjectReferencedSchemaObjectLikeName(parts[0]) {
		semaAppendProjectReferencedSchemaFieldReference(fields, seen, semaProjectReferencedSchemaFieldReference{objectName: parts[0], fieldName: parts[1]})
	}
	return end
}

func semaRecordProjectReferencedSchemaField(ctx *semaProjectReferencedSchemaContext, objectName, fieldName string) {
	semaRecordProjectReferencedSchemaFieldWithType(ctx, objectName, fieldName, "")
}

func semaRecordProjectReferencedSchemaFieldWithType(ctx *semaProjectReferencedSchemaContext, objectName, fieldName, fieldType string) {
	fieldName = strings.TrimSpace(fieldName)
	// Most references repeat one that found its field. The field stays, and a
	// type it was given stays, so the repetition finds and changes nothing.
	reference := semaProjectReferencedSchemaFieldReference{objectName, fieldName, fieldType}
	if objects, ok := ctx.settled[reference]; ok && objects == len(ctx.objects) {
		if semaRepeatNameAnswers {
			ctx.repeatSettled(reference)
		}
		return
	}
	if semaSkipProjectReferencedSchemaField(fieldName) {
		return
	}
	idx, ok := ctx.schemaObjectIndex(objectName, semaProjectReferencedSchemaObjectLikeName(objectName))
	if !ok {
		return
	}
	if ctx.schemaNameIsChildRelationship(ctx.objects[idx].Name, fieldName) {
		return
	}
	if ctx.unsuppliedFieldRejects(ctx.objects[idx].Name, fieldName) {
		return
	}
	guessed := true
	if semaProjectReferencedSchemaAPINamesMatch(ctx.namespace, fieldName, "Name") {
		fieldType = "Text"
		guessed = false
	}
	for _, field := range ctx.objects[idx].Fields {
		if semaProjectReferencedSchemaAPINamesMatch(ctx.namespace, field.Name, fieldName) || semaProjectReferencedSchemaAPINamesMatch(ctx.namespace, field.RelationshipName, fieldName) {
			if fieldType != "" {
				before := len(ctx.objects[idx].Fields)
				ctx.objects[idx].Fields = semaProjectReferencedUpsertSchemaField(ctx.ownFields(idx), schema.Field{Name: fieldName, Type: fieldType, TypeGuessed: guessed})
				if len(ctx.objects[idx].Fields) != before {
					return
				}
			}
			if ctx.settled == nil {
				ctx.settled = make(map[semaProjectReferencedSchemaFieldReference]int)
			}
			ctx.settled[reference] = len(ctx.objects)
			return
		}
	}
	if !ctx.allowsFieldInference(ctx.objects[idx].Name) || ctx.customSchemaClosed && semaCustomFieldName(fieldName) {
		return
	}
	if fieldType == "" {
		fieldType = semaApexTypeForSchemaField(schema.Field{Name: fieldName, Type: "Object"})
	}
	if fieldType == "" {
		fieldType = "Any"
	}
	ctx.objects[idx].Fields = semaProjectReferencedUpsertSchemaField(ctx.ownFields(idx), schema.Field{Name: fieldName, Type: fieldType, TypeGuessed: guessed})
}

// repeatSettled records a settled reference again and panics if that changes
// something. The tests of this package do it for every one.
func (ctx *semaProjectReferencedSchemaContext) repeatSettled(reference semaProjectReferencedSchemaFieldReference) {
	idx, found := ctx.schemaObjectIndex(reference.objectName, false)
	if !found {
		panic(fmt.Sprintf("the object of the settled field %+v is unknown", reference))
	}
	objects, fields := len(ctx.objects), slices.Clone(ctx.objects[idx].Fields)
	delete(ctx.settled, reference)
	semaRecordProjectReferencedSchemaFieldWithType(ctx, reference.objectName, reference.fieldName, reference.fieldType)
	if len(ctx.objects) != objects || !reflect.DeepEqual(ctx.objects[idx].Fields, fields) {
		panic(fmt.Sprintf("the settled field %+v changes its object", reference))
	}
}

func semaRecordProjectReferencedLookupSchemaField(ctx *semaProjectReferencedSchemaContext, objectName, fieldName, parentObjectName string) {
	fieldName = strings.TrimSpace(fieldName)
	parentObjectName = strings.TrimSpace(parentObjectName)
	if semaSkipProjectReferencedSchemaField(fieldName) || parentObjectName == "" {
		return
	}
	idx, ok := ctx.schemaObjectIndex(objectName, semaProjectReferencedSchemaObjectLikeName(objectName))
	if !ok {
		return
	}
	parentIdx, parentOK := ctx.schemaObjectIndex(parentObjectName, semaProjectReferencedSchemaObjectLikeName(parentObjectName))
	if parentOK {
		parentObjectName = ctx.objects[parentIdx].Name
	} else if ctx.customSchemaClosed {
		return
	}
	if ctx.schemaNameIsChildRelationship(ctx.objects[idx].Name, fieldName) {
		return
	}
	relationshipName := semaProjectReferencedParentRelationshipName(fieldName)
	if relationshipName == "" {
		semaRecordProjectReferencedSchemaField(ctx, objectName, fieldName)
		return
	}
	if ctx.unsuppliedFieldRejects(ctx.objects[idx].Name, fieldName) {
		return
	}
	for _, field := range ctx.objects[idx].Fields {
		if semaProjectReferencedSchemaAPINamesMatch(ctx.namespace, field.RelationshipName, relationshipName) && len(field.ReferenceTo) > 0 {
			return
		}
	}
	if !ctx.allowsFieldInference(ctx.objects[idx].Name) || ctx.customSchemaClosed && semaCustomFieldName(fieldName) {
		return
	}
	ctx.objects[idx].Fields = semaProjectReferencedUpsertSchemaField(ctx.ownFields(idx), schema.Field{
		Name:             fieldName,
		Type:             "Lookup",
		ReferenceTo:      []string{parentObjectName},
		RelationshipName: relationshipName,
		TypeGuessed:      true,
	})
}

func semaProjectReferencedUpsertSchemaField(fields []schema.Field, incoming schema.Field) []schema.Field {
	for i, existing := range fields {
		if !semaSchemaAPINameEquivalent(existing.Name, incoming.Name) {
			continue
		}
		if incoming.Type != "" && (fields[i].Type == "" || strings.EqualFold(fields[i].Type, "Any") || strings.EqualFold(fields[i].Type, "Object")) {
			fields[i].Type = incoming.Type
			fields[i].TypeGuessed = incoming.TypeGuessed
		}
		if len(fields[i].ReferenceTo) == 0 && len(incoming.ReferenceTo) > 0 {
			fields[i].ReferenceTo = append([]string(nil), incoming.ReferenceTo...)
			fields[i].TypeGuessed = fields[i].TypeGuessed || incoming.TypeGuessed
		}
		if fields[i].RelationshipName == "" {
			fields[i].RelationshipName = incoming.RelationshipName
		}
		if fields[i].ChildRelationshipName == "" {
			fields[i].ChildRelationshipName = incoming.ChildRelationshipName
		}
		return fields
	}
	return append(fields, incoming)
}

func semaProjectReferencedSchemaFieldTypeFromValue(value string) string {
	value = strings.TrimSpace(value)
	switch {
	case value == "":
		return ""
	case strings.HasPrefix(value, "'"):
		return "Text"
	case strings.EqualFold(value, "true"), strings.EqualFold(value, "false"):
		return "Checkbox"
	case semaDecimalLiteral(value), semaIntLiteral(value):
		return "Number"
	case !strings.Contains(value, "("):
		return ""
	}
	compact := strings.ToLower(strings.Join(strings.Fields(value), ""))
	switch {
	case strings.Contains(compact, ".format("), strings.Contains(compact, ".formatgmt("):
		return "Text"
	case strings.HasPrefix(compact, "date.today("), strings.HasPrefix(compact, "system.date.today("), strings.HasPrefix(compact, "date.newinstance("):
		return "Date"
	case strings.HasPrefix(compact, "datetime.now("), strings.HasPrefix(compact, "system.now("), strings.HasPrefix(compact, "system.datetime.now("), strings.HasPrefix(compact, "datetime.newinstance("):
		return "Datetime"
	default:
		return ""
	}
}

func semaProjectReferencedSchemaAPINamesMatch(namespace, left, right string) bool {
	left = strings.TrimSpace(left)
	right = strings.TrimSpace(right)
	if left == "" || right == "" {
		return false
	}
	if strings.EqualFold(left, right) {
		return true
	}
	if namespaced, ok := semaProjectNamespacedAPIName(namespace, right); ok && strings.EqualFold(left, namespaced) {
		return true
	}
	if namespaced, ok := semaProjectNamespacedAPIName(namespace, left); ok && strings.EqualFold(namespaced, right) {
		return true
	}
	if local, ok := semaProjectLocalAPIName(namespace, left); ok && strings.EqualFold(local, right) {
		return true
	}
	if local, ok := semaProjectLocalAPIName(namespace, right); ok && strings.EqualFold(left, local) {
		return true
	}
	return storage.MatchesAPIName(namespace, left, right)
}

func semaProjectReferencedSchemaObjectLikeName(name string) bool {
	name = strings.TrimSpace(name)
	if semaHasAPISuffixFold(name, "__c") || semaHasAPISuffixFold(name, "__mdt") || semaHasAPISuffixFold(name, "__e") {
		return true
	}
	_, ok := semaProjectReferencedStandardSObjectNames()[name]
	return ok
}

var semaProjectReferencedStandardSObjectNameCache struct {
	once  sync.Once
	names map[string]struct{}
}

// semaProjectReferencedStandardSObjectNames builds the set on first use. At
// package init it forced storage to decode its feature describe sidecar in
// every process, including ones that never check a class.
func semaProjectReferencedStandardSObjectNames() map[string]struct{} {
	semaProjectReferencedStandardSObjectNameCache.once.Do(func() {
		names := append(storage.KnownStandardObjectNames(), semaAdditionalStandardSObjectNames()...)
		out := make(map[string]struct{}, len(names))
		for _, name := range names {
			out[name] = struct{}{}
		}
		semaProjectReferencedStandardSObjectNameCache.names = out
	})
	return semaProjectReferencedStandardSObjectNameCache.names
}

func semaProjectReferencedParentRelationshipName(fieldName string) string {
	fieldName = strings.TrimSpace(fieldName)
	switch {
	case semaHasAPISuffixFold(fieldName, "__c") && len(fieldName) > 3:
		return fieldName[:len(fieldName)-3] + "__r"
	case semaHasAPISuffixFold(fieldName, "id") && len(fieldName) > 2:
		return fieldName[:len(fieldName)-2]
	default:
		return ""
	}
}

func semaSkipProjectReferencedSchemaField(fieldName string) bool {
	fieldName = strings.TrimSpace(fieldName)
	return fieldName == "" ||
		semaHasAPISuffixFold(fieldName, "__r") ||
		semaHasAPISuffixFold(fieldName, "__pc") ||
		semaHasAPISuffixFold(fieldName, "__pr") ||
		semaProjectReferencedCommonRelationshipName(fieldName) ||
		strings.EqualFold(fieldName, "class") ||
		strings.EqualFold(fieldName, "SObjectType") ||
		strings.EqualFold(fieldName, "Fields")
}

func semaProjectReferencedCommonRelationshipName(name string) bool {
	return strings.EqualFold(name, "recordtype") ||
		strings.EqualFold(name, "owner") ||
		strings.EqualFold(name, "createdby") ||
		strings.EqualFold(name, "lastmodifiedby") ||
		strings.EqualFold(name, "setupowner") ||
		strings.EqualFold(name, "contact") ||
		strings.EqualFold(name, "account") ||
		strings.EqualFold(name, "parent") ||
		strings.EqualFold(name, "parentaccount") ||
		strings.EqualFold(name, "user")
}

func semaHasAPISuffixFold(name, suffix string) bool {
	if len(name) < len(suffix) {
		return false
	}
	return strings.EqualFold(name[len(name)-len(suffix):], suffix)
}

func semaProjectReferencedScanIdentifier(source string, start int) (int, int, bool) {
	if start < 0 {
		start = 0
	}
	for start < len(source) && !semaProjectReferencedIdentifierStart(source[start]) {
		start++
	}
	return semaProjectReferencedScanIdentifierAt(source, start)
}

func semaProjectReferencedScanIdentifierAt(source string, start int) (int, int, bool) {
	if start >= len(source) {
		return 0, 0, false
	}
	if !semaProjectReferencedIdentifierStart(source[start]) {
		return 0, 0, false
	}
	if start > 0 && semaProjectReferencedIdentifierPart(source[start-1]) {
		return 0, 0, false
	}
	end := start + 1
	for end < len(source) && semaProjectReferencedIdentifierPart(source[end]) {
		end++
	}
	return start, end, true
}

func semaProjectReferencedIdentifierStart(ch byte) bool {
	return (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || ch == '_'
}

func semaProjectReferencedIdentifierPart(ch byte) bool {
	return semaProjectReferencedIdentifierStart(ch) || (ch >= '0' && ch <= '9')
}

func semaProjectReferencedSkipSpaces(source string, idx int) int {
	for idx < len(source) {
		switch source[idx] {
		case ' ', '\t', '\r', '\n':
			idx++
		default:
			return idx
		}
	}
	return idx
}

func semaProjectReferencedMatchingParen(source string, open int) (int, bool) {
	if open < 0 || open >= len(source) || source[open] != '(' {
		return 0, false
	}
	depth := 0
	for i := open; i < len(source); i++ {
		switch source[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i, true
			}
		}
	}
	return 0, false
}

func semaProjectReferencedSchemaScanSource(source string) string {
	return newSourceFacts(source).schemaScanSource()
}
