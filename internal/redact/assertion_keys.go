package redact

import (
	"encoding/json"
	"strconv"
	"strings"
)

// AssertionKeys masks registered secrets used as JSON member names in an
// assertion. Share aliases across objects so expected and actual maps can
// still be compared, even when several keys mask to the same name.
func (r Redactor) AssertionKeys(message string) string {
	var out strings.Builder
	last := 0
	r.VisitAssertionKeyReplacements(message, func(start, end int, replacement string) {
		out.WriteString(message[last:start])
		out.WriteString(replacement)
		last = end
	})
	if last == 0 {
		return message
	}
	out.WriteString(message[last:])
	return out.String()
}

// VisitAssertionKeyReplacements visits the changed JSON key contents in byte
// order. The offsets exclude the surrounding quotes.
func (r Redactor) VisitAssertionKeyReplacements(message string, visit func(start, end int, replacement string)) {
	if len(r.exact) == 0 {
		return
	}
	members := assertionMembers(message)
	used := make(map[string]bool)
	for _, m := range members {
		used[m.name] = true
	}

	aliases := make(map[string]string)
	nextSuffix := make(map[string]int)
	for _, m := range members {
		alias, ok := aliases[m.name]
		if !ok {
			spans := r.spans(m.name)
			if len(spans) == 0 {
				continue
			}
			base := maskSpans(m.name, spans)
			alias = base
			for used[alias] {
				nextSuffix[base]++
				alias = base + "#" + strconv.Itoa(nextSuffix[base])
			}
			used[alias] = true
			aliases[m.name] = alias
		}
		encoded, _ := json.Marshal(alias)
		visit(m.start+1, m.end-1, string(encoded[1:len(encoded)-1]))
	}
}

type assertionMember struct {
	textSpan
	name string
}

// Prose may precede or separate the JSON objects. Decode each whole object
// before scanning its quoted strings so a colon in prose is not a member.
func assertionMembers(message string) []assertionMember {
	var members []assertionMember
	for pos := 0; pos < len(message); {
		offset := strings.IndexByte(message[pos:], '{')
		if offset < 0 {
			break
		}
		start := pos + offset
		dec := json.NewDecoder(strings.NewReader(message[start:]))
		var object json.RawMessage
		if err := dec.Decode(&object); err != nil {
			pos = start + 1
			continue
		}
		pos = start + len(object)
		for i := 0; i < len(object); {
			offset := strings.IndexByte(message[start+i:pos], '"')
			if offset < 0 {
				break
			}
			i += offset
			end := i + jsonString.FindIndex(object[i:])[1]
			next := strings.TrimLeft(message[start+end:pos], " \r\t\n")
			if strings.HasPrefix(next, ":") {
				var name string
				json.Unmarshal(object[i:end], &name) // object is valid JSON.
				members = append(members, assertionMember{textSpan{start + i, start + end}, name})
			}
			i = end
		}
	}
	return members
}
