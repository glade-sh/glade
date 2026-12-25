package project

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var (
	setupStringRE         = newSetupRegexp(`'(?:\\.|[^'\\])*'|"(?:\\.|[^"\\])*"`)
	setupJoinedStringsRE  = newSetupRegexp(`'(?:\\.|[^'\\])*'(?:\s*\+\s*'(?:\\.|[^'\\])*')+`)
	setupQueryRootRE      = newSetupRegexp(`(?i)\bFROM\s+([A-Za-z_][A-Za-z0-9_]*)(?:\s+([A-Za-z_][A-Za-z0-9_]*))?`)
	setupCodeTokenRE      = newSetupRegexp(`[A-Za-z_][A-Za-z0-9_]*|[^\s]`)
	networkCallRE         = newSetupRegexp(`(?i)\bNetwork\s*\.\s*(getNetworkId|getLoginUrl|getLogoutUrl|getSelfRegUrl|forgotPassword|communitiesLanding)\s*\(`)
	networkObjectRE       = newSetupRegexp(`(?i)^(Network|NetworkMember)$`)
	networkSchemaTokenRE  = newSetupRegexp(`(?i)\b(?:Schema\s*\.\s*SObjectType\s*\.\s*(?:Network|NetworkMember)\b|(?:Network|NetworkMember)\s*\.\s*SObjectType\b)`)
	networkSchemaLookupRE = newSetupRegexp(`(?i)\bSchema\s*\.\s*getGlobalDescribe\s*\(\s*\)\s*\.\s*get\s*\(\s*'(?:Network|NetworkMember)'\s*\)`)
	portalFieldRE         = newSetupRegexp(`(?i)\bIsPortalEnabled\b`)
	portalAssignmentRE    = newSetupRegexp(`(?i)\bIsPortalEnabled\s*=`)
	territoryFieldRE      = newSetupRegexp(`(?i)\bTerritory2Id\b`)
	territoryAssignmentRE = newSetupRegexp(`(?i)\bTerritory2Id\s*=`)
	externalUserTypeRE    = newSetupRegexp(`(?i)\bUserType\s*={1,2}\s*'(CustomerSuccess|PowerCustomerSuccess|PowerPartner|CspLitePortal)'`)
	territoryTypeRE       = newSetupRegexp(`(?i)^(Territory2|Territory2Model|Territory2Type|UserTerritory2Association|ObjectTerritory2Association)$`)
	territoryUseRE        = newSetupRegexp(`(?i)\b(Territory2|Territory2Model|Territory2Type|UserTerritory2Association|ObjectTerritory2Association)\b\s*(?:[>\[]|[A-Za-z_][A-Za-z0-9_]*\b|\.\s*(SObjectType|fields)\b)`)
	territoryNewRE        = newSetupRegexp(`(?i)\bnew\s+(Territory2|Territory2Model|Territory2Type|UserTerritory2Association|ObjectTerritory2Association)\s*\(`)
	schemaImportRE        = newSetupRegexp(`(?i)\bimport\b[^;\n]*\bfrom\s*['"]@salesforce/schema/([^'"]+)['"]`)
	territorySchemaRE     = newSetupRegexp(`(?i)\bSchema\s*\.\s*getGlobalDescribe\s*\(\s*\)\s*\.\s*get\s*\(\s*'(Territory2|Territory2Model|Territory2Type|UserTerritory2Association|ObjectTerritory2Association)'\s*\)`)
)

