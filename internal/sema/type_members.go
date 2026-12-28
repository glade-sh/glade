package sema

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
)

type typeMembers struct {
	name                              string
	effectiveAPIVersion               string
	requestedAPIVersion               string
	shortKey                          string
	namespace                         string
	dependency                        bool
	receiverDependencySource          bool
	receiverDependencyPeers           []string
	dataWeaveScriptResource           bool
	platform                          bool
	sobject                           bool
	platformEvent                     bool
	generatedHistory                  bool
	generatedFeed                     bool
	externalPackageSObject            bool
	partialSObject                    bool
	completeSchemaSObject             bool
	nestingDepth                      int
	testVisible                       bool
	isTest                            bool
	kind                              apexast.DeclarationKind
	superClass                        string
	interfaces                        []string
	modifiers                         []string
	constructorsAuthoritative         bool
	methods                           map[string][]typesys.MemberSymbol
	constructors                      []typesys.MemberSymbol
	fields                            map[string]typesys.MemberSymbol
	syntheticChildRelationshipAliases map[string]struct{}
	syntheticStandardSObject          bool
	standardSObjectFieldsLoaded       bool
	// withheldFields are platform fields the running user cannot see
	// (schema.Object.WithheldFields), by normalized name.
	withheldFields map[string]bool
	// enumValuesUnknown marks an enum of a package artifact that does not list
	// its constants. Artifacts built before 0.5 never list them.
	enumValuesUnknown bool
}

type semaTypeMemberModel struct {
	contactSharingModel         string
	orgShapeFeatures            []string
	customSchemaClosed          bool
	constructorDefinitions      sync.Map
	constructorSchemaOnce       sync.Once
	receiverDependencyInstalled bool
	customLabelNames            map[string]bool
	managedLabelNamespaces      []string
	customLabelsKnown           bool
	knowledgeEnabled            bool
	members                     map[string]typeMembers
	shortCandidates             map[string][]string
	ambiguousNamesOnce          sync.Once
	ambiguousNames              map[string]bool
	platform                    *semaLazyPlatformTypeMemberModel
	// sourceTypesByFile retains duplicate source-backed type variants that
	// share a global Apex name. A repository can contain independent SFDX
	// packages with the same class name; method-body analysis must overlay the
	// nested types from the file currently being checked instead of borrowing
	// whichever duplicate won the global precedence map.
	sourceTypesByFile map[string][]typesys.TypeSymbol
	// sourceMembersByUnit groups source-backed type members by their nearest
	// nested SFDX project and source tree. Aggregate corpus roots can contain
	// many independent projects, and a project can retain both force-app and
	// mdapi representations with the same Apex names.
	sourceMembersByUnit           map[string]map[string]typeMembers
	sourceUnitsWithDuplicates     map[string]bool
	sourceUnitByFile              map[string]string
	completeSourceNestedTypes     map[string]bool
	completeDependencyNestedTypes map[string]bool
	sourceScopeByAlias            map[string]semaSourceScope
	sourceProjectByUnit           map[string]string
	defaultSourceScope            semaSourceScope
}

type semaLazyPlatformTypeMemberModel struct {
	symbols      []typesys.TypeSymbol
	symbolsByKey map[string]*typesys.TypeSymbol
	// excludedByKey holds the keys a gated stub type the view leaves out
	// owns, as it owned them in the ungated view; disjoint from symbolsByKey.
	excludedByKey  map[string]int
	excluded       typesys.ExcludedPlatformTypes
	candidates     map[string][]string
	lookups        sync.Map
	fieldNamesOnce sync.Once
	fieldNames     map[string]struct{}
}

type semaPlatformTypeMemberLookup struct {
	members typeMembers
	ok      bool
}

func (m *semaTypeMemberModel) lookup(key string) (typeMembers, bool) {
	if m == nil {
		return typeMembers{}, false
	}
	if members, ok := m.members[key]; ok {
		return members, true
	}
	if m.platform != nil {
		return m.platform.lookup(key)
	}
	return typeMembers{}, false
}

func (m *semaTypeMemberModel) candidateKeys(short string) []string {
	if m == nil {
		return nil
	}
	if candidates := m.shortCandidates[short]; len(candidates) > 0 {
		return candidates
	}
	if m.platform != nil {
		return m.platform.candidateKeys(short)
	}
	return nil
}

func (m *semaTypeMemberModel) hasField(key string) bool {
	if m == nil || key == "" {
		return false
	}
	for _, members := range m.members {
		if _, ok := members.fields[key]; ok {
			return true
		}
	}
	return m.platform != nil && m.platform.hasField(key)
}

type semaTypeMemberState struct {
	base     *semaTypeMemberModel
	platform *semaTypeMemberModel
	// unknownHistory records speculative misses and every subsequently visible
	// hydrated field, including entries that are later replaced.
	unknownHistory *semaUnknownHistory
	// later, set by an incremental run, answers semaAnyKnownField after the
	// body pass for the history the run did not merge into the view.
	later *semaLaterHistory
	// The enclosing block's local methods are visible to its transient types.
	anonymousEnclosingMethods map[string][]resolvedMember
}

type semaTypeMemberView struct {
	triggerOwner string
	methodErrors map[int]*diagnostic.Range
	// statementsChecked is set when the statement check read the body.
	statementsChecked bool
	// bodyOwner and bodyMember are the class and the member of the checked
	// body, and bodyInherits tells that the class or one around it has a
	// superclass. checkedReceiver is the receiver of the call checked last.
	// hiddenDeclarations collects the offsets of its locals whose declared type
	// the class may not see.
	bodyOwner          *typesys.TypeSymbol
	bodyMember         *typesys.MemberSymbol
	bodyInherits       bool
	checkedReceiver    *checkedReceiver
	hiddenDeclarations *[]hiddenSpan

	state                     *semaTypeMemberState
	current                   map[string]typeMembers
	hydrated                  map[string]typeMembers
	canonical                 *semaCanonicalNames
	sourceUnit                string
	anonymous                 bool
	anonymousLocalMethod      bool
	savedNestedCursorLocal    bool
	cursorCountReceiver       bool
	savedPaginationBody       paginationScope
	savedPaginationReferences bool
	savedBodyBeforeAPI61      bool
	namedApexReferenceObjects bool
	namedApexReferenceMembers map[string]typeMembers
	hydrationEpoch            *uint64
	bodyFieldScopeMemo        *semaBodyFieldScopeMemo
	methodFamilies            map[semaMethodFamilyKey][]resolvedMember
	lastMethodFamily          semaMethodFamilyKey
	lastMethodFamilyValid     bool
	// lexicalShadows memoizes semaLexicalShadowingInner by owner and name.
	lexicalShadows map[string]string
	// answers is set where bodies are checked, not while the types are built,
	// and is shared by the copies a view makes for one body. A copy with other
	// current types must not keep it.
	answers *semaNameAnswers
	// inference holds the running text inferences and the answers they gave. It
	// belongs to one body.
	inference *semaInference
	// trace, when set, attributes hydration to the type being checked.
	trace *semaHydrationTrace
}

// A source declaration closes nested names only in its own project and
// namespace. Different source trees within one SFDX project share this scope.
type semaSourceScope struct {
	project   string
	namespace string
}

func (s *semaTypeMemberState) anonymousView() *semaTypeMemberView {
	view := s.view()
	view.anonymous = true
	return view
}

func semaSourceTypeInCallingScope(model *semaTypeMemberView, owner string, members typeMembers) bool {
	if model == nil || model.state == nil || model.state.base == nil {
		return false
	}
	base := model.state.base
	target, known := base.sourceScopeByAlias[normalizeName(members.name)]
	if !known {
		return false
	}
	if model.anonymous || owner == "" {
		return target == base.defaultSourceScope
	}
	if model.sourceUnit != "" {
		project, known := base.sourceProjectByUnit[model.sourceUnit]
		if !known {
			return false
		}
		current, known := model.lookupName(owner)
		if !known {
			return false
		}
		namespace := normalizeName(current.namespace)
		if namespace == "" {
			namespace = base.defaultSourceScope.namespace
		}
		return target == (semaSourceScope{project: project, namespace: namespace})
	}
	caller, known := base.sourceScopeByAlias[normalizeName(owner)]
	return known && caller == target
}

func newSemaTypeMemberState(base *semaTypeMemberModel) *semaTypeMemberState {
	return newSemaTypeMemberStateWithPlatform(base, semaPlatformTypeMemberModel())
}

func newSemaTypeMemberStateWithPlatform(base, platform *semaTypeMemberModel) *semaTypeMemberState {
	return &semaTypeMemberState{
		base:     base,
		platform: platform,
	}
}

func (s *semaTypeMemberState) view() *semaTypeMemberView {
	return &semaTypeMemberView{
		state:          s,
		hydrated:       make(map[string]typeMembers),
		canonical:      newSemaCanonicalNames(semaAnalysisCanonicalNameLimit),
		hydrationEpoch: new(uint64),
	}
}

func (v *semaTypeMemberView) fieldHydrationEpoch() *uint64 {
	if v.hydrationEpoch == nil {
		v.hydrationEpoch = new(uint64)
	}
	return v.hydrationEpoch
}

func (v *semaTypeMemberView) changedHydration() {
	epoch := v.fieldHydrationEpoch()
	*epoch++
}

// lookup finds a type by its normalized name. typeMembers is large, so it is
// copied once, from the map that has it to the caller.
func (v *semaTypeMemberView) lookup(key string) (members typeMembers, ok bool) {
	if v == nil || v.state == nil {
		return members, false
	}
	if members, ok = v.current[key]; ok {
		return members, true
	}
	if members, ok = v.hydrated[key]; ok {
		return members, true
	}
	if base := v.state.base; base != nil {
		if v.sourceUnit != "" {
			if members, ok = base.sourceMembersByUnit[v.sourceUnit][key]; ok {
				return members, true
			}
		}
		if members, ok = base.members[key]; ok {
			return members, true
		}
		if base.platform != nil {
			if members, ok = base.platform.lookup(key); ok {
				return members, true
			}
		}
	}
	if v.state.platform != nil {
		if members, ok = v.state.platform.lookup(key); ok {
			if v.trace != nil {
				v.trace.store(typeMembers{}, false, members)
			}
			v.hydrated[key] = members
			if v.state.unknownHistory != nil {
				v.state.unknownHistory.hydrated(members)
			}
			v.changedHydration()
			return members, true
		}
	}
	return v.namedApexReferenceObjectMembers(key)
}

// has reports whether lookup finds a type, without copying the type.
func (v *semaTypeMemberView) has(key string) bool {
	if v == nil || v.state == nil {
		return false
	}
	if _, ok := v.current[key]; ok {
		return true
	}
	if _, ok := v.hydrated[key]; ok {
		return true
	}
	if base := v.state.base; base != nil {
		if v.sourceUnit != "" {
			if _, ok := base.sourceMembersByUnit[v.sourceUnit][key]; ok {
				return true
			}
		}
		if _, ok := base.members[key]; ok {
			return true
		}
	}
	_, ok := v.lookup(key)
	return ok
}

func (v *semaTypeMemberView) hasName(name string) bool {
	return v.has(v.canonicalName(name))
}

func (v *semaTypeMemberView) get(key string) typeMembers {
	members, _ := v.lookup(key)
	return members
}

func (v *semaTypeMemberView) lookupName(name string) (typeMembers, bool) {
	return v.lookup(v.canonicalName(name))
}

func (v *semaTypeMemberView) canonicalName(name string) string {
	if v == nil || v.canonical == nil {
		return normalizeName(name)
	}
	return v.canonical.canonical(name)
}

// holdsClass reports whether key is the name of a class of the project or of a
// package. A platform type gives way to the object of its name.
func (v *semaTypeMemberView) holdsClass(key string) bool {
	if v == nil || v.state == nil {
		return false
	}
	members, ok := v.current[key]
	if !ok {
		members, ok = v.hydrated[key]
	}
	if base := v.state.base; !ok && base != nil {
		if v.sourceUnit != "" {
			members, ok = base.sourceMembersByUnit[v.sourceUnit][key]
		}
		if !ok {
			members, ok = base.members[key]
		}
	}
	return ok && !members.sobject && !members.platform
}

func (v *semaTypeMemberView) storeHydrated(key string, members typeMembers) {
	if v == nil || v.state == nil || key == "" {
		return
	}
	if v.namedApexReferenceObjects && members.platform && members.sobject {
		if name, ok := semaNamedApexReferenceObjectName(key); ok {
			if v.namedApexReferenceMembers == nil {
				v.namedApexReferenceMembers = make(map[string]typeMembers)
			}
			v.namedApexReferenceMembers[name] = members
			v.changedHydration()
			return
		}
	}
	if v.trace != nil {
		previous, replaced := v.hydrated[key]
		v.trace.store(previous, replaced, members)
	}
	v.hydrated[key] = members
	if v.state.unknownHistory != nil {
		v.state.unknownHistory.hydrated(members)
	}
	v.changedHydration()
}

func (v *semaTypeMemberView) shortCandidateKeys(short string) []string {
	if v == nil || v.state == nil {
		return nil
	}
	var base, platform []string
	if v.state.base != nil {
		base = v.state.base.candidateKeys(short)
	}
	if v.state.platform != nil {
		platform = v.state.platform.candidateKeys(short)
	}
	if len(base) == 0 {
		return platform
	}
	if len(platform) == 0 {
		return base
	}
	out := make([]string, 0, len(base)+len(platform))
	out = append(out, base...)
	seen := make(map[string]bool, len(base))
	for _, key := range base {
		seen[key] = true
	}
	for _, key := range platform {
		if !seen[key] {
			out = append(out, key)
		}
	}
	return out
}

var semaPlatformTypeMemberModelCache typesys.PlatformViewCache[*semaTypeMemberModel]

func semaPlatformTypeMemberModel() *semaTypeMemberModel {
	return semaPlatformTypeMemberModelCache.GetWithExcluded(buildSemaPlatformTypeMemberModelWithExcluded)
}

func buildSemaPlatformTypeMemberModel(symbols []typesys.TypeSymbol) *semaTypeMemberModel {
	return buildSemaPlatformTypeMemberModelWithExcluded(symbols, typesys.ExcludedPlatformTypes{})
}

func buildSemaPlatformTypeMemberModelWithExcluded(symbols []typesys.TypeSymbol, excluded typesys.ExcludedPlatformTypes) *semaTypeMemberModel {
	return &semaTypeMemberModel{
		members:  map[string]typeMembers{},
		platform: newSemaLazyPlatformTypeMemberModelWithExcluded(symbols, excluded),
	}
}

func newSemaLazyPlatformTypeMemberModel(symbols []typesys.TypeSymbol) *semaLazyPlatformTypeMemberModel {
	return newSemaLazyPlatformTypeMemberModelWithExcluded(symbols, typesys.ExcludedPlatformTypes{})
}

// semaPlatformSymbolKeyRef names the owner of a key: a view symbol, or the
// gated stub type at excluded index when symbol is nil.
type semaPlatformSymbolKeyRef struct {
	symbol   *typesys.TypeSymbol
	excluded int
}

func newSemaLazyPlatformTypeMemberModelWithExcluded(symbols []typesys.TypeSymbol, excluded typesys.ExcludedPlatformTypes) *semaLazyPlatformTypeMemberModel {
	// The typesys view is process-immutable. Index names once, then materialize
	// member maps only for symbols an analysis actually resolves. Gated stub
	// types the view leaves out are indexed by name in their ungated place and
	// built only when a lookup selects one.
	model := &semaLazyPlatformTypeMemberModel{
		symbols:      symbols,
		symbolsByKey: make(map[string]*typesys.TypeSymbol, len(symbols)*2),
		candidates:   make(map[string][]string),
		excluded:     excluded,
	}
	if excluded.Len() != 0 {
		model.excludedByKey = make(map[string]int)
	}
	exists := func(key string) bool {
		if _, ok := model.symbolsByKey[key]; ok {
			return true
		}
		_, ok := model.excludedByKey[key]
		return ok
	}
	put := func(key string, ref semaPlatformSymbolKeyRef) {
		if ref.symbol != nil {
			model.symbolsByKey[key] = ref.symbol
			delete(model.excludedByKey, key)
			return
		}
		delete(model.symbolsByKey, key)
		model.excludedByKey[key] = ref.excluded
	}
	shortAliases := make(map[string]semaPlatformSymbolKeyRef)
	ambiguousShortAliases := make(map[string]bool)
	typesys.EachPlatformTypeName(symbols, excluded, func(namespace, name string, _ apexast.DeclarationKind, symbol *typesys.TypeSymbol, excludedIndex int) {
		ref := semaPlatformSymbolKeyRef{symbol: symbol, excluded: excludedIndex}
		localKey := normalizeName(name)
		qualifiedKey := localKey
		if namespace != "" {
			qualifiedKey = normalizeName(namespace) + "." + localKey
		}
		short := semaShortTypeKeyFromNormalizedKey(localKey)
		// Platform symbols may carry the namespace separately from Name.
		// Neither representation may register an unavailable bare SObject name.
		referenceOnlyAlias := qualifiedKey != short && storage.IsReferenceOnlyStandardObject(short)
		if !exists(localKey) && (localKey != short || !referenceOnlyAlias) {
			put(localKey, ref)
		}
		put(qualifiedKey, ref)
		if short == "" {
			return
		}
		// A namespaced platform type cannot make an unavailable reference-only
		// SObject name resolve as a bare type. Keep its qualified entries above.
		if referenceOnlyAlias {
			return
		}
		if short != localKey {
			if existing, exists := shortAliases[short]; !exists {
				shortAliases[short] = ref
			} else if existing != ref {
				ambiguousShortAliases[short] = true
			}
			model.candidates[short] = appendUniqueSemaCandidate(model.candidates[short], short)
		}
		model.candidates[short] = appendUniqueSemaCandidate(model.candidates[short], localKey)
		model.candidates[short] = appendUniqueSemaCandidate(model.candidates[short], qualifiedKey)
	})
	for short, ref := range shortAliases {
		if !ambiguousShortAliases[short] {
			if !exists(short) {
				put(short, ref)
			}
		}
	}
	for short := range ambiguousShortAliases {
		if exists(short) {
			continue
		}
		candidates := model.candidates[short]
		filtered := candidates[:0]
		for _, candidate := range candidates {
			if candidate != short {
				filtered = append(filtered, candidate)
			}
		}
		model.candidates[short] = filtered
	}
	return model
}

