package apextest

import (
	"crypto/sha256"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/storage"
)

// sourceScanMemoEnabled turns on the per-source scan memos. A long-lived
// caller (the test daemon) re-runs the project-wide source scans after every
// edit; one-shot runs scan each source once and keep no memo.
var sourceScanMemoEnabled atomic.Bool

// EnableSourceScanMemo makes the project-wide Apex source scans reuse their
// per-source results across runs. Results are keyed by the source text, so an
// edit, delete or rename only changes which keys are asked for, and every
// org- or configuration-dependent step still runs on each call.
func EnableSourceScanMemo() { sourceScanMemoEnabled.Store(true) }

// backgroundPublications serializes startup-cache writes that runs with
// Options.BackgroundDiskPublication hand off: the memory cache already serves
// the runtime, and the disk copy only speeds a later process start. Each
// write takes a sequence number when its run hands it off; a write older than
// one already written for the same project root is dropped, so a slow write
// cannot replace a newer entry.
var (
	backgroundPublications     sync.Mutex
	backgroundPublicationsDone sync.WaitGroup
	publicationRootsMu         sync.Mutex
	publicationRoots           = map[string]*publicationRoot{}
)

func publishInBackground(root string, publish func()) {
	write := orderedPublication(root, publish)
	backgroundPublicationsDone.Add(1)
	go func() {
		defer backgroundPublicationsDone.Done()
		// Keep detached disk I/O serialized across projects.
		backgroundPublications.Lock()
		defer backgroundPublications.Unlock()
		write()
	}()
}

// A root retains ordering state only while a write is queued or running.
// issued and pending belong to publicationRootsMu; written belongs to mu.
type publicationRoot struct {
	mu              sync.Mutex
	issued, written uint64
	pending         int
}

func orderedPublication(root string, publish func()) func() {
	order, seq := claimPublicationRoot(root)
	return func() {
		defer order.release(root)
		order.mu.Lock()
		defer order.mu.Unlock()
		if order.written > seq {
			return
		}
		order.written = seq
		publish()
	}
}

// Direct writers take the rollback lock but never supersede a queued write
// or skip their own write because another request finished first.
func publishSynchronously(root string, publish func()) {
	order, _ := claimPublicationRoot(root)
	defer order.release(root)
	order.mu.Lock()
	defer order.mu.Unlock()
	publish()
}

func claimPublicationRoot(root string) (*publicationRoot, uint64) {
	publicationRootsMu.Lock()
	defer publicationRootsMu.Unlock()
	order := publicationRoots[root]
	if order == nil {
		order = new(publicationRoot)
		publicationRoots[root] = order
	}
	order.issued++
	order.pending++
	return order, order.issued
}

func (order *publicationRoot) release(root string) {
	publicationRootsMu.Lock()
	defer publicationRootsMu.Unlock()
	order.pending--
	if order.pending == 0 {
		delete(publicationRoots, root)
	}
}

// sourceScanMemoLimit and sourceScanMemoByteLimit bound a memo by entries
// and by the source bytes its entries were computed from (each entry holds
// data proportional to its source); past either the memo starts over. Every
// edit of a file adds an entry, so a long-lived daemon needs both bounds.
const (
	sourceScanMemoLimit     = 1 << 15
	sourceScanMemoByteLimit = 256 << 20
)

// sourceScanMemo memoizes a pure function of one source text.
type sourceScanMemo[T any] struct {
	mu      sync.Mutex
	entries map[[sha256.Size]byte]T
	bytes   int
}

func (m *sourceScanMemo[T]) get(source string, compute func(string) T) T {
	if !sourceScanMemoEnabled.Load() {
		return compute(source)
	}
	key := sha256.Sum256([]byte(source))
	m.mu.Lock()
	value, ok := m.entries[key]
	m.mu.Unlock()
	if ok {
		return value
	}
	value = compute(source)
	m.mu.Lock()
	if m.entries == nil || len(m.entries) >= sourceScanMemoLimit || m.bytes+len(source) > sourceScanMemoByteLimit {
		m.entries = make(map[[sha256.Size]byte]T)
		m.bytes = 0
	}
	if _, present := m.entries[key]; !present {
		m.bytes += len(source)
	}
	m.entries[key] = value
	m.mu.Unlock()
	return value
}

func (m *sourceScanMemo[T]) len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.entries)
}

// standardFieldSourceMatches holds every pattern match the standard-field
// scan takes from one source. It depends on the source alone; the scan
// replays it against the org on each call.
type standardFieldSourceMatches struct {
	childRefs      []projectChildRelationshipSourceReference
	scanSource     string
	typed          [][]string
	packageObjects []string
	booleanRight   [][]int
	booleanLeft    [][]int
	booleanNot     [][]int
	numericRight   [][]int
	numericLeft    [][]int
	getAll         [][]int
	schemaFields   [][]int
	sobjectFields  [][]int
	newLiterals    [][]int
	literals       [][]int
	staticFields   [][]int
	variableField  [][]int
}

var (
	standardFieldMatchMemo sourceScanMemo[*standardFieldSourceMatches]
	recordTypeScanMemo     sourceScanMemo[[]projectRecordTypeReference]
)

