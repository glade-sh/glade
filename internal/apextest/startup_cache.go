package apextest

import (
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/startupcache"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/visualforce"
	"github.com/glade-sh/glade/internal/vm"
)

var disableDiskCache atomic.Bool

// This version identifies the compiled Apex runtime stored in the startup cache.
// Change it when a cached runtime can no longer be reused safely.
const testRuntimeCacheABI = "apextest-runtime-v78"

// TestRuntimeCacheABI is the runtime version used by the test runner and cache status.
const TestRuntimeCacheABI = testRuntimeCacheABI

func DisableDiskCacheForTesting() func() {
	wasDisabled := disableDiskCache.Load()
	disableDiskCache.Store(true)
	return func() {
		disableDiskCache.Store(wasDisabled)
	}
}

// EnableDiskCacheForTesting enables the disk cache until the returned restore
// function is called. It lets integration tests exercise cache-enabled paths
// when their package test harness disables disk I/O by default.
func EnableDiskCacheForTesting() func() {
	wasDisabled := disableDiskCache.Load()
	disableDiskCache.Store(false)
	return func() {
		disableDiskCache.Store(wasDisabled)
	}
}

func diskCacheEnabled() bool {
	return !disableDiskCache.Load()
}

func diskRuntimeCacheKey(index typesys.Index, key runtimeCacheKey, input *startupcache.ValidatedInput) string {
	diskKey := string(key)
	if input.HasApplicationFiles() {
		// Earlier caches stored Classic menu visibility separately from its tab grants.
		diskKey += "|application-menu-grants-v4"
	}
	if input.HasProfileFiles() {
		// Older cached orgs omit the profile mappings used by record-type describe.
		diskKey += "|describe-record-type-profiles-v1"
	}
	if input.HasVisualforcePages() {
		// The index can predate these files. Older readers cannot validate
		// a cold registration with registry candidates.
		diskKey += "|visualforce-registry-candidates-v2"
	}
	for _, object := range index.Objects {
		if object.HasCompleteFieldSnapshot() {
			// Earlier runtimes could share the same content key without
			// preserving the authority of a verified field inventory.
			diskKey += "|complete-field-snapshot-v1"
			break
		}
	}
	for _, object := range index.Objects {
		if schema.TracksCustomObjectDeploymentOrder(object.Name) {
			// Earlier payloads derived deployment order from the sorted index.
			diskKey += "|custom-object-deployment-order-v2"
			break
		}
	}
	// Existing runtimes could have lowered an adjacent inline SOSL parent
	// path with synthetic spaces when the component compiled before API 62.
	legacyInlineSOSL := func(api string) bool {
		return apexversion.AtLeast(api, 50) && apexversion.Before(api, 62)
	}
	// Persisted descriptors written before saved Apex versions were retained
	// cannot distinguish legacy hierarchy custom-setting initializer frames.
	legacyClass := slices.ContainsFunc(index.Types, func(typ typesys.TypeSymbol) bool {
		return typ.HasSourceSnapshot() && apexversion.Before(typ.RequestedAPIVersion, 25)
	})
	legacyTrigger := slices.ContainsFunc(index.Triggers, func(trigger typesys.TriggerSymbol) bool {
		return trigger.HasSourceSnapshot() && apexversion.Before(trigger.RequestedAPIVersion, 22)
	})
	if legacyClass || legacyTrigger {
		diskKey += "|hierarchy-saved-api-v1"
	}
	for _, typ := range index.Types {
		if typ.HasSourceSnapshot() && legacyInlineSOSL(typ.EffectiveAPIVersion) {
			return diskKey + "|legacy-inline-sosl-parent-path-v1"
		}
	}
	for _, trigger := range index.Triggers {
		if trigger.HasSourceSnapshot() && legacyInlineSOSL(trigger.EffectiveAPIVersion) {
			return diskKey + "|legacy-inline-sosl-parent-path-v1"
		}
	}
	return diskKey
}

