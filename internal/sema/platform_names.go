package sema

import (
	"maps"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/typesys"
)

const semaAnalysisCanonicalNameLimit = 4 * 1024

const (
	semaSharedNameMemoLimit = 64 * 1024
	semaNameMemoMaxBytes    = 1024
)

var semaNormalizedNames = newSemaCanonicalNames(semaSharedNameMemoLimit)

// semaCanonicalNames retains only spellings that require case folding. Lowercase
// ASCII names already pass through normalizeName without allocation and do not
// consume cache entries. The fixed limit prevents a reused Analyzer from
// becoming an unbounded process-global string store.
type semaCanonicalNames struct {
	mu    sync.Mutex
	names map[string]string
	limit int
	read  semaReadNames[string]
}

// semaReadNames is a copy of a name memo that all workers read without a lock.
// A name it lacks is looked up in the memo under the memo's lock. When such
// lookups have cost as much as a copy, the memo is copied again. The answers
// follow from the names alone, so an old copy is never wrong.
type semaReadNames[V any] struct {
	published atomic.Pointer[semaPublishedNames[V]]
	late      int // lookups the memo answered since the last copy; under its lock
}

type semaPublishedNames[V any] struct {
	names map[string]V
	// full says that the memo takes no further names, so a name that is not
	// here needs no second look.
	full bool
}

func (r *semaReadNames[V]) load(name string) (value V, ok, full bool) {
	if published := r.published.Load(); published != nil {
		value, ok = published.names[name]
		return value, ok, published.full
	}
	return value, false, false
}

// foundLocked tells the copy that the memo answered a lookup.
func (r *semaReadNames[V]) foundLocked(names map[string]V, limit int) {
	// A copy of n names costs about as much as n/8 locked lookups.
	if r.late++; r.late*8 >= len(names) {
		r.published.Store(&semaPublishedNames[V]{names: maps.Clone(names), full: len(names) >= limit})
		r.late = 0
	}
}

func newSemaCanonicalNames(limit int) *semaCanonicalNames {
	if limit < 0 {
		limit = 0
	}
	return &semaCanonicalNames{limit: limit}
}

func (c *semaCanonicalNames) canonical(name string) string {
	name = strings.TrimSpace(name)
	if name == "" || !semaNameNeedsCaseFold(name) {
		return name
	}
	if c == nil || c.limit == 0 || len(name) > semaNameMemoMaxBytes {
		return normalizeNameUncached(name)
	}
	canonical, ok, full := c.read.load(name)
	if ok {
		return canonical
	}
	if !full {
		c.mu.Lock()
		if canonical, ok = c.names[name]; ok {
			c.read.foundLocked(c.names, c.limit)
		}
		full = len(c.names) >= c.limit
		c.mu.Unlock()
		if ok {
			return canonical
		}
	}
	canonical = normalizeNameUncached(name)
	if canonical == name {
		return name
	}
	if full || len(canonical) > semaNameMemoMaxBytes {
		return canonical
	}
	c.mu.Lock()
	if existing, exists := c.names[name]; exists {
		canonical = existing
	} else if len(c.names) < c.limit {
		if c.names == nil {
			c.names = make(map[string]string)
		}
		// Names can be slices of a source file. The changed canonical value
		// already owns its bytes; retain only a copy of the input spelling.
		c.names[strings.Clone(name)] = canonical
	}
	c.mu.Unlock()
	return canonical
}

func (c *semaCanonicalNames) size() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.names)
}

func semaNameNeedsCaseFold(name string) bool {
	for i := 0; i < len(name); i++ {
		if name[i] >= 'A' && name[i] <= 'Z' || name[i] >= 0x80 {
			return true
		}
	}
	return false
}

var (
	semaPlatformAliasOnce sync.Once
	semaPlatformAliasMap  map[string]string
	semaPlatformNames     = &semaPlatformNameMemo{limit: semaSharedNameMemoLimit}
)

// Both results depend only on the exact input and immutable platform tables.
// Limit entries and bytes, and own retained strings so source slices cannot
// keep entire files alive after an analysis finishes.
type semaPlatformNameMemo struct {
	mu            sync.Mutex
	aliases       map[string]string
	receivers     map[string]bool
	limit         int
	readAliases   semaReadNames[string]
	readReceivers semaReadNames[bool]
}

