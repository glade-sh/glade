package sema

import (
	"os"

	"github.com/glade-sh/glade/internal/namespaceremap"
	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/typesys"
)

func semaSourceCacheKey(path, namespace string, remaps []namespaceremap.Rule) string {
	return path + "\x00" + namespace + "\x00" + namespaceremap.Fingerprint(remaps)
}

// readSemaSourceForType remains for focused internal benchmarks. Production
// analysis routes every phase through semaSources.
func readSemaSourceForType(typ typesys.TypeSymbol, cache map[string]string) (string, bool) {
	key := semaSourceCacheKey(typ.File, typ.Namespace, typ.SourceNamespaceRemaps)
	if source, ok := cache[key]; ok {
		return source, true
	}
	resolver := newSemaSources(nil, nil)
	text, ok := resolver.normalizedForType(typ)
	if ok {
		cache[key] = text
	}
	return text, ok
}

type semaSourceText struct {
	raw        string
	normalized string
}

type semaSourceResult struct {
	text semaSourceText
	ok   bool
}

// semaSources is one analysis-local resolver for every source-backed sema
// phase. An attached build artifact is authoritative: a miss never falls back
// to the filesystem.
type semaSources struct {
	artifacts            *typesys.BuildArtifacts
	capturedSource       func(string) (string, bool)
	fallback             map[typesys.SourceOccurrenceKey]semaSourceResult
	facts                map[typesys.SourceOccurrenceKey]*sourceFacts
	previousFacts        map[typesys.SourceOccurrenceKey]*sourceFacts // read-only facts from the prior incremental analysis
	declarationPositions map[typesys.SourceOccurrenceKey]*semaDeclarationPositions
	recorder             *perfRecorder
}

func newSemaSources(artifacts *typesys.BuildArtifacts, recorder *perfRecorder) *semaSources {
	return newSemaSourcesWithCaptured(artifacts, nil, recorder)
}

// semaSourcesOrDisk returns shared, or a resolver that reads from disk when
// the caller has none.
func semaSourcesOrDisk(shared *semaSources) *semaSources {
	if shared != nil {
		return shared
	}
	return newSemaSources(nil, nil)
}

func newSemaSourcesWithCaptured(artifacts *typesys.BuildArtifacts, capturedSource func(string) (string, bool), recorder *perfRecorder) *semaSources {
	return &semaSources{
		artifacts:      artifacts,
		capturedSource: capturedSource,
		fallback:       make(map[typesys.SourceOccurrenceKey]semaSourceResult),
		facts:          make(map[typesys.SourceOccurrenceKey]*sourceFacts),
		recorder:       recorder,
	}
}

func (s *semaSources) normalizedForType(typ typesys.TypeSymbol) (string, bool) {
	text, _, ok := s.forType(typ)
	return text.normalized, ok
}

func (s *semaSources) rawForType(typ typesys.TypeSymbol) (string, bool) {
	text, _, ok := s.forType(typ)
	return text.raw, ok
}

func (s *semaSources) factsForType(typ typesys.TypeSymbol) (*sourceFacts, bool) {
	text, key, ok := s.forType(typ)
	if !ok {
		return nil, false
	}
	if facts, exists := s.facts[key]; exists {
		return facts, true
	}
	facts := s.previousFacts[key]
	if facts == nil || facts.sourceText() != text.normalized {
		facts = newSourceFacts(text.normalized)
	}
	s.facts[key] = facts
	return facts, true
}

// factsForTypes is factsForType for many types, on all processors. A type
// without a source gives nil.
func (s *semaSources) factsForTypes(types []typesys.TypeSymbol) []*sourceFacts {
	out := make([]*sourceFacts, len(types))
	texts := make([]string, len(types))
	keys := make([]typesys.SourceOccurrenceKey, len(types))
	var missing []int
	for i := range types {
		text, key, ok := s.forType(types[i])
		if !ok {
			continue
		}
		keys[i], texts[i] = key, text.normalized
		if out[i] = s.facts[key]; out[i] != nil {
			continue
		}
		if kept := s.previousFacts[key]; kept != nil && kept.sourceText() == text.normalized {
			out[i], s.facts[key] = kept, kept
			continue
		}
		missing = append(missing, i)
	}
	semaOnAllProcessors(len(missing), func(n int) { out[missing[n]] = newSourceFacts(texts[missing[n]]) })
	for _, i := range missing {
		if first := s.facts[keys[i]]; first != nil {
			out[i] = first
		} else {
			s.facts[keys[i]] = out[i]
		}
	}
	return out
}

func (s *semaSources) normalizedForTrigger(trigger typesys.TriggerSymbol) (string, bool) {
	text, ok := s.forOccurrence(trigger.SourceOccurrenceKey(), trigger.File, trigger.Namespace, trigger.SourceNamespaceRemaps)
	return text.normalized, ok
}

func (s *semaSources) forType(typ typesys.TypeSymbol) (semaSourceText, typesys.SourceOccurrenceKey, bool) {
	key := typ.SourceOccurrenceKey()
	text, ok := s.forOccurrence(key, typ.File, typ.Namespace, typ.SourceNamespaceRemaps)
	return text, key, ok
}

func (s *semaSources) forOccurrence(key typesys.SourceOccurrenceKey, file, namespace string, remaps []namespaceremap.Rule) (semaSourceText, bool) {
	if file == "" {
		s.miss()
		return semaSourceText{}, false
	}
	if s.artifacts != nil {
		source, ok := s.artifacts.SourceForOccurrence(key)
		if !ok {
			s.miss()
			return semaSourceText{}, false
		}
		s.hit()
		return semaSourceText{raw: source.RawString(), normalized: source.NormalizedString()}, true
	}
	if result, resolved := s.fallback[key]; resolved {
		if result.ok {
			s.hit()
		} else {
			s.miss()
		}
		return result.text, result.ok
	}
	if s.capturedSource != nil {
		raw, ok := s.capturedSource(file)
		if !ok {
			s.miss()
			s.fallback[key] = semaSourceResult{}
			return semaSourceText{}, false
		}
		typesys.NoteApexSource(raw)
		normalized := project.NormalizeApexNamespaceTokens(raw, namespace)
		if len(remaps) > 0 {
			normalized = namespaceremap.ApplySource(remaps, normalized)
		}
		text := semaSourceText{raw: raw, normalized: normalized}
		s.fallback[key] = semaSourceResult{text: text, ok: true}
		s.hit()
		return text, true
	}
	s.miss()
	if s.recorder != nil {
		s.recorder.counters.SourceArenaFallbackReads++
	}
	data, err := os.ReadFile(file) // #nosec G304 -- file is an indexed project source path carried by the analyzed type or trigger occurrence.
	if err != nil {
		s.fallback[key] = semaSourceResult{}
		return semaSourceText{}, false
	}
	raw := string(data)
	typesys.NoteApexSource(raw)
	normalized := project.NormalizeApexNamespaceTokens(raw, namespace)
	if len(remaps) > 0 {
		normalized = namespaceremap.ApplySource(remaps, normalized)
	}
	text := semaSourceText{raw: raw, normalized: normalized}
	s.fallback[key] = semaSourceResult{text: text, ok: true}
	return text, true
}

func (s *semaSources) hit() {
	if s != nil && s.recorder != nil {
		s.recorder.counters.SourceArenaHits++
	}
}

func (s *semaSources) miss() {
	if s != nil && s.recorder != nil {
		s.recorder.counters.SourceArenaMisses++
	}
}
