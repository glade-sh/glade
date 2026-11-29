package vm

import (
	"go/ast"
	goparser "go/parser"
	gotoken "go/token"
	"strconv"
	"strings"
	"testing"
)

// generatedSwitchCases returns, for the named function in a generated source
// file, each switch case key with the first literal returned by that case.
func generatedSwitchCases(t *testing.T, file, funcName string) (keys []string, firstResult map[string]ast.Expr) {
	t.Helper()
	fset := gotoken.NewFileSet()
	parsed, err := goparser.ParseFile(fset, file, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	firstResult = map[string]ast.Expr{}
	for _, decl := range parsed.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != funcName {
			continue
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			clause, ok := n.(*ast.CaseClause)
			if !ok {
				return true
			}
			for _, expr := range clause.List {
				lit, ok := expr.(*ast.BasicLit)
				if !ok || lit.Kind != gotoken.STRING {
					continue
				}
				key, err := strconv.Unquote(lit.Value)
				if err != nil {
					t.Fatal(err)
				}
				keys = append(keys, key)
				for _, stmt := range clause.Body {
					if ret, ok := stmt.(*ast.ReturnStmt); ok && len(ret.Results) > 0 {
						firstResult[key] = ret.Results[0]
					}
				}
			}
			return true
		})
	}
	if len(keys) == 0 {
		t.Fatalf("%s: no switch cases found in %s", funcName, file)
	}
	return keys, firstResult
}

func stringLiteralOf(t *testing.T, expr ast.Expr) string {
	t.Helper()
	lit, ok := expr.(*ast.BasicLit)
	if !ok {
		t.Fatalf("expected string literal, got %T", expr)
	}
	value, err := strconv.Unquote(lit.Value)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func TestConnectAPIAcceptedPrefixesTable(t *testing.T) {
	keys, results := generatedSwitchCases(t, "platform_connectapi_prefix_rules.go", "connectAPIAcceptedPrefixes")
	for _, key := range keys {
		got, ok := connectAPIAcceptedPrefixes(key)
		if !ok {
			t.Fatalf("%s: rule not found", key)
		}
		if want := stringLiteralOf(t, results[key]); got != want {
			t.Fatalf("%s: prefixes = %q, want %q", key, got, want)
		}
		if got != "" && got != "*" && !(strings.HasPrefix(got, "|") && strings.HasSuffix(got, "|")) {
			t.Fatalf("%s: malformed prefix set %q", key, got)
		}
	}
	if got, ok := connectAPIAcceptedPrefixes("connectapi.nosuchclass.nomethod()"); ok || got != "" {
		t.Fatalf("unknown key = %q, %v", got, ok)
	}
}

func TestConnectAPIUserIDRuleTable(t *testing.T) {
	keys, _ := generatedSwitchCases(t, "platform_connectapi_user_id_rules.go", "connectAPIUserIDRule")
	for _, key := range keys {
		rule, ok := connectAPIUserIDRule(key)
		if !ok {
			t.Fatalf("%s: rule not found", key)
		}
		if rule.param == "" || rule.index < 0 {
			t.Fatalf("%s: incomplete rule %+v", key, rule)
		}
	}
	if rule, ok := connectAPIUserIDRule("connectapi.nosuchclass.nomethod()"); ok || rule != (connectAPIArgumentRule{}) {
		t.Fatalf("unknown key = %+v, %v", rule, ok)
	}
}

func TestConnectAPIOutputDiscriminatorTables(t *testing.T) {
	keys, results := generatedSwitchCases(t, "platform_connectapi_output_discriminators.go", "connectAPIOutputDiscriminator")
	for _, key := range keys {
		for _, name := range []string{key, strings.ToUpper(key[:1]) + key[1:]} {
			got, ok := connectAPIOutputDiscriminator(name)
			if !ok || got != stringLiteralOf(t, results[key]) {
				t.Fatalf("%s: discriminator = %q, %v", name, got, ok)
			}
		}
	}
	known := map[string]bool{}
	for _, key := range keys {
		known[key] = true
	}
	overrides, _ := generatedSwitchCases(t, "platform_connectapi_output_discriminators.go", "connectAPIOverrideAssignedDiscriminator")
	for _, key := range overrides {
		if !known[key] {
			t.Errorf("%s: override entry has no discriminator", key)
		}
		if !connectAPIOverrideAssignedDiscriminator(key) || !connectAPIOverrideAssignedDiscriminator(strings.ToUpper(key)) {
			t.Errorf("%s: override entry not honored", key)
		}
	}
	if got, ok := connectAPIOutputDiscriminator("ConnectApi.NoSuchType"); ok || got != "" {
		t.Fatalf("unknown type = %q, %v", got, ok)
	}
	if connectAPIOverrideAssignedDiscriminator("ConnectApi.NoSuchType") {
		t.Fatal("unknown type must not override")
	}
}