// symbolForKey returns the platform symbol that owns key, building a gated
// stub symbol the view leaves out on first use.
func (m *semaLazyPlatformTypeMemberModel) symbolForKey(key string) (*typesys.TypeSymbol, bool) {
	if symbol, ok := m.symbolsByKey[key]; ok {
		return symbol, true
	}
	if index, ok := m.excludedByKey[key]; ok {
		return m.excluded.Symbol(index), true
	}
	return nil, false
}

func appendUniqueSemaCandidate(candidates []string, key string) []string {
	for _, existing := range candidates {
		if existing == key {
			return candidates
		}
	}
	return append(candidates, key)
}

func (m *semaLazyPlatformTypeMemberModel) lookup(key string) (typeMembers, bool) {
	if m == nil || key == "" {
		return typeMembers{}, false
	}
	if cached, ok := m.lookups.Load(key); ok {
		result := cached.(semaPlatformTypeMemberLookup)
		return semaCloneTypeMembers(result.members), result.ok
	}
	result := semaPlatformTypeMemberLookup{}
	if objectName, ok := semaStandardSObjectNameForKey(key); ok {
		result.members = semaStandardSObjectPlaceholder(objectName)
		result.ok = true
	} else if symbol, ok := m.symbolForKey(key); ok {
		result.members = semaTypeMembersFromPlatformSymbol(*symbol)
		result.ok = true
	} else {
		return typeMembers{}, false
	}
	actual, _ := m.lookups.LoadOrStore(key, result)
	result = actual.(semaPlatformTypeMemberLookup)
	return semaCloneTypeMembers(result.members), result.ok
}

func (m *semaLazyPlatformTypeMemberModel) candidateKeys(short string) []string {
	if m == nil || short == "" {
		return nil
	}
	return append([]string(nil), m.candidates[short]...)
}

func (m *semaLazyPlatformTypeMemberModel) hasField(key string) bool {
	if m == nil || key == "" {
		return false
	}
	m.fieldNamesOnce.Do(func() {
		fields := make(map[string]struct{})
		for i := range m.symbols {
			for _, member := range m.symbols[i].Members {
				if member.Kind == apexast.DeclarationField || member.Kind == apexast.DeclarationProperty {
					fields[normalizeName(member.Name)] = struct{}{}
				}
			}
		}
		m.fieldNames = fields
	})
	if _, ok := m.fieldNames[key]; ok {
		return true
	}
	return m.excluded.HasFieldName(key)
}

func semaTypeMembersFromPlatformSymbol(symbol typesys.TypeSymbol) typeMembers {
	members := typeMembers{
		name:                      semaTypeMembersName(symbol),
		effectiveAPIVersion:       symbol.EffectiveAPIVersion,
		shortKey:                  semaShortTypeKey(symbol.Name),
		namespace:                 symbol.Namespace,
		dependency:                true,
		platform:                  true,
		kind:                      symbol.Kind,
		superClass:                symbol.SuperClass,
		interfaces:                append([]string(nil), symbol.Interfaces...),
		modifiers:                 append([]string(nil), symbol.Modifiers...),
		constructorsAuthoritative: symbol.ConstructorsAuthoritative,
		methods:                   make(map[string][]typesys.MemberSymbol),
		fields:                    make(map[string]typesys.MemberSymbol),
	}
	for _, member := range symbol.Members {
		member = semaCloneMemberSymbol(member)
		switch member.Kind {
		case apexast.DeclarationMethod:
			key := normalizeName(member.Name)
			members.methods[key] = append(members.methods[key], member)
		case apexast.DeclarationConstructor:
			members.constructors = append(members.constructors, member)
		case apexast.DeclarationField, apexast.DeclarationProperty:
			members.fields[normalizeName(member.Name)] = member
		}
	}
	return members
}

const semaCurrentTypeScopeKey = "__glade_current_type"

const semaInferenceDepthScopeKey = "__glade_inference_depth"

const semaSyntheticStandardSObjectFieldModifier = "__glade_standard_sobject_field"

const semaDeclaredFeatureFieldModifier = "__glade_declared_feature_field"

// semaMemberParameterNames returns the case-insensitive parameter name set for
// a method or constructor. Locals and nested bindings may not reuse these names.
func semaMemberParameterNames(member typesys.MemberSymbol) map[string]struct{} {
	if len(member.Parameters) == 0 {
		return nil
	}
	out := make(map[string]struct{}, len(member.Parameters))
	for _, param := range member.Parameters {
		name := strings.TrimSpace(param.Name)
		if name == "" {
			continue
		}
		out[normalizeName(name)] = struct{}{}
	}
	return out
}

func (a *Analyzer) checkMethodBodies(index typesys.Index) []diagnostic.Diagnostic {
	return a.checkMethodBodiesWithRecorder(index, nil)
}

func (a *Analyzer) checkMethodBodiesWithRecorder(index typesys.Index, recorder *perfRecorder) []diagnostic.Diagnostic {
	return a.checkMethodBodiesWithState(index, buildSemaTypeMemberState(index, recorder, a.sources), recorder)
}

func buildSemaTypeMemberState(index typesys.Index, recorder *perfRecorder, sourceResolvers ...*semaSources) *semaTypeMemberState {
	modelStarted := recorder.beginPhase()
	var sources *semaSources
	if len(sourceResolvers) > 0 {
		sources = sourceResolvers[0]
	}
	model := buildTypeMembersWithSources(index, sources)
	if recorder != nil {
		recorder.endPhase(&recorder.counters.TypeMemberModel, modelStarted)
	}
	return newSemaTypeMemberState(model)
}

func (a *Analyzer) checkMethodBodiesWithState(index typesys.Index, state *semaTypeMemberState, recorder *perfRecorder) []diagnostic.Diagnostic {
	return a.checkMethodBodiesWithView(index, state.view(), recorder)
}

func (a *Analyzer) checkMethodBodiesWithView(index typesys.Index, model *semaTypeMemberView, recorder *perfRecorder) []diagnostic.Diagnostic {
	workers := semaMethodBodyWorkerCount()
	if workers <= 1 || model == nil || model.state == nil {
		return a.checkMethodBodiesWithViewWorkers(index, model, recorder, 1)
	}
	return a.checkMethodBodiesSpeculative(index, model, recorder, workers)
}

// semaUnknownHistory records the union of fields that appeared during a
// speculative run. A field can disappear from a view when an entry is replaced,
// so examining only the final views would miss a possible serial dependency.
type semaUnknownHistory struct {
	mu           sync.Mutex
	missingNames map[string]struct{}
	fields       map[string]struct{}
}

func newSemaUnknownHistory() *semaUnknownHistory {
	return &semaUnknownHistory{missingNames: make(map[string]struct{}), fields: make(map[string]struct{})}
}

// seed includes the view history that every worker starts with. A worker can
// replace one of those entries before it observes a missing field.
func (h *semaUnknownHistory) seed(view *semaTypeMemberView) {
	for _, members := range view.hydrated {
		h.hydrated(members)
	}
}

func (h *semaUnknownHistory) missing(name string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.missingNames[normalizeName(name)] = struct{}{}
}

func (h *semaUnknownHistory) hydrated(members typeMembers) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for name := range members.fields {
		h.fields[name] = struct{}{}
	}
}

func (h *semaUnknownHistory) conflict() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	for name := range h.missingNames {
		if _, ok := h.fields[name]; ok {
			return true
		}
	}
	return false
}

func (h *semaUnknownHistory) hasMissing() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.missingNames) != 0
}

// checkMethodBodiesSpeculative checks bodies on several workers and still
// reports exactly what one worker reports. A single worker carries one view
// through every type, so a type's check can see what earlier types hydrated.
// Parallel workers see less. The only reader of that history is
// semaAnyKnownField. Record each negative answer and each hydrated field; a
// collision may depend on serial history and requires a serial retry. Otherwise
// merge the worker histories for subsequent passes.
func (a *Analyzer) checkMethodBodiesSpeculative(index typesys.Index, model *semaTypeMemberView, recorder *perfRecorder, workers int) []diagnostic.Diagnostic {
	started := recorder.beginPhase()
	watch := newSemaUnknownHistory()
	watch.seed(model)
	probed := &semaTypeMemberState{
		base: model.state.base, platform: model.state.platform, unknownHistory: watch,
		anonymousEnclosingMethods: model.state.anonymousEnclosingMethods,
	}
	scratch := model.cloneOnto(probed)
	run := &semaBodyRun{seedWorkers: true}
	diagnostics, recovered := a.checkMethodBodiesRecovering(index, scratch, workers, run)
	if watch.conflict() || (recovered != nil && watch.hasMissing()) {
		// The discarded attempt still cost time, so it stays in the phase. The
		// serial pass reads the same sources the attempt already counted, so
		// it does not count them again.
		if recorder != nil {
			recorder.addPhaseDuration(&recorder.counters.MethodBodies, started)
		}
		return a.checkMethodBodiesRun(index, model, recorder, 1, &semaBodyRun{repeatsAttempt: true})
	}
	if recovered != nil {
		panic(recovered)
	}
	for _, view := range run.views {
		model.mergeHydrated(view)
	}
	if recorder != nil {
		recorder.endPhase(&recorder.counters.MethodBodies, started)
	}
	return diagnostics
}

// checkMethodBodiesRecovering runs the speculative attempt and hands back a
// panic instead of raising it: a raised probe discards the attempt, panic
// included, because the serial rerun may not reach it.
func (a *Analyzer) checkMethodBodiesRecovering(index typesys.Index, scratch *semaTypeMemberView, workers int, run *semaBodyRun) (diagnostics []diagnostic.Diagnostic, recovered any) {
	defer func() {
		if value := recover(); value != nil {
			recovered = semaCapturePanic(value)
		}
	}()
	return a.checkMethodBodiesRun(index, scratch, nil, workers, run), nil
}

// semaBodyRun carries the extras of a speculative parallel body run.
type semaBodyRun struct {
	// seedWorkers starts each worker's view from the primary view's hydrated
	// entries, as a serial run's view would be when body checking began.
	seedWorkers bool
	// abort, once true, stops workers from claiming further types.
	abort *atomic.Bool
	// views receives every worker view, primary first.
	views []*semaTypeMemberView
	// repeatsAttempt marks the serial pass that follows a discarded attempt.
	// The attempt already counted the source reads of the passes that run
	// before the bodies, so this pass leaves those counters as they were.
	repeatsAttempt bool
}

// semaWorkerPanic carries a recovered panic together with the stack of the
// goroutine that raised it. A worker's panic is raised again from the
// coordinator, whose own stack says nothing about the failing body check.
// Printing it with %v gives the original value, as a serial run's panic does.
// %+v adds the original stack.
type semaWorkerPanic struct {
	value any
	stack []byte
}

// semaCapturePanic wraps a value just returned by recover, on the stack that
// raised it. A value already wrapped keeps its first stack.
func semaCapturePanic(value any) *semaWorkerPanic {
	if wrapped, ok := value.(*semaWorkerPanic); ok {
		return wrapped
	}
	return &semaWorkerPanic{value: value, stack: debug.Stack()}
}

func (p *semaWorkerPanic) Error() string { return fmt.Sprint(p.value) }

func (p *semaWorkerPanic) Unwrap() error {
	err, _ := p.value.(error)
	return err
}

func (p *semaWorkerPanic) Format(state fmt.State, verb rune) {
	_, _ = fmt.Fprint(state, p.value)
	if verb == 'v' && state.Flag('+') {
		_, _ = fmt.Fprintf(state, "\n%s", p.stack)
	}
}

// cloneOnto returns a view over state that starts with v's configuration and
// hydrated entries. Entries are replaced, never edited in place, so sharing
// their maps is safe.
func (v *semaTypeMemberView) cloneOnto(state *semaTypeMemberState) *semaTypeMemberView {
	out := state.view()
	out.current = v.current
	out.sourceUnit = v.sourceUnit
	out.anonymous = v.anonymous
	out.namedApexReferenceObjects = v.namedApexReferenceObjects
	for key, members := range v.hydrated {
		out.hydrated[key] = members
	}
	if len(v.namedApexReferenceMembers) != 0 {
		out.namedApexReferenceMembers = make(map[string]typeMembers, len(v.namedApexReferenceMembers))
		for key, members := range v.namedApexReferenceMembers {
			out.namedApexReferenceMembers[key] = members
		}
	}
	return out
}

// mergeHydrated adds src's hydrated entries to v. An entry both views hold
// keeps v's members and gains the fields only src's copy has, which is what a
// view that saw both histories would hold. When v's copy is still a standard
// SObject placeholder and src's copy is the hydrated entry built from it, the
// hydrated entry is the base, so the merged entry also reports its fields as
// loaded instead of being rebuilt on the next lookup.
func (v *semaTypeMemberView) mergeHydrated(src *semaTypeMemberView) {
	v.answers, v.inference = nil, nil
	merge := func(dst map[string]typeMembers, from map[string]typeMembers) {
		for key, members := range from {
			held, ok := dst[key]
			if !ok {
				dst[key] = members
				continue
			}
			if members.standardSObjectFieldsLoaded && !held.standardSObjectFieldsLoaded {
				// Entries are shared between views, so build a new field map.
				fields := make(map[string]typesys.MemberSymbol, len(members.fields)+len(held.fields))
				for fieldKey, field := range members.fields {
					fields[fieldKey] = field
				}
				for fieldKey, field := range held.fields {
					fields[fieldKey] = field
				}
				members.fields = fields
				dst[key] = members
				continue
			}
			var fields map[string]typesys.MemberSymbol
			for fieldKey, field := range members.fields {
				if _, has := held.fields[fieldKey]; has {
					continue
				}
				if fields == nil {
					fields = make(map[string]typesys.MemberSymbol, len(held.fields)+1)
					for k, f := range held.fields {
						fields[k] = f
					}
				}
				fields[fieldKey] = field
			}
			if fields != nil {
				held.fields = fields
				dst[key] = held
			}
		}
	}
	merge(v.hydrated, src.hydrated)
	if len(src.namedApexReferenceMembers) != 0 {
		if v.namedApexReferenceMembers == nil {
			v.namedApexReferenceMembers = make(map[string]typeMembers, len(src.namedApexReferenceMembers))
		}
		merge(v.namedApexReferenceMembers, src.namedApexReferenceMembers)
	}
	v.changedHydration()
}

// semaMethodBodyMaxWorkers bounds the body-check workers. Each worker holds a
// private member view, and bodies are CPU bound, so more than a few cores
// add memory without adding speed.
const semaMethodBodyMaxWorkers = 8

// semaMethodBodyWorkerCount follows the process's CPU budget: one worker under
// GOMAXPROCS=1 (the serial path), up to semaMethodBodyMaxWorkers otherwise.
// Diagnostics do not depend on the count.
func semaMethodBodyWorkerCount() int {
	workers := runtime.GOMAXPROCS(0)
	if workers > semaMethodBodyMaxWorkers {
		workers = semaMethodBodyMaxWorkers
	}
	if workers < 1 {
		workers = 1
	}
	return workers
}

func (a *Analyzer) checkMethodBodiesWithViewWorkers(index typesys.Index, model *semaTypeMemberView, recorder *perfRecorder, workerCount int) []diagnostic.Diagnostic {
	return a.checkMethodBodiesRun(index, model, recorder, workerCount, nil)
}

func (a *Analyzer) checkMethodBodiesRun(index typesys.Index, model *semaTypeMemberView, recorder *perfRecorder, workerCount int, run *semaBodyRun) []diagnostic.Diagnostic {
	constructability := buildConstructability(index)
	duplicateTypes := semaDuplicateTypeKeys(index)
	sources := a.sources
	if sources == nil {
		sources = newSemaSources(nil, recorder)
	}
	var diagnostics []diagnostic.Diagnostic
	bodyStarted := recorder.beginPhase()
	var arenaBefore sourceArenaCounts
	if run != nil && run.repeatsAttempt {
		arenaBefore = recorder.sourceArenaCounts()
	}
	diagnostics = append(diagnostics, a.checkFieldInitializerTypes(index, model, sources)...)
	workItems := buildSemaMethodBodyWorkItems(index, sources)
	if run != nil && run.repeatsAttempt {
		recorder.setSourceArenaCounts(arenaBefore)
	}
	if workerCount > 1 {
		tasks := buildSemaMethodBodyTasks(index, workItems)
		if workerCount > len(tasks) {
			workerCount = len(tasks)
		}
		if workerCount > 1 {
			results := make([]semaMethodBodyResult, len(index.Types))
			views := make([]*semaTypeMemberView, workerCount)
			views[0] = model
			for workerID := 1; workerID < workerCount; workerID++ {
				if run != nil && run.seedWorkers {
					views[workerID] = model.cloneOnto(model.state)
				} else {
					views[workerID] = model.state.view()
				}
			}
			if run != nil {
				run.views = views
			}
			// Worker w takes tasks w, w+n, w+2n, ..., so each type's view is the
			// same on every run. Each result lands in its own type's slot and
			// the merge below walks the slots in the serial order.
			var workers sync.WaitGroup
			for workerID := 0; workerID < workerCount; workerID++ {
				workerID := workerID
				workers.Add(1)
				go func() {
					defer workers.Done()
					for taskIndex := workerID; taskIndex < len(tasks); taskIndex += workerCount {
						if run != nil && run.abort != nil && run.abort.Load() {
							return
						}
						task := tasks[taskIndex]
						results[task.typeIndex] = a.checkSemaMethodBodyTask(index, task, workItems, views[workerID], duplicateTypes, constructability)
					}
				}()
			}
			workers.Wait()
			// The serial path stops at the first panicking type in index order.
			for typeIndex := range results {
				if results[typeIndex].recovered != nil {
					panic(results[typeIndex].recovered)
				}
			}
			for _, typeIndex := range semaInnerFirstTypeOrder(index) {
				diagnostics = append(diagnostics, results[typeIndex].diagnostics...)
			}
			if recorder != nil {
				recorder.endPhase(&recorder.counters.MethodBodies, bodyStarted)
			}
			return diagnostics
		}
	}
	if run != nil {
		// Fewer tasks than workers: the pass ran serially on this view, which
		// holds the history the caller's view must receive.
		run.views = []*semaTypeMemberView{model}
	}
	workItemIndex := 0
	byType := make([][]diagnostic.Diagnostic, len(index.Types))
	for typeIndex, typ := range index.Types {
		if skipProjectDiagnosticType(typ) {
			continue
		}
		bodyModel := model
		if duplicateTypes[semaTypeSymbolKey(typ)] > 1 || semaSourceUnitHasDuplicate(model, typ) {
			bodyModel = semaModelWithCurrentType(model, typ)
		}
		for workItemIndex < len(workItems) && workItems[workItemIndex].typeIndex == typeIndex {
			item := workItems[workItemIndex]
			workItemIndex++
			itemType, member, ok := resolveSemaMethodBodyWorkItem(index, item)
			if !ok {
				continue
			}
			byType[typeIndex] = append(byType[typeIndex], a.checkBodyText(&index, itemType, member, item.body, item.bodyOffset, item.source, bodyModel, constructability)...)
		}
	}
	for _, typeIndex := range semaInnerFirstTypeOrder(index) {
		diagnostics = append(diagnostics, byType[typeIndex]...)
	}
	if recorder != nil {
		recorder.endPhase(&recorder.counters.MethodBodies, bodyStarted)
	}
	return diagnostics
}

