package sema

import (
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
)

// USER rows name an enclosing sibling class, not a particular nominal type.
// The other five types retain their captured generic arguments exactly.
func capturedInheritedFinalType(model *semaTypeMemberView, scope, outer, raw string) bool {
	resolved := resolveNestedTypeReference(model, scope, raw)
	switch normalizeName(strings.ReplaceAll(semaCanonicalPlatformAlias(resolved), " ", "")) {
	case "integer", "string", "account", "list<string>", "map<string,object>":
		return true
	}
	user, _, ok := semaLookupTypeMembers(model, resolved)
	return ok && !user.dependency && !user.platform && user.namespace == "" && user.kind == apexast.DeclarationClass &&
		user.nestingDepth == 1 && hasModifier(user.modifiers, "public") && !hasModifier(user.modifiers, "abstract") &&
		strings.EqualFold(user.name, outer+"."+shortNestedTypeName(user.name))
}