func standardFieldMatchesFromSource(source string) *standardFieldSourceMatches {
	scanSource := apexReferenceScanSource(source)
	matches := &standardFieldSourceMatches{
		childRefs:      projectChildRelationshipSourceReferences(source),
		scanSource:     scanSource,
		typed:          typedVariableMatches(scanSource),
		packageObjects: sema.PackageObjectDeclarations(scanSource),
	}
	hasCall := strings.Contains(scanSource, "(")
	if hasCall && strings.Contains(scanSource, ")") {
		matches.literals = sObjectLiteralMatches(scanSource)
		if strings.Contains(scanSource, "new") {
			matches.newLiterals = newSObjectLiteralMatches(scanSource)
		}
	}
	if !strings.Contains(scanSource, ".") {
		return matches
	}
	if hasCall {
		matches.getAll = getAllMatches(scanSource)
	}
	if strings.Contains(scanSource, "=") {
		matches.booleanRight = booleanRightMatches(scanSource)
		matches.booleanLeft = booleanLeftMatches(scanSource)
	}
	if strings.Contains(scanSource, "!") {
		matches.booleanNot = booleanNegationMatches(scanSource)
	}
	if strings.ContainsAny(scanSource, "=<>") {
		matches.numericRight = numericRightMatches(scanSource)
		matches.numericLeft = numericLeftMatches(scanSource)
	}
	if mayContainFolded(scanSource, strings.ToLower(scanSource), ".sobjecttype.") {
		matches.schemaFields = apexSchemaSObjectTypeFieldReferencePattern.FindAllStringSubmatchIndex(scanSource, -1)
		matches.sobjectFields = apexSObjectTypeFieldReferencePattern.FindAllStringSubmatchIndex(scanSource, -1)
	}
	// These patterns have identical captures. Replay them separately against the
	// org and local variables to retain their original precedence.
	matches.staticFields = dottedFieldReferenceMatches(scanSource)
	matches.variableField = matches.staticFields
	return matches
}

// typedVariableMatches returns the "Type name" pairs of source. A field that a
// query selects, filters or sorts by can stand before a keyword the way a type
// stands before a variable (SELECT Id,Other__c FROM Parent__c), and naming that
// field does not declare an object. Inside a query only the names that can hold
// an object count.
func typedVariableMatches(source string) [][]string {
	var queries [][]int
	if strings.Contains(source, "[") {
		queries = apexInlineQueryStartPattern.FindAllStringIndex(source, -1)
	}
	var matches [][]string
	queryEnd, next := 0, 0
	for _, offsets := range typedVariableOffsets(source) {
		typeStart := offsets[2]
		for next < len(queries) && queries[next][0] < typeStart {
			if queries[next][0] >= queryEnd {
				queryEnd = inlineQueryEnd(source, queries[next][0])
			}
			next++
		}
		if typeStart < queryEnd && (!queryNamesObjectAt(source, typeStart) || storage.StripAnyNamespaceToken(source[typeStart:offsets[3]]) != source[typeStart:offsets[3]]) {
			continue
		}
		matches = append(matches, []string{
			source[offsets[0]:offsets[1]], source[offsets[2]:offsets[3]], source[offsets[4]:offsets[5]],
		})
	}
	return matches
}

// inlineQueryEnd returns the offset of the bracket that closes the query opened
// at start, or the end of source. A bind expression can hold brackets itself.
func inlineQueryEnd(source string, start int) int {
	depth := 0
	for i := start; i < len(source); i++ {
		switch source[i] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return len(source)
}

// queryNamesObjectAt reports whether the name at start follows a query keyword
// that takes an object: FROM, RETURNING, or WHEN in a TYPEOF clause.
func queryNamesObjectAt(source string, start int) bool {
	end := start
	for end > 0 && strings.IndexByte(" \t\r\n", source[end-1]) >= 0 {
		end--
	}
	wordStart := end
	for wordStart > 0 && isApexIdentifierPart(source[wordStart-1]) {
		wordStart--
	}
	word := source[wordStart:end]
	return strings.EqualFold(word, "FROM") || strings.EqualFold(word, "RETURNING") || strings.EqualFold(word, "WHEN")
}

// dottedFieldReferenceMatches follows the field scanner's ASCII identifier
// boundaries and returns non-overlapping matches. The offsets share one
// backing array so scanning source does not allocate per reference.
func dottedFieldReferenceMatches(source string) [][]int {
	var offsets [][6]int
	for start := 0; start < len(source); {
		if !isApexIdentifierPart(source[start]) {
			start++
			continue
		}
		leftEnd := start + 1
		for leftEnd < len(source) && isApexIdentifierPart(source[leftEnd]) {
			leftEnd++
		}
		fieldStart := leftEnd + 1
		if !isApexIdentifierStart(source[start]) || fieldStart >= len(source) ||
			source[leftEnd] != '.' || !isApexIdentifierStart(source[fieldStart]) || source[fieldStart] == '_' {
			start = leftEnd
			continue
		}
		fieldEnd := fieldStart + 1
		for fieldEnd < len(source) && isApexIdentifierPart(source[fieldEnd]) {
			fieldEnd++
		}
		offsets = append(offsets, [6]int{start, fieldEnd, start, leftEnd, fieldStart, fieldEnd})
		start = fieldEnd
	}
	if len(offsets) == 0 {
		return nil
	}
	matches := make([][]int, len(offsets))
	for i := range offsets {
		matches[i] = offsets[i][:]
	}
	return matches
}

// fieldSetConstantMemo holds the field set constant matches of one source;
// most sources have none, and the org-dependent steps run per call.
var fieldSetConstantMemo sourceScanMemo[[][]string]

func fieldSetConstantMatches(source string) [][]string {
	if !mayContainFolded(source, strings.ToLower(source), "field_set", "fieldset") {
		return nil
	}
	return apexFieldSetConstantPattern.FindAllStringSubmatch(source, -1)
}

func scanRecordTypesFromApexSourceMemo(source string) []projectRecordTypeReference {
	return recordTypeScanMemo.get(source, scanRecordTypesFromApexSource)
}