func tryLoadDiskRuntime(index typesys.Index) (runtimeCacheEntry, bool) {
	key := runtimeKey(index)
	return tryLoadDiskRuntimeWithSourceDigests(index, nil, key)
}

func tryLoadDiskRuntimeWithSourceDigests(index typesys.Index, digests *typesys.SourceDigestSet, key runtimeCacheKey) (runtimeCacheEntry, bool) {
	if !diskCacheEnabled() {
		return runtimeCacheEntry{}, false
	}
	input, err := validatedDiskRuntimeInput(index, digests)
	if err != nil {
		return runtimeCacheEntry{}, false
	}
	return tryLoadDiskRuntimeWithValidatedInput(index, key, input)
}

func tryLoadDiskRuntimeWithValidatedInput(index typesys.Index, key runtimeCacheKey, input *startupcache.ValidatedInput) (runtimeCacheEntry, bool) {
	if !diskCacheEnabled() {
		return runtimeCacheEntry{}, false
	}
	root := strings.TrimSpace(index.Project.Root)
	if root == "" {
		return runtimeCacheEntry{}, false
	}
	root = filepath.Clean(root)
	entry, err := startupcache.ReadFreshRuntimeWithValidatedInput(root, startupcache.SubdirTest, startupcache.Version, testRuntimeCacheABI, diskRuntimeCacheKey(index, key, input), input)
	if err != nil || entry == nil || staleDiskPageRegistrations(input, entry.Runtime) {
		return runtimeCacheEntry{}, false
	}
	entry.Org.SetSourceNamespaces(index.SourceNamespaces)
	return runtimeCacheEntryFromStartup(*entry, visualforcePagesDeclared(index))
}

func tryLoadDiskRuntimeWithPerf(index typesys.Index, digests *typesys.SourceDigestSet, key runtimeCacheKey, counters *runPerfCounters) (runtimeCacheEntry, bool) {
	if !diskCacheEnabled() {
		return runtimeCacheEntry{}, false
	}
	input, err := validatedDiskRuntimeInput(index, digests)
	if err != nil {
		return runtimeCacheEntry{}, false
	}
	return tryLoadDiskRuntimeWithPerfValidatedInput(index, key, input, counters)
}

func tryLoadDiskRuntimeWithPerfValidatedInput(index typesys.Index, key runtimeCacheKey, input *startupcache.ValidatedInput, counters *runPerfCounters) (runtimeCacheEntry, bool) {
	if !diskCacheEnabled() {
		return runtimeCacheEntry{}, false
	}
	root := strings.TrimSpace(index.Project.Root)
	if root == "" {
		return runtimeCacheEntry{}, false
	}
	root = filepath.Clean(root)
	entry, stats, err := startupcache.ReadFreshRuntimeWithValidatedInputAndStats(root, startupcache.SubdirTest, startupcache.Version, testRuntimeCacheABI, diskRuntimeCacheKey(index, key, input), input)
	counters.phases.cacheValidateNS.Add(stats.ValidationNS)
	counters.phases.cacheDecodeNS.Add(stats.DecodeNS)
	if err != nil || entry == nil || staleDiskPageRegistrations(input, entry.Runtime) {
		return runtimeCacheEntry{}, false
	}
	entry.Org.SetSourceNamespaces(index.SourceNamespaces)
	return runtimeCacheEntryFromStartupWithPerf(*entry, visualforcePagesDeclared(index), counters)
}

// Unverified registrations may include pages supplied by the accepted registry.
func staleDiskPageRegistrations(input *startupcache.ValidatedInput, runtime startupcache.CompiledRuntime) bool {
	if !runtime.PageSourcesValidated && (input.HasVisualforcePages() || len(runtime.PageNames) != 0) {
		return true
	}
	for root, files := range runtime.PageRegistryCandidates {
		if visualforce.HasAcceptedPageForFiles(root, files) {
			return true
		}
	}
	return false
}

