package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"slices"
	"sort"
	"sync"
	"sync/atomic"
)

// Catalog names and their resolution are generated and immutable. Keep the
// resolved sequence so repeated eager spreads avoid refilling the bounded
// general-purpose name memo.
var canonicalStandardSpreadNames = sync.OnceValue(func() []string {
	names := KnownStandardObjectNames()
	resolved := make([]string, 0, len(names))
	for _, name := range names {
		if !standardSpreadIncludes(name) {
			continue
		}
		if canonical, ok := ResolveKnownStandardObjectName(name); ok {
			name = canonical
		}
		resolved = append(resolved, name)
	}
	return resolved
})

var standardCatalogStampCache struct {
	once  sync.Once
	stamp string
}

// StandardCatalogStamp identifies the standard object catalog: a digest of its
// sorted object names. Data generated from the catalog records it and is
// refused when it no longer matches. It is a cheap first check; the tests that
// rebuild such data are the guard for changes inside a definition.
func StandardCatalogStamp() string {
	standardCatalogStampCache.once.Do(func() {
		sum := sha256.New()
		for _, name := range KnownStandardObjectNames() {
			sum.Write([]byte(name))
			sum.Write([]byte{0})
		}
		standardCatalogStampCache.stamp = hex.EncodeToString(sum.Sum(nil))
	})
	return standardCatalogStampCache.stamp
}

// EnsureStandardObjectSpread materializes the full standard schema catalog,
// the starting point of every `glade test` org. Network and NetworkMember wait
// for the Communities setting. Callers apply the project feature shape
// afterward, which removes any object the declared features turn off.
func EnsureStandardObjectSpread(org *OrgState) {
	if org == nil {
		return
	}
	markExistingExplicitBeforeSpread(org)
	org.eagerStandardSpread = true
	org.ensureFeatureProfile()
	// Only a plain-profile build of a fresh eager org produces the definitions
	// an isolated catalog build would; any other start keeps the full check.
	record := canonicalFeatureSignature(org.Features) == "" && !org.lazyStandardSpread && org.StandardSpread == ""
	var installed []string
	pruned := plainDeveloperPrunedObjects()
	for _, objectName := range canonicalStandardSpreadNames() {
		if record && slices.Contains(pruned[:], objectName) {
			if _, exists := org.Objects[objectName]; !exists {
				installed = append(installed, objectName)
			}
		}
		ensureCanonicalStandardObjectWithProfile(org, objectName, org.Features)
	}
	if !record || len(installed) == 0 {
		return
	}
	snapshot := make(map[string]installedSpreadDefinition, len(org.spreadInstalled)+len(installed))
	maps.Copy(snapshot, org.spreadInstalled)
	for _, objectName := range installed {
		if object, ok := org.Objects[objectName]; ok {
			snapshot[objectName] = recordInstalledSpreadDefinition(object.Definition)
		}
	}
	org.spreadInstalled = snapshot
}

// standardSpreadIncludes reports whether the spread seeds a catalog object.
// Network and NetworkMember arrive with the NetworksEnabled setting through
// the org shape instead.
func standardSpreadIncludes(objectName string) bool {
	return objectName != "Network" && objectName != "NetworkMember"
}

// EnableLazyStandardSpread marks an org whose standard catalog objects are
// added on first reference instead of at construction. `glade exec` uses it so
// anonymous Apex sees the same standard objects as `glade test` without
// building the whole spread for every call. The org's feature shape must
// already be applied: each lazily added object takes the org's feature profile,
// exactly as the eager spread does after ApplyProjectOrgShape.
func (o *OrgState) EnableLazyStandardSpread() {
	if o == nil {
		return
	}
	markExistingExplicitBeforeSpread(o)
	o.ensureFeatureProfile()
	o.lazyStandardSpread = true
	o.legacySpreadCompleted = new(atomic.Bool)
	o.ensureSpreadSuppression()
}

// LazyStandardSpreadEnabled reports whether catalog objects are still pending
// for this org. MaterializeStandardObjectSpread clears it.
func (o *OrgState) LazyStandardSpreadEnabled() bool {
	return o != nil && (o.lazyStandardSpread || o.StandardSpread != "")
}

