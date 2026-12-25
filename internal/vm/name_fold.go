package vm

import (
	"bytes"
	"strings"
)

// Apex names ignore case, so tables are keyed by names in lower case. These
// helpers ask such a table without building the lower-case text on the heap.
// Each gives the answer strings.ToLower would give: a name with a byte outside
// ASCII takes the long way, because ToLower turns U+212A into k and U+0130
// into i, which no fold of single bytes does.

// lower returns strings.ToLower(name) in b's own space when it fits. The
// result is for a map index or a switch and must not outlive b.
func (b *asciiLowerBuffer) lower(name string) []byte {
	return appendLower(b[:0], name)
}

// lowerDotted is lower of owner + "." + member.
func (b *asciiLowerBuffer) lowerDotted(owner, member string) []byte {
	return appendLower(append(appendLower(b[:0], owner), '.'), member)
}

// appendLower appends strings.ToLower(name) to dst.
func appendLower(dst []byte, name string) []byte {
	if isASCII(name) {
		return asciiLowerInto(dst, name)
	}
	return append(dst, strings.ToLower(name)...)
}

// hasLowerPrefix is strings.HasPrefix(strings.ToLower(name), prefix) for a
// prefix that is lower-case ASCII without i or k.
func hasLowerPrefix(name, prefix string) bool {
	return len(name) >= len(prefix) && isLowerOf(name[:len(prefix)], prefix)
}

// hasLowerSuffix is strings.HasSuffix(strings.ToLower(name), suffix) for a
// suffix that is lower-case ASCII without i or k.
func hasLowerSuffix(name, suffix string) bool {
	return len(name) >= len(suffix) && isLowerOf(name[len(name)-len(suffix):], suffix)
}

func isLowerOf(name, lower string) bool {
	for i := 0; i < len(lower); i++ {
		c := name[i]
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != lower[i] {
			return false
		}
	}
	return true
}

// lowerForFold returns a spelling strings.EqualFold treats as it treats
// strings.ToLower(name).
func lowerForFold(name string) string {
	if isASCII(name) {
		return name
	}
	return strings.ToLower(name)
}

// lastIndexLower is strings.LastIndex(strings.ToLower(name), part).
func lastIndexLower(name, part string) int {
	var buf asciiLowerBuffer
	return bytes.LastIndex(buf.lower(name), []byte(part))
}
