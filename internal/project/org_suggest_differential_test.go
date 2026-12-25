package project

import (
	"regexp"
	"strings"
	"testing"

	apexast "github.com/glade-sh/apex-parser"
)

func TestSetupEvidenceScanMatchesOriginal(t *testing.T) {
	sources := []struct {
		text     string
		metadata bool
	}{
		{"class Sample { void m(){ Account a = new Account(IsPersonAccount=true); } }", false},
		{"class Sample { void m(Opportunity o){ o.CurrencyIsoCode='USD'; } }", false},
		{"class Sample { void m(){ Database.query('SELECT a.Color__pc FROM Account a'); } }", false},
		{"class Sample { void m(){ List<Network> n = [SELECT Id FROM Network]; } }", false},
		{"class Sample { void m(){ User u = new User(IsPortalEnabled=true); } }", false},
		{"class Sample { void m(){ String s = Site.getBaseUrl(); } }", false},
		{"class Sample { void m(){ Opportunity o = new Opportunity(Territory2Id=null); } }", false},
		{"class Sample { String s = 'CurrencyIsoCode IsPersonAccount Site'; /* Network.getNetworkId() */ }", false},
		{"class Sample { void m(){ Database.query('SELECT Id FROM Account WHERE Name = 'K''); } }", false},
		{"\xff SELECT Id FROM Account", false},
		{"<CustomField><fullName>Account.PersonEmail</fullName></CustomField>", true},
		{"<broken>", true},
		{"<CustomField><fullName>Account.CurrencyIsoCode</fullName></CustomField>", true},
	}
	for _, input := range sources {
		scan := setupEvidenceScan{raw: input.text, metadata: input.metadata}
		for _, custom := range []map[string]bool{nil, {"color__pc": true}, {"other__pc": true}} {
			for _, rule := range featureEvidenceRules {
				rule.customPersonFields = custom
				got, want := scan.matches(rule), originalMatchesSetupFeature(rule, input.text, input.metadata)
				if got != want {
					t.Errorf("feature %s source %q metadata %v: got %v want %v", rule.feature, input.text, input.metadata, got, want)
				}
			}
		}
	}
}

// originalTypedSetupFieldEvidence is typedSetupFieldEvidence as released in
// 0.5.0, word for word.
func originalTypedSetupFieldEvidence(source, code, object, fields string) bool {
	receivers := []string{object}
	variableRE := regexp.MustCompile(`(?i)\b` + object + `\s+([A-Za-z_][A-Za-z0-9_]*)\b`)
	for _, match := range variableRE.FindAllStringSubmatch(code, -1) {
		name := regexp.QuoteMeta(match[1])
		declarations := regexp.MustCompile(`(?i)\b([A-Za-z_][A-Za-z0-9_.]*(?:\s*<[^;(){}=]+>)?(?:\s*\[\s*\])?)\s+` + name + `\b`)
		ambiguous := false
		for _, declaration := range declarations.FindAllStringSubmatch(code, -1) {
			if strings.EqualFold(declaration[1], "return") || strings.EqualFold(declaration[1], "throw") {
				continue
			}
			if !strings.EqualFold(declaration[1], object) {
				ambiguous = true
			}
		}
		// The scanner is deliberately conservative when methods reuse a name with
		// different types; a Map key must not inherit another method's User type.
		if !ambiguous {
			receivers = append(receivers, name)
		}
	}
	spaceDot := `\s*\.\s*`
	fieldMap := `(?:` + spaceDot + `fields(?:` + spaceDot + `getMap\s*\(\s*\))?)?`
	describe := `(?:` + spaceDot + `SObjectType)?(?:` + spaceDot + `getDescribe\s*\(\s*\))?`
	dynamicSchema := `\bSchema` + spaceDot + `getGlobalDescribe\s*\(\s*\)` + spaceDot + `get\s*\(\s*'` + object + `'\s*\)` + describe + fieldMap
	receiver := `(?:\b(?:` + strings.Join(receivers, "|") + `)` + describe + fieldMap + `|\bnew\s+` + object + `\s*\([^)]*\)|` + dynamicSchema + `)` + spaceDot
	field := regexp.MustCompile(`(?i)` + receiver + `(?:` + fields + `)`)
	return setupMatchOutsideString(field, source, code)
}

