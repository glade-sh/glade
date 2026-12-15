package testreport

import (
	"bytes"
	"encoding/json"
	"errors"
	"iter"
	"slices"
	"strings"
	"sync"

	"github.com/glade-sh/glade/internal/redact"
)

// MaskAssertionKeys returns a report copy with registered local credentials
// masked in serialized assertion map keys. The runner keeps its raw result.
func (r Run) MaskAssertionKeys() Run {
	credentials := sync.OnceValue(func() redact.Redactor { return redact.New() })
	var suites []Suite
	for i, suite := range r.Suites {
		var cases []Case
		for j, c := range suite.Cases {
			if c.Problem == nil || !strings.Contains(c.Problem.Message, "{") {
				continue
			}
			if !IsAssertionProblem(c.Reason, c.Problem.Type) {
				continue
			}
			message := credentials().AssertionKeys(c.Problem.Message)
			if message == c.Problem.Message {
				continue
			}
			if cases == nil {
				cases = slices.Clone(suite.Cases)
			}
			problem := *c.Problem
			problem.Message = message
			cases[j].Problem = &problem
		}
		if cases != nil {
			if suites == nil {
				suites = slices.Clone(r.Suites)
			}
			suites[i].Cases = cases
		}
	}
	if suites != nil {
		r.Suites = suites
	}
	return r
}

// IsAssertionProblem identifies the assertion markers shared by report formats.
func IsAssertionProblem(reason Reason, kind string) bool {
	return reason == ReasonAssertion || kind == "System.AssertException" || kind == "AssertException" || kind == "AssertionException"
}

// MaskSavedAssertionKeys replaces only the affected string values so every
// field occurrence, including duplicate names, survives historical export.
func MaskSavedAssertionKeys(data []byte) ([]byte, bool, error) {
	trimmed := bytes.TrimLeft(data, " \t\r\n")
	document := savedJSON{data: trimmed, offset: len(data) - len(trimmed)}
	if !json.Valid(data) {
		document.partial = &savedPrefix{}
	}
	credentials := sync.OnceValue(func() redact.Redactor { return redact.New() })
	var out bytes.Buffer
	last := 0
	for suite := range document.list("suites") {
		for c := range suite.list("cases") {
			if c.partial != nil { // Its reason or problem type may still be missing.
				break
			}
			for problem := range c.fields("problem") {
				if !savedAssertion(c, problem) {
					continue
				}
				for field := range problem.fields("message") {
					message := field.text()
					if !strings.Contains(message, "{") {
						continue
					}
					if masked := credentials().AssertionKeys(message); masked != message {
						encoded, _ := json.Marshal(masked)
						out.Write(data[last:field.offset])
						out.Write(encoded)
						last = field.offset + len(field.data)
					}
				}
			}
		}
	}
	if prefix := document.partial; prefix != nil {
		if prefix.end == 0 {
			return nil, false, errors.New("invalid saved results JSON")
		}
		data = append(data[:prefix.end:prefix.end], prefix.closers...)
	}
	if last == 0 {
		return data, false, nil
	}
	out.Write(data[last:])
	return out.Bytes(), true, nil
}

func savedAssertion(c, problem savedJSON) bool {
	for reason := range c.fields("reason") {
		if IsAssertionProblem(Reason(reason.text()), "") {
			return true
		}
	}
	for kind := range problem.fields("type") {
		if IsAssertionProblem("", kind.text()) {
			return true
		}
	}
	return false
}

// A partial run can supply complete fields, suites and cases before truncation.
// Keep the longest such prefix and close only its enclosing containers.
type savedPrefix struct {
	end     int
	closers string
}

type savedJSON struct {
	data    []byte
	offset  int
	partial *savedPrefix
	closers string
}

func (item savedJSON) fields(name string) iter.Seq[savedJSON] {
	return item.children('{', name)
}

func (item savedJSON) list(name string) iter.Seq[savedJSON] {
	return func(yield func(savedJSON) bool) {
		for list := range item.fields(name) {
			for value := range list.children('[', "") {
				if !yield(value) {
					return
				}
			}
		}
	}
}

func (item savedJSON) children(container byte, name string) iter.Seq[savedJSON] {
	return func(yield func(savedJSON) bool) {
		if len(item.data) == 0 || item.data[0] != container {
			return
		}
		decoder := json.NewDecoder(bytes.NewReader(item.data))
		decoder.Token()
		for first := true; decoder.More(); first = false {
			match := true
			closer, separator := "]", ","
			if container == '{' {
				key, err := decoder.Token()
				if err != nil {
					return
				}
				match = strings.EqualFold(key.(string), name)
				closer, separator = "}", ":"
			}
			offset := decoder.InputOffset()
			var raw json.RawMessage
			if err := decoder.Decode(&raw); err != nil {
				if match && item.partial != nil {
					tail := bytes.TrimLeft(item.data[offset:], " \t\r\n")
					if container == '{' || !first {
						value, ok := bytes.CutPrefix(tail, []byte(separator))
						if !ok {
							return
						}
						tail = bytes.TrimLeft(value, " \t\r\n")
					}
					yield(savedJSON{
						data: tail, offset: item.offset + len(item.data) - len(tail),
						partial: item.partial, closers: closer + item.closers,
					})
				}
				return
			}
			end := int(decoder.InputOffset())
			if item.partial != nil {
				item.partial.end, item.partial.closers = item.offset+end, closer+item.closers
			}
			if match && !yield(savedJSON{data: raw, offset: item.offset + end - len(raw)}) {
				return
			}
		}
	}
}

func (item savedJSON) text() string {
	var text string
	json.Unmarshal(item.data, &text)
	return text
}
