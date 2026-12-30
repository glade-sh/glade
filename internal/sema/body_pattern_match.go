package sema

import "strings"

// The patterns the body checks run over every method body, matched by hand. The
// regexp engine backtracks through a body byte by byte; every one of these
// patterns can go only one way at each byte, but for the closing bracket of
// type arguments and the optional final or transient. Each function returns
// what the pattern named in its comment returns, and the tests compare the two.
//
// A case-insensitive pattern also matches the long s and the Kelvin sign.
// Text that holds one of them is left to the pattern itself.

const (
	semaWordByte  = 1 << iota // [A-Za-z0-9_]
	semaFirstByte             // [A-Za-z_]
	semaSpaceByte             // \s
	semaStopByte              // [;=(){}], which no type argument contains
)

var semaByteKinds = func() (kinds [256]uint8) {
	for c := range kinds {
		switch b := byte(c); {
		case b >= 'A' && b <= 'Z', b >= 'a' && b <= 'z', b == '_':
			kinds[c] = semaWordByte | semaFirstByte
		case b >= '0' && b <= '9':
			kinds[c] = semaWordByte
		case isWhitespace(b):
			kinds[c] = semaSpaceByte
		case strings.IndexByte(";=(){}", b) >= 0:
			kinds[c] = semaStopByte
		}
	}
	return kinds
}()

func semaIsByte(s string, i int, kind uint8) bool {
	return i < len(s) && semaByteKinds[s[i]]&kind != 0
}

// semaOddFold reports text a case-insensitive pattern reads differently.
func semaOddFold(s string) bool {
	return strings.Contains(s, "\u017f") || strings.Contains(s, "\u212a")
}

func semaSkipSpace(s string, i int) int {
	for i < len(s) && semaByteKinds[s[i]]&semaSpaceByte != 0 {
		i++
	}
	return i
}

// semaWordEnd returns the end of [A-Za-z_][A-Za-z0-9_]* at i, or i.
func semaWordEnd(s string, i int) int {
	if !semaIsByte(s, i, semaFirstByte) {
		return i
	}
	for i++; i < len(s) && semaByteKinds[s[i]]&semaWordByte != 0; i++ {
	}
	return i
}

// semaTypeNameEnd returns the end of [A-Za-z_][A-Za-z0-9_.]* at i, or i.
func semaTypeNameEnd(s string, i int) int {
	if !semaIsByte(s, i, semaFirstByte) {
		return i
	}
	for i++; i < len(s) && (s[i] == '.' || semaByteKinds[s[i]]&semaWordByte != 0); i++ {
	}
	return i
}

// semaBracketsEnd returns the end of (?:\s*\[\s*\])* at i.
func semaBracketsEnd(s string, i int) int {
	for {
		open := semaSkipSpace(s, i)
		if open >= len(s) || s[open] != '[' {
			return i
		}
		closing := semaSkipSpace(s, open+1)
		if closing >= len(s) || s[closing] != ']' {
			return i
		}
		i = closing + 1
	}
}

// semaFoldAt reports whether lower, in ASCII letters, stands at i in any case.
func semaFoldAt(s string, i int, lower string) bool {
	if len(s)-i < len(lower) {
		return false
	}
	for j := 0; j < len(lower); j++ {
		c := s[i+j]
		if c >= 'A' && c <= 'Z' {
			c |= 0x20
		}
		if c != lower[j] {
			return false
		}
	}
	return true
}

// semaArgumentEnds calls try with the end of \s*<[^;=(){}]+> at i, the longest
// first, until try accepts one.
func semaArgumentEnds(s string, i int, try func(end int) bool) bool {
	open := semaSkipSpace(s, i)
	if open >= len(s) || s[open] != '<' {
		return false
	}
	stop := open + 1
	for stop < len(s) && semaByteKinds[s[stop]]&semaStopByte == 0 {
		stop++
	}
	for end := stop; end > open+2; end-- {
		if s[end-1] == '>' && try(end) {
			return true
		}
	}
	return false
}

// semaDeclaration is a type and the name after it.
type semaDeclaration struct{ typeStart, typeEnd, nameStart, nameEnd, end int }

