package dwgo

import (
	"regexp"
	"strings"
)

type yamlWriter struct {
	*jsonValueWriter
}

func writeYAML(out *limitedOutput, v value) error {
	w := yamlWriter{&jsonValueWriter{out: out}}
	if err := w.put("%YAML 1.2\n---\n"); err != nil {
		return err
	}
	return w.node(v, 0)
}

func (w yamlWriter) node(v value, depth int) error {
	w.nodes++
	if depth > maxDepth || w.nodes > maxNodes {
		return outputLimit()
	}
	switch {
	case evalIsList(v):
		if len(v.items) == 0 {
			return w.put("[]")
		}
		for i, item := range v.items {
			if err := w.entry(i, depth, "", item, true); err != nil {
				return err
			}
		}
	case evalIsObject(v):
		if len(v.fields) == 0 {
			return w.put("{}")
		}
		for i, f := range v.fields {
			if err := w.entry(i, depth, f.name, f.value, false); err != nil {
				return err
			}
		}
	case v.kind == "string" || v.kind == "key":
		if !strings.Contains(v.text, "\n") {
			return w.text(v.text)
		}
		// YAML infers block indentation from the first nonempty line.
		if v.text[0] == ' ' || v.text[0] == '\t' || strings.HasSuffix(v.text, "\n\n") ||
			strings.IndexFunc(v.text, func(r rune) bool { return r < 32 && r != '\n' && r != '\t' }) >= 0 {
			return w.quoted(v.text)
		}
		style := "|-"
		if strings.HasSuffix(v.text, "\n") {
			style = "|"
		}
		if err := w.put(style); err != nil {
			return err
		}
		indent := strings.Repeat("  ", max(1, depth))
		for line := range strings.SplitSeq(v.text, "\n") {
			if err := w.put("\n"); err != nil {
				return err
			}
			if line != "" {
				if err := w.put(indent); err != nil {
					return err
				}
				if err := w.put(line); err != nil {
					return err
				}
			}
		}
	case v.kind == "boolean" || v.kind == "null" || evalIsNumber(v):
		return w.write(v, depth)
	default:
		return gapf("unsupported YAML scalar %s", v.kind)
	}
	return nil
}

func (w yamlWriter) entry(i, depth int, name string, v value, sequence bool) error {
	if i > 0 {
		if err := w.put("\n" + strings.Repeat("  ", depth)); err != nil {
			return err
		}
	}
	prefix := "-"
	if !sequence {
		if err := w.text(name); err != nil {
			return err
		}
		prefix = ":"
	}
	space := " "
	if evalIsObject(v) || evalIsList(v) {
		space = "\n" + strings.Repeat("  ", depth+1)
	}
	if err := w.put(prefix + space); err != nil {
		return err
	}
	return w.node(v, depth+1)
}

var yamlReserved = regexp.MustCompile(`(?i)^(true|false|null|~|[-+]?\.(nan|inf)|[-+]?0[ox][0-9a-f]+)$`)

func (w yamlWriter) text(s string) error {
	if s == "" || strings.TrimSpace(s) != s || strings.ContainsAny(s, "\n\r\t") || strings.ContainsAny(s[:1], "#&*!|>'\"%@{}[],`"+"?") ||
		strings.HasPrefix(s, "- ") || s == "-" || strings.HasPrefix(s, "---") || strings.HasPrefix(s, "...") ||
		strings.Contains(s, ": ") || strings.HasSuffix(s, ":") || strings.Contains(s, " #") || strings.IndexFunc(s, func(r rune) bool { return r < 32 }) >= 0 || yamlReserved.MatchString(s) || evalNumberSyntax.MatchString(s) {
		return w.quoted(s)
	}
	return w.put(s)
}