func persistDiskRuntime(index typesys.Index, digests *typesys.SourceDigestSet, key runtimeCacheKey, org storage.OrgState, entry runtimeCacheEntry) {
	if !diskCacheEnabled() {
		return
	}
	input, err := validatedDiskRuntimeInput(index, digests)
	if err != nil {
		return
	}
	persistDiskRuntimeWithValidatedInput(index, key, org, entry, input, false)
}

// persistable reports whether a later run can start from the saved entry. The
// file has no place for a trigger that did not compile: a run restored from it
// would pass tests that fail for that trigger here.
func (entry runtimeCacheEntry) persistable() bool {
	return !entry.pageRegistry.retained && len(entry.TriggerErrors) == 0
}

func persistDiskRuntimeWithValidatedInput(index typesys.Index, key runtimeCacheKey, org storage.OrgState, entry runtimeCacheEntry, input *startupcache.ValidatedInput, deferWrite bool) {
	if !diskCacheEnabled() || !entry.persistable() {
		return
	}
	root := strings.TrimSpace(index.Project.Root)
	if root == "" {
		return
	}
	canonicalRoot, err := filepath.Abs(root)
	if err != nil || input == nil || filepath.Clean(canonicalRoot) != input.ProjectRoot() {
		return
	}
	runtimeKey := diskRuntimeCacheKey(index, key, input)
	if deferWrite && !startupcache.MissedBefore(canonicalRoot, startupcache.SubdirTest, runtimeKey) {
		return
	}
	cacheEntry, err := startupcache.NewEntryWithValidatedInput(input, org, startupcache.CompiledRuntime{
		Methods:                entry.Methods,
		Classes:                PersistableClasses(entry.Classes),
		Triggers:               entry.Triggers,
		PageNames:              entry.PageNames,
		PageSourcesValidated:   true,
		PageRegistryCandidates: entry.pageRegistry.candidates,
	})
	if err != nil {
		return
	}
	cacheEntry.RuntimeABI = testRuntimeCacheABI
	cacheEntry.RuntimeKey = runtimeKey
	_ = startupcache.Write(&cacheEntry, startupcache.SubdirTest)
}

func persistDiskRuntimeWithPerf(index typesys.Index, digests *typesys.SourceDigestSet, key runtimeCacheKey, org storage.OrgState, entry runtimeCacheEntry, counters *runPerfCounters) {
	if !diskCacheEnabled() {
		return
	}
	input, err := validatedDiskRuntimeInput(index, digests)
	if err != nil {
		return
	}
	persistDiskRuntimeWithPerfValidatedInput(index, key, org, entry, input, counters, false)
}

func persistDiskRuntimeWithPerfValidatedInput(index typesys.Index, key runtimeCacheKey, org storage.OrgState, entry runtimeCacheEntry, input *startupcache.ValidatedInput, counters *runPerfCounters, deferWrite bool) {
	if !diskCacheEnabled() || !entry.persistable() {
		return
	}
	root := strings.TrimSpace(index.Project.Root)
	if root == "" {
		return
	}
	canonicalRoot, err := filepath.Abs(root)
	if err != nil || input == nil || filepath.Clean(canonicalRoot) != input.ProjectRoot() {
		return
	}
	runtimeKey := diskRuntimeCacheKey(index, key, input)
	if deferWrite && !startupcache.MissedBefore(canonicalRoot, startupcache.SubdirTest, runtimeKey) {
		return
	}
	cacheEntry, err := startupcache.NewEntryWithValidatedInput(input, org, startupcache.CompiledRuntime{
		Methods:                entry.Methods,
		Classes:                PersistableClasses(entry.Classes),
		Triggers:               entry.Triggers,
		PageNames:              entry.PageNames,
		PageSourcesValidated:   true,
		PageRegistryCandidates: entry.pageRegistry.candidates,
	})
	if err != nil {
		return
	}
	cacheEntry.RuntimeABI = testRuntimeCacheABI
	cacheEntry.RuntimeKey = runtimeKey
	stats, _ := startupcache.WriteWithStats(&cacheEntry, startupcache.SubdirTest)
	counters.phases.cacheEncodeNS.Add(stats.EncodeNS)
}