// LazyStandardObjectName resolves a name to a catalog object the lazy spread
// would still add: a known standard object the org shape allows and that is
// not installed yet. The result is the canonical API name. It only reads
// the org.
func LazyStandardObjectName(org *OrgState, name string) (string, bool) {
	if org != nil && org.StandardSpread != "" {
		return spreadObjectOwed(org, name)
	}
	if org == nil || !org.lazyStandardSpread {
		return "", false
	}
	canonical, ok := ResolveKnownStandardObjectName(name)
	if !ok || !standardSpreadIncludes(canonical) {
		return "", false
	}
	if _, exists := org.Objects[canonical]; exists {
		return "", false
	}
	if !spreadReadView(org).allowsSpreadInventory(canonical) {
		return "", false
	}
	return canonical, true
}

// EnsureLazyStandardObject installs one pending catalog object and reports its
// canonical name. It is a no-op for names the lazy spread would not add.
//
// The object goes through the same two steps as in an eager org: the plain
// catalog definition the spread seeds, then the refresh with the org's feature
// profile that ApplyProjectOrgShape performs. One direct ensure with the
// profile is not the same definition for every object.
func EnsureLazyStandardObject(org *OrgState, name string) (string, bool) {
	canonical, ok := LazyStandardObjectName(org, name)
	if !ok {
		return "", false
	}
	if org.StandardSpread != "" {
		if installed, ok := installSpreadObject(org, canonical); ok {
			return installed, true
		}
		ensureStandardObjectWithProfile(org, canonical, nil)
		if org.StandardSpread == standardSpreadShaped {
			applyShapeToLazyObject(org, canonical)
		}
		recordSuppressedSpreadObject(org, canonical, nil)
		return canonical, true
	}
	ensureStandardObjectWithProfile(org, canonical, nil)
	applyShapeToLazyObject(org, canonical)
	recordSuppressedSpreadObject(org, canonical, nil)
	return canonical, true
}

// ApplyOrgShapeToObject gives one object kept from another schema the
// capability fields the org's profile adds to every object.
func ApplyOrgShapeToObject(org *OrgState, objectName string) {
	if org != nil {
		applyShapeToLazyObject(org, objectName)
		switch objectName {
		case "Order":
			refreshOrderQuoteChangeEventReference(org, objectName, "QuoteId")
		case "OrderItem":
			refreshOrderQuoteChangeEventReference(org, objectName, "QuoteLineItemId")
		}
	}
}

// applyShapeToLazyObject repeats, for one object, what ApplyProjectOrgShape did
// to every object of an eager org: the whole-org feature appliers, the field
// overlay refresh for the org's profile, and record type rows.
func applyShapeToLazyObject(org *OrgState, objectName string) {
	if org.HasFeature("MultiCurrency") {
		applyMultiCurrencyField(org, objectName)
	}
	refreshObjectFeatureFields(org, objectName)
	if _, ok := org.Objects["RecordType"]; ok {
		if object := org.Objects[objectName]; len(object.Definition.RecordTypes) > 0 {
			ensureRecordTypeRecordsForObject(org, objectName)
		}
	}
}

// refreshObjectFeatureFields is refreshOrgFeatureFields for one object.
func refreshObjectFeatureFields(org *OrgState, objectName string) {
	object, ok := org.Objects[objectName]
	if !ok || !standardObjectFieldsNeedWrite(object.Definition, canonicalFeatureSignature(org.Features)) {
		return
	}
	object.Definition = object.Definition.Clone()
	EnsureStandardObjectFieldsForFeatures(&object.Definition, org.Features)
	org.Objects[objectName] = object
	org.ClearRuntimeSchemaStamp()
}

