package sema

import (
	"math/rand"
	"strings"
	"testing"
)

// The brace index of a body answers what a scan from the begin answers.
func TestBlocksOfABodyMatchTheScan(t *testing.T) {
	check := func(body string) {
		t.Helper()
		blocks := newSemaBlocks(body)
		for pos := 0; pos <= len(body); pos++ {
			gotStart, gotEnd := blocks.boundsAt(pos)
			if start, end := blockBoundsAt(body, pos); gotStart != start || gotEnd != end {
				t.Fatalf("block around %d of %q: got %d to %d, want %d to %d", pos, body, gotStart, gotEnd, start, end)
			}
		}
	}
	tokens := []string{"{", "}", "{", "}", "a", ";", "'", "'}'", "//", "/*", "*/", "/", "\n", " ", "\\'"}
	random := rand.New(rand.NewSource(20261225))
	var body strings.Builder
	for range 20000 {
		body.Reset()
		for range random.Intn(16) {
			body.WriteString(tokens[random.Intn(len(tokens))])
		}
		check(body.String())
	}
}

// The cheap suffix test means what lower-casing the whole text means.
func TestLowerSuffix(t *testing.T) {
	for _, text := range []string{"", "class", ".class", "A.CLASS", "a.cla\u017fs", "\u0130.Class", "x.clas", "Foo__C", "__c", "\xff__c"} {
		for _, suffix := range []string{".class", "__c", "when", "l"} {
			if got, want := semaHasLowerSuffix(text, suffix), strings.HasSuffix(strings.ToLower(text), suffix); got != want {
				t.Errorf("semaHasLowerSuffix(%q, %q) = %t, want %t", text, suffix, got, want)
			}
		}
	}
}