// Only explicit platform contexts count as optional-feature evidence.
// Local declarations and labels can use the same spellings without org setup.
func matchesSetupFeature(rule featureEvidence, source string, metadata bool) bool {
	scan := setupEvidenceScan{raw: source, metadata: metadata}
	return scan.matches(rule)
}
func (scan *setupEvidenceScan) matches(rule featureEvidence) bool {
	if rule.feature == "PersonAccounts" || rule.feature == "MultiCurrency" {
		return scan.platform(rule)
	}
	if scan.metadata {
		return scan.metadataUses(rule.feature)
	}
	if rule.feature == "Sites" && !strings.Contains(scan.raw, "Site") {
		return false
	}
	source, code := scan.text()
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
		if networkCallRE.get().MatchString(code) || scan.mayContain("isportalenabled", "usertype") && (typedSetupFieldEvidence(source, code, "User", `IsPortalEnabled\b|UserType\s*={1,2}\s*'(?:CustomerSuccess|PowerCustomerSuccess|PowerPartner|CspLitePortal)'|(?:get|put)\s*\(\s*'IsPortalEnabled'`) || setupConstructorEvidence(source, code, "User", portalAssignmentRE.get())) {
			return true
		}
	} else if rule.feature == "NetworksEnabled" && (networkSchemaTokenRE.get().MatchString(code) || setupMatchOutsideString(networkSchemaLookupRE.get(), source, code)) {
		return true
	} else if rule.feature == "Territory2" && (territoryUseRE.get().MatchString(code) || territoryNewRE.get().MatchString(code) || setupMatchOutsideString(territorySchemaRE.get(), source, code) || scan.mayContain("territory2id") && (typedSetupFieldEvidence(source, code, "Opportunity", `Territory2Id\b|(?:get|put)\s*\(\s*'Territory2Id'`) || setupConstructorEvidence(source, code, "Opportunity", territoryAssignmentRE.get()))) {
		return true
	}
	for _, query := range scan.executedQueries() {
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

func maskSetupStrings(source string) string {
	return setupStringRE.get().ReplaceAllStringFunc(source, func(s string) string { return strings.Repeat(" ", len(s)) })
}

func setupMatchOutsideString(pattern *regexp.Regexp, source, code string) bool {
	for _, loc := range pattern.FindAllStringIndex(source, -1) {
		if code[loc[0]] == source[loc[0]] {
			return true
		}
	}
	return false
}

func setupConstructorEvidence(source, code, object string, field *regexp.Regexp) bool {
	pattern := regexp.MustCompile(`(?i)\bnew\s+` + object + `\s*\([^)]*\)`)
	for _, loc := range pattern.FindAllStringIndex(code, -1) {
		if field.MatchString(code[loc[0]:loc[1]]) || (object == "User" && setupMatchOutsideString(externalUserTypeRE.get(), source[loc[0]:loc[1]], code[loc[0]:loc[1]])) {
			return true
		}
	}
	return false
}

func typedSetupFieldEvidence(source, code, object, fields string) bool {
	spaceDot := `\s*\.\s*`
	fieldMap := `(?:` + spaceDot + `fields(?:` + spaceDot + `getMap\s*\(\s*\))?)?`
	describe := `(?:` + spaceDot + `SObjectType)?(?:` + spaceDot + `getDescribe\s*\(\s*\))?`
	dynamicSchema := `\bSchema` + spaceDot + `getGlobalDescribe\s*\(\s*\)` + spaceDot + `get\s*\(\s*'` + object + `'\s*\)` + describe + fieldMap
	use := func(receivers []string) *regexp.Regexp {
		receiver := `(?:\b(?:` + strings.Join(receivers, "|") + `)` + describe + fieldMap + `|\bnew\s+` + object + `\s*\([^)]*\)|` + dynamicSchema + `)` + spaceDot
		return regexp.MustCompile(`(?i)` + receiver + `(?:` + fields + `)`)
	}
	receivers := []string{object}
	variableRE := regexp.MustCompile(`(?i)\b` + object + `\s+([A-Za-z_][A-Za-z0-9_]*)\b`)
	var names []string
	seen := map[string]bool{}
	for _, match := range variableRE.FindAllStringSubmatch(code, -1) {
		if name := regexp.QuoteMeta(match[1]); !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	// Leaving names out below cannot make a use appear. Few files have one, and
	// looking for the other declarations of each name takes a pass per name.
	if !use(append(receivers, names...)).MatchString(source) {
		return false
	}
	for _, name := range names {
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
	return setupMatchOutsideString(use(receivers), source, code)
}

type setupMetadataNode struct {
	XMLName  xml.Name
	Text     string              `xml:",chardata"`
	Children []setupMetadataNode `xml:",any"`
}

func setupMetadataUsesFeature(source, feature string) bool {
	var root setupMetadataNode
	if xml.Unmarshal([]byte(source), &root) != nil {
		return false
	}
	return setupMetadataNodeUsesFeature(root, feature)
}
func setupMetadataNodeUsesFeature(root setupMetadataNode, feature string) bool {
	var visit func(setupMetadataNode, string) bool
	visit = func(node setupMetadataNode, object string) bool {
		for _, child := range node.Children {
			if child.XMLName.Local == "object" || child.XMLName.Local == "sobjectType" {
				object = strings.TrimSpace(child.Text)
			}
		}
		value := strings.TrimSpace(node.Text)
		switch node.XMLName.Local {
		case "object", "referenceTo", "sobjectType":
			if setupMetadataReference(value, feature) {
				return true
			}
		case "field":
			if !strings.Contains(value, ".") && object != "" {
				value = object + "." + value
			}
			if setupMetadataReference(value, feature) {
				return true
			}
		}
		for _, child := range node.Children {
			if visit(child, object) {
				return true
			}
		}
		return false
	}
	return visit(root, "")
}

func setupMetadataReference(value, feature string) bool {
	if feature == "Sites" {
		return false
	}
	if feature == "PersonAccounts" {
		object, field, ok := strings.Cut(value, ".")
		return ok && ((strings.EqualFold(object, "Account") && personAccountFieldRE.get().MatchString(field)) || (strings.EqualFold(object, "Contact") && strings.EqualFold(field, "IsPersonAccount")))
	}
	if feature == "MultiCurrency" {
		object, field, ok := strings.Cut(value, ".")
		return currencyTypeRE.get().MatchString(value) || (ok && currencyObjectRE.get().MatchString(object) && strings.EqualFold(field, "CurrencyIsoCode"))
	}
	if feature == "Territory2" {
		return territoryTypeRE.get().MatchString(strings.SplitN(value, ".", 2)[0]) || strings.EqualFold(value, "Opportunity.Territory2Id")
	}
	if feature == "NetworksEnabled" {
		return networkObjectRE.get().MatchString(strings.SplitN(value, ".", 2)[0])
	}
	return strings.EqualFold(value, "User.IsPortalEnabled")
}