func originalMatchesSetupFeature(rule featureEvidence, source string, metadata bool) bool {
	if rule.feature == "PersonAccounts" || rule.feature == "MultiCurrency" {
		return originalMatchesPlatformFieldFeature(rule, source, metadata)
	}
	if metadata {
		return setupMetadataUsesFeature(source, rule.feature)
	}
	source = stripApexComments(source)
	code := maskSetupStrings(source)
	if rule.feature == "Sites" {
		// Match an identifier, member access, method identifier and call token.
		// Comments and literal contents cannot supply any of these tokens.
		tokens := setupCodeTokenRE.get().FindAllString(code, -1)
		for i := 0; i+3 < len(tokens); i++ {
			if tokens[i] == "Site" && tokens[i+1] == "." && tokens[i+3] == "(" && rule.pattern.get().MatchString("Site."+tokens[i+2]) {
				return true
			}
		}
		return false
	}
	for _, loc := range schemaImportRE.get().FindAllStringSubmatchIndex(source, -1) {
		if code[loc[0]] == source[loc[0]] && setupMetadataReference(source[loc[2]:loc[3]], rule.feature) {
			return true
		}
	}
	// NetworksEnabled needs no pattern here: only queries and schema references
	// of the objects count, and the Network class calls are Communities evidence.
	if rule.feature == "Communities" {
		if networkCallRE.get().MatchString(code) || originalTypedSetupFieldEvidence(source, code, "User", `IsPortalEnabled\b|UserType\s*={1,2}\s*'(?:CustomerSuccess|PowerCustomerSuccess|PowerPartner|CspLitePortal)'|(?:get|put)\s*\(\s*'IsPortalEnabled'`) || setupConstructorEvidence(source, code, "User", portalAssignmentRE.get()) {
			return true
		}
	} else if rule.feature == "NetworksEnabled" && (networkSchemaTokenRE.get().MatchString(code) || setupMatchOutsideString(networkSchemaLookupRE.get(), source, code)) {
		return true
	} else if rule.feature == "Territory2" && (territoryUseRE.get().MatchString(code) || territoryNewRE.get().MatchString(code) || setupMatchOutsideString(territorySchemaRE.get(), source, code) || originalTypedSetupFieldEvidence(source, code, "Opportunity", `Territory2Id\b|(?:get|put)\s*\(\s*'Territory2Id'`) || setupConstructorEvidence(source, code, "Opportunity", territoryAssignmentRE.get())) {
		return true
	}
	for _, query := range setupExecutedQueries(source, code) {
		root := fromObjectRE.get().FindStringSubmatch(query)
		if len(root) != 2 {
			continue
		}
		queryCode := maskSetupStrings(query)
		if rule.feature == "Territory2" {
			if territoryTypeRE.get().MatchString(root[1]) || (strings.EqualFold(root[1], "Opportunity") && territoryFieldRE.get().MatchString(queryCode)) {
				return true
			}
		} else if rule.feature == "NetworksEnabled" {
			if networkObjectRE.get().MatchString(root[1]) {
				return true
			}
		} else if strings.EqualFold(root[1], "User") && (portalFieldRE.get().MatchString(queryCode) || setupMatchOutsideString(externalUserTypeRE.get(), query, queryCode)) {
			return true
		}
	}
	return false
}

