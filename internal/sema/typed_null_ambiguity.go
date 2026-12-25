package sema

import "strings"

// onlyUntypedNulls reports a call with the literal null alone. The captured
// rows (overload_declared_type, nullList to nullIter) reject it against any two
// signatures, collections and equal return types included.
func onlyUntypedNulls(argTypes []string) bool {
	for _, argType := range argTypes {
		if !strings.EqualFold(argType, "null") {
			return false
		}
	}
	return len(argTypes) != 0
}

func capturedCollectionOverloadBase(candidates []resolvedMember) string {
	if len(candidates) != 3 {
		return ""
	}
	base := ""
	seen := map[string]bool{}
	for _, candidate := range candidates {
		if len(candidate.member.Parameters) != 1 {
			return ""
		}
		param := semaCanonicalAssignableType(candidate.member.Parameters[0].Type)
		current, args := semaGenericBaseAndArgs(param)
		current = normalizeName(current)
		if base != "" && base != current {
			return ""
		}
		base = current
		switch base {
		case "list", "set":
			if len(args) != 1 {
				return ""
			}
		case "map":
			if len(args) != 2 || !strings.EqualFold(args[0], "String") {
				return ""
			}
		default:
			return ""
		}
		seen[normalizeName(args[len(args)-1])] = true
	}
	if len(seen) == 3 && seen["string"] && seen["object"] && seen["id"] {
		return base
	}
	return ""
}
