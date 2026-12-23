package sema

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

type managedPackageReference struct {
	Namespace  string
	TypeName   string
	MemberName string
	// Label is set when TypeName is what follows [System.]Label.<namespace>.
	Label bool
	// start and end bound the dotted name that starts with the namespace.
	start, end int
}

// managedPackageReferences lists the names behind the namespace in source
// whose comments and strings are blanked (maskSavedSource).
func managedPackageReferences(masked []byte, namespace string) []managedPackageReference {
	matches := managedPackageReferencePattern(namespace).FindAllSubmatchIndex(masked, -1)
	out := make([]managedPackageReference, 0, len(matches))
	for _, match := range matches {
		name := string(masked[match[2]:match[3]])
		ref := managedPackageReference{Namespace: namespace, TypeName: name, start: match[0], end: match[3]}
		if dot := strings.LastIndexByte(name, '.'); dot >= 0 {
			ref.TypeName, ref.MemberName = name[:dot], name[dot+1:]
		}
		if before, dotted := previousToken(masked, ref.start); before == "." {
			// Behind a dot the name is a member, unless it follows Label.
			word, at := previousToken(masked, dotted)
			if !strings.EqualFold(word, "Label") {
				continue
			}
			ref.start = at
			if before, dotted = previousToken(masked, at); before == "." {
				word, at = previousToken(masked, dotted)
				if !strings.EqualFold(word, "System") {
					continue
				}
				ref.start = at
				if before, _ = previousToken(masked, at); before == "." {
					continue
				}
			}
			ref.Label = true
		}
		out = append(out, ref)
	}
	return out
}

// managedPackageLabels lists the labels of each loaded artifact by namespace,
// in lower case and without the namespace prefix.
func managedPackageLabels(index typesys.Index) map[string]map[string]bool {
	out := make(map[string]map[string]bool)
	for _, symbol := range index.CodeIntelSymbols {
		if symbol.Kind != "label" || !symbol.Artifact || symbol.Namespace == "" {
			continue
		}
		namespace := strings.ToLower(symbol.Namespace)
		if out[namespace] == nil {
			out[namespace] = make(map[string]bool)
		}
		out[namespace][strings.TrimPrefix(strings.ToLower(symbol.Name), namespace+"__")] = true
	}
	return out
}

// managedPackageScope finds the package references of one source file. It
// blanks the source and collects scopes only for a file that has a candidate.
type managedPackageScope struct {
	analyzer *Analyzer
	index    typesys.Index
	model    *semaTypeMemberView
	file     string
	source   string
	masked   []byte
	// fields holds the name of every field, in lower case.
	fields func() map[string]bool
}

// fieldNames lists the names of the fields and properties of all types.
func fieldNames(index typesys.Index) map[string]bool {
	out := make(map[string]bool)
	for _, typ := range index.Types {
		for _, member := range typ.Members {
			if member.Kind == apexast.DeclarationField || member.Kind == apexast.DeclarationProperty {
				out[strings.ToLower(member.Name)] = true
			}
		}
	}
	return out
}

// mayDeclare tells whether a variable called name can exist in the source: a
// field of some type, or a name in this file that no dot precedes or follows.
// Most files that use a package have neither, and need no scopes.
func (s *managedPackageScope) mayDeclare(name string) bool {
	if s.fields()[strings.ToLower(name)] {
		return true
	}
	for start := 0; start < len(s.masked); start++ {
		if !isApexIdentifierChar(s.masked[start]) {
			continue
		}
		end := start
		for end < len(s.masked) && isApexIdentifierChar(s.masked[end]) {
			end++
		}
		if strings.EqualFold(string(s.masked[start:end]), name) {
			before, _ := previousToken(s.masked, start)
			after, _ := nextToken(s.masked, end)
			if before != "." && after != "." {
				return true
			}
		}
		start = end
	}
	return false
}

func (s *managedPackageScope) references(namespace string) []managedPackageReference {
	if !managedPackageReferencePattern(namespace).MatchString(s.source) {
		return nil
	}
	if s.masked == nil {
		s.masked = maskSavedSource(s.source)
	}
	declared := make(map[string]bool)
	return slices.DeleteFunc(managedPackageReferences(s.masked, namespace), func(ref managedPackageReference) bool {
		if s.model == nil || !ref.Label && managedReferenceNamesType(s.masked, ref.start, ref.end) {
			return false
		}
		first := ref.start
		for first < len(s.masked) && isApexIdentifierChar(s.masked[first]) {
			first++
		}
		name := string(s.masked[ref.start:first])
		possible, known := declared[name]
		if !known {
			possible = s.mayDeclare(name)
			declared[name] = possible
		}
		return possible && s.variableAt(name, ref.start)
	})
}

