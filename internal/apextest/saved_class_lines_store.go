package apextest

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"

	"github.com/glade-sh/glade/internal/semanticcache"
)

// savedClassLinesByDigest holds what apexcov.SavedClassLineBytes returned for a
// source, under the digest of that source. The sizes depend on nothing else,
// so an entry is never stale, and an edit asks for a digest that is not there.
// Computing them takes a full parse of nearly every test class at each start.
type savedClassLinesByDigest map[[sha256.Size]byte]map[string]int

func savedClassLinesKey(root string) string {
	sum := sha256.Sum256([]byte("saved-class-lines-v1\x00" + root)) // precheck:allow name of the project's cache entry
	return hex.EncodeToString(sum[:])
}

// loadSavedClassLines returns the sizes an earlier process of this build left
// for the project. Any failure is an empty result.
func loadSavedClassLines(root string) savedClassLinesByDigest {
	data, ok := semanticcache.LoadPersistedGate(savedClassLinesKey(root))
	if !ok {
		return nil
	}
	var kept savedClassLinesByDigest
	if gob.NewDecoder(bytes.NewReader(data)).Decode(&kept) != nil {
		return nil
	}
	return kept
}

func storeSavedClassLines(root string, lines savedClassLinesByDigest) {
	var out bytes.Buffer
	if gob.NewEncoder(&out).Encode(lines) == nil {
		semanticcache.StorePersistedGate(savedClassLinesKey(root), out.Bytes())
	}
}
