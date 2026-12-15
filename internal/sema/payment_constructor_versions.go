package sema

import (
	"slices"
	"strconv"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
)

const (
	authorizationReversalRequestAdded = 51
	postAuthorizationRequestAdded     = 54
	paymentConstructorVersionPrefix   = "Method not added until version "
)

// HistoricalPaymentLaunchIndex binds source-inferred field types to the
// generation accepted for a debugger launch. A later edit cannot change
// overload resolution against that generation's metadata and declarations.
func HistoricalPaymentLaunchIndex(index typesys.Index, artifacts *typesys.BuildArtifacts) typesys.Index {
	if artifacts == nil || artifacts.Sources == nil || !apexversion.Before(index.Project.SourceAPIVersion, postAuthorizationRequestAdded) {
		return index
	}
	return enrichIndexWithProjectReferencedSchemaFieldsWithSources(index, newSemaSources(artifacts, nil))
}

// SavedPaymentConstructorVersionError checks the selected class's compile unit
// with its saved API and the same overload resolution as the regular test gate.
func SavedPaymentConstructorVersionError(index typesys.Index, file, apiVersion, source string) *diagnostic.Diagnostic {
	if !apexversion.Before(apiVersion, postAuthorizationRequestAdded) {
		return nil
	}
	analyzer := NewAnalyzer()
	analyzer.prepareAnalysisContext(index, AnalyzeOptions{
		CapturedSource: func(path string) (string, bool) {
			return source, path == file
		},
	})
	index = prepareAnalysisIndexWithSources(index, analyzer.sources)
	analyzer.prepareAnalysisModel(index)
	state := buildSemaTypeMemberState(index, nil, analyzer.sources)
	// Resolve against the project declarations, then check only the accepted
	// compilation unit. Other files may have changed since startup.
	index.Types = state.base.sourceTypesByFile[file]
	return paymentConstructorVersionError(analyzer.checkMethodBodiesWithState(index, state, nil), file)
}

func paymentConstructorVersionError(diagnostics []diagnostic.Diagnostic, file string) *diagnostic.Diagnostic {
	for _, d := range diagnostics {
		if (file == "" || d.File == file) && d.Code == "GLADESEMA028" && strings.HasPrefix(d.NativeMessage, paymentConstructorVersionPrefix) &&
			strings.Contains(d.NativeMessage, ": void commercepayments.") {
			return &d
		}
	}
	return nil
}

// Payment request constructors were added after the first API versions:
// AuthorizationReversalRequest in 51.0 and PostAuthorizationRequest in 54.0
// (g2p_payment_adapter_neighbors/org.tsv:192-229 and 268-305, APIs 50.0-68.0).
func (a *Analyzer) semaPaymentConstructorNotAdded(typ typesys.TypeSymbol, resolvedTypeName string, expr ir.Expr, scope irSemaScope, start int, source string, model *semaTypeMemberView) (diagnostic.Diagnostic, bool) {
	if len(expr.NamedArgs) != 0 || !(model.anonymous || typ.IsTest) {
		return diagnostic.Diagnostic{}, false
	}
	var added int
	var name string
	var params []string
	switch strings.ToLower(resolvedTypeName) {
	case "commercepayments.authorizationreversalrequest":
		added, name, params = authorizationReversalRequestAdded, "commercepayments.AuthorizationReversalRequest", []string{"Double", "String"}
	case "commercepayments.postauthorizationrequest":
		added, name, params = postAuthorizationRequestAdded, "commercepayments.PostAuthorizationRequest", []string{"Double"}
	default:
		return diagnostic.Diagnostic{}, false
	}
	if len(expr.Args) != len(params) || !apexversion.Before(typ.EffectiveAPIVersion, added) {
		return diagnostic.Diagnostic{}, false
	}
	if members, ok := model.lookup(normalizeName(resolvedTypeName)); !ok || !members.platform {
		return diagnostic.Diagnostic{}, false
	}
	// Every operand must resolve without project members. A conditional can
	// otherwise infer its result from just one of its branches.
	locals := newIRSemaScope(nil)
	locals.anonymous = scope.anonymous
	for name, declared := range scope.flat() {
		if !scope.hasNonFieldBinding(name) {
			declared = ""
		}
		locals.declare(name, declared)
	}
	platform := newSemaTypeMemberStateWithPlatform(&semaTypeMemberModel{}, model.state.platform).view()
	for _, arg := range expr.Args {
		if !a.paymentPlatformOperand(arg, scope, locals, model, platform, typ.Name) {
			return diagnostic.Diagnostic{}, false
		}
	}
	argTypes := irCallArgTypes(a, expr.Args, locals, platform, "")
	if !slices.Equal(argTypes, irCallArgTypes(a, expr.Args, scope, model, typ.Name)) ||
		semaArgTypesContainUnknown(argTypes) || semaPaymentDecimalType(argTypes[0]) || !semaArgsMatch(params, argTypes, platform) {
		return diagnostic.Diagnostic{}, false
	}
	message := paymentConstructorVersionPrefix + strconv.Itoa(added) + ".0: void " + name + ".<init>(" + strings.Join(params, ", ") + ")"
	return diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA028", File: typ.File,
		Message: message, NativeMessage: message, Range: semaRange(source, start, start+len(resolvedTypeName))}, true
}

