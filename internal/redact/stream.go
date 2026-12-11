package redact

import (
	"io"
	"regexp"
	"strings"
)

const maxBracedValue = 64 << 10

// Stream masks registered secrets in a helper process's output as it arrives.
// Braced credentials up to maxBracedValue bytes follow the complete-message
// rule. Longer values are masked even if a closing brace eventually arrives.
type Stream struct {
	out          io.Writer
	redactor     Redactor
	held         []byte
	assignment   assignmentScanner
	labelContext string
	// heldMasked is how many leading bytes of held belong to a secret whose
	// marker was already written.
	heldMasked int
	// braced records masked portions still in held. A possible exact match
	// can hold bytes past the end of an oversized braced value.
	braced                     []textSpan
	pending                    string
	home, homeTail, beforeHome string
}

func (r Redactor) Stream(w io.Writer) *Stream {
	return &Stream{out: w, redactor: r}
}

// DiagnosticStream also abbreviates home paths in operational helper output.
func (r Redactor) DiagnosticStream(w io.Writer) *Stream {
	s := r.Stream(w)
	s.home = currentHome()
	return s
}

func (s *Stream) Write(data []byte) (int, error) {
	if err := s.flush(); err != nil {
		return 0, err
	}
	consumed := 0
	for len(data) > 0 {
		// A single large Write must obey the same bound as many small ones.
		n := min(len(data), 16<<10)
		s.consume(data[:n])
		consumed += n
		if err := s.flush(); err != nil {
			return consumed, err
		}
		data = data[n:]
	}
	return consumed, nil
}

func (s *Stream) consume(data []byte) {
	s.braced = s.assignment.scan(data, len(s.held), s.braced)
	s.held = append(s.held, data...)
	if s.assignment.open == 1 && !s.assignment.oversized && len(s.braced) == 0 {
		return
	}
	text := string(s.held)
	cut := s.redactor.heldStart(text)
	spans, labelledCut := s.redactor.labelledPasswords(text, s.labelContext, false, s.redactor.spans(text))
	cut = min(cut, labelledCut)
	if s.assignment.open > 0 {
		if s.assignment.oversized {
			// Keep a masked byte so the next chunk continues the same marker.
			cut = min(cut, len(text)-1)
		} else {
			cut = min(cut, s.assignment.open-1)
		}
		s.assignment.open = max(1, s.assignment.open-cut)
	}
	if len(s.braced) != 0 {
		s.braced = mergeSpans(s.braced)
		spans = mergeSpans(append(spans, s.braced...))
		remaining := s.braced[:0]
		for _, span := range s.braced {
			if span.end > cut {
				remaining = append(remaining, textSpan{max(0, span.start-cut), span.end - cut})
			}
		}
		s.braced = remaining
	}
	s.release(text, cut, spans)
}

// Close writes the remaining output. The stream stays usable afterwards.
func (s *Stream) Close() error {
	return s.close(false)
}

// CloseTruncated writes the remaining output after an interrupted read. A
// pending prefix is masked since the rest of the credential may have been lost.
func (s *Stream) CloseTruncated() error {
	return s.close(true)
}

func (s *Stream) close(truncated bool) error {
	if err := s.flush(); err != nil {
		return err
	}
	text := string(s.held)
	spans, partial := s.redactor.labelledPasswords(text, s.labelContext, !truncated, s.redactor.spans(text))
	if truncated && partial < len(text) {
		spans = append(spans, textSpan{partial, len(text)})
	}
	if s.assignment.open > 0 && (truncated || !s.assignment.closing) {
		s.braced = append(s.braced, textSpan{s.assignment.open - 1, len(text)})
	}
	if truncated {
		if start := s.redactor.heldStart(text); start < len(text) {
			spans = append(spans, textSpan{start, len(text)})
		}
	}
	spans = mergeSpans(append(spans, s.braced...))
	s.braced = nil
	s.assignment = assignmentScanner{}
	s.release(text, len(text), spans)
	s.pending += s.diagnostic("", true)
	s.beforeHome = ""
	s.labelContext = ""
	return s.flush()
}

