package apexast

import (
	"net/url"
	"path/filepath"
	"sort"
	"strings"
)

// StringLiteralEnd returns the first byte past an Apex string or the end
// of the input for an unterminated string. Start points at the opening quote.
func StringLiteralEnd(source string, start int) int {
	if end, ok := MultilineStringEnd(source, start); ok {
		return end
	}
	i := start + 1
	for i < len(source) {
		if source[i] == '\'' && !hasOddPrecedingBackslashes(source, i) {
			if i+1 < len(source) && source[i+1] == '\'' {
				i += 2
				continue
			}
			return i + 1
		}
		i++
	}
	return i
}

func hasOddPrecedingBackslashes(source string, index int) bool {
	count := 0
	for index > 0 && source[index-1] == '\\' {
		count++
		index--
	}
	return count%2 == 1
}

// MultilineStringEnd returns the byte after a complete triple-quoted literal.
func MultilineStringEnd(source string, start int) (int, bool) {
	const delimiter = "'''"
	body := start + len(delimiter)
	if body >= len(source) || !strings.HasPrefix(source[start:], delimiter) || (source[body] != '\n' && source[body] != '\r') {
		return 0, false
	}
	end := strings.Index(source[body:], delimiter)
	if end < 0 {
		return 0, false
	}
	return body + end + len(delimiter), true
}

type LineMap struct {
	starts []int
}

func NewLineMap(source string) LineMap {
	starts := []int{0}
	for i, r := range source {
		if r == '\n' {
			starts = append(starts, i+1)
		}
	}
	return LineMap{starts: starts}
}

func (m LineMap) Position(offset int) Position {
	if offset < 0 {
		offset = 0
	}
	line := sort.Search(len(m.starts), func(i int) bool { return m.starts[i] > offset }) - 1
	return Position{
		Line:   line + 1,
		Column: offset - m.starts[line] + 1,
		Offset: offset,
	}
}

func FileURI(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}
	if !strings.HasPrefix(u.Path, "/") {
		u.Path = "/" + u.Path
	}
	return u.String()
}

func excerpt(source string, line int) string {
	if line <= 0 {
		return ""
	}
	start := 0
	current := 1
	for i, r := range source {
		if current == line && r == '\n' {
			return source[start:i]
		}
		if r == '\n' {
			current++
			start = i + 1
		}
	}
	if current == line {
		return source[start:]
	}
	return ""
}