// semaDeclarationAt matches, at i,
// ([A-Za-z_][A-Za-z0-9_.]*(?:\s*<[^;=(){}]+>)?(?:\s*\[\s*\])*)\s+([A-Za-z_][A-Za-z0-9_]*)\s*
// and one of the closing bytes.
func semaDeclarationAt(s string, i int, closing string) (d semaDeclaration, ok bool) {
	name := semaTypeNameEnd(s, i)
	if name == i {
		return d, false
	}
	named := func(typeEnd int) bool {
		typeEnd = semaBracketsEnd(s, typeEnd)
		nameStart := semaSkipSpace(s, typeEnd)
		nameEnd := semaWordEnd(s, nameStart)
		if nameStart == typeEnd || nameEnd == nameStart {
			return false
		}
		last := semaSkipSpace(s, nameEnd)
		if last >= len(s) || strings.IndexByte(closing, s[last]) < 0 {
			return false
		}
		d = semaDeclaration{i, typeEnd, nameStart, nameEnd, last + 1}
		return true
	}
	return d, semaArgumentEnds(s, name, named) || named(name)
}

// semaAfterModifier returns the end of (?i:final|transient)\s+ at i, or -1.
func semaAfterModifier(s string, i int) int {
	for _, modifier := range [...]string{"final", "transient"} {
		if semaFoldAt(s, i, modifier) {
			after := i + len(modifier)
			if next := semaSkipSpace(s, after); next > after {
				return next
			}
		}
	}
	return -1
}

// semaModifiedAt is match behind an optional modifier.
func semaModifiedAt(s string, i int, match func(s string, i int) (semaDeclaration, bool)) (semaDeclaration, bool) {
	if !semaIsByte(s, i, semaFirstByte) {
		return semaDeclaration{}, false
	}
	if c := s[i] | 0x20; c == 'f' || c == 't' {
		if after := semaAfterModifier(s, i); after >= 0 {
			if d, ok := match(s, after); ok {
				return d, true
			}
		}
	}
	return match(s, i)
}

// semaStatementBegins are the bytes a statement can begin behind. A match takes
// that byte in.
var (
	semaStatementBegins = semaByteSet("\n;{}")
	semaLineBegins      = semaByteSet("\n;")
)

func semaByteSet(members string) *[256]bool {
	var set [256]bool
	for i := 0; i < len(members); i++ {
		set[members[i]] = true
	}
	return &set
}

// semaNextBegin finds the first place at or after from where
// (?m)(?:^|[begins])\s* matches, and the first byte behind the spaces. next is
// where to look if nothing matches there: no place between gives another byte.
func semaNextBegin(s string, from int, begins *[256]bool) (at, first, next int) {
	for i := from; i < len(s); i++ {
		if begins[s[i]] {
			first = semaSkipSpace(s, i+1)
		} else if i == 0 || s[i-1] == '\n' {
			first = semaSkipSpace(s, i)
		} else {
			continue
		}
		if first < len(s) && !begins[s[first]] {
			return i, first, first + 1
		}
		return i, first, first
	}
	return -1, -1, -1
}

// semaNextLine is semaNextBegin for (?m)^\s*.
func semaNextLine(s string, from int) (at, first, next int) {
	if from > 0 && s[from-1] != '\n' {
		line := strings.IndexByte(s[from:], '\n')
		if line < 0 {
			return -1, -1, -1
		}
		from += line + 1
	}
	if from >= len(s) {
		return -1, -1, -1
	}
	first = semaSkipSpace(s, from)
	return from, first, min(first+1, len(s))
}

func semaLocalDeclarationAt(s string, i int) (semaDeclaration, bool) {
	return semaDeclarationAt(s, i, ",=;")
}

// localDeclPattern, the first match only. The caller asks semaOddFold.
func semaFirstLocalDecl(s string) []int {
	for from := 0; ; {
		at, first, next := semaNextBegin(s, from, semaStatementBegins)
		if at < 0 {
			return nil
		}
		if d, ok := semaModifiedAt(s, first, semaLocalDeclarationAt); ok {
			return d.match(at)
		}
		from = next
	}
}

func (d semaDeclaration) match(at int) []int {
	return []int{at, d.end, d.typeStart, d.typeEnd, d.nameStart, d.nameEnd}
}