// release queues text[:cut] with secrets masked and holds text[cut:]. A secret
// that crosses cut gets its marker now; the part of it at or after cut is held
// as already masked, so a later match that overlaps it joins the same marker.
func (s *Stream) release(text string, cut int, spans []textSpan) {
	if cut == 0 {
		return
	}
	if len(s.redactor.short) != 0 {
		// With horizontal padding collapsed, a complete password label and
		// its preceding boundary fit in the last 32 bytes.
		context := labelPadding.ReplaceAllString(s.labelContext+text[:cut], " ")
		s.labelContext = strings.Clone(context[max(0, len(context)-32):])
	}
	if s.heldMasked > 0 {
		spans = mergeSpans(append(spans, textSpan{0, s.heldMasked}))
	}
	var out strings.Builder
	last, masked := 0, 0
	for _, span := range spans {
		if span.start >= cut {
			break
		}
		out.WriteString(text[last:span.start])
		if span.start > 0 || s.heldMasked == 0 {
			out.WriteString(marker)
		}
		if span.end > cut {
			masked = span.end - cut
		}
		last = min(span.end, cut)
	}
	out.WriteString(text[last:cut])
	s.pending = s.diagnostic(out.String(), false)
	s.held, s.heldMasked = s.held[cut:], masked
	if len(s.held) == 0 {
		s.held = nil
	}
}

// Keep a possible home prefix until its next byte determines the right path
// boundary. The preceding bytes preserve the left boundary across writes.
func (s *Stream) diagnostic(part string, final bool) string {
	if s.home == "" {
		return part
	}
	text := s.beforeHome + s.homeTail + part
	out, cut := formatHome(text, len(s.beforeHome), s.home, final, false, nil)
	s.homeTail = strings.Clone(text[cut:])
	s.beforeHome = strings.Clone(text[max(0, cut-len("file:///")):cut])
	return out
}

func (s *Stream) flush() error {
	if s.pending == "" {
		return nil
	}
	n, err := io.WriteString(s.out, s.pending)
	if n == len(s.pending) {
		s.pending = ""
		return err
	}
	s.pending = s.pending[n:]
	if err == nil {
		return io.ErrShortWrite
	}
	return err
}

// heldStart returns the start of the longest suffix of text that is a proper
// prefix of a registered secret, or len(text) if there is none.
func (r Redactor) heldStart(text string) int {
	start := len(text)
	for _, value := range r.exact {
		for n := min(len(value)-1, len(text)); n > 0 && len(text)-n < start; n-- {
			if strings.HasSuffix(text, value[:n]) {
				start = len(text) - n
				break
			}
		}
	}
	return start
}

var beforeOpeningBrace = regexp.MustCompile(assignmentHead + `\z`)

// open is one plus the offset of the pending braced value, including any
// already masked portion of an oversized value held across writes. A single
// '}' at a chunk boundary can still be the first half of an escaped '}}'.
type assignmentScanner struct {
	open      int
	closing   bool
	oversized bool
	// The longest credential name with its flag, delimiter and boundary fits
	// in half this buffer after horizontal padding has been collapsed.
	head [64]byte
	n    int
}

// scan returns spans of oversized braced values in the pending input.
func (a *assignmentScanner) scan(data []byte, offset int, masked []textSpan) []textSpan {
	for i, b := range data {
		if a.open != 0 {
			if !a.closing || b == '}' {
				// A pair of closing braces is a literal brace within the value.
				a.closing = b == '}' && !a.closing
				if offset+i-(a.open-1)+1 > maxBracedValue {
					a.oversized = true
				}
				continue
			}
			if a.oversized {
				masked = append(masked, textSpan{a.open - 1, offset + i})
			}
			a.open, a.closing, a.oversized = 0, false, false
			a.head[0] = '}'
			a.n = 1
		}
		if b == '{' && beforeOpeningBrace.Match(a.head[:a.n]) {
			a.open = offset + i + 1
			continue
		}
		if a.n > 0 && (b == ' ' || b == '\t') && (a.head[a.n-1] == ' ' || a.head[a.n-1] == '\t') {
			// Multiple blanks are padding or a boundary, never the single
			// literal space allowed inside some credential names.
			a.head[a.n-1] = '\t'
			continue
		}
		if a.n == len(a.head) {
			a.n = copy(a.head[:], a.head[len(a.head)/2:])
		}
		a.head[a.n] = b
		a.n++
	}
	if a.oversized {
		masked = append(masked, textSpan{a.open - 1, offset + len(data)})
	}
	return masked
}
