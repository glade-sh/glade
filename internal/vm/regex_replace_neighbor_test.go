package vm

import "testing"

func TestRegexReplaceUncapturedNeighbors(t *testing.T) {
	for _, tc := range []struct {
		name, input, pattern, replacement, want string
		all                                     bool
	}{
		{"ascii", "abc", "", "-", "-a-b-c-", true},
		{"bmp", "aéb", "x*", "-", "-a-é-b-", true},
		// Direct String assertion and end alternative: regex_surrogate_edges/org.tsv:770-771 (also 62, 67, 68).
		{"assertion", "😀a", "(?=.)", "!", "!\xed\xa0\xbd!\xed\xb8\x80!a", true},
		{"assertionAlternative", "😀a", "(?=.)|$", "!", "!\xed\xa0\xbd!\xed\xb8\x80!a!", true},
		{"first", "a😀b", "", "-", "-a😀b", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := stringRegexReplace("String.replaceAll", tc.input, []Value{String(tc.pattern), String(tc.replacement)}, tc.all)
			if err != nil || got != tc.want {
				t.Fatalf("got %q, err %v; want %q", got, err, tc.want)
			}
		})
	}
}
