package lsp

import (
	"crypto/sha256"
	"io"
	"math"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

type occurrenceFile struct {
	size     int64
	modified time.Time
	digest   [sha256.Size]byte
	valid    bool
	nonASCII bool
	words    map[string]bool
}
type occurrenceSnapshot struct {
	seq   uint64
	files map[string]occurrenceFile
}

type occurrenceIndex struct {
	files    map[string]occurrenceFile
	names    map[string][]string
	deferred map[string]func() occurrenceFile
}

type referenceSources struct {
	files     []string
	openPaths map[string]openDocument
}

// occurrenceDocumentsLocked captures buffer text along with the selected URI
// aliases. Both candidate filtering and scanning use this same document state.
func (h *Handler) occurrenceDocumentsLocked() map[string]openDocument {
	if len(h.documentPaths) == 0 {
		return nil
	}
	paths := make(map[string]openDocument, len(h.documentPaths))
	for path, group := range h.documentPaths {
		// Scan the buffer cursor lookup reads (Handler.documentText): the
		// alias most recently opened or edited. Locations carry that buffer's
		// URI, and Rename refuses when other aliases hold different text.
		paths[path] = h.documents[group.current]
	}
	return paths
}

func (h *requestHandler) referenceCandidates(name string) referenceSources {
	for i := 0; i < len(name); i++ {
		if !isIdentifierByte(name[i]) {
			return h.allReferenceSources()
		}
	}
	candidates := map[string]bool{}
	h.docMu.RLock()
	openPaths := h.occurrenceDocumentsLocked()
	h.docMu.RUnlock()
	for _, doc := range openPaths {
		candidates[doc.Path] = true
	}
	isOpen := func(path string) bool {
		if len(openPaths) == 0 {
			return false
		}
		_, ok := openPaths[canonicalDocumentPath(path)]
		return ok
	}

	h.generation.occurrenceOnce.Do(func() {
		idx := occurrenceIndex{files: make(map[string]occurrenceFile), names: make(map[string][]string)}
		previous := h.occurrenceCache.Load()
		seen := map[string]bool{}
		add := func(path string) {
			if path == "" || seen[path] {
				return
			}
			seen[path] = true
			// Defer disk indexing until a request needs the closed file.
			if isOpen(path) {
				if idx.deferred == nil {
					idx.deferred = make(map[string]func() occurrenceFile)
				}
				idx.deferred[path] = sync.OnceValue(func() occurrenceFile {
					return indexOccurrenceFile(path, occurrenceFile{})
				})
				return
			}
			var old occurrenceFile
			if previous != nil {
				old = previous.files[path]
			}
			file := indexOccurrenceFile(path, old)
			idx.files[path] = file
			for word := range file.words {
				idx.names[word] = append(idx.names[word], path)
			}
		}
		for _, typ := range h.index.Types {
			add(typ.File)
		}
		for _, tr := range h.index.Triggers {
			add(tr.File)
		}
		snapshot := &occurrenceSnapshot{seq: h.generation.seq, files: idx.files}
		for {
			current := h.occurrenceCache.Load()
			if current != nil && current.seq >= snapshot.seq {
				break
			}
			if h.occurrenceCache.CompareAndSwap(current, snapshot) {
				break
			}
		}
		h.generation.occurrences = idx
	})
	idx := h.generation.occurrences
	// An indexed path can spell the same file differently from its open URI.
	// Its open buffer is already a candidate.
	word := strings.ToLower(name)
	for _, p := range idx.names[word] {
		if !isOpen(p) {
			candidates[p] = true
		}
	}
	// Keep one buffer for the common case of small files. Content still has
	// to be checked, including in-place edits with their timestamps restored.
	var scratch [16 << 10]byte
	for p, old := range idx.files {
		if !candidates[p] && !isOpen(p) && (!old.valid || old.nonASCII || !old.matches(p, scratch[:])) {
			candidates[p] = true
		}
	}
	for p, load := range idx.deferred {
		if isOpen(p) {
			continue
		}
		file := load()
		if file.words[word] || !file.valid || file.nonASCII || !file.matches(p, scratch[:]) {
			candidates[p] = true
		}
	}
	files := make([]string, 0, len(candidates))
	for p := range candidates {
		files = append(files, p)
	}
	sort.Strings(files)
	return referenceSources{files: files, openPaths: openPaths}
}

func indexOccurrenceFile(path string, old occurrenceFile) occurrenceFile {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return occurrenceFile{}
	}
	// Reuse is provisional: candidate filtering checks the content digest
	// even when a replacement preserves its metadata.
	if old.valid && old.size == info.Size() && old.modified.Equal(info.ModTime()) {
		return old
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return occurrenceFile{}
	}
	words := map[string]bool{}
	nonASCII := false
	for i := 0; i < len(data); {
		if !isIdentifierByte(data[i]) {
			if data[i] >= 0x80 {
				nonASCII = true
			}
			i++
			continue
		}
		start := i
		for i < len(data) && isIdentifierByte(data[i]) {
			i++
		}
		words[strings.ToLower(string(data[start:i]))] = true
	}
	return occurrenceFile{size: info.Size(), modified: info.ModTime(), digest: sha256.Sum256(data), valid: true, nonASCII: nonASCII, words: words}
}

// matches checks metadata before opening the file. The full scanner handles
// changed or unreadable paths and owns the only open of a known FIFO.
func (old occurrenceFile) matches(path string, scratch []byte) bool {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != old.size || !info.ModTime().Equal(old.modified) {
		return false
	}
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	// Read one extra byte to detect growth since Stat.
	if old.size >= math.MaxInt {
		return false
	}
	if old.size >= int64(len(scratch)) {
		scratch = make([]byte, old.size+1)
	}
	n, err := io.ReadFull(file, scratch[:old.size+1])
	return n == int(old.size) && (err == io.EOF || err == io.ErrUnexpectedEOF) &&
		sha256.Sum256(scratch[:n]) == old.digest
}
