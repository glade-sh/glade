package sema

import "regexp"

// semaBindingBegins are the bytes a declaration can begin behind.
var semaBindingBegins = semaByteSet(";({,}")

// A declaration behind an annotation, from the annotation on. An annotation's
// name can give its last letters to the type, which the engine knows how to do.
var (
	semaAnnotatedSpacedBinding  = regexp.MustCompile(`(?i)\A` + semaBindingDeclarationModifiers + semaSpacedBindingNames)
	semaAnnotatedCompactBinding = regexp.MustCompile(`(?i)\A` + semaBindingDeclarationModifiers + semaCompactBindingNames)
)

var semaBindingModifiers = [...]string{"public", "private", "protected", "global", "static", "final", "transient", "virtual", "abstract", "override", "webservice"}

// semaBindingDeclarations returns what semaBindingDeclaration finds, or, for
// names that need no space before them, semaCompactGenericBindingDeclaration.
func semaBindingDeclarations(s string, spaced bool) (out [][]int) {
	for from := 0; ; {
		at, first, next := semaNextBegin(s, from, semaBindingBegins)
		if at < 0 {
			return out
		}
		var match []int
		if first < len(s) && s[first] == '@' {
			match = semaAnnotatedBindingAt(s, first, spaced)
		} else {
			match = semaModifiedBindingAt(s, first, spaced)
		}
		if match == nil {
			from = next
			continue
		}
		match[0] = at
		out = append(out, match)
		from = match[1]
	}
}

func semaAnnotatedBindingAt(s string, i int, spaced bool) []int {
	pattern := semaAnnotatedCompactBinding
	if spaced {
		pattern = semaAnnotatedSpacedBinding
	}
	match := pattern.FindStringSubmatchIndex(s[i:])
	for j := range match {
		match[j] += i
	}
	return match
}

// semaModifiedBindingAt matches a declaration at i. A modifier is a type if
// nothing else can be: "static x" declares x.
func semaModifiedBindingAt(s string, i int, spaced bool) []int {
	end := semaWordEnd(s, i)
	if end == i {
		return nil
	}
	if after := semaSkipSpace(s, end); after > end {
		for _, modifier := range semaBindingModifiers {
			if len(modifier) == end-i && semaFoldAt(s, i, modifier) {
				if match := semaModifiedBindingAt(s, after, spaced); match != nil {
					return match
				}
				break
			}
		}
	}
	return semaBindingAt(s, i, end, spaced)
}

// semaBindingAt matches the type whose first word is s[i:end], and the name
// behind it.
func semaBindingAt(s string, i, end int, spaced bool) []int {
	for {
		dot := semaSkipSpace(s, end)
		if dot >= len(s) || s[dot] != '.' {
			break
		}
		word := semaSkipSpace(s, dot+1)
		next := semaWordEnd(s, word)
		if next == word {
			return nil
		}
		end = next
	}
	open := semaSkipSpace(s, end)
	if open >= len(s) || s[open] != '<' {
		if !spaced {
			return nil
		}
		return semaBindingNameAt(s, i, end, spaced)
	}
	for j := open + 2; j < len(s) && semaByteKinds[s[j-1]]&semaStopByte == 0; j++ {
		if s[j] == '>' {
			if match := semaBindingNameAt(s, i, j+1, spaced); match != nil {
				return match
			}
		}
	}
	return nil
}

func semaBindingNameAt(s string, i, end int, spaced bool) []int {
	if end+1 < len(s) && s[end] == '[' && s[end+1] == ']' {
		end += 2
	}
	name := semaSkipSpace(s, end)
	nameEnd := semaWordEnd(s, name)
	if nameEnd == name || spaced && name == end {
		return nil
	}
	return []int{0, nameEnd, i, end, name, nameEnd}
}
