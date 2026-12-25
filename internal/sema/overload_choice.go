package sema

import (
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/overload"
	"github.com/glade-sh/glade/internal/typesys"
)

// chooseResolvedMember asks package overload, as the runtime does, which
// declaration a call binds to. Candidates are listed from the class of the
// call outwards.
func chooseResolvedMember(candidates []resolvedMember, argTypes []string, model *semaTypeMemberView, memo *semaRelationMemo) overload.Choice {
	listed := make([]overload.Candidate, len(candidates))
	scope, depth := 0, 0
	for i, candidate := range candidates {
		if i > 0 && !strings.EqualFold(candidate.owner, candidates[i-1].owner) {
			first := i - 1
			for first > 0 && listed[first-1].Scope == scope {
				first--
			}
			if semaIsSubclass(model, candidate.owner, candidates[first].owner) {
				return overload.Choice{Outcome: overload.Unknown, Index: -1} // not listed from the inside out
			}
			if candidate.enclosingBlock || !semaInheritsFrom(model, candidates[first].owner, candidate.owner) {
				scope, depth = scope+1, -1
			}
			depth++
		}
		listed[i] = semaOverloadCandidate(candidate.member)
		listed[i].Scope, listed[i].Depth = scope, depth
		listed[i].Platform = semaPlatformBacked(model, candidate.owner)
	}
	return overload.Choose(listed, semaOverloadArgs(argTypes), semaOverloadTypes{model, memo})
}

// hiddenClosestMember refuses a call whose closest method is private or
// protected elsewhere, although another one is visible (overload_inherited_set,
// privateOutside, protectedOutside, OvPriThis and OvPriPlain).
func hiddenClosestMember(d diagnostic.Diagnostic, target resolvedMember, candidates []resolvedMember, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	if len(candidates) < 2 || hasModifier(target.member.Modifiers, "static") || semaPlatformBacked(model, target.owner) {
		return d, false
	}
	params := make([]string, len(target.member.Parameters))
	for i, param := range target.member.Parameters {
		params[i] = param.Type
	}
	d.NativeMessage = "Method is not visible: " + target.member.Type + " " + target.owner + "." + target.member.Name + "(" + strings.Join(params, ", ") + ")"
	return d, true
}

func semaInheritsFrom(model *semaTypeMemberView, typeName, ancestor string) bool {
	return semaIsSubclass(model, typeName, ancestor) || semaTypeMatches(model, typeName, ancestor, make(map[string]bool))
}

func semaPlatformBacked(model *semaTypeMemberView, owner string) bool {
	members, _, ok := semaLookupTypeMembers(model, owner)
	return ok && (members.dependency || members.sobject || members.platform)
}

func semaOverloadCandidate(member typesys.MemberSymbol) overload.Candidate {
	params := make([]string, len(member.Parameters))
	for i, param := range member.Parameters {
		params[i] = param.Type
	}
	return overload.Candidate{Params: params, Static: hasModifier(member.Modifiers, "static")}
}

// semaOverloadArgs gives a dynamic query its declared type. Elsewhere the
// checker lets its result stand for a list of any record.
func semaOverloadArgs(argTypes []string) []string {
	args := argTypes
	for i, arg := range argTypes {
		if strings.EqualFold(arg, "Database.QueryResult") {
			if &args[0] == &argTypes[0] {
				args = slices.Clone(argTypes)
			}
			args[i] = "List<SObject>"
		}
	}
	return args
}

type semaOverloadTypes struct {
	model *semaTypeMemberView
	memo  *semaRelationMemo
}

func (t semaOverloadTypes) Same(left, right string) bool {
	return strings.EqualFold(semaCanonicalPlatformAlias(left), semaCanonicalPlatformAlias(right))
}

func (t semaOverloadTypes) Assignable(from, to string) bool {
	return !semaRefusedCollection(to, from, t.model) && semaMemoConversionScore(to, from, t.model, t.memo) >= 0
}
