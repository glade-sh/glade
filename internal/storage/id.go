package storage

import (
	"fmt"
	"iter"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

type ID string

// DefaultOrgID is the local organization Id used when a fixture names none.
// Salesforce organization Ids are not zero-padded counters, so the default
// mixes letter case to stay outside counter-style Id generators, including
// this package's upper-case base-36 sequences. A fake Organization Id built
// by test code must not equal the running org's Id.
const DefaultOrgID = "00D000000000mH2"

// DefaultUserID is the seeded running user's Id. Mixed case keeps it outside
// decimal and upper-case base-36 counter-style Id generators.
const DefaultUserID = "005000000000aBLAAY"

// DefaultProfileID is the seeded running user's profile Id.
const DefaultProfileID = "00e000000000e2JAAQ"

// DefaultSalesforceLicenseID is the seeded Salesforce user license Id.
const DefaultSalesforceLicenseID = "100000000000001"

func (id ID) String() string {
	return string(id)
}

// ID18 returns the 18-character form of a 15-character Salesforce Id. Other
// inputs are returned unchanged.
func ID18(text string) string {
	if len(text) != 15 {
		return text
	}
	out := id18Bytes(text)
	return string(out[:])
}

func id18Bytes(text string) [18]byte {
	const checksumChars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ012345"
	var out [18]byte
	copy(out[:], text)
	for chunk := 0; chunk < 3; chunk++ {
		mask := 0
		for bit := 0; bit < 5; bit++ {
			if ch := text[chunk*5+bit]; ch >= 'A' && ch <= 'Z' {
				mask |= 1 << bit
			}
		}
		out[15+chunk] = checksumChars[mask]
	}
	return out
}

// HasRecordID probes the two spellings directly, including deleted rows.
func (obj *ObjectState) HasRecordID(id ID) bool {
	if _, ok := obj.Records[id]; ok {
		return true
	}
	// The lookups build no string, so a miss allocates nothing.
	switch len(id) {
	case 15:
		long := id18Bytes(string(id))
		_, ok := obj.Records[ID(long[:])]
		return ok
	case 18:
		_, ok := obj.Records[id[:15]]
		return ok
	}
	return false
}

// AlternateID returns the other map key for a short or long ID.
func AlternateID(id ID) (ID, bool) {
	switch len(id) {
	case 15:
		return ID(ID18(string(id))), true
	case 18:
		return id[:15], true
	}
	return "", false
}

// HasInvalidChecksum reports whether an 18-character ID has a suffix that
// disagrees with its case-sensitive first 15 characters.
func (id ID) HasInvalidChecksum() bool {
	return len(id) == 18 && ID18(string(id[:15])) != string(id)
}

// IDIdentityKey preserves the case-sensitive record identity used by IDsEqual.
func IDIdentityKey(id ID) ID {
	if len(id) >= 15 {
		return id[:15]
	}
	return id
}

func IDsEqual(left, right ID) bool {
	return IDIdentityKey(left) == IDIdentityKey(right)
}

var recordIdentityScans, recordIdentityVisits atomic.Uint64

// RecordIdentityVisitCount counts keys examined by identity scans.
func RecordIdentityVisitCount() uint64 { return recordIdentityVisits.Load() }

// RecordIdentityScanCount counts fallback traversals of record maps.
func RecordIdentityScanCount() uint64 { return recordIdentityScans.Load() }

// RecordIdentities yields each stored ID and its case-sensitive identity key.
func (obj *ObjectState) RecordIdentities() iter.Seq2[ID, ID] {
	return func(yield func(ID, ID) bool) {
		recordIdentityScans.Add(1)
		var visits uint64
		defer func() { recordIdentityVisits.Add(visits) }()
		for id := range obj.Records {
			visits++
			if !yield(id, IDIdentityKey(id)) {
				return
			}
		}
	}
}

func LookupRecordByID(records map[ID]Record, id ID) (ID, Record, bool) {
	if records == nil || id == "" {
		return "", Record{}, false
	}
	if record, ok := records[id]; ok {
		return id, record, true
	}
	switch len(id) {
	case 15:
		long := id18Bytes(string(id))
		if row, found := records[ID(long[:])]; found {
			return ID(long[:]), row, true
		}
	case 18:
		if row, found := records[id[:15]]; found {
			return id[:15], row, true
		}
	}
	recordIdentityScans.Add(1)
	key := IDIdentityKey(id)
	// Read the keys only: a record has about 500 bytes, and most searches that
	// come here look through whole tables for an ID that is not there.
	var visits uint64
	for storedID := range records {
		visits++
		if IDIdentityKey(storedID) == key {
			recordIdentityVisits.Add(visits)
			return storedID, records[storedID], true
		}
	}
	recordIdentityVisits.Add(visits)
	return "", Record{}, false
}

type IDGenerator struct {
	Prefixes     map[string]string
	Sequences    map[string]uint64
	Offset       uint64
	PrefixLookup func(objectName string) string
}

func NewIDGenerator(prefixes map[string]string) IDGenerator {
	return IDGenerator{
		Prefixes:  copyStringMap(prefixes),
		Sequences: make(map[string]uint64),
	}
}

func NewStandardIDGenerator() IDGenerator {
	generator := NewIDGenerator(standardKeyPrefixes())
	generator.PrefixLookup = StandardKeyPrefix
	return generator
}

// Runtime identities start with a nonzero high body digit. Logical sequences
// remain small counters, while encoded IDs stay distinct from fixture counters.
const runtimeIDBodyOffset uint64 = 131621703842267136 // 36^11

// A sparse import near the end must leave room for new 12-digit bodies.
const (
	storedIDHeadroom = 1_000_000
	lastDecimalBody  = 999_999_999_999
	lastBase36Body   = 36*runtimeIDBodyOffset - 1
)

// AdvanceStoredIDSequences raises counters when a server loads records.
// Imports can supply IDs without counters. History rows can hold IDs from
// other tables, so collect maxima by prefix, including deleted rows.
func (org *OrgState) AdvanceStoredIDSequences() int {
	if org == nil {
		return 0
	}
	highest := make(map[string]uint64)
	var jobs uint64
	visited := 0
	for _, table := range org.Objects {
		for id := range table.Records {
			visited++
			if len(id) != 15 && len(id) != 18 {
				continue
			}
			prefix, body := string(id[:3]), string(id[3:15])
			// Jobs and their scheduled triggers share a decimal sequence.
			if prefix == "707" || prefix == "08e" {
				if n, err := strconv.ParseUint(body, 10, 64); err == nil && n <= lastDecimalBody-storedIDHeadroom {
					jobs = max(jobs, n)
				}
				continue
			}
			// Runtime IDs use upper-case base 36 above the fixture range.
			if body[0] == '0' || strings.IndexAny(body, "abcdefghijklmnopqrstuvwxyz") >= 0 {
				continue
			}
			n, err := strconv.ParseUint(body, 36, 64)
			if err == nil && n > runtimeIDBodyOffset && n <= lastBase36Body-storedIDHeadroom {
				highest[prefix] = max(highest[prefix], n-runtimeIDBodyOffset)
			}
		}
	}
	if org.IDSequences == nil {
		org.IDSequences = make(map[string]uint64)
	}
	if jobs > org.IDSequences["AsyncApexJob"] {
		org.IDSequences["AsyncApexJob"] = jobs
	}
	for name, table := range org.Objects {
		prefix := table.Definition.KeyPrefix
		if n := highest[prefix]; n != 0 {
			org.IDSequences[name] = max(n, org.IDSequences[name])
		}
	}
	// A mirror can adopt the prefix before its standard owner is loaded.
	for prefix, n := range highest {
		if name := StandardKeyPrefixOwner(prefix); name != "" {
			org.IDSequences[name] = max(n, org.IDSequences[name])
		}
	}
	return visited
}

func NewRuntimeIDGenerator(prefixes map[string]string) IDGenerator {
	g := NewIDGenerator(prefixes)
	g.Offset = runtimeIDBodyOffset
	return g
}

// NewRuntimeIDGeneratorWithOwnedPrefixes builds a runtime generator from a map
// the caller will not mutate or share.
func NewRuntimeIDGeneratorWithOwnedPrefixes(prefixes map[string]string) IDGenerator {
	return IDGenerator{
		Prefixes:  prefixes,
		Sequences: make(map[string]uint64),
		Offset:    runtimeIDBodyOffset,
	}
}

func NewRuntimeIDGeneratorForOrg(org *OrgState) IDGenerator {
	return IDGenerator{
		Prefixes:  make(map[string]string),
		Sequences: make(map[string]uint64),
		Offset:    runtimeIDBodyOffset,
		PrefixLookup: func(objectName string) string {
			if org == nil {
				return ""
			}
			state, ok := org.Objects[objectName]
			if !ok {
				return ""
			}
			return state.Definition.KeyPrefix
		},
	}
}

func (g *IDGenerator) Next(objectName string) (ID, error) {
	prefix := g.Prefixes[objectName]
	if prefix == "" && g.PrefixLookup != nil {
		prefix = strings.TrimSpace(g.PrefixLookup(objectName))
		if prefix != "" {
			if g.Prefixes == nil {
				g.Prefixes = make(map[string]string)
			}
			g.Prefixes[objectName] = prefix
		}
	}
	if prefix == "" {
		return "", fmt.Errorf("storage: missing key prefix for %s", objectName)
	}
	if len(prefix) != 3 {
		return "", fmt.Errorf("storage: key prefix for %s must be 3 characters", objectName)
	}
	next := g.Sequences[objectName] + 1
	g.Sequences[objectName] = next
	return ID(prefix + leftPadBase36(next+g.Offset, 12)), nil
}

// NextUnoccupied allocates the next ID that records does not already hold
// in its 15- or 18-character form. Setup loaders write rows directly under
// the allocated ID, and imported fixtures can occupy slots past the counter.
func (g *IDGenerator) NextUnoccupied(objectName string, records map[ID]Record) (ID, error) {
	for {
		id, err := g.Next(objectName)
		if err != nil {
			return "", err
		}
		if _, short := records[id]; short {
			continue
		}
		if _, long := records[ID(ID18(string(id)))]; !long {
			return id, nil
		}
	}
}

func AssignDeterministicPrefixes(objectNames []string, explicit map[string]string) map[string]string {
	out := copyStringMap(StandardKeyPrefixes())
	// Resolve every requested standard identity before allocating custom ones.
	// Stub-backed objects can have a captured prefix outside the base catalog.
	for _, name := range objectNames {
		if prefix := StandardKeyPrefix(name); prefix != "" {
			out[name] = prefix
		}
	}
	for object, prefix := range explicit {
		if prefix != "" {
			out[object] = prefix
		}
	}

	names := append([]string(nil), objectNames...)
	sort.Strings(names)
	customIndex := 0
	metadataIndex := 0
	for _, name := range names {
		if out[name] != "" {
			continue
		}
		prefix := customPrefix(customIndex)
		customIndex++
		for prefixInUse(out, prefix) {
			prefix = customPrefix(customIndex)
			customIndex++
		}
		if strings.HasSuffix(strings.ToLower(name), "__mdt") {
			prefix = customMetadataPrefix(metadataIndex)
			metadataIndex++
			for prefixInUse(out, prefix) {
				prefix = customMetadataPrefix(metadataIndex)
				metadataIndex++
			}
		}
		out[name] = prefix
	}
	return out
}

func EnsureUniqueKeyPrefixes(org *OrgState) {
	if org == nil {
		return
	}
	if org.keyPrefixesValidated && org.keyPrefixesValidatedObjectCount == len(org.Objects) {
		if strings.TrimSpace(org.RuntimeSchemaStamp) != "" && org.keyPrefixesValidatedGeneration == org.RuntimeGenerationID() {
			return
		}
		if keyPrefixValidationSnapshotMatches(org) {
			org.keyPrefixesValidatedGeneration = org.RuntimeGenerationID()
			return
		}
	}
	if uniqueKeyPrefixesAlreadyValid(org) {
		markKeyPrefixesValidated(org)
		return
	}
	if org.StandardSpread != "" {
		applySpreadKeyPrefixPlan(org)
		markKeyPrefixesValidated(org)
		return
	}
	names := make([]string, 0, len(org.Objects))
	for name := range org.Objects {
		names = append(names, name)
	}
	sort.Strings(names)
	entries := make([]keyPrefixEntry, len(names))
	for i, name := range names {
		state := org.Objects[name]
		entries[i] = keyPrefixEntry{name: name, prefix: state.Definition.KeyPrefix, customSetting: IsCustomSettingDefinition(state.Definition)}
	}
	assigned := assignUniqueKeyPrefixes(entries)
	changed := false
	for i, name := range names {
		state := org.Objects[name]
		if state.Definition.KeyPrefix != assigned[i] {
			changed = true
		}
		state.Definition.KeyPrefix = assigned[i]
		org.Objects[name] = state
	}
	if changed {
		org.ClearRuntimeSchemaStamp()
	}
	markKeyPrefixesValidated(org)
}

func uniqueKeyPrefixesAlreadyValid(org *OrgState) bool {
	if len(org.Objects) == 0 {
		return true
	}
	var seen [keyPrefixBitsetWords]uint64
	for name, state := range org.Objects {
		rawPrefix := state.Definition.KeyPrefix
		prefix := strings.TrimSpace(rawPrefix)
		if rawPrefix != prefix || len(prefix) != 3 {
			return false
		}
		if standardPrefix := standardKeyPrefixForObject(name); standardPrefix != "" && prefix != standardPrefix {
			return false
		}
		if reservedObject := standardKeyPrefixOwner(prefix); reservedObject != "" && !strings.EqualFold(reservedObject, name) {
			return false
		}
		index, ok := keyPrefixBitsetIndex(prefix)
		if !ok {
			return false
		}
		word := index / 64
		mask := uint64(1) << (index % 64)
		if seen[word]&mask != 0 {
			return false
		}
		seen[word] |= mask
	}
	return true
}

// keyPrefixSnapshotEntry records one object's key prefix at validation time.
type keyPrefixSnapshotEntry struct {
	name   string
	prefix string
}

// markKeyPrefixesValidated records every object's prefix. The snapshot is a
// fresh slice on every mark because org clones share it by value copy.
func markKeyPrefixesValidated(org *OrgState) {
	if org.StandardSpread != "" {
		org.spreadPrefixesPlanned = true
	}
	org.keyPrefixesValidated = true
	org.keyPrefixesValidatedObjectCount = len(org.Objects)
	org.keyPrefixesValidatedGeneration = org.RuntimeGenerationID()
	snapshot := make([]keyPrefixSnapshotEntry, 0, len(org.Objects))
	for name, state := range org.Objects {
		snapshot = append(snapshot, keyPrefixSnapshotEntry{name: name, prefix: state.Definition.KeyPrefix})
	}
	org.keyPrefixesValidatedPrefixes = snapshot
}

// keyPrefixValidationSnapshotMatches reports whether every object's prefix
// equals its snapshot prefix, reading a name absent from the snapshot as "".
// The fast path walks the snapshot slice and reads only KeyPrefix, instead of
// iterating Objects and copying every ObjectState. Any difference it sees is
// re-decided by the full Objects walk, so the answer is unchanged when a
// same-count swap adds an object without a prefix.
func keyPrefixValidationSnapshotMatches(org *OrgState) bool {
	keyPrefixSnapshotValidationCalls.Add(1)
	if org.keyPrefixesValidatedPrefixes == nil || len(org.keyPrefixesValidatedPrefixes) != len(org.Objects) {
		return false
	}
	for _, entry := range org.keyPrefixesValidatedPrefixes {
		if org.Objects[entry.name].Definition.KeyPrefix != entry.prefix {
			return keyPrefixValidationSnapshotMatchesByObject(org)
		}
	}
	return true
}

// keyPrefixSnapshotObjectWalks counts full Objects walks; tests use it to keep
// the unchanged-org check on the snapshot fast path.
var keyPrefixSnapshotObjectWalks atomic.Uint64

// keyPrefixSnapshotValidationCalls counts snapshot checks for focused clone
// reuse tests.
var keyPrefixSnapshotValidationCalls atomic.Uint64

func keyPrefixValidationSnapshotMatchesByObject(org *OrgState) bool {
	keyPrefixSnapshotObjectWalks.Add(1)
	prefixes := make(map[string]string, len(org.keyPrefixesValidatedPrefixes))
	for _, entry := range org.keyPrefixesValidatedPrefixes {
		prefixes[entry.name] = entry.prefix
	}
	for name, state := range org.Objects {
		if prefixes[name] != state.Definition.KeyPrefix {
			return false
		}
	}
	return true
}

func keyPrefixAvailableForObject(prefix, objectName string, used map[string]string) bool {
	if len(prefix) != 3 {
		return false
	}
	if owner := used[prefix]; owner != "" && !strings.EqualFold(owner, objectName) {
		return false
	}
	if reservedObject := standardKeyPrefixOwner(prefix); reservedObject != "" && !strings.EqualFold(reservedObject, objectName) {
		return false
	}
	return true
}

func standardKeyPrefixForObject(objectName string) string {
	if prefix := standardKeyPrefixBaseData[objectName]; prefix != "" {
		return prefix
	}
	if prefix := standardObjectKeyPrefixData[objectName]; prefix != "" {
		return prefix
	}
	return capturedStandardKeyPrefix(objectName)
}

// Bound the cache by captured catalog names. It stores only immutable catalog
// results, never prefixes allocated or overridden in an org.
var capturedKeyPrefixCache sync.Map

func capturedStandardKeyPrefix(objectName string) string {
	if prefix, ok := capturedKeyPrefixCache.Load(objectName); ok {
		return prefix.(string)
	}
	canonical, known := standardDescribeCatalogCanonicalName(objectName)
	if !known {
		return ""
	}
	if prefix, ok := capturedKeyPrefixCache.Load(canonical); ok {
		return prefix.(string)
	}
	prefix, known := StandardObjectDescribeKeyPrefix(canonical)
	if !known {
		return ""
	}
	value := ""
	if prefix != nil {
		if _, valid := keyPrefixBitsetIndex(*prefix); valid {
			value = *prefix
		}
	}
	cached, _ := capturedKeyPrefixCache.LoadOrStore(canonical, value)
	return cached.(string)
}

func standardKeyPrefixOwner(prefix string) string {
	return standardKeyPrefixOwnerData()[prefix]
}

const keyPrefixAlphabetSize = 62
const keyPrefixBitsetWords = (keyPrefixAlphabetSize*keyPrefixAlphabetSize*keyPrefixAlphabetSize + 63) / 64

func keyPrefixBitsetIndex(prefix string) (int, bool) {
	if len(prefix) != 3 {
		return 0, false
	}
	first, ok := keyPrefixCharIndex(prefix[0])
	if !ok {
		return 0, false
	}
	second, ok := keyPrefixCharIndex(prefix[1])
	if !ok {
		return 0, false
	}
	third, ok := keyPrefixCharIndex(prefix[2])
	if !ok {
		return 0, false
	}
	return (first*keyPrefixAlphabetSize+second)*keyPrefixAlphabetSize + third, true
}

func keyPrefixCharIndex(ch byte) (int, bool) {
	switch {
	case ch >= '0' && ch <= '9':
		return int(ch - '0'), true
	case ch >= 'A' && ch <= 'Z':
		return int(ch-'A') + 10, true
	case ch >= 'a' && ch <= 'z':
		return int(ch-'a') + 36, true
	default:
		return 0, false
	}
}

var standardKeyPrefixOwnerData = sync.OnceValue(buildStandardKeyPrefixOwnerData)

func buildStandardKeyPrefixOwnerData() map[string]string {
	owners := make(map[string]string, len(standardKeyPrefixBaseData)+len(standardObjectKeyPrefixData))
	for object, prefix := range standardKeyPrefixBaseData {
		if prefix != "" {
			owners[prefix] = object
		}
	}
	for object, prefix := range standardObjectKeyPrefixData {
		if prefix != "" {
			owners[prefix] = object
		}
	}
	return owners
}

var standardKeyPrefixBaseData = map[string]string{
	"Account":                 "001",
	"CaseComment":             "00a", // Named schema_classification_boundaries, API 62/65/67.
	"Contact":                 "003",
	"CollaborationGroup":      "0F9",
	"FeedComment":             "0D7",
	"FeedItem":                "0D5",
	"User":                    "005",
	"Opportunity":             "006",
	"OpportunityLineItem":     "00k",
	"RecordType":              "012",
	"Attachment":              "00P",
	"Document":                "015",
	"Organization":            "00D",
	"Group":                   "00G",
	"ListView":                "00B",
	"UserRole":                "00E",
	"Profile":                 "00e",
	"UserLicense":             "100",
	"BatchApexErrorEvent":     "1Be",
	"ContentVersion":          "068",
	"ContentDocument":         "069",
	"ContentDocumentLink":     "06A",
	"EmailTemplate":           "00X",
	"PermissionSet":           "0PS",
	"PermissionSetAssignment": "0Pa",
	"PricebookEntry":          "01u",
	"FieldPermissions":        "0FP",
	"FlowDefinitionView":      "3dd",
	"FlowVariableView":        "3ad",
	"FlowVersionView":         "3vd",
	"ObjectPermissions":       "110",
	"SetupEntityAccess":       "0J0",
	"Knowledge__ka":           "kA0",
	"Knowledge__kav":          "ka0",
}

var standardKeyPrefixCache struct {
	once     sync.Once
	prefixes map[string]string
}

func standardKeyPrefixes() map[string]string {
	standardKeyPrefixCache.once.Do(func() {
		prefixes := copyStringMap(standardKeyPrefixBaseData)
		for object, prefix := range standardObjectKeyPrefixes() {
			if prefix != "" {
				prefixes[object] = prefix
			}
		}
		standardKeyPrefixCache.prefixes = prefixes
	})
	return standardKeyPrefixCache.prefixes
}

func StandardKeyPrefixes() map[string]string {
	return copyStringMap(standardKeyPrefixes())
}

func StandardKeyPrefix(objectName string) string {
	if prefix := standardKeyPrefixes()[objectName]; prefix != "" {
		return prefix
	}
	return capturedStandardKeyPrefix(objectName)
}

func ValidateID(id ID) error {
	length := len(id)
	if length != 15 && length != 18 {
		return fmt.Errorf("storage: id %q must be 15 or 18 characters", id)
	}
	for _, r := range id {
		if !isBase62(r) {
			return fmt.Errorf("storage: id %q contains non-base62 character %q", id, r)
		}
	}
	return nil
}

func leftPadBase36(v uint64, width int) string {
	text := strings.ToUpper(strconv.FormatUint(v, 36))
	if len(text) >= width {
		return text
	}
	return strings.Repeat("0", width-len(text)) + text
}

// Local custom metadata uses its own prefix pool. Sorting callers provide a
// deterministic local allocation order, not an org-independent Salesforce ID.
func customMetadataPrefix(index int) string {
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	if index < len(alphabet)*len(alphabet) {
		return "m" + string(alphabet[index/len(alphabet)]) + string(alphabet[index%len(alphabet)])
	}
	// Preserve the allocator's general overflow capacity after the m pool.
	return customPrefix(index)
}

// Local custom settings use their own prefix pool. This keeps synthesized IDs
// stable when an unrelated object is added to the same fixture composition.
func CustomSettingPrefix(index int) string {
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	if index < 0 {
		index = 0
	}
	base := len(alphabet)
	if index < base*base {
		return "s" + string(alphabet[index/base]) + string(alphabet[index%base])
	}
	return customPrefix(index)
}

func customPrefix(index int) string {
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	if index < 0 {
		index = 0
	}
	base := len(alphabet)
	leadingARange := base * base
	if index < leadingARange {
		first := index / base
		second := index % base
		return "a" + string(alphabet[first]) + string(alphabet[second])
	}
	index -= leadingARange
	first := (index / (base * base)) % (base - 1)
	if first >= 36 {
		first++
	}
	second := (index / base) % base
	third := index % base
	return string(alphabet[first]) + string(alphabet[second]) + string(alphabet[third])
}

func prefixInUse(prefixes map[string]string, prefix string) bool {
	for _, existing := range prefixes {
		if existing == prefix {
			return true
		}
	}
	return false
}

func copyStringMap(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func isBase62(r rune) bool {
	return r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z'
}

// keyPrefixEntry is one object as the key prefix assignment sees it.
type keyPrefixEntry struct {
	name          string
	prefix        string
	customSetting bool
}

func isKnownStandardObjectName(name string) bool {
	_, ok := ResolveKnownStandardObjectName(name)
	return ok
}

// assignUniqueKeyPrefixes returns the final key prefix of each entry, which
// must be sorted by name. Standard prefixes win where available; a conflicting
// or invalid prefix takes the next free custom prefix in name order.
func assignUniqueKeyPrefixes(entries []keyPrefixEntry) []string {
	pool := keyPrefixPool{reserved: make(map[string]bool, len(entries))}
	return pool.assign(entries)
}

type keyPrefixPool struct {
	reserved                                    map[string]bool
	nextCustom, nextMetadata, nextCustomSetting int
}

func (pool *keyPrefixPool) assign(entries []keyPrefixEntry) []string {
	used := make(map[string]string, len(entries))
	for _, entry := range entries {
		pool.reserved[strings.TrimSpace(entry.prefix)] = true
		// A custom object sorted before a standard one cannot claim its prefix.
		if prefix := standardKeyPrefixForObject(entry.name); prefix != "" {
			if owner := standardKeyPrefixOwner(prefix); owner != "" {
				used[prefix] = owner
			} else if used[prefix] == "" {
				used[prefix] = entry.name
			}
		}
	}
	// A standard object without a describe prefix holds only a local
	// placeholder. It cannot displace the prefix of a custom object. Catalog names
	// such as Knowledge__DataCategorySelection are standard objects too.
	for _, entry := range entries {
		prefix := strings.TrimSpace(entry.prefix)
		if strings.Contains(entry.name, "__") && !isKnownStandardObjectName(entry.name) && keyPrefixAvailableForObject(prefix, entry.name, used) {
			used[prefix] = entry.name
		}
	}
	out := make([]string, len(entries))
	for i, entry := range entries {
		name := entry.name
		prefix := strings.TrimSpace(entry.prefix)
		if standardPrefix := standardKeyPrefixForObject(name); standardPrefix != "" && keyPrefixAvailableForObject(standardPrefix, name, used) {
			prefix = standardPrefix
		}
		if !keyPrefixAvailableForObject(prefix, name, used) {
			for {
				candidate := ""
				switch {
				case entry.customSetting:
					candidate = CustomSettingPrefix(pool.nextCustomSetting)
					pool.nextCustomSetting++
				case strings.HasSuffix(strings.ToLower(name), "__mdt"):
					candidate = customMetadataPrefix(pool.nextMetadata)
					pool.nextMetadata++
				default:
					candidate = customPrefix(pool.nextCustom)
					pool.nextCustom++
				}
				if !pool.reserved[candidate] && keyPrefixAvailableForObject(candidate, name, used) {
					prefix = candidate
					break
				}
			}
		}
		out[i] = prefix
		used[prefix] = name
	}
	return out
}