func originalMatchesPlatformFieldFeature(rule featureEvidence, source string, metadata bool) bool {
	if metadata {
		return setupMetadataUsesFeature(source, rule.feature)
	}
	source = stripApexComments(source)
	code := maskSetupStrings(source)
	for _, loc := range schemaImportRE.get().FindAllStringSubmatchIndex(source, -1) {
		if code[loc[0]] == source[loc[0]] && setupMetadataReference(source[loc[2]:loc[3]], rule.feature) {
			return true
		}
	}
	objects := []string{"Account", "Contact"}
	field := personAccountFieldPattern
	if rule.feature == "MultiCurrency" {
		field = `CurrencyIsoCode`
		objects = nil
		seen := map[string]bool{}
		// Include type names in schema lookups, which are string arguments.
		for _, object := range setupIdentifierRE.get().FindAllString(source, -1) {
			key := strings.ToLower(object)
			if currencyObjectRE.get().MatchString(object) && !seen[key] {
				objects = append(objects, object)
				seen[key] = true
			}
		}
	}
	for _, object := range objects {
		objectField := field
		if rule.feature == "PersonAccounts" && strings.EqualFold(object, "Contact") {
			objectField = `IsPersonAccount`
		}
		fields := objectField + `\b|(?:get|put)\s*\(\s*'` + objectField + `'`
		assignment := regexp.MustCompile(`(?i)\b` + objectField + `\s*=`)
		if originalTypedSetupFieldEvidence(source, code, regexp.QuoteMeta(object), fields) || setupConstructorEvidence(source, code, regexp.QuoteMeta(object), assignment) {
			return true
		}
	}
	for _, query := range setupExecutedQueries(source, code) {
		if originalSetupQueryUsesPlatformFeature(query, rule.feature, rule.customPersonFields) {
			return true
		}
	}
	return false
}

// The standalone parser exposes field identifiers separately from result aliases,
// bind expressions and literal values. Only field nodes consult standard or
// project field metadata.
func originalSetupQueryUsesPlatformFeature(query, feature string, customPersonFields map[string]bool) bool {
	query = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(query), "["), "]")
	source := "class SetupQuery { Object rows = [" + query + "]; }"
	parsed := apexast.ParseSourceAST("SetupQuery.cls", source)
	if len(parsed.Diagnostics) != 0 {
		return false
	}
	text := func(node apexast.ASTNode) string { return source[node.Range.Start.Offset:node.Range.End.Offset] }
	var walk func(apexast.ASTNode, string, string, map[string]apexast.ASTNode, bool) bool
	walk = func(node apexast.ASTNode, object, qualifier string, aliases map[string]apexast.ASTNode, resultField bool) bool {
		switch node.Kind {
		case "bound_apex_expression", "string_literal":
			return false
		case "soql_query_body":
			object, qualifier = "", ""
			aliases = map[string]apexast.ASTNode{}
			for _, clause := range node.Children {
				if clause.Kind == "from_clause" {
					var from func(apexast.ASTNode)
					from = func(part apexast.ASTNode) {
						if part.Kind == "storage_identifier" && object == "" {
							object = text(part)
						}
						if part.Kind == "storage_alias" && len(part.Children) > 1 {
							qualifier = text(part.Children[1])
						}
						for _, child := range part.Children {
							from(child)
						}
					}
					from(clause)
				}
				if clause.Kind == "select_clause" {
					for _, part := range clause.Children {
						if part.Kind == "alias_expression" && len(part.Children) > 1 {
							aliases[strings.ToLower(text(part.Children[1]))] = part.Children[0]
						}
					}
				}
			}
			if feature == "MultiCurrency" && currencyTypeRE.get().MatchString(object) {
				return true
			}
		case "alias_expression":
			if len(node.Children) == 0 {
				return false
			}
			return walk(node.Children[0], object, qualifier, aliases, false)
		case "field_identifier":
			field := text(node)
			if resultField {
				if input, ok := aliases[strings.ToLower(field)]; ok {
					return walk(input, object, qualifier, nil, false)
				}
			}
			if prefix, rest, ok := strings.Cut(field, "."); ok {
				if !strings.EqualFold(prefix, object) && !strings.EqualFold(prefix, qualifier) {
					return false
				}
				field = rest
			}
			return setupFeatureFieldMetadata(feature, object, field) ||
				(feature == "PersonAccounts" && strings.EqualFold(object, "Account") && customPersonFields[strings.ToLower(field)])
		case "function_expression":
			if feature == "MultiCurrency" && len(node.Children) > 0 && strings.EqualFold(text(node.Children[0]), "convertCurrency") {
				return true
			}
		case "having_clause", "order_by_clause":
			resultField = true
		}
		for _, child := range node.Children {
			if walk(child, object, qualifier, aliases, resultField) {
				return true
			}
		}
		return false
	}
	for _, node := range parsed.Nodes {
		if walk(node, "", "", nil, false) {
			return true
		}
	}
	return false
}
