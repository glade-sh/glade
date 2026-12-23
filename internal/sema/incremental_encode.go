package sema

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"sort"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// persistedIncrementalState is incrementalSnapshot in a form another process
// of the same build can read. The digests decide there, as they do here,
// whether anything of it is reused. The lexical source facts are left out:
// they are a cache of the captured sources and are computed again.
type persistedIncrementalState struct {
	OptionsFP   string
	IndexDigest [sha256.Size]byte
	TypeDigests [][sha256.Size]byte
	// Names holds every field name once; the records refer to it by position.
	Names []string
	Ever  []uint32
	Types []persistedIncrementalType
}

type persistedIncrementalType struct {
	Diagnostics []persistedDiagnostic
	Hydration   *persistedHydration
}

type persistedHydration struct {
	// Position is typeIndex, worker and round; the array is sent even when
	// all three are zero, so a record without answers stays a record.
	Position               [3]int
	Yes, Assumed, No, Self []uint32
}

// persistedDiagnostic keeps the one pointer to a scalar apart: gob drops a
// pointer to a zero number.
type persistedDiagnostic struct {
	Diagnostic diagnostic.Diagnostic
	NativeLine [2]int
}

// Encode returns the state of the last analysis for DecodeIncrementalState in
// a later process of the same build. It returns nil when there is nothing to
// reuse.
func (s *IncrementalState) Encode() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.prev == nil {
		return nil
	}
	snapshot := s.prev
	state := persistedIncrementalState{
		OptionsFP: snapshot.optionsFP, IndexDigest: snapshot.indexDigest, TypeDigests: snapshot.typeDigests,
		Types: make([]persistedIncrementalType, len(snapshot.typeDigests)),
	}
	if len(snapshot.typeDiags) != len(state.Types) || len(snapshot.typeHydration) != len(state.Types) {
		return nil
	}
	positions := make(map[string]uint32)
	names := func(set map[string]struct{}) []uint32 {
		if len(set) == 0 {
			return nil
		}
		sorted := make([]string, 0, len(set))
		for name := range set {
			sorted = append(sorted, name)
		}
		sort.Strings(sorted)
		out := make([]uint32, len(sorted))
		for i, name := range sorted {
			position, ok := positions[name]
			if !ok {
				position = uint32(len(state.Names))
				positions[name] = position
				state.Names = append(state.Names, name)
			}
			out[i] = position
		}
		return out
	}
	state.Ever = names(snapshot.ever)
	for i := range state.Types {
		for _, d := range snapshot.typeDiags[i] {
			kept := persistedDiagnostic{Diagnostic: d}
			if d.NativeLine != nil {
				kept.NativeLine = [2]int{1, *d.NativeLine}
				kept.Diagnostic.NativeLine = nil
			}
			state.Types[i].Diagnostics = append(state.Types[i].Diagnostics, kept)
		}
		if record := snapshot.typeHydration[i]; record != nil {
			state.Types[i].Hydration = &persistedHydration{
				Position: [3]int{record.typeIndex, record.worker, record.round},
				Yes:      names(record.yes), Assumed: names(record.assumed), No: names(record.no), Self: names(record.self),
			}
		}
	}
	var out bytes.Buffer
	if err := gob.NewEncoder(&out).Encode(state); err != nil {
		return nil
	}
	return out.Bytes()
}

// DecodeIncrementalState returns a state whose next Analyze continues from the
// encoded one. Anything unreadable gives an empty state, whose next Analyze is
// a full run. The caller only passes data written by the same build.
func DecodeIncrementalState(data []byte) *IncrementalState {
	empty := NewIncrementalState()
	if len(data) == 0 {
		return empty
	}
	var state persistedIncrementalState
	if err := gob.NewDecoder(bytes.NewReader(data)).Decode(&state); err != nil || len(state.Types) != len(state.TypeDigests) {
		return empty
	}
	valid := true
	names := func(positions []uint32) map[string]struct{} {
		if len(positions) == 0 {
			return nil
		}
		set := make(map[string]struct{}, len(positions))
		for _, position := range positions {
			if int(position) >= len(state.Names) {
				valid = false
				return nil
			}
			set[state.Names[position]] = struct{}{}
		}
		return set
	}
	snapshot := &incrementalSnapshot{
		optionsFP: state.OptionsFP, indexDigest: state.IndexDigest, typeDigests: state.TypeDigests,
		typeDiags: make([][]diagnostic.Diagnostic, len(state.Types)), typeHydration: make([]*semaTypeHydration, len(state.Types)),
		ever: names(state.Ever),
	}
	for i, typ := range state.Types {
		for _, kept := range typ.Diagnostics {
			d := kept.Diagnostic
			if kept.NativeLine[0] != 0 {
				line := kept.NativeLine[1]
				d.NativeLine = &line
			}
			snapshot.typeDiags[i] = append(snapshot.typeDiags[i], d)
		}
		if record := typ.Hydration; record != nil {
			snapshot.typeHydration[i] = &semaTypeHydration{
				typeIndex: record.Position[0], worker: record.Position[1], round: record.Position[2],
				yes: names(record.Yes), assumed: names(record.Assumed), no: names(record.No), self: names(record.Self),
			}
		}
	}
	if !valid {
		return empty
	}
	empty.prev = snapshot
	return empty
}