func validatedDiskRuntimeInput(index typesys.Index, digests *typesys.SourceDigestSet) (*startupcache.ValidatedInput, error) {
	return validatedDiskRuntimeInputWithLookup(index, digests, nil)
}

func validatedDiskRuntimeInputWithLookup(index typesys.Index, digests *typesys.SourceDigestSet, lookup *runtimeDigestLookup) (*startupcache.ValidatedInput, error) {
	root := strings.TrimSpace(index.Project.Root)
	if root == "" {
		return nil, nil
	}
	if lookup == nil {
		return startupcache.ValidateInputWithSourceDigests(filepath.Clean(root), digests)
	}
	return startupcache.ValidateInputWithSourceDigestsAndScopedLookup(filepath.Clean(root), digests, lookup.eligible, lookup.current)
}

func validatedDiskRuntimeInputForPublication(index typesys.Index, digests *typesys.SourceDigestSet, lookup *startupcache.ValidatedInput, digestLookups ...*runtimeDigestLookup) (*startupcache.ValidatedInput, bool) {
	if lookup == nil {
		return nil, false
	}
	var digestLookup *runtimeDigestLookup
	if len(digestLookups) != 0 {
		digestLookup = digestLookups[0]
	}
	current, err := validatedDiskRuntimeInputWithLookup(index, digests, digestLookup)
	if err != nil || current == nil || current.Digest() != lookup.Digest() {
		return nil, false
	}
	return current, true
}

// pagesDeclared is visualforcePagesDeclared for the index that accepted entry.
func runtimeCacheEntryFromStartup(entry startupcache.Entry, pagesDeclared bool) (runtimeCacheEntry, bool) {
	runtime := CompiledProjectRuntime{
		Methods:   entry.Runtime.Methods,
		Classes:   RestoreLazyClasses(entry.Runtime.Classes),
		Triggers:  entry.Runtime.Triggers,
		PageNames: entry.Runtime.PageNames,
	}
	pageNames := append([]string(nil), runtime.PageNames...)
	baseMachine := vm.New(nil)
	baseMachine.SetTraceEnabled(false)
	registerVisualforcePages(baseMachine, pageNames, pagesDeclared)
	baseErr := registerBaseRuntime(baseMachine, runtime.Methods, runtime.Classes, runtime.Triggers)
	org := entry.Org
	return validateRestoredRuntimeEntry(runtimeCacheEntry{
		Methods:       runtime.Methods,
		Classes:       runtime.Classes,
		Triggers:      runtime.Triggers,
		TriggerErrors: nil,
		PageNames:     pageNames,
		pageRegistry:  pageRegistryState{candidates: entry.Runtime.PageRegistryCandidates},
		BaseErr:       baseErr,
		restored:      vm.NewRestoredRuntimeTemplate(org, baseMachine),
	})
}