func (c *semaPlatformNameMemo) canonicalAlias(typeName string) string {
	if c == nil || c.limit <= 0 || typeName == "" || len(typeName) > semaNameMemoMaxBytes {
		return semaCanonicalPlatformAliasUncached(typeName)
	}
	canonical, ok, full := c.readAliases.load(typeName)
	if ok {
		return canonical
	}
	if !full {
		c.mu.Lock()
		if canonical, ok = c.aliases[typeName]; ok {
			c.readAliases.foundLocked(c.aliases, c.limit)
		}
		full = len(c.aliases) >= c.limit
		c.mu.Unlock()
		if ok {
			return canonical
		}
	}
	canonical = semaCanonicalPlatformAliasUncached(typeName)
	if full || len(canonical) > semaNameMemoMaxBytes {
		return canonical
	}
	c.mu.Lock()
	if existing, exists := c.aliases[typeName]; exists {
		canonical = existing
	} else if len(c.aliases) < c.limit {
		if c.aliases == nil {
			c.aliases = make(map[string]string)
		}
		key := strings.Clone(typeName)
		if canonical == typeName {
			canonical = key
		} else {
			canonical = strings.Clone(canonical)
		}
		c.aliases[key] = canonical
	}
	c.mu.Unlock()
	return canonical
}

func (c *semaPlatformNameMemo) knownReceiver(typeName string) bool {
	if c == nil || c.limit <= 0 || typeName == "" || len(typeName) > semaNameMemoMaxBytes {
		return semaKnownPlatformTypeReceiverUncached(typeName)
	}
	known, ok, full := c.readReceivers.load(typeName)
	if ok {
		return known
	}
	if !full {
		c.mu.Lock()
		if known, ok = c.receivers[typeName]; ok {
			c.readReceivers.foundLocked(c.receivers, c.limit)
		}
		full = len(c.receivers) >= c.limit
		c.mu.Unlock()
		if ok {
			return known
		}
	}
	known = semaKnownPlatformTypeReceiverUncached(typeName)
	if full {
		return known
	}
	c.mu.Lock()
	if existing, exists := c.receivers[typeName]; exists {
		known = existing
	} else if len(c.receivers) < c.limit {
		if c.receivers == nil {
			c.receivers = make(map[string]bool)
		}
		c.receivers[strings.Clone(typeName)] = known
	}
	c.mu.Unlock()
	return known
}

func semaCanonicalPlatformAlias(typeName string) string {
	return semaPlatformNames.canonicalAlias(typeName)
}

func semaCanonicalPlatformAliasUncached(typeName string) string {
	typeName = strings.TrimSpace(typeName)
	if typeName == "" {
		return typeName
	}
	base, args := semaGenericBaseAndArgs(typeName)
	if len(args) > 0 {
		canonicalArgs := make([]string, len(args))
		for i, arg := range args {
			canonicalArgs[i] = semaCanonicalPlatformAliasUncached(arg)
		}
		return semaCanonicalPlatformAliasUncached(base) + "<" + strings.Join(canonicalArgs, ",") + ">"
	}
	if canonical, ok := semaPlatformAlias(typeName); ok {
		return canonical
	}
	return typeName
}

func semaExplicitPlatformQualifiedName(typeName string) bool {
	typeName = strings.TrimSpace(typeName)
	if !strings.Contains(typeName, ".") {
		return false
	}
	canonical := semaCanonicalPlatformAlias(typeName)
	if strings.EqualFold(canonical, typeName) {
		return false
	}
	root, _, _ := strings.Cut(typeName, ".")
	switch normalizeName(root) {
	case "system", "schema", "apexpages":
		return true
	default:
		return false
	}
}

func ensureSemaPlatformAliases() {
	semaPlatformAliasOnce.Do(func() {
		aliases := map[string]string{}
		for _, name := range typesys.StandardSystemNamespaceTypeNames() {
			aliases[normalizeName("System."+name)] = name
		}
		for _, name := range typesys.StandardSchemaNamespaceTypeNames() {
			aliases[normalizeName(name)] = "Schema." + name
			aliases[normalizeName("System."+name)] = "Schema." + name
		}
		aliases[normalizeName("ApexPages.PageReference")] = "PageReference"
		aliases[normalizeName("APEX_OBJECT")] = "Object"
		aliases[normalizeName("System.APEX_OBJECT")] = "Object"
		semaPlatformAliasMap = aliases
	})
}

func semaPlatformAlias(typeName string) (string, bool) {
	ensureSemaPlatformAliases()
	canonical, ok := semaPlatformAliasMap[normalizeName(typeName)]
	return canonical, ok
}

func semaPlatformAliases() map[string]string {
	ensureSemaPlatformAliases()
	aliases := make(map[string]string, len(semaPlatformAliasMap))
	for key, canonical := range semaPlatformAliasMap {
		aliases[key] = canonical
	}
	return aliases
}