// semaInnerFirstTypeOrder lists type indices so that the inner types declared
// in a top-level type's file precede that type. Native deploys report method
// errors inside inner types before the outer class's own
// (testdata/inner_error_order/org.tsv). Each group keeps its declaration order.
func semaInnerFirstTypeOrder(index typesys.Index) []int {
	order := make([]int, 0, len(index.Types))
	placed := make([]bool, len(index.Types))
	for i, typ := range index.Types {
		if placed[i] {
			continue
		}
		if typ.NestingDepth == 0 && typ.File != "" {
			prefix := strings.ToLower(typ.Name) + "."
			for j := i + 1; j < len(index.Types); j++ {
				inner := index.Types[j]
				if !placed[j] && inner.NestingDepth > 0 && inner.File == typ.File && strings.HasPrefix(strings.ToLower(inner.Name), prefix) {
					order = append(order, j)
					placed[j] = true
				}
			}
		}
		order = append(order, i)
		placed[i] = true
	}
	return order
}

// semaTriggerContextTypeKey is the member-model key for the platform `Trigger`
// context type.
const semaTriggerContextTypeKey = "trigger"

type semaTriggerBodyWorkItem struct {
	triggerIndex int
	body         string
	bodyOffset   int
	source       string
}

func buildSemaTriggerBodyWorkItems(index typesys.Index, sources *semaSources) []semaTriggerBodyWorkItem {
	var workItems []semaTriggerBodyWorkItem
	for triggerIndex, trigger := range index.Triggers {
		if trigger.Dependency || trigger.File == "" {
			continue
		}
		source, ok := sources.normalizedForTrigger(trigger)
		if !ok {
			continue
		}
		body, bodyOffset, extracted := semaBodyFromRange(source, trigger.BodyRange)
		if !extracted {
			continue
		}
		workItems = append(workItems, semaTriggerBodyWorkItem{
			triggerIndex: triggerIndex,
			body:         body,
			bodyOffset:   bodyOffset,
			source:       source,
		})
	}
	return workItems
}

func (a *Analyzer) checkTriggerBodiesWithView(index typesys.Index, model *semaTypeMemberView, recorder *perfRecorder) []diagnostic.Diagnostic {
	sources := a.sources
	if sources == nil {
		sources = newSemaSources(nil, recorder)
	}
	bodyStarted := recorder.beginPhase()
	workItems := buildSemaTriggerBodyWorkItems(index, sources)
	var diagnostics []diagnostic.Diagnostic
	if len(workItems) > 0 {
		constructability := buildConstructability(index)
		for _, item := range workItems {
			trigger := index.Triggers[item.triggerIndex]
			diagnostics = append(diagnostics, a.checkTriggerUnits(&index, trigger, item.body, item.bodyOffset, item.source, model, constructability)...)
		}
	}
	if recorder != nil {
		recorder.endPhase(&recorder.counters.MethodBodies, bodyStarted)
	}
	return diagnostics
}

// Trigger names and class names occupy separate namespaces. Use a non-Apex
// key for trigger source-scope lookup, so a same-named class cannot supply
// lexical members to a trigger body or its local methods.
func (m *semaTypeMemberView) triggerScope(owner string) bool {
	if m == nil || m.triggerOwner == "" {
		return false
	}
	outer, _, _ := strings.Cut(owner, ".")
	return strings.EqualFold(outer, m.triggerOwner)
}

// semaTriggerBodyDeclaration models a trigger body as the static void member it
// behaves like: no owning class state, no parameters, and no return value.
func semaTriggerBodyDeclaration(trigger typesys.TriggerSymbol) (typesys.TypeSymbol, typesys.MemberSymbol) {
	typ := typesys.TypeSymbol{
		Kind:                  apexast.DeclarationClass,
		Name:                  typesys.TriggerOwner(trigger.Namespace, trigger.Name),
		File:                  trigger.File,
		SourceRoot:            trigger.SourceRoot,
		Version:               trigger.Version,
		SourceNamespaceRemaps: trigger.SourceNamespaceRemaps,
		Dependency:            trigger.Dependency,
		Namespace:             trigger.Namespace,
		EffectiveAPIVersion:   trigger.EffectiveAPIVersion,
		RequestedAPIVersion:   trigger.RequestedAPIVersion,
		Range:                 trigger.Range,
	}
	member := typesys.MemberSymbol{
		Kind:      apexast.DeclarationTrigger,
		Name:      trigger.Name,
		Type:      "void",
		Modifiers: []string{"static"},
		BodyRange: trigger.BodyRange,
		Range:     trigger.Range,
	}
	return typ, member
}

// semaModelWithTriggerScope specializes the platform `Trigger` context to the
// object the trigger is declared on, matching how Salesforce types
// Trigger.new/old/newMap/oldMap inside a trigger body.
func semaModelWithTriggerScope(model *semaTypeMemberView, trigger typesys.TriggerSymbol) *semaTypeMemberView {
	objectName := strings.TrimSpace(trigger.ObjectName)
	if objectName == "" {
		return model
	}
	context, ok := model.lookup(semaTriggerContextTypeKey)
	if !ok {
		return model
	}
	context = semaCloneTypeMembers(context)
	recordType := map[string]string{
		"new":    "List<" + objectName + ">",
		"old":    "List<" + objectName + ">",
		"newmap": "Map<Id," + objectName + ">",
		"oldmap": "Map<Id," + objectName + ">",
	}
	for key, fieldType := range recordType {
		field, exists := context.fields[key]
		if !exists {
			continue
		}
		field.Type = fieldType
		context.fields[key] = field
	}
	out := &semaTypeMemberView{
		triggerOwner:   typesys.TriggerOwner(trigger.Namespace, trigger.Name),
		state:          model.state,
		current:        make(map[string]typeMembers, len(model.current)+1),
		hydrated:       model.hydrated,
		hydrationEpoch: model.fieldHydrationEpoch(),
		trace:          model.trace,
	}
	for key, members := range model.current {
		out.current[key] = members
	}
	out.current[semaTriggerContextTypeKey] = context
	return out
}

type semaMethodBodyTask struct {
	typeIndex     int
	workItemStart int
	workItemEnd   int
}

type semaMethodBodyResult struct {
	diagnostics []diagnostic.Diagnostic
	recovered   any
}

func buildSemaMethodBodyTasks(index typesys.Index, workItems []semaMethodBodyWorkItem) []semaMethodBodyTask {
	tasks := make([]semaMethodBodyTask, 0, len(index.Types))
	workItemIndex := 0
	for typeIndex, typ := range index.Types {
		if skipProjectDiagnosticType(typ) {
			continue
		}
		workItemStart := workItemIndex
		for workItemIndex < len(workItems) && workItems[workItemIndex].typeIndex == typeIndex {
			workItemIndex++
		}
		tasks = append(tasks, semaMethodBodyTask{
			typeIndex:     typeIndex,
			workItemStart: workItemStart,
			workItemEnd:   workItemIndex,
		})
	}
	return tasks
}

func (a *Analyzer) checkSemaMethodBodyTask(index typesys.Index, task semaMethodBodyTask, workItems []semaMethodBodyWorkItem, model *semaTypeMemberView, duplicateTypes map[string]int, constructability map[string]typesys.TypeSymbol) (result semaMethodBodyResult) {
	defer func() {
		if value := recover(); value != nil {
			result.recovered = semaCapturePanic(value)
		}
	}()
	typ := index.Types[task.typeIndex]
	bodyModel := model
	if duplicateTypes[semaTypeSymbolKey(typ)] > 1 || semaSourceUnitHasDuplicate(model, typ) {
		bodyModel = semaModelWithCurrentType(model, typ)
	}
	for workItemIndex := task.workItemStart; workItemIndex < task.workItemEnd; workItemIndex++ {
		item := workItems[workItemIndex]
		itemType, member, ok := resolveSemaMethodBodyWorkItem(index, item)
		if !ok {
			continue
		}
		result.diagnostics = append(result.diagnostics, a.checkBodyText(&index, itemType, member, item.body, item.bodyOffset, item.source, bodyModel, constructability)...)
	}
	return result
}

type semaMethodBodyWorkItem struct {
	typeIndex     int
	memberIndex   int
	accessorIndex int
	body          string
	bodyOffset    int
	source        string
}

const semaMethodBodyNoAccessor = -1

type semaMethodBodySource struct {
	typeIndex int
	source    string
}

func buildSemaMethodBodyWorkItems(index typesys.Index, sources *semaSources) []semaMethodBodyWorkItem {
	return buildSemaMethodBodyWorkItemsFor(index, sources, nil)
}

// buildSemaMethodBodyWorkItemsFor builds the work items of the types include
// admits; a nil include admits every type.
func buildSemaMethodBodyWorkItemsFor(index typesys.Index, sources *semaSources, include func(typeIndex int) bool) []semaMethodBodyWorkItem {
	bodySources, workItemCount := collectSemaMethodBodySources(index, sources, include)
	workItems := make([]semaMethodBodyWorkItem, 0, workItemCount)
	for _, bodySource := range bodySources {
		typeIndex := bodySource.typeIndex
		typ := index.Types[typeIndex]
		source := bodySource.source
		appendBody := func(memberIndex, accessorIndex int, bodyRange *diagnostic.Range) {
			body, bodyOffset, extracted := semaBodyFromRange(source, bodyRange)
			if !extracted {
				return
			}
			workItems = append(workItems, semaMethodBodyWorkItem{
				typeIndex:     typeIndex,
				memberIndex:   memberIndex,
				accessorIndex: accessorIndex,
				body:          body,
				bodyOffset:    bodyOffset,
				source:        source,
			})
		}
		for memberIndex, member := range typ.Members {
			switch member.Kind {
			case apexast.DeclarationMethod, apexast.DeclarationConstructor, apexast.DeclarationInitializer:
				appendBody(memberIndex, semaMethodBodyNoAccessor, member.BodyRange)
			case apexast.DeclarationProperty:
				for accessorIndex, accessor := range member.Accessors {
					if accessor.HasBody {
						appendBody(memberIndex, accessorIndex, accessor.BodyRange)
					}
				}
			}
		}
	}
	return workItems
}

func resolveSemaMethodBodyWorkItem(index typesys.Index, item semaMethodBodyWorkItem) (typesys.TypeSymbol, typesys.MemberSymbol, bool) {
	if item.typeIndex < 0 || item.typeIndex >= len(index.Types) {
		return typesys.TypeSymbol{}, typesys.MemberSymbol{}, false
	}
	typ := index.Types[item.typeIndex]
	if item.memberIndex < 0 || item.memberIndex >= len(typ.Members) {
		return typesys.TypeSymbol{}, typesys.MemberSymbol{}, false
	}
	member := typ.Members[item.memberIndex]
	if item.accessorIndex == semaMethodBodyNoAccessor {
		switch member.Kind {
		case apexast.DeclarationMethod, apexast.DeclarationConstructor, apexast.DeclarationInitializer:
			return typ, member, true
		default:
			return typesys.TypeSymbol{}, typesys.MemberSymbol{}, false
		}
	}
	if member.Kind != apexast.DeclarationProperty || item.accessorIndex < 0 || item.accessorIndex >= len(member.Accessors) {
		return typesys.TypeSymbol{}, typesys.MemberSymbol{}, false
	}
	accessor := member.Accessors[item.accessorIndex]
	if !accessor.HasBody {
		return typesys.TypeSymbol{}, typesys.MemberSymbol{}, false
	}
	member.Kind = apexast.DeclarationMethod
	member.Name += "." + accessor.Kind
	if accessor.Kind == "set" {
		propertyType := member.Type
		member.Type = "void"
		member.Parameters = []apexast.Parameter{{Name: "value", Type: propertyType}}
	}
	return typ, member, true
}

func collectSemaMethodBodySources(index typesys.Index, sources *semaSources, include func(typeIndex int) bool) ([]semaMethodBodySource, int) {
	var bodySources []semaMethodBodySource
	workItemCount := 0
	for typeIndex, typ := range index.Types {
		if skipProjectDiagnosticType(typ) || !semaTypeHasMethodBodyWork(typ) {
			continue
		}
		if include != nil && !include(typeIndex) {
			continue
		}
		source, ok := sources.normalizedForType(typ)
		if !ok {
			continue
		}
		count := countExtractableSemaMethodBodyRanges(typ, source)
		if count == 0 {
			continue
		}
		bodySources = append(bodySources, semaMethodBodySource{typeIndex: typeIndex, source: source})
		workItemCount += count
	}
	return bodySources, workItemCount
}

func countExtractableSemaMethodBodyRanges(typ typesys.TypeSymbol, source string) int {
	count := 0
	countRange := func(bodyRange *diagnostic.Range) {
		if _, _, extracted := semaBodyFromRange(source, bodyRange); extracted {
			count++
		}
	}
	for _, member := range typ.Members {
		switch member.Kind {
		case apexast.DeclarationMethod, apexast.DeclarationConstructor, apexast.DeclarationInitializer:
			countRange(member.BodyRange)
		case apexast.DeclarationProperty:
			for _, accessor := range member.Accessors {
				if accessor.HasBody {
					countRange(accessor.BodyRange)
				}
			}
		}
	}
	return count
}

func semaTypeHasMethodBodyWork(typ typesys.TypeSymbol) bool {
	for _, member := range typ.Members {
		switch member.Kind {
		case apexast.DeclarationMethod, apexast.DeclarationConstructor, apexast.DeclarationInitializer:
			return true
		case apexast.DeclarationProperty:
			for _, accessor := range member.Accessors {
				if accessor.HasBody {
					return true
				}
			}
		}
	}
	return false
}

func semaDuplicateTypeKeys(index typesys.Index) map[string]int {
	counts := make(map[string]int)
	for _, typ := range index.Types {
		counts[semaTypeSymbolKey(typ)]++
	}
	return counts
}

// semaSourceUnitKey identifies the nearest nested SFDX project containing a
// source file. Aggregate corpus roots intentionally contain many independent
// projects, so SourceRoot alone is insufficient to disambiguate duplicate
// Apex names. When no project marker is available, the physical file itself
// is the safest fallback and still groups a top-level type with its nested
// symbols.
func semaSourceUnitKey(file, sourceRoot string) string {
	return semaSourceUnitKeyCached(file, sourceRoot, nil)
}

// Indexed source units belong to this model's immutable build generation.
// Unindexed files have no captured marker identity or invalidation generation:
// their root and live marker walk must be observed on every lookup. In
// particular, caching a negative walk would hide a newly created project.
func (m *semaTypeMemberModel) sourceUnitForFile(file, sourceRoot string) string {
	if unit := m.sourceUnitByFile[file]; unit != "" {
		return unit
	}
	return semaSourceUnitKey(file, sourceRoot)
}

func semaSourceUnitKeyCached(file, sourceRoot string, cache map[string]string) string {
	file, dir, ok := semaSourceUnitFile(file)
	if !ok {
		return ""
	}
	if cache != nil {
		if key, ok := cache[dir]; ok {
			return key
		}
	}
	key := ""
	semaSourceUnitMarkerWalk(dir, sourceRoot, func(marker string) bool {
		if _, err := os.Stat(marker); err == nil {
			key = semaSourceTreeKey(filepath.Dir(marker), file)
			return true
		}
		return false
	})
	if key == "" {
		key = "file:" + file
	}
	if cache != nil {
		cache[dir] = key
	}
	return key
}

// semaSourceUnitFile cleans a type's source path for the source-unit lookup
// and returns it with its directory. ok is false for an empty path.
func semaSourceUnitFile(file string) (cleaned, dir string, ok bool) {
	cleaned = filepath.Clean(strings.TrimSpace(file))
	if cleaned == "" || cleaned == "." {
		return "", "", false
	}
	return cleaned, filepath.Dir(cleaned), true
}