func runtimeCacheEntryFromStartupWithPerf(entry startupcache.Entry, pagesDeclared bool, counters *runPerfCounters) (runtimeCacheEntry, bool) {
	projectStarted := time.Now()
	runtime := CompiledProjectRuntime{
		Methods:   entry.Runtime.Methods,
		Classes:   RestoreLazyClasses(entry.Runtime.Classes),
		Triggers:  entry.Runtime.Triggers,
		PageNames: entry.Runtime.PageNames,
	}
	pageNames := append([]string(nil), runtime.PageNames...)
	baseMachine := vm.New(nil)
	baseMachine.SetTraceEnabled(false)
	registerVisualforcePages(baseMachine, pageNames, pagesDeclared)
	baseErr := registerBaseRuntime(baseMachine, runtime.Methods, runtime.Classes, runtime.Triggers)
	counters.recordObservedPhaseDuration(&counters.phases.projectCompileNS, time.Since(projectStarted))

	orgStarted := time.Now()
	org := entry.Org
	restored := vm.NewRestoredRuntimeTemplate(org, baseMachine)
	counters.recordObservedPhaseDuration(&counters.phases.orgBuildNS, time.Since(orgStarted))
	return validateRestoredRuntimeEntry(runtimeCacheEntry{
		Methods:       runtime.Methods,
		Classes:       runtime.Classes,
		Triggers:      runtime.Triggers,
		TriggerErrors: nil,
		PageNames:     pageNames,
		pageRegistry:  pageRegistryState{candidates: entry.Runtime.PageRegistryCandidates},
		BaseErr:       baseErr,
		restored:      restored,
	})
}

func validateRestoredRuntimeEntry(entry runtimeCacheEntry) (runtimeCacheEntry, bool) {
	// Disk payloads are decoded and rebuilt outside the in-memory compiler
	// boundary. Validate their complete structure exactly once before they can
	// be published for narrow runner projections. The marker is not serialized.
	if !validateRuntimeCacheEntryStructure(entry) {
		return runtimeCacheEntry{}, false
	}
	entry.executionProjectionValidated = true
	return entry, true
}

type standardFieldScanResult struct {
	Inferred              map[string]map[string]storage.Field
	ChildRelationshipRefs map[string]projectChildRelationshipSourceReference
	CustomObjects         map[string]struct{}
	ListCustomSettings    map[string]struct{}
}

func mergeStandardFieldScanResults(results []standardFieldScanResult) standardFieldScanResult {
	out := standardFieldScanResult{
		Inferred:              make(map[string]map[string]storage.Field),
		ChildRelationshipRefs: make(map[string]projectChildRelationshipSourceReference),
		CustomObjects:         make(map[string]struct{}),
		ListCustomSettings:    make(map[string]struct{}),
	}
	for _, result := range results {
		for objectName, fields := range result.Inferred {
			if out.Inferred[objectName] == nil {
				out.Inferred[objectName] = make(map[string]storage.Field)
			}
			for fieldName, field := range fields {
				if _, ok := out.Inferred[objectName][fieldName]; !ok {
					out.Inferred[objectName][fieldName] = field
				}
			}
		}
		for key, ref := range result.ChildRelationshipRefs {
			out.ChildRelationshipRefs[key] = ref
		}
		for name := range result.CustomObjects {
			out.CustomObjects[name] = struct{}{}
		}
		for name := range result.ListCustomSettings {
			out.ListCustomSettings[name] = struct{}{}
		}
	}
	return out
}

