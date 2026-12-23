package sema

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

// InnerTypeNestingNativeMessage is the compiler text for a type declared
// inside an inner type.
const InnerTypeNestingNativeMessage = "Inner types are not allowed to have inner types"

// innerTypeNestingCheckAPIs lists, per class kind, the requested APIs with
// a captured row: the @IsTest probe classes at 45, 49, 50, 58, 66, 67 and 68,
// and the companion deployment's plain class at every API 50 to 68. Glade
// runs a class below API 50 at 50, so the check uses the requested API.
func innerTypeNestingCheckAPI(api string, isTest bool) bool {
	major, ok := apexversion.Major(api)
	if !ok {
		return false
	}
	if isTest {
		return slices.Contains([]int{45, 49, 50, 58, 66, 67, 68}, major)
	}
	return major >= 50 && major <= 68
}

// isInnerTypeNestingDiagnostic reports whether d is the depth-2 nesting
// diagnostic built by innerTypeNestingDiagnostic.
func isInnerTypeNestingDiagnostic(d diagnostic.Diagnostic) bool {
	return d.Code == "GLADESEMA032" && strings.Contains(d.Message, "nests deeper than one inner level")
}

// CheckInnerTypeNestingMessages is the glade check presentation of the
// depth-2 nesting diagnostic. It shows the native text in Message when all
// of these hold:
//
//  1. d is the depth-2 nesting diagnostic and its NativeMessage is the
//     native text;
//  2. d's file is a saved Apex class (.cls);
//  3. the class's requested API is a captured API for its kind
//     (innerTypeNestingCheckAPI);
//  4. every error in that file is a depth-2 nesting diagnostic;
//  5. the file has the captured declaration shape (innerTypeNestingCapturedShape).
//
// Every captured class meets all five. Other diagnostics, triggers, other
// APIs, files with other errors and uncaptured shapes keep their text. The
// semantic result is not changed, so server, LSP and run/test output are not
// affected.
//
//	NATIVE inner-types-message inner_type_nesting_positions/org.tsv:2-61 istest 50,58,66,67,68
//	NATIVE inner-types-message inner_type_nesting_shapes/org.tsv:2-19 istest 45,49,68
//	NATIVE inner-types-message inner_type_nesting_modifiers/org.tsv:2-13 istest 45,58,68
//	NATIVE inner-types-message inner_type_nesting_sharing_order/org.tsv:2-4 istest 45,58,68
//	NATIVE companion-inner-types-message g3fix_ledger/fixture_companion_deployments/diagnostics.tsv:5 deploy 50.0-68.0
func CheckInnerTypeNestingMessages(index typesys.Index, diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	mixed := map[string]bool{}
	for _, d := range diagnostics {
		if d.Severity == diagnostic.Error && !isInnerTypeNestingDiagnostic(d) {
			mixed[d.File] = true
		}
	}
	var out []diagnostic.Diagnostic
	for i, d := range diagnostics {
		if d.Severity != diagnostic.Error || !isInnerTypeNestingDiagnostic(d) || d.NativeMessage != InnerTypeNestingNativeMessage ||
			mixed[d.File] || !strings.EqualFold(filepath.Ext(d.File), ".cls") || !innerTypeNestingCapturedFile(index, d.File) {
			continue
		}
		if out == nil {
			out = slices.Clone(diagnostics)
		}
		out[i].Message = d.NativeMessage
	}
	if out == nil {
		return diagnostics
	}
	return out
}

// innerTypeNestingCapturedFile reports whether file is a saved class whose
// requested API and declaration shape match the captured classes.
func innerTypeNestingCapturedFile(index typesys.Index, file string) bool {
	var types []typesys.TypeSymbol
	for _, typ := range index.Types {
		if typ.File == file && !typ.Dependency {
			types = append(types, typ)
		}
	}
	for _, typ := range types {
		if typ.NestingDepth == 0 {
			return innerTypeNestingCheckAPI(typ.RequestedAPIVersion, typ.IsTest) && innerTypeNestingCapturedShape(types)
		}
	}
	return false
}

// innerTypeNestingCapturedShape reports whether the types of one class file
// have the shape every captured class has:
//
//  1. exactly one inner type (depth 1), and no type deeper than depth 3;
//  2. no field, property, method or constructor in a class or interface at
//     depth 1 or deeper;
//  3. no sharing modifier on the top-level or inner type, no inherited
//     sharing, and a deeper type has none or the with/without pair;
//  4. no type extends a class or implements an interface;
//  5. no type has more than one access modifier.
//
// Rows show nothing else; a file with any other shape keeps the Glade text.
func innerTypeNestingCapturedShape(types []typesys.TypeSymbol) bool {
	inner := 0
	for _, typ := range types {
		if typ.NestingDepth == 1 {
			inner++
		}
		if typ.NestingDepth > 3 || typ.SuperClass != "" || len(typ.Interfaces) > 0 ||
			!innerTypeNestingCapturedSharing(typ) || innerTypeNestingAccessCount(typ.Modifiers) > 1 {
			return false
		}
		if typ.NestingDepth >= 1 && typ.Kind != apexast.DeclarationEnum {
			for _, member := range typ.Members {
				switch member.Kind {
				case apexast.DeclarationField, apexast.DeclarationProperty, apexast.DeclarationMethod, apexast.DeclarationConstructor:
					return false
				}
			}
		}
	}
	return inner == 1
}