// lineLocalDeclPattern
func semaLineLocalDecls(s string) (out [][]int) {
	for from := 0; ; {
		at, first, next := semaNextLine(s, from)
		if at < 0 {
			return out
		}
		if d, ok := semaModifiedAt(s, first, semaLocalDeclarationAt); ok {
			out = append(out, d.match(at))
			next = d.end
		}
		from = next
	}
}

// wrappedLocalDeclPattern
func semaWrappedLocalDecls(s string) (out [][]int) {
	wrapped := func(s string, i int) (d semaDeclaration, ok bool) {
		line := i
		for line < len(s) && s[line] != '\n' && semaByteKinds[s[line]]&semaStopByte == 0 {
			line++
		}
		if line < i+2 || line >= len(s) || s[line] != '\n' || !semaIsByte(s, i, semaFirstByte) {
			return d, false
		}
		nameStart := semaSkipSpace(s, line+1)
		nameEnd := semaWordEnd(s, nameStart)
		last := semaSkipSpace(s, nameEnd)
		if nameStart == line+1 || nameEnd == nameStart || last >= len(s) || s[last] != '=' {
			return d, false
		}
		return semaDeclaration{i, line, nameStart, nameEnd, last + 1}, true
	}
	for from := 0; ; {
		at, first, next := semaNextLine(s, from)
		if at < 0 {
			return out
		}
		if d, ok := semaModifiedAt(s, first, wrapped); ok {
			out = append(out, d.match(at))
			next = d.end
		}
		from = next
	}
}

// noSpaceGenericLocalDeclPattern
func semaNoSpaceGenericLocalDecls(s string) (out [][]int) {
	unspaced := func(s string, i int) (d semaDeclaration, ok bool) {
		typeName := semaTypeNameEnd(s, i)
		if typeName == i {
			return d, false
		}
		named := func(typeEnd int) bool {
			nameEnd := semaWordEnd(s, typeEnd)
			last := semaSkipSpace(s, nameEnd)
			if nameEnd == typeEnd || last >= len(s) || s[last] != ',' && s[last] != '=' && s[last] != ';' {
				return false
			}
			d = semaDeclaration{i, typeEnd, typeEnd, nameEnd, last + 1}
			return true
		}
		if semaArgumentEnds(s, typeName, named) {
			return d, true
		}
		brackets := semaBracketsEnd(s, typeName)
		ok = brackets > typeName && named(brackets)
		return d, ok
	}
	for from := 0; ; {
		at, first, next := semaNextBegin(s, from, semaLineBegins)
		if at < 0 {
			return out
		}
		if d, ok := semaModifiedAt(s, first, unspaced); ok {
			out = append(out, d.match(at))
			next = d.end
		}
		from = next
	}
}

// assignmentPattern
func semaAssignments(s string) (out [][]int) {
	for from := 0; ; {
		at, first, next := semaNextBegin(s, from, semaStatementBegins)
		if at < 0 {
			return out
		}
		if end := semaWordEnd(s, first); end > first && semaIsByte(s, end, semaSpaceByte) && end+1 < len(s) && s[end+1] == '=' {
			out = append(out, []int{at, end + 2, first, end})
			next = end + 2
		}
		from = next
	}
}

// returnPattern. Its ^ is the begin of the text, not of a line.
func semaReturns(s string) (out [][]int) {
	for i := 0; i < len(s); {
		if i > 0 && !semaStatementBegins[s[i]] {
			i++
			continue
		}
		first := semaSkipSpace(s, i)
		if semaStatementBegins[s[i]] {
			first = semaSkipSpace(s, i+1)
		}
		match := semaReturnAt(s, i, first)
		if match == nil {
			// Behind the spaces stands the only other candidate.
			i = max(first, i+1)
			continue
		}
		out = append(out, match)
		i = match[1]
	}
	return out
}

func semaReturnAt(s string, at, first int) []int {
	if !semaFoldAt(s, first, "return") {
		return nil
	}
	after := first + len("return")
	value := semaSkipSpace(s, after)
	if value >= len(s) {
		return nil
	}
	if s[value] == ';' {
		return []int{at, value + 1, -1, -1, -1, -1}
	}
	if value == after && s[value] != '(' {
		return nil
	}
	end := strings.IndexByte(s[value+1:], ';')
	if end < 0 {
		return nil
	}
	end += value + 1
	if value > after {
		return []int{at, end + 1, value, end, -1, -1}
	}
	if end == value+1 {
		return nil
	}
	return []int{at, end + 1, -1, -1, value, end}
}