// variableAt tells whether name is a local, parameter or field at pos.
func (s *managedPackageScope) variableAt(name string, pos int) bool {
	inside := func(r *diagnostic.Range) bool {
		return r != nil && r.Start.Offset <= pos && pos < r.End.Offset
	}
	var owner typesys.TypeSymbol
	for _, typ := range s.index.Types {
		if typ.File == s.file && !typ.Dependency && inside(&typ.Range) &&
			(owner.File == "" || typ.Range.End.Offset-typ.Range.Start.Offset < owner.Range.End.Offset-owner.Range.Start.Offset) {
			owner = typ
		}
	}
	if owner.File == "" {
		return false
	}
	var member typesys.MemberSymbol
	bodyRange := (*diagnostic.Range)(nil)
	for _, candidate := range owner.Members {
		if inside(candidate.BodyRange) {
			member, bodyRange = candidate, candidate.BodyRange
			break
		}
		for _, accessor := range candidate.Accessors {
			if !inside(accessor.BodyRange) {
				continue
			}
			member, bodyRange = candidate, accessor.BodyRange
			if strings.EqualFold(accessor.Kind, "set") {
				member.Parameters = []apexast.Parameter{{Name: "value", Type: candidate.Type}}
			}
		}
	}
	model := s.model
	if semaSourceUnitHasDuplicate(model, owner) {
		model = semaModelWithCurrentType(model, owner)
	}
	base := semaBodyBaseScope(owner, member, model)
	if body, offset, ok := semaBodyFromRange(s.source, bodyRange); ok {
		scopes, _ := s.analyzer.collectBodyScopes(owner, member, body, offset, s.source, base, model)
		if _, visible := scopes.visibleAt(name, pos-offset); visible {
			return true
		}
	} else if _, visible := base[normalizeName(name)]; visible {
		return true
	}
	// An inner class also sees the static fields of its outer class.
	for outer := owner.Name; strings.Contains(outer, "."); {
		outer = outer[:strings.LastIndexByte(outer, '.')]
		if field, ok := semaResolveField(model, outer, name, make(map[string]bool)); ok && hasModifier(field.member.Modifiers, "static") {
			return true
		}
	}
	return false
}

// managedReferenceNamesType tells whether the dotted name that covers
// masked[start:end] stands where only a type can stand. A variable with the
// name of the namespace does not hide it there.
func managedReferenceNamesType(masked []byte, start, end int) bool {
	for end < len(masked) && (isApexIdentifierChar(masked[end]) || masked[end] == '.') {
		end++
	}
	name := string(masked[start:end])
	if strings.EqualFold(name[strings.LastIndexByte(name, '.')+1:], "class") {
		return true
	}
	before, at := previousToken(masked, start)
	after, next := nextToken(masked, end)
	switch strings.ToLower(before) {
	case "new", "instanceof", "extends", "implements":
		return true
	case ":", "upsert", "merge":
		return false // A query bind, or the first operand of two.
	}
	if isApexIdentifierChar(after[0]) {
		return !strings.EqualFold(after, "instanceof") // The type of a declaration.
	}
	switch after {
	case "[":
		closing, _ := nextToken(masked, next)
		return closing == "]"
	case ")":
		if before != "(" {
			return false
		}
		operand, _ := nextToken(masked, next)
		if operand != "(" && !isApexIdentifierChar(operand[0]) || strings.EqualFold(operand, "instanceof") {
			return false
		}
		switch keyword, _ := previousToken(masked, at); strings.ToLower(keyword) {
		case "if", "while", ":":
			return false
		}
		return true // A cast.
	case ">", ",", "{":
		return managedReferenceInTypeList(masked, start)
	}
	return false
}

// managedReferenceInTypeList tells whether the name at start is a type
// argument or an entry of an implements clause.
func managedReferenceInTypeList(masked []byte, start int) bool {
	depth := 0
	for {
		token, at := previousToken(masked, start)
		switch lower := strings.ToLower(token); {
		case token == ">":
			depth++
		case token == "<" && depth > 0:
			depth--
		case token == "<":
			switch name, _ := previousToken(masked, at); strings.ToLower(name) {
			case "list", "set", "map", "iterable", "iterator", "batchable":
				return true
			}
			return false
		case lower == "implements" || lower == "extends":
			return true
		case token != "," && token != "." && !isApexIdentifierChar(token[0]):
			return false
		}
		start = at
	}
}

// previousToken gives the word or the character that ends before at, and
// where it starts. At the start of the source it gives a space.
func previousToken(masked []byte, at int) (string, int) {
	for at > 0 && isWhitespace(masked[at-1]) {
		at--
	}
	if at == 0 {
		return " ", 0
	}
	start := at - 1
	if isApexIdentifierChar(masked[start]) {
		for start > 0 && isApexIdentifierChar(masked[start-1]) {
			start--
		}
	}
	return string(masked[start:at]), start
}

// nextToken gives the word or the character that starts at or after at, and
// where it ends. At the end of the source it gives a space.
func nextToken(masked []byte, at int) (string, int) {
	for at < len(masked) && isWhitespace(masked[at]) {
		at++
	}
	if at >= len(masked) {
		return " ", at
	}
	end := at + 1
	if isApexIdentifierChar(masked[at]) {
		for end < len(masked) && isApexIdentifierChar(masked[end]) {
			end++
		}
	}
	return string(masked[at:end]), end
}