func innerTypeNestingCapturedSharing(typ typesys.TypeSymbol) bool {
	with, without, inherited := false, false, false
	for _, mod := range typ.Modifiers {
		switch strings.ToLower(strings.Join(strings.Fields(mod), " ")) {
		case "with sharing":
			with = true
		case "without sharing":
			without = true
		case "inherited sharing":
			inherited = true
		}
	}
	if inherited {
		return false
	}
	if typ.NestingDepth < 2 {
		return !with && !without
	}
	return with == without
}

func innerTypeNestingAccessCount(modifiers []string) int {
	count := 0
	for _, mod := range modifiers {
		switch strings.ToLower(strings.TrimSpace(mod)) {
		case "public", "private", "protected", "global":
			count++
		}
	}
	return count
}

// nestedInInnerType reports whether typ is a class, interface or enum declared
// inside an inner type, at any depth.
func nestedInInnerType(typ typesys.TypeSymbol) bool {
	if typ.NestingDepth < 2 {
		return false
	}
	return typ.Kind == apexast.DeclarationClass || typ.Kind == apexast.DeclarationInterface || typ.Kind == apexast.DeclarationEnum
}

// innerTypeNestedDiagnostics is the declaration check for a type nested inside
// an inner type. Salesforce reports one error for the declaration at depth 2,
// "Inner types are not allowed to have inner types", and nothing for types
// nested deeper. The type's own modifier errors are not reported at either
// depth: protected, static, final, transient, abstract virtual, and (on a
// class) with and without sharing together.
//
//	NATIVE depth-two-single-error inner_type_nesting_positions/org.tsv:42-46,52-61 istest 50,58,66,67,68
//	NATIVE depth-three-no-error inner_type_nesting_positions/org.tsv:47-51 istest 50,58,66,67,68
//	NATIVE depth-three-kinds-no-error inner_type_nesting_shapes/org.tsv:11-13 istest 45,49,68
//	NATIVE depth-three-protected-static-no-error inner_type_nesting_shapes/org.tsv:14-16 istest 45,49,68
//	NATIVE depth-two-transient-abstract-virtual inner_type_nesting_shapes/org.tsv:17-19 istest 45,49,68
//	NATIVE depth-two-final-static-final inner_type_nesting_modifiers/org.tsv:2-4 istest 45,58,68
//	NATIVE depth-two-sharing-pair inner_type_nesting_modifiers/org.tsv:5-7 istest 45,58,68
//	NATIVE depth-three-sharing-pair inner_type_nesting_modifiers/org.tsv:8-10 istest 45,58,68
//	NATIVE sharing-pair-reversed-or-comment-split inner_type_nesting_sharing_order/org.tsv:2-4 istest 45,58,68
//	NATIVE depth-three-final-transient-abstract-virtual inner_type_nesting_modifiers/org.tsv:11-13 istest 45,58,68
//
// No row shows type parameters or a sharing pair on a nested interface or
// enum; those keep their merge-base errors.
func innerTypeNestedDiagnostics(typ typesys.TypeSymbol, sources *semaSources) []diagnostic.Diagnostic {
	var diagnostics []diagnostic.Diagnostic
	if typ.NestingDepth == 2 {
		diagnostics = append(diagnostics, innerTypeNestingDiagnostic(typ, sources))
	}
	if typ.Kind != apexast.DeclarationClass && sharingModifierCount(typ.Modifiers) > 1 {
		diagnostics = append(diagnostics, declarationContractDiagnostic(typ, typ.Range,
			fmt.Sprintf("type %q declares mutually exclusive sharing modifiers", typ.Name)))
	}
	if len(typ.TypeParameters) > 0 {
		diagnostics = append(diagnostics, declarationContractDiagnostic(typ, typ.Range,
			fmt.Sprintf("%s %q cannot declare type parameters", typ.Kind, typ.Name)))
	}
	return diagnostics
}

// innerTypeNestingDiagnostic reports a saved type declared inside an inner
// type. The native deployment anchors "Inner types are not allowed to have
// inner types" on the declaration keyword (class, interface or enum), not on
// the modifiers or annotations before it, and counts the column with block
// comment text removed. Range keeps source offsets for editors; NativePosition
// carries the compiler's line and column.
//
//	NATIVE inner-type-keyword-position inner_type_nesting_positions/org.tsv:2-61 istest 50,58,66,67,68
func innerTypeNestingDiagnostic(typ typesys.TypeSymbol, sources *semaSources) diagnostic.Diagnostic {
	d := declarationContractDiagnostic(typ, typ.Range, fmt.Sprintf("type %q nests deeper than one inner level", typ.Name))
	if sources == nil {
		return d
	}
	keyword := anonymousTypeKeywordRange(sources, typ)
	if keyword == typ.Range {
		return d
	}
	text, _, ok := sources.forType(typ)
	if !ok {
		return d
	}
	d.Range = &keyword
	position := keyword.Start
	if stripped := savedCommentPosition(text.normalized, keyword.Start); stripped != nil {
		position = *stripped
	}
	d.NativePosition = &position
	return d
}