// semaNextWord finds the first \b[A-Za-z_] at or after from.
func semaNextWord(s string, from int) int {
	for i := from; i < len(s); i++ {
		if semaByteKinds[s[i]]&semaWordByte == 0 {
			continue
		}
		if semaByteKinds[s[i]]&semaFirstByte != 0 && (i == 0 || semaByteKinds[s[i-1]]&semaWordByte == 0) {
			return i
		}
		for i+1 < len(s) && semaByteKinds[s[i+1]]&semaWordByte != 0 {
			i++
		}
	}
	return -1
}

// dottedAssignmentPattern
func semaDottedAssignments(s string) (out [][]int) {
	for i := semaNextWord(s, 0); i >= 0; {
		end := semaWordEnd(s, i)
		if end < len(s) && s[end] == '.' {
			if last := semaWordEnd(s, end+1); last > end+1 && semaIsByte(s, last, semaSpaceByte) && last+1 < len(s) && s[last+1] == '=' {
				out = append(out, []int{i, last + 2, i, end, end + 1, last})
				end = last + 2
			}
		}
		i = semaNextWord(s, end)
	}
	return out
}

// callPattern
func semaCalls(s string) (out [][]int) {
	for i := semaNextWord(s, 0); i >= 0; {
		end := semaPathEnd(s, i)
		if open := semaSkipSpace(s, end); open < len(s) && s[open] == '(' {
			out = append(out, []int{i, open + 1, i, end})
			end = open + 1
		}
		i = semaNextWord(s, end)
	}
	return out
}

// semaPathEnd returns the end of the words joined by dots at i.
func semaPathEnd(s string, i int) int {
	end := semaWordEnd(s, i)
	for end < len(s) && s[end] == '.' {
		next := semaWordEnd(s, end+1)
		if next == end+1 {
			break
		}
		end = next
	}
	return end
}

// semaKeywords visits every place behind \b and lower, in any case, and goes
// on where visit tells it to. visit gets the end of the keyword.
func semaKeywords(s, lower string, visit func(at, end int) int) {
	for i := 0; i+len(lower) <= len(s); {
		if s[i]|0x20 != lower[0] || i > 0 && semaByteKinds[s[i-1]]&semaWordByte != 0 || !semaFoldAt(s, i, lower) {
			i++
			continue
		}
		i = max(visit(i, i+len(lower)), i+1)
	}
}

// constructorPattern
func semaConstructors(s string) (out [][]int) {
	if semaOddFold(s) {
		return constructorPattern.FindAllStringSubmatchIndex(s, -1)
	}
	semaKeywords(s, "new", func(at, end int) int {
		start := semaSkipSpace(s, end)
		name := semaTypeNameEnd(s, start)
		if start == end || name == start {
			return 0
		}
		next := 0
		opened := func(typeEnd int) bool {
			open := semaSkipSpace(s, typeEnd)
			if open >= len(s) || s[open] != '(' {
				return false
			}
			out = append(out, []int{at, open + 1, start, typeEnd})
			next = open + 1
			return true
		}
		_ = semaArgumentEnds(s, name, opened) || opened(name)
		return next
	})
	return out
}

// semaOpened returns the byte behind \s*\(\s* at i, or -1.
func semaOpened(s string, i int) int {
	open := semaSkipSpace(s, i)
	if open >= len(s) || s[open] != '(' {
		return -1
	}
	return semaSkipSpace(s, open+1)
}

// forHeaderPattern
func semaForHeaders(s string) (out [][]int) {
	semaKeywords(s, "for", func(at, end int) int {
		open := semaSkipSpace(s, end)
		if open >= len(s) || s[open] != '(' {
			return 0
		}
		out = append(out, []int{at, open + 1})
		return open + 1
	})
	return out
}

