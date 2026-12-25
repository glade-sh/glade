package apextest

import (
	"math/rand"
	"strings"
	"testing"
)

// The prefix holds every line end of the text before a body and a blank for
// each byte behind the last one, whatever the line ends are.
func TestSourcePositionPrefixOfAnyLineEnds(t *testing.T) {
	want := func(source string) string {
		last := strings.LastIndexAny(source, "\r\n")
		ends := strings.Map(func(r rune) rune {
			if r == '\r' || r == '\n' {
				return r
			}
			return -1
		}, source)
		return ends + strings.Repeat(" ", len(source)-1-last)
	}
	random := rand.New(rand.NewSource(20261226))
	tokens := []string{"a", " ", "\n", "\n", "\r\n", "\r", "é", "{", "\t"}
	for range 20000 {
		var text strings.Builder
		for range random.Intn(12) {
			text.WriteString(tokens[random.Intn(len(tokens))])
		}
		if got := sourcePositionPrefix(text.String()); got != want(text.String()) {
			t.Fatalf("prefix of %q is %q, want %q", text.String(), got, want(text.String()))
		}
	}
	source := strings.Repeat("public class A { }\n", 5000) + "    "
	if allocated := testing.AllocsPerRun(10, func() { _ = sourcePositionPrefix(source) }); allocated > 3 {
		t.Errorf("the prefix of a long source takes %v allocations", allocated)
	}
}