func (a *Analyzer) paymentPlatformOperand(expr ir.Expr, scope, locals irSemaScope, model, platform *semaTypeMemberView, currentType string) bool {
	for _, operand := range expr.Args {
		if !a.paymentPlatformOperand(operand, scope, locals, model, platform, currentType) {
			return false
		}
	}
	for _, operand := range []*ir.Expr{expr.Left, expr.Right} {
		if operand != nil && !a.paymentPlatformOperand(*operand, scope, locals, model, platform, currentType) {
			return false
		}
	}
	if len(expr.NamedArgs) != 0 {
		return false
	}
	// A dotted variable or flattened method call also carries its receiver
	// in its name. Exclude fields and project-defined receivers even when a
	// platform member has the same spelling.
	path := expr.Name
	if expr.Kind == ir.ExprCall {
		switch {
		case expr.Left != nil, expr.Callee == "__ternary", expr.Callee == "__coalesce":
		case strings.HasPrefix(expr.Callee, "__cast:"):
			path = strings.TrimPrefix(expr.Callee, "__cast:")
		default:
			var qualified bool
			if path, _, qualified = splitSemaMethodPath(expr.Callee); !qualified {
				return false
			}
		}
	}
	if path != "" {
		root, _, _ := strings.Cut(path, ".")
		owner := root
		if declared, ok := locals.lookup(root); ok {
			if declared == "" {
				return false
			}
			owner = declared
		}
		if paymentTypeMayResolveToSource(model, currentType, owner) {
			return false
		}
		if m, ok := model.lookupName(resolveNestedTypeName(model, currentType, owner)); ok && !m.platform && !m.sobject {
			return false
		}
	}
	localType := a.inferIRExprType(expr, locals, platform, "")
	return localType != "" && localType == a.inferIRExprType(expr, scope, model, currentType)
}

// Both local declarations and static receivers can select an inherited type.
// A live marker can change which duplicate superclass supplies that name.
func paymentTypeMayResolveToSource(model *semaTypeMemberView, currentType, declared string) bool {
	base := model.state.base
	if len(base.sourceUnitsWithDuplicates) == 0 {
		return false
	}
	for _, ref := range extractTypeNames(declared) {
		for _, key := range base.shortCandidates[normalizeName(ref)] {
			candidate := base.members[key]
			if candidate.platform || candidate.sobject || candidate.nestingDepth == 0 && candidate.kind != apexast.DeclarationEnum {
				continue
			}
			owner, _, nested := splitSemaMethodPath(candidate.name)
			if nested && paymentMayInheritOwner(model, currentType, owner, make(map[string]bool)) {
				return true
			}
		}
	}
	return false
}

func paymentMayInheritOwner(model *semaTypeMemberView, current, owner string, seen map[string]bool) bool {
	for current != "" && !seen[normalizeName(current)] {
		seen[normalizeName(current)] = true
		if strings.EqualFold(current, owner) {
			return true
		}
		for _, typ := range paymentSourceVariants(model, current) {
			if paymentSourceParents(model, typ, make(map[[2]string]bool), func(parent string) bool {
				return paymentMayInheritOwner(model, parent, owner, seen)
			}) {
				return true
			}
		}
		current, _, _ = splitSemaMethodPath(current)
	}
	return false
}

func paymentSourceVariants(model *semaTypeMemberView, name string) []*typesys.TypeSymbol {
	var matches []*typesys.TypeSymbol
	for _, types := range model.state.base.sourceTypesByFile {
		for i := range types {
			if strings.EqualFold(semaTypeMembersName(types[i]), name) {
				matches = append(matches, &types[i])
			}
		}
	}
	return matches
}

// A bare superclass can be inherited by its enclosing class. Look in each
// retained declaration's own file before following that declaration's parent.
func paymentSourceParents(model *semaTypeMemberView, typ *typesys.TypeSymbol, path map[[2]string]bool, visit func(string) bool) bool {
	if typ.SuperClass == "" {
		return false
	}
	base := model.state.base
	if typ.OwnerName != "" && !strings.Contains(typ.SuperClass, ".") {
		var lookup func(*typesys.TypeSymbol) bool
		lookup = func(scope *typesys.TypeSymbol) bool {
			key := [2]string{scope.File, normalizeName(scope.Name + "." + typ.SuperClass)}
			if path[key] {
				return false
			}
			path[key] = true
			defer delete(path, key)
			// Check the retained declaration and its lexical owners before
			// following inherited names, as in resolveNestedTypeName.
			for name := scope.Name; name != ""; {
				for _, nested := range base.sourceTypesByFile[scope.File] {
					if strings.EqualFold(nested.Name, name+"."+typ.SuperClass) {
						return visit(semaTypeMembersName(nested))
					}
				}
				name, _, _ = splitSemaMethodPath(name)
			}
			if scope.SuperClass == "" {
				return visit(typ.SuperClass)
			}
			return paymentSourceParents(model, scope, path, func(parent string) bool {
				ancestors := paymentSourceVariants(model, parent)
				if len(ancestors) == 0 {
					return visit(typ.SuperClass)
				}
				return slices.ContainsFunc(ancestors, lookup)
			})
		}
		types := base.sourceTypesByFile[typ.File]
		for i := range types {
			if strings.EqualFold(types[i].Name, typ.OwnerName) {
				return lookup(&types[i])
			}
		}
	}
	return visit(resolveNestedTypeName(model, typ.Name, typ.SuperClass))
}
