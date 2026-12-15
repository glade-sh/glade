package redact

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// DiagnosticText abbreviates the current home in human-readable operational
// messages. Paths used to open files or connect to sockets use the original.
func (r Redactor) DiagnosticText(message string) string {
	return abbreviateHome(r.Text(message), false, nil)
}

// DiagnosticTextKeepingFiles preserves complete source locations in compiler diagnostics.
func (r Redactor) DiagnosticTextKeepingFiles(message string, sources []string) string {
	spans := r.textSpans(message)
	if len(spans) != 0 {
		var locations []textSpan
		for _, source := range sources {
			if source == "" {
				continue
			}
			for offset := 0; offset < len(message); {
				index := strings.Index(message[offset:], source)
				if index < 0 {
					break
				}
				start := offset + index
				offset = start + len(source)
				if pathStartsAt(message, start) && isSourceLocation(message[start:], []string{source}) {
					locations = append(locations, textSpan{start, offset})
				}
			}
		}
		spans = slices.DeleteFunc(spans, func(span textSpan) bool {
			return slices.ContainsFunc(locations, func(location textSpan) bool {
				return location.start <= span.start && span.end <= location.end
			})
		})
	}
	return abbreviateHome(maskSpans(message, spans), false, sources)
}

// DiagnosticError formats an operational failure for display and preserves its cause.
func (r Redactor) DiagnosticError(err error) error {
	if err == nil {
		return nil
	}
	return maskedError{text: r.DiagnosticText(err.Error()), cause: err}
}

// HostFilesystemError hides the host's absolute filename, including copies in
// wrapping messages. Other errors can carry source diagnostics and pass through.
func HostFilesystemError(err error) error {
	pathErr, ok := errors.AsType[*os.PathError](err)
	if !ok {
		return err
	}
	message := err.Error()
	if filepath.IsAbs(pathErr.Path) {
		message = strings.NewReplacer(
			pathErr.Error(), pathErr.Op+": "+pathErr.Err.Error(),
			strconv.Quote(pathErr.Path), marker,
			pathErr.Path, marker,
		).Replace(message)
	}
	return maskedError{text: New().DiagnosticText(message), cause: err}
}

func currentHome() string {
	home, err := os.UserHomeDir()
	home = filepath.Clean(home)
	if err != nil || !filepath.IsAbs(home) || filepath.Dir(home) == home {
		return ""
	}
	return home
}

// matchHome returns the bytes of a complete match, or a possible prefix at EOF.
func matchHome(text, home string) (size int, complete bool) {
	// POSIX paths are byte strings and need not be valid UTF-8.
	if runtime.GOOS != "windows" {
		n := min(len(text), len(home))
		if text[:n] == home[:n] {
			return n, n == len(home)
		}
		return 0, false
	}
	for i, c := range home {
		if size == len(text) {
			return size, false
		}
		if os.IsPathSeparator(home[i]) {
			// Go stacks use forward slashes and quoted errors can double a backslash.
			if !os.IsPathSeparator(text[size]) {
				return 0, false
			}
			size++
			if i+1 == len(home) || !os.IsPathSeparator(home[i+1]) {
				size = len(text) - len(strings.TrimLeft(text[size:], "/\\"))
			}
			continue
		}
		if !utf8.FullRuneInString(text[size:]) {
			return len(text), false
		}
		_, a := utf8.DecodeRuneInString(text[size:])
		if !strings.EqualFold(text[size:size+a], string(c)) {
			return 0, false
		}
		size += a
	}
	return size, true
}

func abbreviateHome(text string, framesOnly bool, sources []string) string {
	out, _ := formatHome(text, 0, currentHome(), true, framesOnly, sources)
	return out
}

// The prefix before start supplies left-boundary context across helper writes.
// A partial home at the end is held until the next write or EOF.
func formatHome(text string, start int, home string, final, framesOnly bool, sources []string) (string, int) {
	if home == "" {
		return text[start:], len(text)
	}
	var out strings.Builder
	last, cut := start, len(text)
	for i := start; i < len(text); i++ {
		if !pathStartsAt(text, i) || (framesOnly && !(i >= 1 && text[i-1] == '\t' && (i == 1 || text[i-2] == '\n'))) {
			continue
		}
		n, complete := matchHome(text[i:], home)
		if n == 0 {
			continue
		}
		end := i + n
		if !final && end == len(text) && n <= max(2*len(home), 64<<10) {
			cut = i
			break
		}
		if !complete || (end < len(text) && !strings.ContainsRune("/\\ \t\r\n\"')`]:,", rune(text[end]))) || isSourceLocation(text[i:], sources) {
			continue
		}
		out.WriteString(text[last:i])
		out.WriteByte('~')
		last = end
		i = end - 1
	}
	if last == start {
		return text[start:cut], cut
	}
	out.WriteString(text[last:cut])
	return out.String(), cut
}

func pathStartsAt(text string, start int) bool {
	return start == 0 || strings.HasSuffix(text[:start], "file://") ||
		strings.HasSuffix(text[:start], "file:///") || strings.ContainsRune(" \t\r\n\"'(`[=:", rune(text[start-1]))
}

func isSourceLocation(text string, sources []string) bool {
	for _, path := range sources {
		suffix, ok := strings.CutPrefix(text, path)
		if ok && (suffix == "" || strings.ContainsRune(" \t\r\n\"')`]:,", rune(suffix[0]))) {
			return true
		}
	}
	return false
}

// Go embeds build-machine filenames in stack frames. Recognize conventional
// home layouts there even when the binary runs on a different machine.
var buildHomeFrame = regexp.MustCompile(`(?mi)^\t(?:/(?:home|Users)/[^/\n]+|/root|[a-z]:[/\\]Users[/\\][^/\\\n]+)([/\\])`)

// Stack masks credentials and abbreviates home paths in a runtime/debug stack,
// retaining function names, source locations and instruction offsets.
func (r Redactor) Stack(stack string) string {
	return r.stackDiagnostic(stack, true)
}

func (r Redactor) stackDiagnostic(text string, framesOnly bool) string {
	return buildHomeFrame.ReplaceAllString(abbreviateHome(r.Text(text), framesOnly, nil), "\t~${1}")
}

// StackWriter masks each complete diagnostic, including any stack frames.
func (r Redactor) StackWriter(w io.Writer) io.Writer {
	return &outputWriter{w: w, redact: func(data []byte) []byte {
		return []byte(r.WithCredentials(New()).stackDiagnostic(string(data), false))
	}}
}