// semaSourceUnitMarkerWalk passes visit each sfdx-project.json path the
// source-unit lookup probes for a file in dir, nearest first, until visit
// returns true. The walk stops at sourceRoot or the filesystem root.
func semaSourceUnitMarkerWalk(dir, sourceRoot string, visit func(marker string) bool) {
	root := filepath.Clean(strings.TrimSpace(sourceRoot))
	for current := dir; current != "" && current != "."; current = filepath.Dir(current) {
		if visit(filepath.Join(current, "sfdx-project.json")) {
			return
		}
		if root != "." && root != "" && current == root {
			break
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
	}
}

func semaSourceTreeKey(projectRoot, file string) string {
	rel, err := filepath.Rel(projectRoot, file)
	if err != nil || rel == "." || rel == "" {
		return "sfdx:" + projectRoot
	}
	parts := strings.Split(rel, string(filepath.Separator))
	if len(parts) == 0 || strings.Contains(parts[0], ".") {
		return "sfdx:" + projectRoot
	}
	tree := parts[0]
	if tree == "packages" && len(parts) > 1 {
		tree += string(filepath.Separator) + parts[1]
	}
	return "sfdx:" + projectRoot + ":" + tree
}

func semaTypeSymbolKey(typ typesys.TypeSymbol) string {
	if typ.Namespace != "" {
		return normalizeName(typ.Namespace + "." + typ.Name)
	}
	return normalizeName(typ.Name)
}

func semaModelWithCurrentType(model *semaTypeMemberView, typ typesys.TypeSymbol) *semaTypeMemberView {
	out := &semaTypeMemberView{
		state:          model.state,
		current:        make(map[string]typeMembers, 2),
		hydrated:       model.hydrated,
		hydrationEpoch: model.fieldHydrationEpoch(),
		trace:          model.trace,
	}
	addCurrent := func(currentType typesys.TypeSymbol) {
		currentMembers := semaTypeMembersFromSymbol(currentType)
		out.current[normalizeName(currentMembers.name)] = currentMembers
		if currentType.Namespace != "" {
			out.current[normalizeName(currentType.Namespace+"."+currentMembers.name)] = currentMembers
		}
	}
	if model != nil && model.state != nil && model.state.base != nil {
		out.sourceUnit = model.state.base.sourceUnitForFile(typ.File, typ.SourceRoot)
	}
	addCurrent(typ)
	// The global model intentionally keeps one winner for an ambiguous Apex
	// name. During duplicate-type analysis, retain the nested classes belonging
	// to the current source file so `List<Requests>` resolves to the matching
	// package-local `Owner.Requests` variant.
	if model != nil && model.state != nil && model.state.base != nil {
		for _, candidate := range model.state.base.sourceTypesByFile[typ.File] {
			if candidate.Name == typ.Name || !strings.HasPrefix(candidate.Name, typ.Name+".") {
				continue
			}
			addCurrent(candidate)
		}
	}
	for key, currentMembers := range out.current {
		currentMembers.superClass = resolveNestedTypeName(out, currentMembers.name, currentMembers.superClass)
		for i, iface := range currentMembers.interfaces {
			currentMembers.interfaces[i] = resolveNestedTypeName(out, currentMembers.name, iface)
		}
		for fieldKey, field := range currentMembers.fields {
			field.Type = resolveNestedTypeReference(out, currentMembers.name, field.Type)
			currentMembers.fields[fieldKey] = field
		}
		for methodKey, overloads := range currentMembers.methods {
			for i := range overloads {
				overloads[i].Type = resolveNestedTypeReference(out, currentMembers.name, overloads[i].Type)
				for j := range overloads[i].Parameters {
					overloads[i].Parameters[j].Type = resolveNestedTypeReference(out, currentMembers.name, overloads[i].Parameters[j].Type)
				}
			}
			currentMembers.methods[methodKey] = overloads
		}
		for i := range currentMembers.constructors {
			for j := range currentMembers.constructors[i].Parameters {
				currentMembers.constructors[i].Parameters[j].Type = resolveNestedTypeReference(out, currentMembers.name, currentMembers.constructors[i].Parameters[j].Type)
			}
		}
		out.current[key] = currentMembers
	}
	return out
}

func semaResolveTypeMembers(model *semaTypeMemberView, members typeMembers) typeMembers {
	if members.shortKey == "" {
		members.shortKey = semaShortTypeKey(members.name)
	}
	if members.syntheticStandardSObject {
		return members
	}
	members.superClass = resolveNestedTypeName(model, members.name, members.superClass)
	for i, iface := range members.interfaces {
		members.interfaces[i] = resolveNestedTypeName(model, members.name, iface)
	}
	for fieldKey, field := range members.fields {
		field.Type = resolveNestedTypeReference(model, members.name, field.Type)
		members.fields[fieldKey] = field
	}
	for methodKey, overloads := range members.methods {
		for i := range overloads {
			overloads[i].Type = resolveNestedTypeReference(model, members.name, overloads[i].Type)
			for j := range overloads[i].Parameters {
				overloads[i].Parameters[j].Type = resolveNestedTypeReference(model, members.name, overloads[i].Parameters[j].Type)
			}
		}
		members.methods[methodKey] = overloads
	}
	for i := range members.constructors {
		for j := range members.constructors[i].Parameters {
			members.constructors[i].Parameters[j].Type = resolveNestedTypeReference(model, members.name, members.constructors[i].Parameters[j].Type)
		}
	}
	return members
}

func semaSourceUnitHasDuplicate(model *semaTypeMemberView, typ typesys.TypeSymbol) bool {
	if model == nil || model.state == nil || model.state.base == nil {
		return false
	}
	unit := model.state.base.sourceUnitForFile(typ.File, typ.SourceRoot)
	return model.state.base.sourceUnitsWithDuplicates[unit]
}

func semaTypeMembersFromSymbol(typ typesys.TypeSymbol) typeMembers {
	members := typeMembers{
		name:                      semaTypeMembersName(typ),
		effectiveAPIVersion:       typ.EffectiveAPIVersion,
		requestedAPIVersion:       typ.RequestedAPIVersion,
		shortKey:                  semaShortTypeKey(typ.Name),
		namespace:                 typ.Namespace,
		dependency:                typ.Dependency,
		receiverDependencySource:  typ.HasSourceSnapshot() && typ.SourceRoot != "" && !typ.Artifact,
		dataWeaveScriptResource:   typ.IsDataWeaveScriptResource(),
		nestingDepth:              typ.NestingDepth,
		testVisible:               hasAnnotation(typ.Annotations, "TestVisible"),
		isTest:                    typ.IsTest || hasAnnotation(typ.Annotations, "IsTest"),
		kind:                      typ.Kind,
		superClass:                typ.SuperClass,
		interfaces:                append([]string(nil), typ.Interfaces...),
		modifiers:                 append([]string(nil), typ.Modifiers...),
		constructorsAuthoritative: typ.ConstructorsAuthoritative,
		methods:                   make(map[string][]typesys.MemberSymbol),
		fields:                    make(map[string]typesys.MemberSymbol),
	}
	for _, member := range typ.Members {
		member = semaCloneMemberSymbol(member)
		switch member.Kind {
		case apexast.DeclarationMethod:
			members.methods[normalizeName(member.Name)] = append(members.methods[normalizeName(member.Name)], member)
		case apexast.DeclarationConstructor:
			members.constructors = append(members.constructors, member)
		case apexast.DeclarationField, apexast.DeclarationProperty:
			members.fields[normalizeName(member.Name)] = member
		}
	}
	if typ.Kind == apexast.DeclarationEnum {
		for _, value := range semaEnumValues(typ) {
			members.fields[normalizeName(value)] = typesys.MemberSymbol{
				Kind:      apexast.DeclarationField,
				Name:      value,
				Type:      typ.Name,
				Modifiers: []string{"public", "static"},
			}
		}
	}
	return members
}

func buildTypeMembers(index typesys.Index) *semaTypeMemberModel {
	return buildTypeMembersWithSources(index, newSemaSources(nil, nil))
}

func buildTypeMembersWithSources(index typesys.Index, sources *semaSources) *semaTypeMemberModel {
	return buildTypeMemberLayerWithSources(index, sources, semaPlatformTypeMemberModel())
}

// semaTypeMemberLayerBuilds counts whole-project member models built in this
// process. Tests read it to prove an analysis builds one model, not one per class.
var semaTypeMemberLayerBuilds atomic.Int64

func buildTypeMemberLayerWithSources(index typesys.Index, sources *semaSources, platform *semaTypeMemberModel) *semaTypeMemberModel {
	semaTypeMemberLayerBuilds.Add(1)
	if sources == nil {
		sources = newSemaSources(nil, nil)
	}
	out := make(map[string]typeMembers)
	shortAliases := make(map[string][]string)
	sourceTypesByFile := make(map[string][]typesys.TypeSymbol)
	sourceMembersByUnit := make(map[string]map[string]typeMembers)
	sourceUnitCache := make(map[string]string)
	sourceUnitByFile := make(map[string]string)
	projectNamespace := index.Project.Namespace
	for _, typ := range index.Types {
		if typ.File != "" {
			sourceTypesByFile[typ.File] = append(sourceTypesByFile[typ.File], typ)
			sourceUnitByFile[typ.File] = semaSourceUnitKeyCached(typ.File, typ.SourceRoot, sourceUnitCache)
		}
		members := typeMembers{
			name:                      semaTypeMembersName(typ),
			effectiveAPIVersion:       typ.EffectiveAPIVersion,
			requestedAPIVersion:       typ.RequestedAPIVersion,
			shortKey:                  semaShortTypeKey(typ.Name),
			namespace:                 typ.Namespace,
			dependency:                typ.Dependency,
			receiverDependencySource:  typ.HasSourceSnapshot() && typ.SourceRoot != "" && !typ.Artifact,
			dataWeaveScriptResource:   typ.IsDataWeaveScriptResource(),
			nestingDepth:              typ.NestingDepth,
			testVisible:               hasAnnotation(typ.Annotations, "TestVisible"),
			isTest:                    typ.IsTest || hasAnnotation(typ.Annotations, "IsTest"),
			kind:                      typ.Kind,
			superClass:                typ.SuperClass,
			interfaces:                append([]string(nil), typ.Interfaces...),
			modifiers:                 append([]string(nil), typ.Modifiers...),
			constructorsAuthoritative: typ.ConstructorsAuthoritative,
			methods:                   make(map[string][]typesys.MemberSymbol),
			fields:                    make(map[string]typesys.MemberSymbol),
		}
		for _, member := range typ.Members {
			member = semaCloneMemberSymbol(member)
			switch member.Kind {
			case apexast.DeclarationMethod:
				members.methods[normalizeName(member.Name)] = append(members.methods[normalizeName(member.Name)], member)
			case apexast.DeclarationConstructor:
				members.constructors = append(members.constructors, member)
			case apexast.DeclarationField, apexast.DeclarationProperty:
				members.fields[normalizeName(member.Name)] = member
			case apexast.DeclarationEnum:
				nestedName := typ.Name + "." + member.Name
				enumMembers := typeMembers{
					effectiveAPIVersion:      typ.EffectiveAPIVersion,
					requestedAPIVersion:      typ.RequestedAPIVersion,
					name:                     semaQualifiedDependencyTypeName(typ.Namespace, nestedName, typ.Dependency, typ.Artifact, typ.SourceRoot),
					shortKey:                 semaShortTypeKey(nestedName),
					namespace:                typ.Namespace,
					dependency:               typ.Dependency,
					receiverDependencySource: typ.HasSourceSnapshot() && typ.SourceRoot != "" && !typ.Artifact,
					kind:                     apexast.DeclarationEnum,
					modifiers:                append([]string(nil), member.Modifiers...),
					testVisible:              hasAnnotation(member.Annotations, "TestVisible"),
					methods:                  make(map[string][]typesys.MemberSymbol),
					fields:                   make(map[string]typesys.MemberSymbol),
					enumValuesUnknown:        typ.Artifact,
				}
				enumType := typesys.TypeSymbol{
					Kind:  apexast.DeclarationEnum,
					Name:  nestedName,
					File:  typ.File,
					Range: member.Range,
				}
				enumType.Namespace = typ.Namespace
				enumType.SourceNamespaceRemaps = append(enumType.SourceNamespaceRemaps, typ.SourceNamespaceRemaps...)
				enumType.SourceRoot = typ.SourceRoot
				enumType.Version = typ.Version
				enumType.Dependency = typ.Dependency
				for _, value := range semaEnumValuesWithSources(enumType, sources) {
					enumMembers.fields[normalizeName(value)] = typesys.MemberSymbol{
						Kind:      apexast.DeclarationField,
						Name:      value,
						Type:      nestedName,
						Modifiers: []string{"public", "static"},
					}
				}
				if !semaRequiresQualifiedDependencyName(typ) || semaSameNamespaceSourceDependency(index, typ) {
					key := normalizeName(nestedName)
					if semaShouldStoreTypeMembers(out[key], typ) {
						out[key] = enumMembers
					}
					if !semaSameNamespaceSourceDependency(index, typ) {
						shortAliases[normalizeName(member.Name)] = append(shortAliases[normalizeName(member.Name)], nestedName)
					}
				}
				if typ.Namespace != "" {
					key := normalizeName(typ.Namespace + "." + nestedName)
					if existing := out[key]; !typ.Artifact || existing.kind != apexast.DeclarationEnum || existing.enumValuesUnknown {
						out[key] = enumMembers
					}
				}
			}
		}
		members.enumValuesUnknown = artifactEnumValuesUnknown(typ)
		if typ.Kind == apexast.DeclarationEnum && (!typ.Artifact || members.enumValuesUnknown) {
			for _, value := range semaEnumValuesWithSources(typ, sources) {
				members.fields[normalizeName(value)] = typesys.MemberSymbol{
					Kind:      apexast.DeclarationField,
					Name:      value,
					Type:      typ.Name,
					Modifiers: []string{"public", "static"},
				}
			}
		}
		if typ.File != "" {
			unit := sourceUnitByFile[typ.File]
			if sourceMembersByUnit[unit] == nil {
				sourceMembersByUnit[unit] = make(map[string]typeMembers)
			}
			sourceMembersByUnit[unit][normalizeName(members.name)] = members
			if typ.Namespace != "" {
				sourceMembersByUnit[unit][normalizeName(typ.Namespace+"."+members.name)] = members
			}
		}
		if !semaRequiresQualifiedDependencyName(typ) || semaSameNamespaceSourceDependency(index, typ) {
			key := normalizeName(typ.Name)
			if semaShouldStoreTypeMembers(out[key], typ) {
				out[key] = members
			}
		}
		if typ.Namespace != "" {
			key := normalizeName(typ.Namespace + "." + typ.Name)
			// The type of a nested enum lists the constants; its owner does not.
			listed := typ.Artifact && typ.Kind == apexast.DeclarationEnum && !members.enumValuesUnknown && out[key].enumValuesUnknown
			if listed || semaShouldStoreTypeMembers(out[key], typ) {
				out[key] = members
			}
		}
		if short := shortNestedTypeName(typ.Name); !semaGeneratedFlowInterviewType(typ) && !semaRequiresQualifiedDependencyName(typ) && short != typ.Name {
			shortAliases[normalizeName(short)] = append(shortAliases[normalizeName(short)], typ.Name)
		}
	}
	// Standard-object lookups can retain a project-local parent name. Resolve
	// that alias before storing child members, so a later canonical object does
	// not replace the relationship-bearing placeholder at its local alias.
	projectObjectAliases := make(map[string]string)
	for _, object := range index.Objects {
		if localName, ok := semaProjectLocalAPIName(projectNamespace, object.Name); ok {
			projectObjectAliases[normalizeName(localName)] = object.Name
		}
	}
	var contactSharingModel string
	for _, object := range index.Objects {
		if strings.EqualFold(object.Name, "Contact") && object.SharingModel != "" {
			contactSharingModel = object.SharingModel
		}
		objectMemberName := semaObjectMemberStorageName(out, object.Name)
		objectKey := normalizeName(objectMemberName)
		objectMembers, objectOK := out[objectKey]
		if !objectOK {
			objectMembers = typeMembers{
				name:                   object.Name,
				shortKey:               semaShortTypeKey(object.Name),
				namespace:              semaNamespaceFromAPIName(object.Name),
				sobject:                true,
				externalPackageSObject: semaIsExternalManagedPackageAPIName(projectNamespace, object.Name),
				partialSObject:         object.Partial,
				kind:                   apexast.DeclarationClass,
				fields:                 make(map[string]typesys.MemberSymbol),
				methods:                make(map[string][]typesys.MemberSymbol),
			}
		}
		objectMembers.sobject = true
		objectMembers.generatedHistory = object.GeneratedHistoryParent != ""
		objectMembers.generatedFeed = object.GeneratedFeedParent != ""
		// A complete __e object defines an event even when publishBehavior is
		// omitted. Partial field-only metadata must not erase this provenance.
		objectMembers.platformEvent = objectMembers.platformEvent ||
			(!object.Partial && strings.HasSuffix(object.Name, "__e")) ||
			strings.EqualFold(object.PublishBehavior, "PublishImmediately") || strings.EqualFold(object.PublishBehavior, "PublishAfterCommit")
		objectMembers.partialSObject = objectMembers.partialSObject || object.Partial
		objectMembers.completeSchemaSObject = objectMembers.completeSchemaSObject || (!object.Partial && object.FieldsComplete && object.CompleteSnapshot)
		if objectMembers.namespace == "" {
			objectMembers.namespace = semaNamespaceFromAPIName(object.Name)
		}
		objectMembers.externalPackageSObject = semaIsExternalManagedPackageAPIName(projectNamespace, object.Name)
		if objectMembers.fields == nil {
			objectMembers.fields = make(map[string]typesys.MemberSymbol)
		}
		semaAddObjectFieldMembers(&objectMembers, !objectOK, projectNamespace, object, index.Objects)
		for _, withheld := range object.WithheldFields {
			if objectMembers.withheldFields == nil {
				objectMembers.withheldFields = make(map[string]bool, len(object.WithheldFields))
			}
			objectMembers.withheldFields[normalizeName(withheld)] = true
			delete(objectMembers.fields, normalizeName(withheld))
		}
		if object.CustomSettingsType == "" && semaHasLowerSuffix(object.Name, "__c") {
			storage.VisitPlatformChildRelationships(storage.ObjectDefinition{APIName: object.Name}, func(child string, relationship storage.Relationship) {
				if strings.EqualFold(relationship.ChildRelationship, "Shares") {
					if _, shareable := semaShareObjectForSchemaObject(object); !shareable {
						return
					}
				}
				key := normalizeName(relationship.ChildRelationship)
				if _, declared := objectMembers.fields[key]; !declared {
					objectMembers.fields[key] = semaPlatformRelationshipMember(relationship.ChildRelationship, "List<"+child+">")
				}
			})
			if _, declared := objectMembers.fields["userrecordaccess"]; !declared {
				objectMembers.fields["userrecordaccess"] = semaPlatformRelationshipMember("UserRecordAccess", "UserRecordAccess")
			}
		}

		for _, field := range object.Fields {
			childRelationshipNames := []string{}
			if field.ChildRelationshipName != "" {
				childRelationshipNames = append(childRelationshipNames, field.ChildRelationshipName)
			}
			if len(childRelationshipNames) == 0 {
				continue
			}
			for _, parent := range field.ReferenceTo {
				if canonical, ok := projectObjectAliases[normalizeName(parent)]; ok {
					parent = canonical
				}
				parentMemberName := semaObjectMemberStorageName(out, parent)
				parentKey := normalizeName(parentMemberName)
				if parentKey == "" {
					continue
				}
				parentMembers := objectMembers
				if parentKey != objectKey {
					var ok bool
					parentMembers, ok = out[parentKey]
					if !ok {
						parentMembers = typeMembers{
							name:     parent,
							shortKey: semaShortTypeKey(parent),
							sobject:  true,
							kind:     apexast.DeclarationClass,
							fields:   make(map[string]typesys.MemberSymbol),
							methods:  make(map[string][]typesys.MemberSymbol),
						}
						// A relationship-only entry shadows the lazy platform
						// object. Keep a known standard parent synthetic so its
						// standard fields hydrate beside the child relationship.
						if standardName, known := semaStandardSObjectNameForKey(parentKey); known {
							parentMembers.name = standardName
							parentMembers.syntheticStandardSObject = true
						}
					}
				} else if parentMembers.fields == nil {
					parentMembers = typeMembers{
						name:     object.Name,
						shortKey: semaShortTypeKey(object.Name),
						sobject:  true,
						kind:     apexast.DeclarationClass,
						fields:   make(map[string]typesys.MemberSymbol),
						methods:  make(map[string][]typesys.MemberSymbol),
					}
				}
				parentMembers.sobject = true
				if parentMembers.fields == nil {
					parentMembers.fields = make(map[string]typesys.MemberSymbol)
				}
				for _, childRelationshipName := range childRelationshipNames {
					childRelationship := typesys.MemberSymbol{
						Kind:      apexast.DeclarationField,
						Name:      childRelationshipName,
						Type:      "List<" + object.Name + ">",
						Modifiers: []string{"public"},
					}
					if field.ChildRelationshipNameInferred {
						semaAddSyntheticChildRelationshipAlias(&parentMembers, projectNamespace, childRelationship)
					} else {
						semaAddDeclaredChildRelationshipMember(&parentMembers, projectNamespace, childRelationship)
					}
					if strings.HasSuffix(childRelationshipName, "__r") {
						continue
					}
					childRelationshipAlias := childRelationshipName + "__r"
					semaAddSyntheticChildRelationshipAlias(&parentMembers, projectNamespace, typesys.MemberSymbol{
						Kind:      apexast.DeclarationField,
						Name:      childRelationshipAlias,
						Type:      "List<" + object.Name + ">",
						Modifiers: []string{"public"},
					})
				}
				if parentKey == objectKey {
					objectMembers = parentMembers
				} else {
					semaStoreSObjectTypeMembers(out, projectNamespace, parentMemberName, parentMembers)
				}
			}
		}
		semaStoreSObjectTypeMembers(out, projectNamespace, objectMemberName, objectMembers)
	}
	semaApplyQualifiedSystemTypeAliases(out, platform)
	semaApplyPlatformInterfaceOverlays(out, platform)
	semaApplyPlatformFieldOverlays(out, platform)
	for short, names := range shortAliases {
		if len(names) == 1 {
			if _, exists := out[short]; exists {
				continue
			}
			// An inner type named like an implicitly visible platform type is
			// reachable only lexically; elsewhere the name stays the platform type.
			if semaImplicitPlatformTypeShortName(short) {
				continue
			}
			out[short] = out[normalizeName(names[0])]
		}
	}
	sourceUnitsWithDuplicates := make(map[string]bool)
	duplicateKeys := semaDuplicateTypeKeys(index)
	for _, typ := range index.Types {
		if typ.File == "" || duplicateKeys[semaTypeSymbolKey(typ)] < 2 {
			continue
		}
		sourceUnitsWithDuplicates[sourceUnitByFile[typ.File]] = true
	}
	customLabelNames := make(map[string]bool, len(index.CustomLabelNames))
	for _, name := range index.CustomLabelNames {
		customLabelNames[normalizeName(name)] = true
	}
	complete, completeDeps, scopes, projects, defaultScope := semaCompleteSourceNestedInventories(index, sourceUnitByFile)
	model := &semaTypeMemberModel{
		contactSharingModel:           contactSharingModel,
		orgShapeFeatures:              append([]string(nil), index.OrgShapeFeatures...),
		customSchemaClosed:            index.CustomSchemaClosed,
		customLabelNames:              customLabelNames,
		managedLabelNamespaces:        index.ManagedLabelNamespaces(),
		customLabelsKnown:             index.CustomLabelsKnown,
		members:                       out,
		sourceTypesByFile:             sourceTypesByFile,
		sourceMembersByUnit:           sourceMembersByUnit,
		sourceUnitsWithDuplicates:     sourceUnitsWithDuplicates,
		sourceUnitByFile:              sourceUnitByFile,
		completeSourceNestedTypes:     complete,
		completeDependencyNestedTypes: completeDeps,
		sourceScopeByAlias:            scopes,
		sourceProjectByUnit:           projects,
		defaultSourceScope:            defaultScope,
	}
	for _, feature := range index.OrgShapeFeatures {
		if strings.EqualFold(feature, "Knowledge") {
			model.knowledgeEnabled = true
			break
		}
	}
	view := newSemaTypeMemberStateWithPlatform(model, platform).view()
	for unit, membersByKey := range sourceMembersByUnit {
		unitView := *view
		unitView.sourceUnit = unit
		unitView.bodyFieldScopeMemo = nil
		unitView.methodFamilies = nil
		unitView.lastMethodFamilyValid = false
		for key, members := range membersByKey {
			membersByKey[key] = semaResolveTypeMembers(&unitView, members)
		}
	}
	for key, members := range out {
		out[key] = semaResolveTypeMembers(view, members)
	}
	model.shortCandidates = buildSemaShortCandidateIndex(out, semaTypeMemberCandidateKeys(index))
	model.receiverDependencyInstalled = markReceiverDependencyPeers(out, index)
	return model
}

// Only actual, unambiguous source declarations without an inherited inventory
// close their nested names. Count lookup aliases as well as namespace-qualified
// identities: independent packaging namespaces can share an unqualified name.
func semaCompleteSourceNestedInventories(index typesys.Index, units map[string]string) (map[string]bool, map[string]bool, map[string]semaSourceScope, map[string]string, semaSourceScope) {
	nearestProject := func(dir, sourceRoot string) string {
		project := ""
		semaSourceUnitMarkerWalk(dir, sourceRoot, func(marker string) bool {
			if _, err := os.Stat(marker); err != nil {
				return false
			}
			project = filepath.Dir(marker)
			if absolute, err := filepath.Abs(project); err == nil {
				project = absolute
			}
			return true
		})
		return project
	}
	defaultScope := semaSourceScope{namespace: normalizeName(index.Project.Namespace)}
	if root := strings.TrimSpace(index.Project.Root); root != "" {
		defaultScope.project = nearestProject(filepath.Clean(root), "")
	}
	projects := make(map[string]string)
	scopes := make(map[string]semaSourceScope)
	aliases := make([][]string, len(index.Types))
	counts := make(map[string]int)
	for i, typ := range index.Types {
		add := func(name string) {
			key := normalizeName(name)
			for _, previous := range aliases[i] {
				if key == previous {
					return
				}
			}
			aliases[i] = append(aliases[i], key)
			counts[key]++
		}
		name := semaTypeMembersName(typ)
		add(name)
		if !semaRequiresQualifiedDependencyName(typ) || semaSameNamespaceSourceDependency(index, typ) {
			add(typ.Name)
		}
		if typ.Namespace != "" {
			add(typ.Namespace + "." + typ.Name)
			add(typ.Namespace + "." + name)
		}
	}
	// Count duplicate triggers across projects within their own namespace.
	for _, trigger := range index.Triggers {
		counts[normalizeName(typesys.TriggerOwner(trigger.Namespace, trigger.Name))]++
	}
	complete := make(map[string]bool)
	completeDeps := make(map[string]bool)
	for i, typ := range index.Types {
		if typ.Dependency && !index.Subset && !typ.Artifact && (typ.Namespace == "" || semaSameNamespaceSourceDependency(index, typ)) && typ.SourceRoot != "" && typ.File != "" && typ.HasSourceSnapshot() && typ.SuperClass == "" && len(typ.Interfaces) == 0 {
			unambiguous := true
			for _, key := range aliases[i] {
				unambiguous = unambiguous && counts[key] == 1
			}
			if unambiguous {
				for _, key := range aliases[i] {
					completeDeps[key] = true
				}
			}
		}
		if typ.Dependency || typ.Artifact || typ.File == "" || !typ.HasSourceSnapshot() {
			continue
		}
		unambiguous := true
		for _, key := range aliases[i] {
			unambiguous = unambiguous && counts[key] == 1
		}
		unit := units[typ.File]
		project, cached := projects[unit]
		if !cached {
			project = nearestProject(filepath.Dir(typ.File), typ.SourceRoot)
			if project == "" {
				project = defaultScope.project
			}
			projects[unit] = project
		}
		namespace := normalizeName(typ.Namespace)
		if namespace == "" {
			namespace = defaultScope.namespace
		}
		if unambiguous {
			for _, key := range aliases[i] {
				scopes[key] = semaSourceScope{project: project, namespace: namespace}
				complete[key] = typ.SuperClass == "" && len(typ.Interfaces) == 0
			}
		}
	}
	// Triggers have a calling project even though they are not class symbols.
	// Record only unique trigger identities; ambiguous owners still defer.
	for _, trigger := range index.Triggers {
		key := normalizeName(typesys.TriggerOwner(trigger.Namespace, trigger.Name))
		if trigger.Dependency || trigger.File == "" || !trigger.SourceBacked || counts[key] != 1 {
			continue
		}
		project := nearestProject(filepath.Dir(trigger.File), trigger.SourceRoot)
		if project == "" {
			project = defaultScope.project
		}
		namespace := normalizeName(trigger.Namespace)
		if namespace == "" {
			namespace = defaultScope.namespace
		}
		scopes[key] = semaSourceScope{project: project, namespace: namespace}
	}
	return complete, completeDeps, scopes, projects, defaultScope
}

func buildSemaTypeMemberView(index typesys.Index) *semaTypeMemberView {
	return newSemaTypeMemberState(buildTypeMembers(index)).view()
}

// semaLazyView hands a pass one member view, built on first use. With a state
// the view layers over the analysis' shared type-member model; without one the
// pass builds a private model, as callers outside a full analysis do. A pass
// that never reaches a candidate declaration builds nothing.
type semaLazyView struct {
	state *semaTypeMemberState
	index typesys.Index
	model *semaTypeMemberView
}

func (l *semaLazyView) get() *semaTypeMemberView {
	if l.model == nil {
		if l.state != nil {
			l.model = l.state.view()
		} else {
			l.model = buildSemaTypeMemberView(l.index)
		}
	}
	return l.model
}

func semaRequiresQualifiedDependencyName(typ typesys.TypeSymbol) bool {
	return semaRequiresQualifiedDependencyNameValues(typ.Namespace, typ.Dependency, typ.Artifact, typ.SourceRoot)
}

// Source in the project's own namespace participates in unqualified lookup.
// A foreign namespace, an artifact, or an unavailable source proves no such alias.
func semaSameNamespaceSourceDependency(index typesys.Index, typ typesys.TypeSymbol) bool {
	return typ.Dependency && !typ.Artifact && typ.SourceRoot != "" && typ.HasSourceSnapshot() &&
		index.Project.Namespace != "" && strings.EqualFold(index.Project.Namespace, typ.Namespace)
}

func semaGeneratedFlowInterviewType(typ typesys.TypeSymbol) bool {
	return strings.EqualFold(typ.SuperClass, "Flow.Interview") && strings.HasPrefix(strings.ToLower(typ.Name), "flow.interview.")
}

func semaCloneMemberSymbol(member typesys.MemberSymbol) typesys.MemberSymbol {
	member.Modifiers = append([]string(nil), member.Modifiers...)
	member.Annotations = append([]apexast.Annotation(nil), member.Annotations...)
	member.Parameters = semaCloneParameters(member.Parameters)
	member.Accessors = semaCloneAccessors(member.Accessors)
	return member
}

func semaCloneTypeMembers(members typeMembers) typeMembers {
	clone := members
	if members.interfaces != nil {
		clone.interfaces = append([]string(nil), members.interfaces...)
	}
	if members.modifiers != nil {
		clone.modifiers = append([]string(nil), members.modifiers...)
	}
	if members.methods != nil {
		clone.methods = make(map[string][]typesys.MemberSymbol, len(members.methods))
		for key, overloads := range members.methods {
			copied := make([]typesys.MemberSymbol, len(overloads))
			for i, overload := range overloads {
				copied[i] = semaCloneMemberSymbol(overload)
			}
			clone.methods[key] = copied
		}
	}
	if members.constructors != nil {
		clone.constructors = make([]typesys.MemberSymbol, len(members.constructors))
		for i, constructor := range members.constructors {
			clone.constructors[i] = semaCloneMemberSymbol(constructor)
		}
	}
	if members.fields != nil {
		clone.fields = make(map[string]typesys.MemberSymbol, len(members.fields))
		for key, field := range members.fields {
			clone.fields[key] = semaCloneMemberSymbol(field)
		}
	}
	if members.syntheticChildRelationshipAliases != nil {
		clone.syntheticChildRelationshipAliases = make(map[string]struct{}, len(members.syntheticChildRelationshipAliases))
		for key := range members.syntheticChildRelationshipAliases {
			clone.syntheticChildRelationshipAliases[key] = struct{}{}
		}
	}
	return clone
}

func semaCloneParameters(parameters []apexast.Parameter) []apexast.Parameter {
	if len(parameters) == 0 {
		return nil
	}
	out := make([]apexast.Parameter, len(parameters))
	for i, parameter := range parameters {
		out[i] = parameter
		out[i].Modifiers = append([]string(nil), parameter.Modifiers...)
	}
	return out
}

func semaCloneAccessors(accessors []apexast.Accessor) []apexast.Accessor {
	if len(accessors) == 0 {
		return nil
	}
	out := make([]apexast.Accessor, len(accessors))
	for i, accessor := range accessors {
		out[i] = accessor
		out[i].Modifiers = append([]string(nil), accessor.Modifiers...)
	}
	return out
}

func semaTypeMembersName(typ typesys.TypeSymbol) string {
	return semaQualifiedDependencyTypeName(typ.Namespace, typ.Name, typ.Dependency, typ.Artifact, typ.SourceRoot)
}

func semaQualifiedDependencyTypeName(namespace, name string, dependency, artifact bool, sourceRoot string) string {
	if semaRequiresQualifiedDependencyNameValues(namespace, dependency, artifact, sourceRoot) {
		return namespace + "." + name
	}
	return name
}

func semaRequiresQualifiedDependencyNameValues(namespace string, dependency, artifact bool, sourceRoot string) bool {
	return dependency && namespace != "" && (artifact || sourceRoot != "")
}

// artifactEnumValuesUnknown tells whether typ is an enum of a package artifact
// that does not list its constants.
func artifactEnumValuesUnknown(typ typesys.TypeSymbol) bool {
	return typ.Artifact && typ.Kind == apexast.DeclarationEnum && !slices.ContainsFunc(typ.Members, func(member typesys.MemberSymbol) bool {
		return member.Kind == apexast.DeclarationField
	})
}

func semaShouldStoreTypeMembers(existing typeMembers, typ typesys.TypeSymbol) bool {
	if existing.name == "" {
		return true
	}
	return existing.dependency && !typ.Dependency
}

func semaTypeMemberCandidateKeys(index typesys.Index) []string {
	keys := make([]string, 0, len(index.Types)*2)
	for _, typ := range index.Types {
		for _, member := range typ.Members {
			if member.Kind != apexast.DeclarationEnum {
				continue
			}
			nestedName := typ.Name + "." + member.Name
			if !semaRequiresQualifiedDependencyName(typ) || semaSameNamespaceSourceDependency(index, typ) {
				keys = append(keys, normalizeName(nestedName))
			}
			if typ.Namespace != "" {
				keys = append(keys, normalizeName(typ.Namespace+"."+nestedName))
			}
		}
		if !semaRequiresQualifiedDependencyName(typ) || semaSameNamespaceSourceDependency(index, typ) {
			keys = append(keys, normalizeName(typ.Name))
		}
		if typ.Namespace != "" {
			keys = append(keys, normalizeName(typ.Namespace+"."+typ.Name))
		}
		if short := shortNestedTypeName(typ.Name); !semaGeneratedFlowInterviewType(typ) && !semaRequiresQualifiedDependencyName(typ) && short != typ.Name {
			keys = append(keys, normalizeName(short))
		}
	}
	return keys
}

func buildSemaShortCandidateIndex(model map[string]typeMembers, preferredKeys []string) map[string][]string {
	index := make(map[string][]string)
	seen := make(map[string]bool, len(model))
	add := func(key string) {
		if seen[key] {
			return
		}
		members, ok := model[key]
		if !ok {
			return
		}
		seen[key] = true
		short := members.shortKey
		if short == "" {
			short = semaShortTypeKeyFromNormalizedKey(key)
		}
		if short == "" {
			return
		}
		index[short] = append(index[short], key)
	}
	for _, key := range preferredKeys {
		add(key)
	}
	remaining := make([]string, 0, len(model)-len(seen))
	for key := range model {
		if !seen[key] {
			remaining = append(remaining, key)
		}
	}
	sort.Strings(remaining)
	for _, key := range remaining {
		add(key)
	}
	return index
}

func semaTypeMemberViewFromMembers(members map[string]typeMembers) *semaTypeMemberView {
	model := &semaTypeMemberModel{
		members:         members,
		shortCandidates: buildSemaShortCandidateIndex(members, nil),
	}
	return newSemaTypeMemberState(model).view()
}

func semaAddSchemaFieldMember(fields map[string]typesys.MemberSymbol, namespace string, member typesys.MemberSymbol) {
	if fields == nil || strings.TrimSpace(member.Name) == "" {
		return
	}
	fields[normalizeName(member.Name)] = member
	if localName, ok := semaProjectLocalAPIName(namespace, member.Name); ok {
		alias := member
		alias.Name = localName
		fields[normalizeName(localName)] = alias
	}
}

func semaAddSchemaFieldMemberIfAbsent(fields map[string]typesys.MemberSymbol, namespace string, member typesys.MemberSymbol) {
	if fields == nil || strings.TrimSpace(member.Name) == "" {
		return
	}
	if _, exists := fields[normalizeName(member.Name)]; exists {
		return
	}
	fields[normalizeName(member.Name)] = member
	if localName, ok := semaProjectLocalAPIName(namespace, member.Name); ok {
		localKey := normalizeName(localName)
		if _, exists := fields[localKey]; !exists {
			alias := member
			alias.Name = localName
			fields[localKey] = alias
		}
	}
}

func semaAddSchemaParentRelationshipMember(members *typeMembers, namespace string, member typesys.MemberSymbol) {
	if members == nil || members.fields == nil || strings.TrimSpace(member.Name) == "" {
		return
	}
	key := normalizeName(member.Name)
	if _, exists := members.fields[key]; exists {
		if _, synthetic := members.syntheticChildRelationshipAliases[key]; !synthetic {
			return
		}
	}
	semaAddSchemaFieldMember(members.fields, namespace, member)
	delete(members.syntheticChildRelationshipAliases, key)
	if localName, ok := semaProjectLocalAPIName(namespace, member.Name); ok {
		delete(members.syntheticChildRelationshipAliases, normalizeName(localName))
	}
}

func semaAddDeclaredChildRelationshipMember(members *typeMembers, namespace string, member typesys.MemberSymbol) {
	if members == nil || members.fields == nil || strings.TrimSpace(member.Name) == "" {
		return
	}
	semaAddSchemaFieldMember(members.fields, namespace, member)
	delete(members.syntheticChildRelationshipAliases, normalizeName(member.Name))
	if localName, ok := semaProjectLocalAPIName(namespace, member.Name); ok {
		delete(members.syntheticChildRelationshipAliases, normalizeName(localName))
	}
}

func semaAddSyntheticChildRelationshipAlias(members *typeMembers, namespace string, member typesys.MemberSymbol) {
	if members == nil || members.fields == nil || strings.TrimSpace(member.Name) == "" {
		return
	}
	key := normalizeName(member.Name)
	if _, exists := members.fields[key]; exists {
		return
	}
	semaAddSchemaFieldMember(members.fields, namespace, member)
	if members.syntheticChildRelationshipAliases == nil {
		members.syntheticChildRelationshipAliases = make(map[string]struct{})
	}
	members.syntheticChildRelationshipAliases[key] = struct{}{}
	if localName, ok := semaProjectLocalAPIName(namespace, member.Name); ok {
		members.syntheticChildRelationshipAliases[normalizeName(localName)] = struct{}{}
	}
}

func semaLocationComponentFieldNames(fieldName string) []string {
	if !strings.HasSuffix(fieldName, "__c") {
		return nil
	}
	base := strings.TrimSuffix(fieldName, "__c")
	return []string{base + "__Latitude__s", base + "__Longitude__s"}
}

// Keep schema fields and child relationships separate from a same-named Apex
// class. Both schema construction paths must choose the same qualified entry.
func semaObjectMemberStorageName(out map[string]typeMembers, objectName string) string {
	if members, ok := out[normalizeName(objectName)]; ok && !members.sobject && !semaShouldMergeStandardSObjectMembers(objectName, members) {
		return "Schema." + objectName
	}
	return objectName
}

func semaStoreSObjectTypeMembers(out map[string]typeMembers, namespace, objectName string, members typeMembers) {
	key := normalizeName(objectName)
	if key == "" {
		return
	}
	out[key] = members
	if localName, ok := semaProjectLocalAPIName(namespace, objectName); ok {
		localKey := normalizeName(localName)
		if existing, exists := out[localKey]; !exists || existing.sobject {
			out[localKey] = members
		}
	}
}

func semaShortCandidateKeys(model *semaTypeMemberView, short string) []string {
	return model.shortCandidateKeys(short)
}

func semaShouldMergeStandardSObjectMembers(objectName string, members typeMembers) bool {
	if !members.sobject && !members.dependency {
		return false
	}
	if storage.IsKnownStandardObject(objectName) {
		return true
	}
	if !members.dependency {
		return false
	}
	switch normalizeName(objectName) {
	case "profile", "user", "userlicense":
		return true
	default:
		return false
	}
}

var semaStandardSObjectMembersCache struct {
	once      sync.Once
	names     []string
	nameByKey map[string]string
}

func ensureSemaStandardSObjectMembers() {
	semaStandardSObjectMembersCache.once.Do(func() {
		sourceNames := append(storage.KnownStandardObjectNames(), semaAdditionalStandardSObjectNames()...)
		sourceNames = append(sourceNames, semaStandardChangeEventNames(sourceNames)...)
		names := make([]string, 0, len(sourceNames))
		nameByKey := make(map[string]string, len(sourceNames))
		seen := make(map[string]bool, len(sourceNames))
		for _, objectName := range sourceNames {
			key := normalizeName(objectName)
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			names = append(names, objectName)
			nameByKey[key] = objectName
		}
		semaStandardSObjectMembersCache.names = names
		semaStandardSObjectMembersCache.nameByKey = nameByKey
	})
}

func semaStandardSObjectPlaceholder(objectName string) typeMembers {
	return typeMembers{
		name:                     objectName,
		shortKey:                 semaShortTypeKey(objectName),
		sobject:                  true,
		kind:                     apexast.DeclarationClass,
		syntheticStandardSObject: true,
	}
}

func semaBuildStandardSObjectMembers(objectName string) typeMembers {
	members := semaStandardSObjectPlaceholder(objectName)
	members.fields = make(map[string]typesys.MemberSymbol)
	members.methods = make(map[string][]typesys.MemberSymbol)
	addStandardSObjectFields(&members, objectName, true)
	return members
}

func semaEnsureStandardSObjectTypeMembers(model *semaTypeMemberView, key string, members typeMembers) typeMembers {
	if !members.syntheticStandardSObject || members.standardSObjectFieldsLoaded {
		return members
	}
	hydrated := semaBuildStandardSObjectMembers(members.name)
	// Hydration adds catalog fields. It must not drop what the project
	// metadata already recorded on this entry, such as a partial extension of
	// the standard object, which keeps unknown fields open.
	hydrated.namespace = members.namespace
	hydrated.generatedHistory = members.generatedHistory
	hydrated.generatedFeed = members.generatedFeed
	hydrated.platformEvent = members.platformEvent
	hydrated.externalPackageSObject = members.externalPackageSObject
	hydrated.partialSObject = members.partialSObject
	hydrated.completeSchemaSObject = members.completeSchemaSObject
	hydrated.syntheticChildRelationshipAliases = members.syntheticChildRelationshipAliases
	for fieldKey, field := range members.fields {
		hydrated.fields[fieldKey] = field
	}
	hydrated.withheldFields = members.withheldFields
	for fieldKey := range members.withheldFields {
		delete(hydrated.fields, fieldKey)
	}
	for methodKey, methods := range members.methods {
		hydrated.methods[methodKey] = append(hydrated.methods[methodKey], methods...)
	}
	if key == "" {
		key = normalizeName(members.name)
	}
	if key != "" {
		model.storeHydrated(key, hydrated)
	}
	return hydrated
}

func addStandardSObjectFields(members *typeMembers, objectName string, synthetic bool) {
	semaAddCommonSObjectFields(members.fields)
	members.fields[normalizeName("SObjectType")] = typesys.MemberSymbol{
		Kind:      apexast.DeclarationField,
		Name:      "SObjectType",
		Type:      "Schema.SObjectType",
		Modifiers: []string{"public", "static", semaSyntheticStandardSObjectFieldModifier},
	}
	definitionName := objectName
	isChangeEvent := false
	if baseName, ok := semaChangeEventBaseObjectName(objectName); ok {
		definitionName = baseName
		isChangeEvent = true
	}
	if definition, ok := storage.StandardObjectDefinition(definitionName); ok {
		for _, field := range definition.Fields {
			if field.APIName == "" {
				continue
			}
			members.fields[normalizeName(field.APIName)] = typesys.MemberSymbol{
				Kind:      apexast.DeclarationField,
				Name:      field.APIName,
				Type:      semaApexTypeForStorageField(field),
				Modifiers: []string{"public", "static", semaSyntheticStandardSObjectFieldModifier},
			}
			if field.RelationshipName != "" && len(field.ReferenceTo) != 0 {
				relationshipType := "SObject"
				if len(field.ReferenceTo) == 1 {
					relationshipType = field.ReferenceTo[0]
				}
				members.fields[normalizeName(field.RelationshipName)] = typesys.MemberSymbol{
					Kind:      apexast.DeclarationField,
					Name:      field.RelationshipName,
					Type:      relationshipType,
					Modifiers: []string{"public", semaSyntheticStandardSObjectFieldModifier},
				}
			}
		}
	}
	if isChangeEvent {
		members.fields[normalizeName("ChangeEventHeader")] = typesys.MemberSymbol{
			Kind:      apexast.DeclarationField,
			Name:      "ChangeEventHeader",
			Type:      "EventBus.ChangeEventHeader",
			Modifiers: []string{"public", semaSyntheticStandardSObjectFieldModifier},
		}
	}
	for _, field := range semaFallbackStandardSObjectFields(objectName, synthetic) {
		members.fields[normalizeName(field.Name)] = typesys.MemberSymbol{
			Kind:      apexast.DeclarationField,
			Name:      field.Name,
			Type:      semaApexTypeForSchemaField(field),
			Modifiers: []string{"public", "static", semaSyntheticStandardSObjectFieldModifier},
		}
		if field.RelationshipName != "" && len(field.ReferenceTo) != 0 {
			relationshipType := "SObject"
			if len(field.ReferenceTo) == 1 {
				relationshipType = field.ReferenceTo[0]
			}
			members.fields[normalizeName(field.RelationshipName)] = typesys.MemberSymbol{
				Kind:      apexast.DeclarationField,
				Name:      field.RelationshipName,
				Type:      relationshipType,
				Modifiers: []string{"public", semaSyntheticStandardSObjectFieldModifier},
			}
		}
	}
	addFallbackStandardSObjectRelationshipMembers(members, objectName)
	members.standardSObjectFieldsLoaded = true
}

type semaStandardChildRelationshipMember struct {
	name string
	typ  string
}

var semaStandardChildRelationshipCache struct {
	once     sync.Once
	byParent map[string][]semaStandardChildRelationshipMember
}

func ensureSemaStandardChildRelationshipMembers() {
	semaStandardChildRelationshipCache.once.Do(func() {
		byParent := make(map[string][]semaStandardChildRelationshipMember)
		seen := make(map[string]bool)
		// The generated table is the catalog walk over every known standard
		// object (storage.TestStandardChildRelationshipsMatchCatalog pins it);
		// reading it keeps the first child-relationship lookup from decoding
		// every catalog member.
		for _, relationship := range storage.StandardChildRelationships() {
			childName := relationship.Child
			for _, parent := range relationship.Parents {
				parentName := parent
				if canonical, ok := storage.ResolveKnownStandardObjectName(parent); ok {
					parentName = canonical
				}
				parentKey := normalizeName(parentName)
				if parentKey == "" {
					continue
				}
				member := semaStandardChildRelationshipMember{
					name: relationship.Name,
					typ:  "List<" + childName + ">",
				}
				dedupeKey := parentKey + "\x00" + normalizeName(member.name) + "\x00" + normalizeName(member.typ)
				if seen[dedupeKey] {
					continue
				}
				seen[dedupeKey] = true
				byParent[parentKey] = append(byParent[parentKey], member)
			}
		}
		semaStandardChildRelationshipCache.byParent = byParent
	})
}

func semaStandardChildRelationshipKey(objectName string) string {
	key := normalizeName(objectName)
	if canonical, ok := storage.ResolveKnownStandardObjectName(objectName); ok {
		key = normalizeName(canonical)
	}
	return key
}

func semaStandardChildRelationshipMembers(objectName string) []semaStandardChildRelationshipMember {
	ensureSemaStandardChildRelationshipMembers()
	key := semaStandardChildRelationshipKey(objectName)
	members := append([]semaStandardChildRelationshipMember(nil), semaStandardChildRelationshipCache.byParent[key]...)
	if !storage.IsKnownStandardObject(objectName) {
		return members
	}
	seen := make(map[string]bool, len(members))
	for _, member := range members {
		seen[normalizeName(member.name)] = true
	}
	storage.VisitPlatformChildRelationships(storage.ObjectDefinition{APIName: objectName}, func(child string, relationship storage.Relationship) {
		key := normalizeName(relationship.ChildRelationship)
		if seen[key] {
			return
		}
		seen[key] = true
		members = append(members, semaStandardChildRelationshipMember{name: relationship.ChildRelationship, typ: "List<" + child + ">"})
	})
	return members
}

func semaPlatformRelationshipMember(name, typ string) typesys.MemberSymbol {
	return typesys.MemberSymbol{Kind: apexast.DeclarationField, Name: name, Type: typ, Modifiers: []string{"public", semaSyntheticStandardSObjectFieldModifier}}
}

func semaStandardChildRelationshipMemberForKey(objectName, fieldKey string) (typesys.MemberSymbol, bool) {
	ensureSemaStandardChildRelationshipMembers()
	for _, relationship := range semaStandardChildRelationshipCache.byParent[semaStandardChildRelationshipKey(objectName)] {
		if normalizeName(relationship.name) == fieldKey {
			return semaPlatformRelationshipMember(relationship.name, relationship.typ), true
		}
	}
	if storage.IsKnownStandardObject(objectName) {
		if child, relation, ok := storage.LookupPlatformChildRelationship(storage.ObjectDefinition{APIName: objectName}, fieldKey); ok {
			return semaPlatformRelationshipMember(relation.ChildRelationship, "List<"+child+">"), true
		}
	}
	return typesys.MemberSymbol{}, false
}

func semaStandardSObjectNameForKey(key string) (string, bool) {
	ensureSemaStandardSObjectMembers()
	name, ok := semaStandardSObjectMembersCache.nameByKey[key]
	return name, ok
}

func semaStandardChangeEventNames(objectNames []string) []string {
	seen := make(map[string]bool, len(objectNames))
	out := make([]string, 0, len(objectNames))
	for _, objectName := range objectNames {
		if _, ok := semaChangeEventBaseObjectName(objectName); ok {
			continue
		}
		name := objectName + "ChangeEvent"
		key := normalizeName(name)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func semaChangeEventBaseObjectName(objectName string) (string, bool) {
	name := strings.TrimSpace(objectName)
	if strings.HasSuffix(name, "__ChangeEvent") {
		base := strings.TrimSuffix(name, "__ChangeEvent") + "__c"
		return base, base != "__c"
	}
	if strings.HasSuffix(name, "ChangeEvent") {
		base := strings.TrimSuffix(name, "ChangeEvent")
		return base, base != ""
	}
	return "", false
}

// Keep the qualified System path separate from a same-named project type. The
// short entry remains project-owned when present; System.Name always resolves
// through the immutable platform symbol layer.
func semaApplyQualifiedSystemTypeAliases(model map[string]typeMembers, platform *semaTypeMemberModel) {
	for _, name := range []string{
		"Callable", "Finalizer", "FinalizerContext", "HttpCalloutMock", "HttpRequest", "HttpResponse",
		"ParentJobResult", "RestContext", "RestRequest", "RestResponse", "Schedulable", "SchedulableContext",
	} {
		members, ok := semaPlatformTypeMembers(platform, name)
		if !ok {
			continue
		}
		members.name = "System." + name
		members.platform = true
		if name == "FinalizerContext" {
			members.kind = apexast.DeclarationInterface
		}
		model[normalizeName(members.name)] = members
		if _, exists := model[normalizeName(name)]; !exists {
			model[normalizeName(name)] = members
		}
	}
}

func semaApplyPlatformInterfaceOverlays(model map[string]typeMembers, platform *semaTypeMemberModel) {
	semaApplySecurityInterfaceOverlay(model, platform)
	semaSetPlatformInterface(model, platform, "Callable", []string{"System.Callable"}, []typesys.MemberSymbol{{
		Kind: apexast.DeclarationMethod,
		Name: "call",
		Type: "Object",
		Parameters: []apexast.Parameter{
			{Name: "action", Type: "String"},
			{Name: "args", Type: "Map<String,Object>"},
		},
	}})
	semaSetPlatformInterface(model, platform, "StubProvider", []string{"System.StubProvider"}, []typesys.MemberSymbol{{
		Kind: apexast.DeclarationMethod,
		Name: "handleMethodCall",
		Type: "Object",
		Parameters: []apexast.Parameter{
			{Name: "stubbedObject", Type: "Object"},
			{Name: "stubbedMethodName", Type: "String"},
			{Name: "returnType", Type: "Type"},
			{Name: "listOfParamTypes", Type: "List<Type>"},
			{Name: "listOfParamNames", Type: "List<String>"},
			{Name: "listOfArgs", Type: "List<Object>"},
		},
	}})
	semaSetPlatformInterface(model, platform, "HttpCalloutMock", []string{"System.HttpCalloutMock"}, []typesys.MemberSymbol{{
		Kind: apexast.DeclarationMethod,
		Name: "respond",
		Type: "HttpResponse",
		Parameters: []apexast.Parameter{
			{Name: "request", Type: "HttpRequest"},
		},
	}})
}

func semaSetPlatformInterface(model map[string]typeMembers, platform *semaTypeMemberModel, name string, aliases []string, methods []typesys.MemberSymbol) {
	members, ok := semaPlatformTypeMembers(platform, name)
	if !ok {
		members = typeMembers{name: name, shortKey: semaShortTypeKey(name), kind: apexast.DeclarationInterface}
	}
	members.name = "System." + name
	members.platform = true
	members.kind = apexast.DeclarationInterface
	if members.methods == nil {
		members.methods = make(map[string][]typesys.MemberSymbol)
	}
	if members.fields == nil {
		members.fields = make(map[string]typesys.MemberSymbol)
	}
	if members.kind == "" {
		members.kind = apexast.DeclarationInterface
	}
	for _, method := range methods {
		key := normalizeName(method.Name)
		if len(members.methods[key]) == 0 {
			members.methods[key] = append(members.methods[key], method)
		}
	}
	for _, alias := range aliases {
		model[normalizeName(alias)] = members
	}
	if _, exists := model[normalizeName(name)]; !exists {
		model[normalizeName(name)] = members
	}
}

func semaApplyPlatformFieldOverlays(model map[string]typeMembers, platform *semaTypeMemberModel) {
	semaSetPlatformField(model, platform, "RestContext", "request", "RestRequest", true)
	semaSetPlatformField(model, platform, "RestContext", "response", "RestResponse", true)
	for _, field := range []struct {
		name string
		typ  string
	}{
		{"headers", "Map<String,String>"},
		{"httpMethod", "String"},
		{"params", "Map<String,String>"},
		{"remoteAddress", "String"},
		{"requestBody", "Blob"},
		{"requestURI", "String"},
		{"resourcePath", "String"},
	} {
		semaSetPlatformField(model, platform, "RestRequest", field.name, field.typ, false)
	}
	for _, field := range []struct {
		name string
		typ  string
	}{
		{"headers", "Map<String,String>"},
		{"responseBody", "Blob"},
		{"statusCode", "Integer"},
	} {
		semaSetPlatformField(model, platform, "RestResponse", field.name, field.typ, false)
	}
}

func semaSetPlatformField(model map[string]typeMembers, platform *semaTypeMemberModel, typeName, fieldName, fieldType string, static bool) {
	key := normalizeName(typeName)
	qualifiedKey := normalizeName("System." + typeName)
	members, ok := model[qualifiedKey]
	if !ok {
		members, ok = semaPlatformTypeMembers(platform, typeName)
	}
	if !ok {
		members = typeMembers{name: typeName, shortKey: semaShortTypeKey(typeName), methods: make(map[string][]typesys.MemberSymbol), fields: make(map[string]typesys.MemberSymbol)}
	}
	members.name = "System." + typeName
	members.platform = true
	if members.fields == nil {
		members.fields = make(map[string]typesys.MemberSymbol)
	}
	field := members.fields[normalizeName(fieldName)]
	field.Kind = apexast.DeclarationProperty
	field.Name = fieldName
	field.Type = fieldType
	field.Modifiers = semaWithModifier(field.Modifiers, "public")
	if static {
		field.Modifiers = semaWithModifier(field.Modifiers, "static")
	}
	members.fields[normalizeName(fieldName)] = field
	model[qualifiedKey] = members
	if _, exists := model[key]; !exists {
		model[key] = members
	}
}

func semaPlatformTypeMembers(platform *semaTypeMemberModel, name string) (typeMembers, bool) {
	if platform == nil {
		return typeMembers{}, false
	}
	return platform.lookup(normalizeName(name))
}

func semaWithModifier(modifiers []string, modifier string) []string {
	for _, existing := range modifiers {
		if strings.EqualFold(existing, modifier) {
			return modifiers
		}
	}
	return append(modifiers, modifier)
}

func semaAdditionalStandardSObjectNames() []string {
	return []string{"ApexClass", "ApexPage", "CronJobDetail", "CronTrigger", "EntityDefinition", "EntityParticle", "FieldDefinition", "FlowDefinitionView", "Folder", "NamedCredential", "Note", "RecentlyViewed", "Report", "UserEntityAccess", "UserFieldAccess", "UserRecordAccess"}
}

func semaAddCommonSObjectFields(fields map[string]typesys.MemberSymbol) {
	fields[normalizeName("SObjectType")] = typesys.MemberSymbol{
		Kind:      apexast.DeclarationField,
		Name:      "SObjectType",
		Type:      "Schema.SObjectType",
		Modifiers: []string{"public", "static", semaSyntheticStandardSObjectFieldModifier},
	}
	for _, field := range []schema.Field{
		{Name: "Id", Type: "Id"},
		{Name: "Name", Type: "Text"},
		{Name: "IsDeleted", Type: "Checkbox"},
		{Name: "CreatedDate", Type: "Datetime"},
		{Name: "LastActivityDate", Type: "Date"},
		{Name: "LastModifiedDate", Type: "Datetime"},
		{Name: "SystemModstamp", Type: "Datetime"},
		{Name: "CreatedById", Type: "Lookup", ReferenceTo: []string{"User"}, RelationshipName: "CreatedBy"},
		{Name: "LastModifiedById", Type: "Lookup", ReferenceTo: []string{"User"}, RelationshipName: "LastModifiedBy"},
		{Name: "OwnerId", Type: "Lookup", ReferenceTo: []string{"User"}, RelationshipName: "Owner"},
	} {
		key := normalizeName(field.Name)
		if _, exists := fields[key]; !exists {
			fields[key] = typesys.MemberSymbol{
				Kind:      apexast.DeclarationField,
				Name:      field.Name,
				Type:      semaApexTypeForSchemaField(field),
				Modifiers: []string{"public", semaSyntheticStandardSObjectFieldModifier},
			}
		}
		if field.RelationshipName == "" || len(field.ReferenceTo) == 0 {
			continue
		}
		relationshipKey := normalizeName(field.RelationshipName)
		if _, exists := fields[relationshipKey]; exists {
			continue
		}
		relationshipType := "SObject"
		if len(field.ReferenceTo) == 1 {
			relationshipType = field.ReferenceTo[0]
		}
		fields[relationshipKey] = typesys.MemberSymbol{
			Kind:      apexast.DeclarationField,
			Name:      field.RelationshipName,
			Type:      relationshipType,
			Modifiers: []string{"public", semaSyntheticStandardSObjectFieldModifier},
		}
	}
}

func semaAddSObjectProviderMembers(members *typeMembers, provider semaSObjectFieldProvider, namespace string, objects []schema.Object) {
	if members == nil || provider == nil {
		return
	}
	if members.fields == nil {
		members.fields = make(map[string]typesys.MemberSymbol)
	}
	if _, exists := members.fields[normalizeName("SObjectType")]; !exists {
		members.fields[normalizeName("SObjectType")] = typesys.MemberSymbol{
			Kind:      apexast.DeclarationField,
			Name:      "SObjectType",
			Type:      "Schema.SObjectType",
			Modifiers: []string{"public", "static", semaSyntheticStandardSObjectFieldModifier},
		}
	}
	provider.visit(func(field schema.Field) {
		modifiers := func() []string {
			if field.TypeGuessed {
				return []string{"public", semaGuessedFieldTypeModifier}
			}
			return []string{"public"}
		}
		fieldType := semaApexTypeForSchemaFieldInObjects(objects, field)
		if strings.EqualFold(field.Name, "ChangeEventHeader") && strings.EqualFold(field.Type, "EventBus.ChangeEventHeader") {
			fieldType = "EventBus.ChangeEventHeader"
		}
		if fieldType != "" {
			member := typesys.MemberSymbol{
				Kind:      apexast.DeclarationField,
				Name:      field.Name,
				Type:      fieldType,
				Modifiers: modifiers(),
			}
			// Custom Address compounds are read-only like formulas (C01/C02).
			if strings.TrimSpace(field.Formula) != "" || schema.IsCustomAddressField(field) {
				member.Modifiers = append(member.Modifiers, semaCalculatedFieldModifier)
			}
			// SObjectType is a static token on most SObjects, but a small set of
			// platform objects also exposes an instance String field with the same
			// case-insensitive name. A project-backed object must retain that
			// instance field so assignments such as FieldPermissions.SobjectType =
			// 'Account' use the Salesforce field type.
			fieldKey := normalizeName(field.Name)
			if strings.EqualFold(field.Name, "SobjectType") {
				if existing, exists := members.fields[fieldKey]; exists &&
					strings.EqualFold(existing.Name, "SObjectType") &&
					hasModifier(existing.Modifiers, "static") &&
					hasModifier(existing.Modifiers, semaSyntheticStandardSObjectFieldModifier) {
					members.fields[fieldKey] = member
				} else {
					semaAddSchemaFieldMemberIfAbsent(members.fields, namespace, member)
				}
			} else {
				semaAddSchemaFieldMemberIfAbsent(members.fields, namespace, member)
			}
		}
		if strings.EqualFold(field.Type, "Location") {
			for _, componentName := range semaLocationComponentFieldNames(field.Name) {
				semaAddSchemaFieldMemberIfAbsent(members.fields, namespace, typesys.MemberSymbol{
					Kind:      apexast.DeclarationField,
					Name:      componentName,
					Type:      "Decimal",
					Modifiers: modifiers(),
				})
			}
		}
		if len(field.ReferenceTo) == 0 {
			return
		}
		relationshipType := "SObject"
		if len(field.ReferenceTo) == 1 {
			relationshipType = field.ReferenceTo[0]
		}
		if field.RelationshipName != "" {
			semaAddSchemaParentRelationshipMember(members, namespace, typesys.MemberSymbol{
				Kind:      apexast.DeclarationField,
				Name:      field.RelationshipName,
				Type:      relationshipType,
				Modifiers: modifiers(),
			})
		}
		if relationshipFieldName := semaParentRelationshipFieldName(field.Name); relationshipFieldName != "" {
			semaAddSchemaParentRelationshipMember(members, namespace, typesys.MemberSymbol{
				Kind:      apexast.DeclarationField,
				Name:      relationshipFieldName,
				Type:      relationshipType,
				Modifiers: modifiers(),
			})
		}
	})
	provider.visitDeclared(func(field schema.Field) {
		if !storage.StandardObjectFieldRequiresFeature(members.name, field.Name) {
			return
		}
		key := normalizeName(field.Name)
		if member, exists := members.fields[key]; exists {
			member.Modifiers = append(member.Modifiers, semaDeclaredFeatureFieldModifier)
			members.fields[key] = member
		}
	})
}

func semaObjectSupportsRecordTypeRelationship(object schema.Object) bool {
	if semaHasLowerSuffix(object.Name, "__c") {
		return true
	}
	if len(object.RecordTypes) > 0 {
		return true
	}
	for _, field := range object.Fields {
		if strings.EqualFold(field.Name, "RecordTypeId") || strings.EqualFold(field.RelationshipName, "RecordType") {
			return true
		}
	}
	return false
}

func semaFallbackStandardSObjectFields(objectName string, synthetic bool) []schema.Field {
	switch {
	case strings.EqualFold(objectName, "Name"):
		return []schema.Field{
			{Name: "Id", Type: "Id"},
			{Name: "Name", Type: "Text"},
			{Name: "Type", Type: "Text"},
		}
	case strings.EqualFold(objectName, "FlowDefinitionView"):
		return []schema.Field{
			{Name: "Id", Type: "Id"},
			{Name: "ActiveVersionId", Type: "Id"},
			{Name: "ApiVersionRuntime", Type: "Number"},
			{Name: "ApiName", Type: "Text"},
			{Name: "Description", Type: "LongTextArea"},
			{Name: "DurableId", Type: "Text"},
			{Name: "FlowDefinitionViewId", Type: "Id"},
			{Name: "Label", Type: "Text"},
			{Name: "LastModifiedBy", Type: "Text"},
			{Name: "LastModifiedDate", Type: "Datetime"},
			{Name: "ManageableState", Type: "Picklist"},
			{Name: "OverriddenById", Type: "Lookup", ReferenceTo: []string{"Schema.FlowDefinitionView"}, RelationshipName: "OverriddenBy"},
			{Name: "OverriddenFlowId", Type: "Lookup", ReferenceTo: []string{"Schema.FlowDefinitionView"}, RelationshipName: "OverriddenFlow"},
			{Name: "ProcessType", Type: "Text"},
			{Name: "RecordTriggerType", Type: "Text"},
			{Name: "SourceTemplateId", Type: "Lookup", ReferenceTo: []string{"Schema.FlowDefinitionView"}, RelationshipName: "SourceTemplate"},
			{Name: "TriggerOrder", Type: "Number"},
			{Name: "TriggerType", Type: "Text"},
			{Name: "TriggerObjectOrEventId", Type: "Lookup", ReferenceTo: []string{"EntityDefinition"}, RelationshipName: "TriggerObjectOrEvent"},
		}
	case strings.EqualFold(objectName, "Event"):
		return []schema.Field{
			{Name: "IsClosed", Type: "Checkbox"},
		}
	case strings.EqualFold(objectName, "AccountShare"):
		return semaStandardShareFallbackFields("Account", []string{"AccountAccessLevel", "CaseAccessLevel", "ContactAccessLevel", "OpportunityAccessLevel"})
	case strings.EqualFold(objectName, "CaseShare"):
		return semaStandardShareFallbackFields("Case", []string{"CaseAccessLevel"})
	case strings.EqualFold(objectName, "ContactShare"):
		return semaStandardShareFallbackFields("Contact", []string{"ContactAccessLevel"})
	case strings.EqualFold(objectName, "LeadShare"):
		return semaStandardShareFallbackFields("Lead", []string{"LeadAccessLevel"})
	case strings.EqualFold(objectName, "OpportunityShare"):
		return semaStandardShareFallbackFields("Opportunity", []string{"OpportunityAccessLevel"})
	case strings.EqualFold(objectName, "ApexClass"):
		return []schema.Field{
			{Name: "Id", Type: "Id"},
			{Name: "Name", Type: "Text"},
			{Name: "NamespacePrefix", Type: "Text"},
			{Name: "Body", Type: "LongTextArea"},
		}
	case strings.EqualFold(objectName, "CronJobDetail"):
		return []schema.Field{
			{Name: "Id", Type: "Id"},
			{Name: "Name", Type: "Text"},
		}
	case strings.EqualFold(objectName, "CronTrigger"):
		return []schema.Field{
			{Name: "Id", Type: "Id"},
			{Name: "CronExpression", Type: "Text"},
			{Name: "TimesTriggered", Type: "Number"},
			{Name: "NextFireTime", Type: "Datetime"},
			{Name: "CronJobDetailId", Type: "Lookup", ReferenceTo: []string{"CronJobDetail"}, RelationshipName: "CronJobDetail"},
		}
	case synthetic:
		return []schema.Field{
			{Name: "Id", Type: "Id"},
			{Name: "Name", Type: "Text"},
		}
	default:
		return nil
	}
}

func semaStandardShareFallbackFields(parentObject string, accessFields []string) []schema.Field {
	fields := []schema.Field{
		{Name: "Id", Type: "Id"},
		{Name: parentObject + "Id", Type: "Lookup", ReferenceTo: []string{parentObject}, RelationshipName: parentObject},
		{Name: "UserOrGroupId", Type: "Lookup", ReferenceTo: []string{"Name"}, RelationshipName: "UserOrGroup"},
		{Name: "RowCause", Type: "Picklist"},
	}
	for _, accessField := range accessFields {
		fields = append(fields, schema.Field{Name: accessField, Type: "Picklist"})
	}
	return fields
}

func addFallbackStandardSObjectRelationshipMembers(members *typeMembers, objectName string) {
	if !strings.EqualFold(objectName, "PermissionSet") {
		return
	}
	members.fields[normalizeName("Assignments")] = typesys.MemberSymbol{
		Kind:      apexast.DeclarationField,
		Name:      "Assignments",
		Type:      "List<PermissionSetAssignment>",
		Modifiers: []string{"public", semaSyntheticStandardSObjectFieldModifier},
	}
}

func semaApexTypeForSchemaField(field schema.Field) string {
	return semaApexTypeForSchemaFieldInObjects(nil, field)
}

func semaApexTypeForSchemaFieldInObjects(objects []schema.Object, field schema.Field) string {
	fieldType := normalizeName(field.Type)
	if fieldType == "any" || fieldType == "object" {
		fieldType = ""
	}
	if fieldType == "summary" {
		if summarizedType := semaApexTypeForSummarizedField(objects, field.SummarizedField); summarizedType != "" {
			return summarizedType
		}
	}
	switch fieldType {
	case "id":
		return "Id"
	case "checkbox", "boolean":
		return "Boolean"
	case "int", "integer":
		return "Integer"
	case "long":
		return "Long"
	case "decimal", "double", "currency", "percent", "number", "summary":
		return "Decimal"
	case "date":
		return "Date"
	case "datetime":
		return "Datetime"
	case "time":
		return "Time"
	case "base64", "blob":
		return "Blob"
	case "address":
		return "Address"
	case "location":
		return "Location"
	case "metadatarelationship":
		return "String"
	case "lookup", "masterdetail", "externallookup", "indirectlookup", "reference":
		return "Id"
	case "string", "text", "textarea", "longtextarea", "html", "encryptedtext", "email", "phone", "url", "picklist", "multipicklist", "multiselectpicklist", "combobox", "autonumber":
		return "String"
	}
	if field.Name != "" {
		key := normalizeName(field.Name)
		localKey := normalizeName(semaSchemaLocalAPIName(field.Name))
		switch {
		case key == "id" || strings.HasSuffix(key, "id"):
			return "Id"
		case strings.HasSuffix(key, "email"):
			return "String"
		case key == "isdeleted" || strings.HasPrefix(key, "is") || strings.HasPrefix(key, "has") || localKey == "mandatory__c":
			return "Boolean"
		case strings.HasSuffix(localKey, "datetime__c"):
			return "Datetime"
		case strings.HasSuffix(localKey, "date__c"):
			return "Date"
		case key == "name" || key == "developername" || key == "masterlabel" || key == "label" || key == "namespaceprefix" || key == "qualifiedapiname":
			return "String"
		case strings.Contains(key, "name") || strings.Contains(key, "class") || strings.HasSuffix(key, "type") ||
			strings.Contains(localKey, "name") || strings.Contains(localKey, "class") || strings.HasSuffix(localKey, "type__c"):
			return "String"
		}
	}
	if fieldType == "" {
		return ""
	}
	return "Object"
}

func semaApexTypeForSummarizedField(objects []schema.Object, summarizedField string) string {
	objectName, fieldName, ok := strings.Cut(strings.TrimSpace(summarizedField), ".")
	if !ok || objectName == "" || fieldName == "" {
		return ""
	}
	for _, object := range objects {
		if !semaSchemaAPINameEquivalent(object.Name, objectName) {
			continue
		}
		for _, field := range object.Fields {
			if semaSchemaAPINameEquivalent(field.Name, fieldName) {
				return semaApexTypeForSchemaFieldInObjects(objects, field)
			}
		}
	}
	return ""
}

func semaSchemaAPINameEquivalent(left, right string) bool {
	return storage.MatchesAPIName("", left, right)
}

func semaSchemaLocalAPIName(name string) string {
	name = strings.TrimSpace(name)
	if !semaIsCustomAPIName(name) || !semaHasNamespaceToken(name) {
		return name
	}
	first := strings.Index(name, "__")
	if first <= 0 || first+2 >= len(name) || storage.IsStandardFeedTypeName(name[first+2:]) {
		return name
	}
	return name[first+2:]
}

func semaApexTypeForStorageField(field storage.Field) string {
	switch field.Type {
	case storage.FieldID:
		return "Id"
	case storage.FieldBoolean:
		return "Boolean"
	case storage.FieldInteger:
		return "Integer"
	case storage.FieldDecimal:
		return "Decimal"
	case storage.FieldDate:
		return "Date"
	case storage.FieldDateTime:
		return "Datetime"
	case storage.FieldAddress:
		return "Address"
	case storage.FieldBlob:
		return "Blob"
	case storage.FieldReference:
		return "Id"
	case storage.FieldString, storage.FieldPicklist, storage.FieldMultiPicklist:
		return "String"
	case storage.FieldCalculated:
		if valueType := semaApexTypeForSchemaField(schema.Field{Type: semaSchemaTypeForStorageDisplayType(field.DisplayType)}); valueType != "" && valueType != "Object" {
			return valueType
		}
		fallthrough
	default:
		if strings.HasSuffix(normalizeName(field.APIName), "address") {
			return "Address"
		}
		return semaApexTypeForSchemaField(schema.Field{Name: field.APIName})
	}
}

func semaEnumValues(typ typesys.TypeSymbol) []string {
	return semaEnumValuesWithSources(typ, newSemaSources(nil, nil))
}

func semaEnumValuesWithSources(typ typesys.TypeSymbol, sources *semaSources) []string {
	if typ.File == "" || typ.Range.Start.Offset < 0 || typ.Range.End.Offset <= typ.Range.Start.Offset {
		return nil
	}
	source, ok := sources.rawForType(typ)
	if !ok {
		return nil
	}
	if typ.Range.End.Offset > len(source) {
		return nil
	}
	decl := source[typ.Range.Start.Offset:typ.Range.End.Offset]
	open := strings.IndexByte(decl, '{')
	close := strings.LastIndexByte(decl, '}')
	if open < 0 || close <= open {
		return nil
	}
	body := decl[open+1 : close]
	// Strip both line and block comments before splitting on commas
	body = stripComments(body)
	parts := strings.Split(body, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value == "" {
			continue
		}
		if idx := strings.IndexFunc(value, func(r rune) bool {
			return !(r == '_' || (r >= '0' && r <= '9') || (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z'))
		}); idx >= 0 {
			value = strings.TrimSpace(value[:idx])
		}
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}

func stripComments(source string) string {
	var sb strings.Builder
	for len(source) > 0 {
		// Find the next comment start
		lineIdx := strings.Index(source, "//")
		blockIdx := strings.Index(source, "/*")
		if lineIdx < 0 && blockIdx < 0 {
			sb.WriteString(source)
			break
		}
		// Determine which comment comes first
		idx := lineIdx
		if blockIdx >= 0 && (lineIdx < 0 || blockIdx < lineIdx) {
			idx = blockIdx
		}
		sb.WriteString(source[:idx])
		if idx == lineIdx {
			// Line comment: skip to end of line
			if nl := strings.IndexByte(source[idx:], '\n'); nl >= 0 {
				source = source[idx+nl:]
			} else {
				break
			}
		} else {
			// Block comment: skip to */
			if end := strings.Index(source[idx+2:], "*/"); end >= 0 {
				source = source[idx+2+end+2:]
			} else {
				break
			}
		}
	}
	return sb.String()
}

func shortNestedTypeName(typeName string) string {
	if idx := strings.LastIndexByte(typeName, '.'); idx >= 0 {
		return typeName[idx+1:]
	}
	return typeName
}

func resolveNestedTypeName(model *semaTypeMemberView, owner, typeName string) string {
	if model == nil || model.answers == nil || typeName == "" {
		return findNestedTypeName(model, owner, typeName)
	}
	key := semaNameQuestion{unit: model.sourceUnit, owner: owner, name: typeName, referenceObjects: model.namedApexReferenceObjects}
	if resolved, ok := model.answers.names[key]; ok {
		if semaRepeatNameAnswers {
			semaSameNameAnswer(key, resolved, findNestedTypeName(model, owner, typeName))
		}
		return resolved
	}
	resolved := findNestedTypeName(model, owner, typeName)
	model.answers.names = semaRemember(model.answers.names, key, resolved)
	return resolved
}

func findNestedTypeName(model *semaTypeMemberView, owner, typeName string) string {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" {
		return typeName
	}
	ownerIsSystem := len(owner) >= len("system.") && strings.EqualFold(owner[:len("system.")], "system.")
	typeIsSystem := len(typeName) >= len("system.") && strings.EqualFold(typeName[:len("system.")], "system.")
	if ownerIsSystem || typeIsSystem {
		canonical := semaCanonicalPlatformAlias(typeName)
		if semaSystemBuiltinBase(canonical) {
			return canonical
		}
	}
	if semaShouldPreserveExplicitPlatformType(typeName) {
		return typeName
	}
	if ownerIsSystem {
		candidate := "System." + typeName
		if semaExplicitPlatformQualifiedName(candidate) {
			return candidate
		}
	}
	if strings.Contains(typeName, ".") {
		// Inside a DataWeave resource's namespace the generated class can be
		// named through DataWeaveScriptResource without its package prefix.
		if root, _, _ := strings.Cut(typeName, "."); strings.EqualFold(root, "DataWeaveScriptResource") {
			if namespace := semaOwnerTypeNamespace(model, owner); namespace != "" {
				candidate := namespace + "." + typeName
				if members, known := model.lookupName(candidate); known && members.dataWeaveScriptResource {
					return candidate
				}
			}
		}
		// A qualified dependency/member type is already canonical when the model
		// contains that exact key. Resolve it before trying to qualify it relative
		// to the owner; otherwise a second member-model pass turns
		// pkgx.GatewayService into pkgx.pkgx.GatewayService.
		if model.hasName(typeName) {
			return typeName
		}
		if owner != "" {
			candidate := owner + "." + typeName
			if model.hasName(candidate) {
				return candidate
			}
		}
		for end := strings.LastIndexByte(owner, '.'); end >= 0; end = strings.LastIndexByte(owner[:end], '.') {
			candidate := owner[:end] + "." + typeName
			if model.hasName(candidate) {
				return candidate
			}
		}
		if model.hasName(typeName) {
			return typeName
		}
		return semaCanonicalPlatformAlias(typeName)
	}
	firstOwner, _, _ := strings.Cut(owner, ".")
	if strings.EqualFold(firstOwner, typeName) {
		return typeName
	}
	if semaIsCustomAPIName(typeName) {
		if model.hasName(typeName) {
			return typeName
		}
	}
	if namespace := semaOwnerTypeNamespace(model, owner); namespace != "" {
		if namespaced, ok := semaProjectNamespacedAPIName(namespace, typeName); ok {
			if model.hasName(namespaced) {
				return namespaced
			}
		}
	}
	if owner != "" {
		candidate := owner + "." + typeName
		if model.hasName(candidate) {
			return candidate
		}
	}
	for end := strings.LastIndexByte(owner, '.'); end >= 0; end = strings.LastIndexByte(owner[:end], '.') {
		candidate := owner[:end] + "." + typeName
		if model.hasName(candidate) {
			return candidate
		}
	}
	// Inherited project types keep lexical precedence. A project top-level type
	// overrides a nested name only when inherited platform lookup finds it.
	for end := strings.LastIndexByte(owner, '.'); end >= 0; end = strings.LastIndexByte(owner[:end], '.') {
		enclosing := owner[:end]
		if resolved := resolveNestedProjectTypeNameFromSuperclasses(model, enclosing, typeName); resolved != "" {
			return resolved
		}
	}
	if resolved := resolveNestedProjectTypeNameFromSuperclasses(model, owner, typeName); resolved != "" {
		return resolved
	}
	for end := strings.LastIndexByte(owner, '.'); end >= 0; end = strings.LastIndexByte(owner[:end], '.') {
		enclosing := owner[:end]
		if resolved := resolveNestedTypeNameFromSuperclasses(model, enclosing, typeName); resolved != "" {
			return resolved
		}
	}
	if resolved := resolveNestedTypeNameFromSuperclasses(model, owner, typeName); resolved != "" {
		return resolved
	}
	return semaCanonicalPlatformAlias(typeName)
}

var semaImplicitPlatformTypeShortNames struct {
	once  sync.Once
	names map[string]bool
}

// semaImplicitPlatformTypeShortName reports a platform class, enum or
// interface that Apex code can name without a namespace: the unnamed, System
// and Schema namespaces. Other namespaces (for example compression.Level)
// must be qualified, so their simple names never collide with an inner type.
func semaImplicitPlatformTypeShortName(name string) bool {
	semaImplicitPlatformTypeShortNames.once.Do(func() {
		names := make(map[string]bool)
		for _, symbol := range typesys.StandardPlatformSymbolView() {
			if strings.Contains(symbol.Name, ".") {
				continue
			}
			switch normalizeName(symbol.Namespace) {
			case "", "system", "schema":
			default:
				continue
			}
			switch symbol.Kind {
			case apexast.DeclarationClass, apexast.DeclarationEnum, apexast.DeclarationInterface:
				names[normalizeName(symbol.Name)] = true
			}
		}
		semaImplicitPlatformTypeShortNames.names = names
	})
	return semaImplicitPlatformTypeShortNames.names[normalizeName(name)]
}

// semaLexicalShadowingInner returns the source inner class, enum or interface
// that an undotted, implicitly visible platform type name selects from owner
// through lexical or inherited scope. Such a name binds to the inner type, not
// the platform type. Inner enums keep nesting depth 0 in the member model, so
// they are recognized by their dotted name.
func semaLexicalShadowingInner(model *semaTypeMemberView, owner, name string) string {
	name = strings.TrimSpace(name)
	if model == nil || owner == "" || name == "" || strings.ContainsAny(name, ".<>[]() ") || !semaImplicitPlatformTypeShortName(name) {
		return ""
	}
	key := model.sourceUnit + "\x00" + normalizeName(owner) + "\x00" + normalizeName(name)
	if nested, ok := model.lexicalShadows[key]; ok {
		return nested
	}
	nested := ""
	if members, ok := model.lookupName(resolveNestedTypeName(model, owner, name)); ok && !members.platform && !members.dependency && !members.sobject &&
		(members.nestingDepth > 0 || (members.kind == apexast.DeclarationEnum && strings.Contains(members.name, "."))) {
		switch members.kind {
		case apexast.DeclarationClass, apexast.DeclarationEnum, apexast.DeclarationInterface:
			nested = members.name
		}
	}
	if model.lexicalShadows == nil {
		model.lexicalShadows = make(map[string]string)
	}
	model.lexicalShadows[key] = nested
	return nested
}

// semaLexicalCallReceiver keeps direct lexical declarations ahead of
// inherited publishers. When the enclosing scope reaches its EventBus class
// only through inheritance, bare publish selects the one the caller inherits,
// including a publisher declared beside a nested superclass (inner_type_scope/org.tsv).
func semaLexicalCallReceiver(model *semaTypeMemberView, owner, receiver, method string) string {
	if inherited := semaCompetingInheritedEventBusReceiver(model, owner, receiver, method); inherited != "" {
		return inherited
	}
	return semaLexicalShadowingInner(model, owner, receiver)
}

func semaCompetingInheritedEventBusReceiver(model *semaTypeMemberView, owner, receiver, method string) string {
	if !strings.EqualFold(receiver, "EventBus") || !strings.EqualFold(method, "publish") {
		return ""
	}
	selected := semaLexicalShadowingInner(model, owner, receiver)
	if selected == "" {
		return ""
	}
	caller, ok := model.lookupName(owner)
	if !ok || caller.kind != apexast.DeclarationClass || caller.nestingDepth == 0 {
		return ""
	}
	// A declaration in the caller or an enclosing class stays ahead.
	for owner := caller.name; owner != ""; {
		if strings.EqualFold(owner+"."+receiver, selected) {
			return ""
		}
		dot := strings.LastIndexByte(owner, '.')
		if dot < 0 {
			break
		}
		owner = owner[:dot]
	}
	if outer, _ := model.lookupName(selected); outer.kind != apexast.DeclarationClass {
		return ""
	}
	inherited := resolveNestedProjectTypeNameFromSuperclasses(model, caller.name, receiver)
	if inherited != "" && !strings.EqualFold(selected, inherited) {
		if inner, ok := model.lookupName(inherited); ok && inner.kind == apexast.DeclarationClass &&
			inner.nestingDepth > 0 && !inner.dependency {
			return inner.name
		}
	}
	return ""
}

// semaLexicalSourceInnerEnum returns the source inner enum that an undotted
// receiver name selects from owner through lexical or inherited scope.
func semaLexicalSourceInnerEnum(model *semaTypeMemberView, owner, name string) string {
	name = strings.TrimSpace(name)
	if model == nil || owner == "" || name == "" || strings.ContainsAny(name, ".<>[]() ") {
		return ""
	}
	members, ok := model.lookupName(resolveNestedTypeName(model, owner, name))
	if !ok || members.kind != apexast.DeclarationEnum || members.platform || members.dependency || members.sobject || !strings.Contains(members.name, ".") {
		return ""
	}
	return members.name
}

// semaEnumTypeHasMethod reports a method that every enum type declares: the
// enum statics values() and valueOf(String), the instance methods name(),
// ordinal() and toString(), and the Object methods.
func semaEnumTypeHasMethod(model *semaTypeMemberView, enum, method string) bool {
	if semaObjectMethodName(method) || strings.EqualFold(method, "getClass") {
		return true
	}
	_, ok := semaEnumMethodSignature(model, enum, method)
	return ok
}

// Built-in values use canonical names in operators and collection signatures.
// Qualifying platform class identities must not qualify these value types.
func semaSystemBuiltinBase(typeName string) bool {
	switch normalizeName(typeName) {
	case "void", "boolean", "integer", "long", "decimal", "double", "string", "id", "date", "datetime", "time", "blob", "object", "sobject",
		"list", "set", "map", "iterable", "iterator":
		return true
	default:
		return false
	}
}

func semaProjectTopLevelApexTypeName(model *semaTypeMemberView, typeName string) string {
	members, ok := model.lookupName(typeName)
	if !ok || members.platform || members.dependency || members.syntheticStandardSObject || members.nestingDepth != 0 {
		return ""
	}
	switch members.kind {
	case apexast.DeclarationClass, apexast.DeclarationInterface, apexast.DeclarationEnum:
		return members.name
	default:
		return ""
	}
}

func resolveNestedTypeNameFromSuperclasses(model *semaTypeMemberView, owner, typeName string) string {
	return resolveNestedTypeNameFromSuperclassesWithPlatform(model, owner, typeName, true)
}

func resolveNestedProjectTypeNameFromSuperclasses(model *semaTypeMemberView, owner, typeName string) string {
	return resolveNestedTypeNameFromSuperclassesWithPlatform(model, owner, typeName, false)
}

func resolveNestedTypeNameFromSuperclassesWithPlatform(model *semaTypeMemberView, owner, typeName string, includePlatform bool) string {
	seen := make(map[string]bool)
	var enclosingOwners []string
	resolveNested := func(candidate string) string {
		members, ok := model.lookupName(candidate)
		if !ok || (!includePlatform && members.platform) {
			return ""
		}
		if includePlatform && members.platform {
			if projectName := semaProjectTopLevelApexTypeName(model, typeName); projectName != "" {
				return projectName
			}
		}
		return candidate
	}
	for current := owner; current != ""; {
		key := model.canonicalName(current)
		if key == "" || seen[key] {
			break
		}
		seen[key] = true
		members, ok := model.lookup(key)
		if !ok || strings.TrimSpace(members.superClass) == "" {
			break
		}
		candidate := members.superClass + "." + typeName
		if resolved := resolveNested(candidate); resolved != "" {
			return resolved
		}
		for enclosing := members.superClass; strings.Contains(enclosing, "."); {
			enclosing = enclosing[:strings.LastIndexByte(enclosing, '.')]
			enclosingOwners = append(enclosingOwners, enclosing)
		}
		current = members.superClass
	}
	for _, enclosing := range enclosingOwners {
		candidate := enclosing + "." + typeName
		if resolved := resolveNested(candidate); resolved != "" {
			return resolved
		}
	}
	return ""
}

func semaShouldPreserveExplicitPlatformType(typeName string) bool {
	if !semaExplicitPlatformQualifiedName(typeName) {
		return false
	}
	canonical := semaCanonicalPlatformAlias(typeName)
	return !strings.EqualFold(canonical, typeName)
}

func semaOwnerTypeNamespace(model *semaTypeMemberView, owner string) string {
	members, _, ok := semaLookupTypeMembers(model, owner)
	if !ok || strings.TrimSpace(members.namespace) == "" {
		return ""
	}
	return members.namespace
}

func resolveNestedTypeReference(model *semaTypeMemberView, owner, typeName string) string {
	base, args := semaGenericBaseAndArgs(typeName)
	if len(args) == 0 {
		return resolveNestedTypeName(model, owner, typeName)
	}
	// semaGenericBaseAndArgs owns this freshly parsed slice.
	for i, arg := range args {
		args[i] = resolveNestedTypeReference(model, owner, arg)
	}
	return resolveNestedTypeName(model, owner, base) + "<" + strings.Join(args, ",") + ">"
}

func buildConstructability(index typesys.Index) map[string]typesys.TypeSymbol {
	out := make(map[string]typesys.TypeSymbol)
	for _, typ := range index.Types {
		if !typ.Dependency {
			out[normalizeName(typ.Name)] = typ
		}
		if typ.Namespace != "" {
			out[normalizeName(typ.Namespace+"."+typ.Name)] = typ
		}
	}
	return out
}