// MaterializeStandardObjectSpread completes a lazy org: every catalog object
// the shape allows is installed, disallowed gated objects stay out, and record
// type rows exist for the added objects. Callers that enumerate the whole
// schema (global describe, child relationship describes, relationship name
// lookups that missed) use it so their answers match an eagerly built org.
// It returns false when the org was not lazy or is already complete.
func MaterializeStandardObjectSpread(org *OrgState) bool {
	if org != nil && org.StandardSpread != "" {
		return materializeSpreadSource(org)
	}
	if org == nil || !org.lazyStandardSpread {
		return false
	}
	// Materializations of sibling clones can reuse catalog-only field refreshes.
	// A single materialization keeps the direct path and retains no definitions.
	group := legacySpreadGroupFor(org)
	var freshFields map[string]freshCatalogFields
	if group.legacy {
		freshFields = make(map[string]freshCatalogFields)
	}
	org.eagerStandardSpread = true
	org.lazyStandardSpread = false
	// Plain catalog definitions first, then the shape steps in the order an
	// eager org applied them to every object: whole-org feature appliers,
	// gated objects, the field overlay refresh and record type rows. Objects
	// the lean org already shaped are left alone.
	added := make([]string, 0, len(KnownStandardObjectNames()))
	for _, objectName := range KnownStandardObjectNames() {
		if !standardSpreadIncludes(objectName) {
			continue
		}
		if _, exists := org.Objects[objectName]; exists {
			continue
		}
		// A complete private catalog copy can stand in for an ordinary
		// ensure when neither phase produces record-type rows and the
		// intermediate plain definition is not read by feature pruning.
		if freshFields != nil {
			if frozen, ok := legacySpreadDefinition(group, objectName); ok {
				definition := cloneLegacyCatalogDefinition(frozen)
				storeEnsuredStandardObject(org, objectName, ObjectState{Definition: definition}, false)
				freshFields[objectName] = freshCatalogFields{fields: definition.Fields, shaped: true}
				added = append(added, objectName)
				continue
			}
		}
		ensureStandardObjectWithProfile(org, objectName, nil)
		added = append(added, objectName)
		if freshFields != nil {
			// A newly seeded RecordType can receive rows and schema updates as
			// its neighbors arrive. Record-type-bearing objects carry org-local IDs.
			object := org.Objects[objectName]
			if objectName != "RecordType" && objectName != businessLicenseApplicationObject && !plainDeveloperPrunable(objectName) && object.Definition.APIName == objectName && len(object.Definition.RecordTypes) == 0 {
				freshFields[objectName] = freshCatalogFields{fields: object.Definition.Fields}
			}
		}
	}
	if org.HasFeature("MultiCurrency") {
		for _, name := range added {
			applyMultiCurrencyField(org, name)
		}
	}
	refreshOrgFeatureObjects(org)
	refreshOrgFeatureFieldsWithCatalog(org, group, freshFields)
	org.StandardSpreadSuppressed = nil
	if _, ok := org.Objects["RecordType"]; ok {
		ensureRecordTypeRecords(org)
	}
	return true
}

// StandardSpreadObjectsOf lists the spread's catalog objects an org already
// holds, sorted. A lazy org seeds exactly these from the catalog before its
// project metadata and platform fixtures apply, so their definitions match an
// org that started from the whole spread.
func StandardSpreadObjectsOf(org OrgState) []string {
	names := make([]string, 0, len(org.Objects))
	for name := range org.Objects {
		if canonical, ok := ResolveKnownStandardObjectName(name); ok && canonical == name && standardSpreadIncludes(name) {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// StandardKeyPrefixOwner returns the catalog object whose standard key prefix
// is prefix, or "" when no catalog object carries it. Among several objects
// with the same catalog prefix the first by name wins, which is the object an
// org holding the whole spread reports for that prefix. Prefixes known only
// to the captured describe catalog are included; the reverse table is built
// on first use.
func StandardKeyPrefixOwner(prefix string) string {
	if owner := catalogKeyPrefixOwners()[prefix]; owner != "" {
		return owner
	}
	return standardKeyPrefixOwner(prefix)
}

var catalogKeyPrefixOwnerCache struct {
	once   sync.Once
	owners map[string]string
}

func catalogKeyPrefixOwners() map[string]string {
	catalogKeyPrefixOwnerCache.once.Do(func() {
		owners := make(map[string]string)
		for _, name := range KnownStandardObjectNames() {
			prefix := standardKeyPrefixForObject(name)
			if prefix == "" {
				continue
			}
			if _, taken := owners[prefix]; !taken {
				owners[prefix] = name
			}
		}
		catalogKeyPrefixOwnerCache.owners = owners
	})
	return catalogKeyPrefixOwnerCache.owners
}

// MarkExplicitSpreadObject protects project-installed definitions from spread cleanup.
func (o *OrgState) MarkExplicitSpreadObject(name string) {
	if o == nil || !plainDeveloperPrunable(name) {
		return
	}
	if canonical, ok := ResolveKnownStandardObjectName(name); ok {
		name = canonical
	}
	next := make(map[string]bool, len(o.spreadExplicit)+1)
	maps.Copy(next, o.spreadExplicit)
	next[name] = true
	o.spreadExplicit = next
}

// markExistingExplicitBeforeSpread protects definitions installed before
// a spread begins. Existing spread-owned definitions retain their
// original provenance when switching modes.
func markExistingExplicitBeforeSpread(org *OrgState) {
	if org == nil || org.eagerStandardSpread || org.lazyStandardSpread || org.StandardSpread != "" {
		return
	}
	for name := range org.Objects {
		if plainDeveloperPrunable(name) {
			org.MarkExplicitSpreadObject(name)
		}
	}
}
