package semanticcache

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/glade-sh/glade/internal/sema"
	"github.com/glade-sh/glade/internal/typesys"
)

// AnalyzeIncremental analyzes one project generation and continues from the
// state an earlier process of this build left for the same project and slot.
// After an edit inside a method body only the types that edit can affect are
// checked; a signature, schema or option change checks everything. The state
// decides that by digests, so an old one costs a full check and no more, and
// the result always equals sema.AnalyzeWithOptions on the same input.
//
// The returned function leaves the state for the next process. The caller runs
// it once the generation is known to be current.
func AnalyzeIncremental(projectRoot, slot string, index typesys.Index, options sema.AnalyzeOptions) (sema.Result, func()) {
	name := []string{"sema-incremental-v1", projectRoot, sema.AnalyzeOptionsFingerprint(options), slot} // precheck:allow name of the project's cache entry
	sum := sha256.Sum256([]byte(strings.Join(name, "\x00")))                                            // precheck:allow the same
	key := hex.EncodeToString(sum[:])
	data, _ := LoadPersistedGate(key)
	state := sema.DecodeIncrementalState(data)
	result, _ := state.Analyze(index, options)
	return result, func() {
		if encoded := state.Encode(); encoded != nil {
			StorePersistedGate(key, encoded)
		}
	}
}