func scanProjectReferencedStandardFieldsFromSource(org *storage.OrgState, source string, childRelationshipLookup *childRelationshipLookup) standardFieldScanResult {
	result := standardFieldScanResult{
		Inferred:              make(map[string]map[string]storage.Field),
		ChildRelationshipRefs: make(map[string]projectChildRelationshipSourceReference),
		CustomObjects:         make(map[string]struct{}),
		ListCustomSettings:    make(map[string]struct{}),
	}
	scan := standardFieldScan{
		org:           org,
		relationships: childRelationshipLookup,
		inferred:      result.Inferred,
		customObjects: result.CustomObjects,
	}
	matches := standardFieldMatchMemo.get(source, standardFieldMatchesFromSource)
	for _, ref := range matches.childRefs {
		key := strings.ToLower(ref.ParentObject + "\x00" + ref.ChildObject + "\x00" + ref.ChildRelationship)
		result.ChildRelationshipRefs[key] = ref
	}
	scanSource := matches.scanSource
	for _, object := range matches.packageObjects {
		if _, found := org.Objects[object]; !found {
			result.CustomObjects[object] = struct{}{}
		}
	}
	varTypes := make(map[string]string)
	for _, match := range matches.typed {
		if len(match) != 3 {
			continue
		}
		if _, ok := org.Objects[match[1]]; !ok && isCustomDataObjectKey(match[1]) {
			result.CustomObjects[match[1]] = struct{}{}
		}
		if _, ok := org.Objects[match[1]]; ok || isCustomDataObjectKey(match[1]) {
			varTypes[match[2]] = match[1]
		}
	}
	for _, match := range matches.booleanRight {
		if len(match) != 6 {
			continue
		}
		objectName, ok := varTypes[scanSource[match[2]:match[3]]]
		if !ok {
			continue
		}
		scan.recordStandardField(objectName, scanSource[match[4]:match[5]], true)
	}
	for _, match := range matches.booleanLeft {
		if len(match) != 6 {
			continue
		}
		objectName, ok := varTypes[scanSource[match[2]:match[3]]]
		if !ok {
			continue
		}
		scan.recordStandardField(objectName, scanSource[match[4]:match[5]], true)
	}
	for _, match := range matches.booleanNot {
		if len(match) != 6 {
			continue
		}
		objectName, ok := varTypes[scanSource[match[2]:match[3]]]
		if !ok {
			continue
		}
		scan.recordStandardField(objectName, scanSource[match[4]:match[5]], true)
	}
	for _, match := range matches.numericRight {
		if len(match) != 6 {
			continue
		}
		objectName, ok := varTypes[scanSource[match[2]:match[3]]]
		if !ok {
			continue
		}
		scan.recordStandardField(objectName, scanSource[match[4]:match[5]], true)
	}
	for _, match := range matches.numericLeft {
		if len(match) != 6 {
			continue
		}
		objectName, ok := varTypes[scanSource[match[2]:match[3]]]
		if !ok {
			continue
		}
		scan.recordStandardField(objectName, scanSource[match[4]:match[5]], true)
	}
	for _, match := range matches.getAll {
		if len(match) != 4 {
			continue
		}
		result.ListCustomSettings[scanSource[match[2]:match[3]]] = struct{}{}
	}
	for _, match := range matches.schemaFields {
		if len(match) != 6 || apexMemberReferenceIsCall(scanSource, match[1]) {
			continue
		}
		scan.recordStandardField(scanSource[match[2]:match[3]], scanSource[match[4]:match[5]], true)
	}
	for _, match := range matches.sobjectFields {
		if len(match) != 6 || apexMemberReferenceIsCall(scanSource, match[1]) {
			continue
		}
		scan.recordStandardField(scanSource[match[2]:match[3]], scanSource[match[4]:match[5]], true)
	}
	newLiterals := matches.newLiterals
	literals := matches.literals
	for _, match := range newLiterals {
		scan.recordLiteralLookupFields(scanSource, match, varTypes)
	}
	for _, match := range literals {
		scan.recordLiteralLookupFields(scanSource, match, varTypes)
	}
	for _, match := range newLiterals {
		scan.recordLiteralFields(scanSource, match)
	}
	for _, match := range literals {
		scan.recordLiteralFields(scanSource, match)
	}
	for _, match := range matches.staticFields {
		if len(match) != 6 || apexMemberReferenceIsCall(scanSource, match[1]) {
			continue
		}
		scan.recordStandardField(scanSource[match[2]:match[3]], scanSource[match[4]:match[5]], true)
	}
	for _, match := range matches.variableField {
		if len(match) != 6 || apexMemberReferenceIsCall(scanSource, match[1]) {
			continue
		}
		objectName, ok := varTypes[scanSource[match[2]:match[3]]]
		if !ok {
			continue
		}
		scan.recordStandardField(objectName, scanSource[match[4]:match[5]], true)
	}
	return result
}

type standardFieldScan struct {
	org              *storage.OrgState
	relationships    *childRelationshipLookup
	inferred         map[string]map[string]storage.Field
	customObjects    map[string]struct{}
	seen             map[standardFieldName]struct{}
	fieldNameScratch []byte
}