// enhancedForLocalPattern
func semaEnhancedForLocals(s string) (out [][]int) {
	if semaOddFold(s) {
		return enhancedForLocalPattern.FindAllStringSubmatchIndex(s, -1)
	}
	semaKeywords(s, "for", func(at, end int) int {
		first := semaOpened(s, end)
		if first < 0 {
			return 0
		}
		var d semaDeclaration
		ok := false
		if semaFoldAt(s, first, "final") {
			if after := semaSkipSpace(s, first+len("final")); after > first+len("final") {
				d, ok = semaDeclarationAt(s, after, ":")
			}
		}
		if !ok {
			d, ok = semaDeclarationAt(s, first, ":")
		}
		if !ok {
			return 0
		}
		out = append(out, d.match(at))
		return d.end
	})
	return out
}

// catchLocalPattern
func semaCatchLocals(s string) (out [][]int) {
	if semaOddFold(s) {
		return catchLocalPattern.FindAllStringSubmatchIndex(s, -1)
	}
	semaKeywords(s, "catch", func(at, end int) int {
		first := semaOpened(s, end)
		if first < 0 {
			return 0
		}
		types := semaTypeNameEnd(s, first)
		if types == first {
			return 0
		}
		for {
			bar := semaSkipSpace(s, types)
			if bar >= len(s) || s[bar] != '|' {
				break
			}
			start := semaSkipSpace(s, bar+1)
			next := semaTypeNameEnd(s, start)
			if next == start {
				break
			}
			types = next
		}
		nameStart := semaSkipSpace(s, types)
		nameEnd := semaWordEnd(s, nameStart)
		last := semaSkipSpace(s, nameEnd)
		if nameStart == types || nameEnd == nameStart || last >= len(s) || s[last] != ')' {
			return 0
		}
		out = append(out, []int{at, last + 1, first, types, nameStart, nameEnd})
		return last + 1
	})
	return out
}

// typeIdentifierPattern, all matches.
func semaEachTypeIdentifier(s string, visit func(name string)) {
	for i := 0; i < len(s); {
		if semaByteKinds[s[i]]&semaFirstByte == 0 {
			i++
			continue
		}
		end := semaPathEnd(s, i)
		visit(s[i:end])
		i = end
	}
}

// simpleIdentifierPattern
func semaSimpleIdentifier(s string) bool {
	return s != "" && semaWordEnd(s, 0) == len(s)
}

// typeReferencePattern
func semaTypeReference(s string) bool {
	name := semaTypeNameEnd(s, 0)
	if name == 0 {
		return false
	}
	whole := func(end int) bool { return semaBracketsEnd(s, end) == len(s) }
	return name == len(s) || whole(name) || semaArgumentEnds(s, name, whole)
}

func semaDigitsEnd(s string, i int) int {
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return i
}

// intLiteralPattern
func semaIntLiteral(s string) bool {
	s = strings.TrimPrefix(s, "-")
	return s != "" && semaDigitsEnd(s, 0) == len(s)
}

// decimalLiteralPattern
func semaDecimalLiteral(s string) bool {
	s = strings.TrimPrefix(s, "-")
	point := semaDigitsEnd(s, 0)
	return len(s) > 1 && point < len(s) && s[point] == '.' && semaDigitsEnd(s, point+1) == len(s)
}

// newExprPattern cannot match a text that does not begin with "new".
func semaNewExpr(s string) []string {
	if !semaFoldAt(s, 0, "new") || !semaIsByte(s, len("new"), semaSpaceByte) {
		return nil
	}
	return newExprPattern.FindStringSubmatch(s)
}

// semaConstruction is semaNewExpr for a text that is one construction. The
// pattern also takes two of them with an operator between, as in
// new List<A>{ a } == new List<A>{ b }.
// NATIVE internal/apextest/testdata/conformance/typed_equals_versions/org.tsv istest 49.0, 50.0, 62.0, 68.0
func semaConstruction(s string) []string {
	match := semaNewExpr(s)
	if len(match) != 2 || !strings.HasSuffix(strings.TrimSpace(s), "}") {
		return match
	}
	depth := 0
	for i := strings.IndexByte(s, '{'); i < len(s); i++ {
		switch s[i] {
		case '\'':
			i = skipSemaString(s, i)
		case '/':
			if end, ok := skipSemaComment(s, i); ok {
				i = end
			}
		case '{':
			depth++
		case '}':
			if depth--; depth == 0 && strings.TrimSpace(s[i+1:]) != "" {
				return nil
			}
		}
	}
	return match
}
