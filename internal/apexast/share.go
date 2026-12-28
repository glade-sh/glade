package apexast

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"sync"
	"sync/atomic"
)

// A run that loads a project reads the same classes for the type index, the
// saved line sizes and the Visualforce declarations. While parses are shared,
// ParseSource keeps what it returned, and what the derivation took from the
// same tree, for the later readers. Both are functions of the path and the
// text, which are the key. A source with diagnostics is parsed each time.

// Derivation is a second result taken from the tree of a parsed source.
type Derivation struct {
	// Wanted reports a file a later reader asks the result of.
	Wanted func(File) bool
	// Derive computes it from the text and its nodes. Readers must not change
	// what it returns.
	Derive func(source string, nodes []ASTNode) any
}

var derivation atomic.Pointer[Derivation]

// SetDerivation sets what shared parses take from their trees. apexcov, which
// reads the line sizes of a class, sets it when it is linked.
func SetDerivation(d Derivation) { derivation.Store(&d) }

type shareKey struct{ path, source string }

type sharedParse struct {
	file    File
	derived any
}

type parseShare struct {
	mu      sync.Mutex
	entries map[shareKey]sharedParse
}

var sharing atomic.Pointer[parseShare]

var verifyShared atomic.Bool

func init() { verifyShared.Store(os.Getenv("GLADE_VERIFY_SHARED_PARSE") != "") }

// SetVerifyShared makes each shared result be parsed again and compared, and
// returns the previous setting. Package tests run with it.
func SetVerifyShared(value bool) bool { return verifyShared.Swap(value) }

// ShareParses starts keeping parses for later readers, until
// ReleaseSharedParses.
func ShareParses() {
	sharing.CompareAndSwap(nil, &parseShare{entries: make(map[shareKey]sharedParse)})
}

// ReleaseSharedParses drops what was kept. The last reader calls it.
func ReleaseSharedParses() { sharing.Store(nil) }

// Derived returns what the derivation took from a shared parse of source.
func Derived(path, source string) (any, bool) {
	share := sharing.Load()
	if share == nil {
		return nil, false
	}
	share.mu.Lock()
	entry, ok := share.entries[shareKey{path, source}]
	share.mu.Unlock()
	if !ok || entry.derived == nil {
		return nil, false
	}
	return entry.derived, true
}

func (s *parseShare) parse(p *Parser, path, source string) File {
	key := shareKey{path, source}
	s.mu.Lock()
	entry, ok := s.entries[key]
	s.mu.Unlock()
	if ok {
		if verifyShared.Load() {
			fresh, derived := p.parseDeriving(path, source)
			if !reflect.DeepEqual(fresh, entry.file) || !reflect.DeepEqual(derived, entry.derived) {
				panic(fmt.Sprintf("shared parse of %s differs from a new one", path))
			}
		}
		return entry.file.clone()
	}
	file, derived := p.parseDeriving(path, source)
	if file.Diagnostics == nil {
		kept := sharedParse{file: file.clone(), derived: derived}
		s.mu.Lock()
		s.entries[key] = kept
		s.mu.Unlock()
	}
	return file
}

// parseDeriving is ParseSource followed, on the same tree, by the derivation.
func (p *Parser) parseDeriving(path, source string) (File, any) {
	observeSource(source)
	parsed, tree := p.parser.ParseSourceIncremental(path, source, nil)
	defer tree.Close()
	file := p.finishSource(path, source, parsed, tree)
	d := derivation.Load()
	if d == nil || file.Diagnostics != nil || !d.Wanted(file) {
		return file, nil
	}
	return file, d.Derive(source, tree.Nodes(source))
}

// clone copies a file, so that a reader that writes into what it was given
// does not change what the next one gets. It has no diagnostics.
func (f File) clone() File {
	return File{trigger: f.trigger, Path: f.Path, Kind: f.Kind, Declarations: cloneDeclarations(f.Declarations)}
}

func cloneDeclarations(items []Declaration) []Declaration {
	out := slices.Clone(items)
	for i := range out {
		d := &out[i]
		d.Interfaces = slices.Clone(d.Interfaces)
		d.Modifiers = slices.Clone(d.Modifiers)
		d.Annotations = cloneAnnotations(d.Annotations)
		d.Parameters = slices.Clone(d.Parameters)
		for j := range d.Parameters {
			d.Parameters[j].Modifiers = slices.Clone(d.Parameters[j].Modifiers)
			d.Parameters[j].Annotations = cloneAnnotations(d.Parameters[j].Annotations)
		}
		d.Accessors = slices.Clone(d.Accessors)
		for j := range d.Accessors {
			d.Accessors[j].Modifiers = slices.Clone(d.Accessors[j].Modifiers)
			d.Accessors[j].Annotations = cloneAnnotations(d.Accessors[j].Annotations)
			if r := d.Accessors[j].BodyRange; r != nil {
				copied := *r
				d.Accessors[j].BodyRange = &copied
			}
		}
		d.Events = slices.Clone(d.Events)
		d.TypeParameters = slices.Clone(d.TypeParameters)
		if d.BodyRange != nil {
			copied := *d.BodyRange
			d.BodyRange = &copied
		}
		d.Members = cloneDeclarations(d.Members)
	}
	return out
}

func cloneAnnotations(items []Annotation) []Annotation {
	out := slices.Clone(items)
	for i := range out {
		out[i].Arguments = slices.Clone(out[i].Arguments)
	}
	return out
}