type standardFieldName struct{ object, field string }

func (s *standardFieldScan) recordInferredField(objectName, fieldName string, field storage.Field) {
	fields := s.inferred[objectName]
	if _, exists := fields[fieldName]; exists {
		return
	}
	// The scanner's field-name captures contain only ASCII characters. Keep
	// the first spelling and shape in the result while deduplicating by case.
	key := standardFieldName{object: objectName, field: fieldName}
	var folded []byte
	for i := 0; i < len(fieldName); i++ {
		c := fieldName[i]
		if c < 'A' || c > 'Z' {
			continue
		}
		if folded == nil {
			s.fieldNameScratch = append(s.fieldNameScratch[:0], fieldName...)
			folded = s.fieldNameScratch
		}
		folded[i] = c + ('a' - 'A')
	}
	if folded != nil {
		// The temporary string in the map lookup can use the scratch
		// bytes directly. Copy them only when retaining a new key.
		if _, exists := s.seen[standardFieldName{object: objectName, field: string(folded)}]; exists {
			return
		}
		key.field = string(folded)
	} else if _, exists := s.seen[key]; exists {
		return
	}
	if s.seen == nil {
		s.seen = make(map[standardFieldName]struct{})
	}
	s.seen[key] = struct{}{}
	if fields == nil {
		fields = make(map[string]storage.Field)
		s.inferred[objectName] = fields
	}
	fields[fieldName] = field
}

func (s *standardFieldScan) recordStandardField(objectName, fieldName string, allowCustomObject bool) {
	if strings.EqualFold(fieldName, "SObjectType") || strings.EqualFold(fieldName, "Fields") {
		return
	}
	state, ok := s.org.Objects[objectName]
	if !ok {
		if !isCustomDataObjectKey(objectName) {
			return
		}
		if allowCustomObject {
			s.customObjects[objectName] = struct{}{}
		}
		s.recordInferredField(objectName, fieldName, inferredReferencedField(fieldName))
		return
	}
	if _, ok := storage.ResolveFieldName(state.Definition, s.org.Namespace, fieldName); ok {
		return
	}
	if parentRelationshipKnown(state.Definition, fieldName) {
		return
	}
	if projectReferencedNameIsChildRelationship(*s.org, objectName, fieldName, s.relationships) {
		return
	}
	s.recordInferredField(objectName, fieldName, inferredReferencedField(fieldName))
}

func (s *standardFieldScan) recordLiteralFields(scanSource string, match []int) {
	if len(match) != 6 {
		return
	}
	objectName := scanSource[match[2]:match[3]]
	if _, ok := s.org.Objects[objectName]; !ok {
		if storage.StripAnyNamespaceToken(objectName) == objectName {
			return
		}
		s.customObjects[objectName] = struct{}{}
	}
	body := scanSource[match[4]:match[5]]
	for _, argMatch := range apexNamedArgumentPattern.FindAllStringSubmatchIndex(body, -1) {
		if len(argMatch) != 4 || !apexNamedArgumentStartsArgument(body, argMatch[0], argMatch[3]) {
			continue
		}
		s.recordStandardField(objectName, body[argMatch[2]:argMatch[3]], false)
	}
}

func (s *standardFieldScan) recordLiteralLookupFields(scanSource string, match []int, varTypes map[string]string) {
	if len(match) != 6 {
		return
	}
	objectName := scanSource[match[2]:match[3]]
	if _, ok := s.org.Objects[objectName]; !ok {
		if storage.StripAnyNamespaceToken(objectName) == objectName {
			return
		}
		s.customObjects[objectName] = struct{}{}
	}
	body := scanSource[match[4]:match[5]]
	for _, argMatch := range apexNamedArgumentSObjectIDPattern.FindAllStringSubmatchIndex(body, -1) {
		if len(argMatch) != 6 || !apexNamedArgumentStartsArgument(body, argMatch[0], argMatch[3]) {
			continue
		}
		parentObjectName, ok := varTypes[body[argMatch[4]:argMatch[5]]]
		if !ok {
			continue
		}
		s.recordLookupField(objectName, body[argMatch[2]:argMatch[3]], parentObjectName)
	}
}

