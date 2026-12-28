package apexast

import (
	"regexp"
	"slices"
	"strings"

	external "github.com/glade-sh/apex-parser"

	"github.com/glade-sh/glade/internal/diagnostic"
)

// TriggerParts keeps both views of a trigger at the original source offsets.
type TriggerParts struct {
	Statements   string
	MemberSource string
	Members      []Declaration
	Diagnostics  []diagnostic.Diagnostic
}

// TriggerSource belongs to one parse. Consumers get their own declarations.
type TriggerSource struct {
	text  string
	parts TriggerParts
}

func keepTriggerSource(source string, parts TriggerParts) *TriggerSource {
	return &TriggerSource{text: source, parts: parts}
}

// PlainTriggerSource restores a negative result for these exact source bytes.
func PlainTriggerSource(source string) *TriggerSource {
	return keepTriggerSource(source, TriggerParts{Statements: source})
}

// RestoreTriggerSource rebuilds the private parse from snapshot source text.
func RestoreTriggerSource(path, source string) *TriggerSource {
	return keepTriggerSource(source, TriggerMembers(path, source))
}

func (f File) TriggerSource() *TriggerSource { return f.trigger }

func (s *TriggerSource) HasMembers() bool { return s != nil && len(s.parts.Members) > 0 }

func (s *TriggerSource) Parts(path, source string) TriggerParts {
	if s == nil || s.text != source {
		return TriggerMembers(path, source)
	}
	out := s.parts
	out.Members = cloneDeclarations(out.Members)
	out.Diagnostics = slices.Clone(out.Diagnostics)
	for i := range out.Diagnostics {
		d := &out.Diagnostics[i]
		d.Range = copyPosition(d.Range)
		d.NativeLine = copyPosition(d.NativeLine)
		d.SavedCallRange = copyPosition(d.SavedCallRange)
		d.NativePosition = copyPosition(d.NativePosition)
		d.RecoveryAnchor = copyPosition(d.RecoveryAnchor)
	}
	return out
}

func copyPosition[T any](p *T) *T {
	if p == nil {
		return nil
	}
	value := *p
	return &value
}

// TriggerMembers is also used for indexes restored without a parse tree.
func TriggerMembers(path, source string) TriggerParts {
	if strings.HasSuffix(strings.ToLower(path), ".cls") || !mayHaveMembers(source) {
		return TriggerParts{Statements: source}
	}
	observeSource(source)
	p := parserPool.Get().(*Parser)
	defer parserPool.Put(p)
	_, tree := p.parser.ParseSourceIncremental(path, source, nil)
	defer tree.Close()
	return splitTriggerMembers(path, source, tree)
}

var memberWord = regexp.MustCompile(`(?i)\b(class|interface|enum|get|set)\b`)

func mayHaveMembers(source string) bool {
	_, body, ok := strings.Cut(source, "{")
	return ok && strings.Contains(body, "{") && memberWord.MatchString(body)
}

// NATIVE trigger-methods/compile.tsv TmcInner*, TmcClass*, TmcProperty* deploy
// NATIVE types_in_trigger_more/org.tsv Quoted, Actual, Comment tooling
func splitTriggerMembers(path, source string, tree *external.IncrementalTree) TriggerParts {
	unchanged := TriggerParts{Statements: source}
	if !mayHaveMembers(source) {
		return unchanged
	}
	var tokens []annotationSyntaxToken
	tree.VisitTokens(func(start, end int) {
		tokens = append(tokens, annotationSyntaxToken{text: source[start:end], offset: start})
	})
	if len(tokens) < 5 || !strings.EqualFold(tokens[0].text, "trigger") || tokens[len(tokens)-1].text != "}" {
		return unchanged
	}
	var body, start, depth, left int
	var declarations, executable []byte
	for i, token := range tokens {
		switch token.text {
		case "{":
			depth++
			switch depth {
			case 1:
				body, start = i, i+1
			case 2:
				left = i
			}
		case ";":
			if depth == 1 {
				start = i + 1
			}
		case "}":
			depth--
			if depth != 1 {
				continue
			}
			header := tokens[start:left]
			start = i + 1
			if len(header) < 2 || header[len(header)-1].text == ")" {
				continue
			}
			isType := false
			for j, t := range header {
				switch strings.ToLower(t.text) {
				case "class", "interface", "enum":
					isType = j+1 < len(header) && (j == 0 || header[j-1].text != ".")
				}
			}
			if !isType && !triggerPropertyBody(tokens[left+1:i]) {
				continue
			}
			if declarations == nil {
				executable = []byte(source)
				declarations = blankSource(source)
				copy(declarations[tokens[0].offset:], "class")
				copy(declarations[tokens[1].offset:], tokens[1].text)
				declarations[tokens[body].offset], declarations[tokens[len(tokens)-1].offset] = '{', '}'
			}
			first, end := header[0].offset, token.offset+1
			copy(declarations[first:end], source[first:end])
			if !isType {
				// Leave a declaration in place for lexical scope and initialization.
				first = tokens[left].offset
				executable[first] = ';'
				first++
			}
			copy(executable[first:end], blankSource(source[first:end]))
		}
	}
	if declarations == nil || depth != 0 {
		return unchanged
	}
	projection := string(declarations)
	file := ParseSource(path, projection)
	// Report identifier errors after declaration modifiers. Other parser
	// errors leave the original trigger untouched.
	for _, d := range file.Diagnostics {
		if d.Code != "APEXPARSE002" && d.Code != "APEXPARSE003" {
			return unchanged
		}
	}
	if len(file.Declarations) != 1 {
		return unchanged
	}
	var members []Declaration
	for _, member := range file.Declarations[0].Members {
		switch member.Kind {
		case DeclarationClass, DeclarationInterface, DeclarationEnum:
		case DeclarationProperty:
			member.Modifiers = append(member.Modifiers, "static")
		default:
			return unchanged
		}
		members = append(members, member)
	}
	return TriggerParts{Statements: string(executable), MemberSource: projection, Members: members, Diagnostics: file.Diagnostics}
}

func triggerPropertyBody(tokens []annotationSyntaxToken) bool {
	for i, t := range tokens {
		switch strings.ToLower(t.text) {
		case "get", "set":
			return i+1 < len(tokens) && (tokens[i+1].text == ";" || tokens[i+1].text == "{")
		case "{", ";", "=", ",":
			return false
		}
	}
	return false
}