func (s *standardFieldScan) recordLookupField(objectName, fieldName, parentObjectName string) {
	if strings.EqualFold(fieldName, "SObjectType") || strings.EqualFold(fieldName, "Fields") {
		return
	}
	canonicalParentObject, ok := storage.ResolveObjectName(*s.org, parentObjectName)
	if !ok {
		return
	}
	state, ok := s.org.Objects[objectName]
	if !ok {
		if _, stub := s.customObjects[objectName]; !stub {
			return
		}
	}
	if _, ok := storage.ResolveFieldName(state.Definition, s.org.Namespace, fieldName); ok {
		return
	}
	if projectReferencedNameIsChildRelationship(*s.org, objectName, fieldName, s.relationships) {
		return
	}
	field := storage.Field{
		APIName:     fieldName,
		Label:       fieldName,
		Type:        storage.FieldReference,
		DisplayType: string(storage.FieldReference),
		ReferenceTo: []string{canonicalParentObject},
	}
	field.RelationshipName = storage.ParentRelationshipName(field)
	if field.RelationshipName == "" || parentRelationshipKnown(state.Definition, field.RelationshipName) {
		return
	}
	s.recordInferredField(objectName, fieldName, field)
}

func parallelScanProjectReferencedStandardFields(org *storage.OrgState, index typesys.Index, cache *sourceCache, childRelationshipLookup *childRelationshipLookup) standardFieldScanResult {
	files := projectReferencedApexFiles(index)
	if len(files) == 0 {
		return standardFieldScanResult{}
	}
	if childRelationshipLookup == nil {
		childRelationshipLookup = projectReferencedChildRelationshipLookup(*org)
	}
	if compileWorkers(len(files)) <= 1 {
		var merged standardFieldScanResult
		for _, file := range files {
			cache.build.at("scan_standard_fields")
			if source, err := cache.read(file); err == nil {
				merged = mergeStandardFieldScanResults([]standardFieldScanResult{merged, scanProjectReferencedStandardFieldsFromSource(org, source, childRelationshipLookup)})
			}
		}
		return merged
	}
	results := make(chan standardFieldScanResult, len(files))
	runRuntimeBuildJobs(len(files), cache.build, "scan_standard_fields", func(i int) {
		if source, err := cache.read(files[i]); err == nil {
			results <- scanProjectReferencedStandardFieldsFromSource(org, source, childRelationshipLookup)
		}
	})
	close(results)
	collected := make([]standardFieldScanResult, 0, len(files))
	for r := range results {
		collected = append(collected, r)
	}
	return mergeStandardFieldScanResults(collected)
}

func projectReferencedApexFiles(index typesys.Index) []string {
	seen := make(map[string]bool)
	var files []string
	for _, typ := range index.Types {
		if !typ.HasSourceSnapshot() || typ.File == "" || typ.Dependency || seen[typ.File] {
			continue
		}
		seen[typ.File] = true
		files = append(files, typ.File)
	}
	return files
}

func applyStandardFieldScanResult(org *storage.OrgState, scan standardFieldScanResult) {
	for objectName := range scan.CustomObjects {
		ensurePermissionReferencedObject(org, objectName)
	}
	for objectName := range scan.ListCustomSettings {
		recordProjectReferencedListCustomSetting(org, objectName)
	}
	childRelationshipLookup := projectReferencedChildRelationshipLookup(*org)
	applyProjectReferencedSourceChildRelationships(org, scan.Inferred, scan.ChildRelationshipRefs, childRelationshipLookup)
	applyReferencedStandardFieldSet(org, scan.Inferred, childRelationshipLookup)
}
