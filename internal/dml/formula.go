package dml

import (
	"fmt"
	"html"
	"math"
	"math/big"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/glade-sh/glade/internal/stablemath"
	"github.com/glade-sh/glade/internal/storage"
)

type formulaKind int

const (
	formulaNull formulaKind = iota
	formulaBool
	formulaString
	formulaNumber
	formulaDate
)

type formulaValue struct {
	kind                formulaKind
	bool                bool
	text                string
	number              float64
	numberText          string
	fieldType           storage.FieldType
	display             string
	missingRelationship bool
}

func evaluateRecordFormula(formula string, record storage.Record) (bool, bool) {
	parser := formulaParser{tokens: tokenizeFormula(html.UnescapeString(formula)), record: record}
	value, ok := parser.parseExpression()
	if !ok || parser.peek().typ != formulaTokenEOF {
		return false, false
	}
	return value.truthy(), true
}

func evaluateRecordFormulaInOrg(formula string, org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record) (bool, bool) {
	return evaluateRecordFormulaInOrgAsUser(formula, org, definition, record, "")
}

func evaluateRecordFormulaInOrgAsUser(formula string, org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, userID storage.ID, permissionFields ...map[string]storage.Value) (bool, bool) {
	parser := formulaParser{
		tokens:               tokenizeFormula(html.UnescapeString(formula)),
		record:               record,
		org:                  org,
		definition:           definition,
		namespace:            formulaSourceNamespace("", definition),
		userID:               userID,
		permissionUserFields: firstPermissionFields(permissionFields),
	}
	value, ok := parser.parseExpression()
	if !ok || parser.peek().typ != formulaTokenEOF {
		return false, false
	}
	return value.truthy(), true
}

func evaluateRecordFormulaInOrgWithContext(formula string, org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, prior *storage.Record, isNew bool) (bool, bool) {
	return evaluateRecordFormulaInOrgWithNamespace(formula, "", org, definition, record, prior, isNew, "")
}

func evaluateRecordFormulaInOrgWithNamespace(formula, namespace string, org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, prior *storage.Record, isNew bool, userID storage.ID, permissionFields ...map[string]storage.Value) (bool, bool) {
	parser := formulaParser{
		tokens:               tokenizeFormula(html.UnescapeString(formula)),
		record:               record,
		org:                  org,
		definition:           definition,
		namespace:            formulaSourceNamespace(namespace, definition),
		prior:                prior,
		isNew:                isNew,
		userID:               userID,
		permissionUserFields: firstPermissionFields(permissionFields),
	}
	value, ok := parser.parseExpression()
	if !ok || parser.peek().typ != formulaTokenEOF {
		return false, false
	}
	return value.truthy(), true
}

func evaluateCustomValidationFormulaInOrgWithNamespace(formula, namespace string, org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, prior *storage.Record, isNew bool, userID storage.ID, permissionFields ...map[string]storage.Value) (bool, bool) {
	return evaluateValidationRule(formula, namespace, org, definition, record, prior, isNew, false, userID, firstPermissionFields(permissionFields))
}

// evaluateValidationRule evaluates the formula of a validation rule. With
// ownRollups the record and its prior read their roll-ups from themselves.
func evaluateValidationRule(formula, namespace string, org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, prior *storage.Record, isNew, ownRollups bool, userID storage.ID, permissionFields map[string]storage.Value) (bool, bool) {
	parser := formulaParser{
		triggerRecord:        ownRollups,
		tokens:               tokenizeFormula(html.UnescapeString(formula)),
		record:               record,
		org:                  org,
		definition:           definition,
		namespace:            formulaSourceNamespace(namespace, definition),
		prior:                prior,
		isNew:                isNew,
		userID:               userID,
		permissionUserFields: permissionFields,
		validationRule:       true,
	}
	value, ok := parser.parseExpression()
	if !ok || parser.peek().typ != formulaTokenEOF {
		return false, false
	}
	// An evaluated arithmetic error causes a custom validation rule to fail.
	return parser.validationError || value.truthy(), true
}

func evaluateRecordFormulaValue(formula string, field storage.Field, record storage.Record) (storage.Value, bool, bool) {
	parser := formulaParser{tokens: tokenizeFormula(html.UnescapeString(formula)), record: record}
	value, ok := parser.parseExpression()
	if !ok || parser.peek().typ != formulaTokenEOF {
		return storage.Value{}, false, false
	}
	if value.kind == formulaNull {
		return storage.NullValue(), true, true
	}
	value = renderFormulaBR(value, false)
	if calculatedStringFormulaBlankValue(field, value) {
		return storage.NullValue(), true, true
	}
	return materializedFormulaFieldValue(field, value)
}

// evaluateRecordFormulaValueLineFeed is evaluateRecordFormulaValue for the
// workflow field update surface, where BR() finishes as a line feed.
func evaluateRecordFormulaValueLineFeed(formula string, field storage.Field, record storage.Record) (storage.Value, bool, bool) {
	parser := formulaParser{tokens: tokenizeFormula(html.UnescapeString(formula)), record: record}
	value, ok := parser.parseExpression()
	if !ok || parser.peek().typ != formulaTokenEOF {
		return storage.Value{}, false, false
	}
	if value.kind == formulaNull {
		return storage.NullValue(), true, true
	}
	value = renderFormulaBR(value, true)
	if calculatedStringFormulaBlankValue(field, value) {
		return storage.NullValue(), true, true
	}
	return materializedFormulaFieldValue(field, value)
}

func EvaluateRecordFormulaValueInOrg(formula string, field storage.Field, org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record) (storage.Value, bool, bool) {
	return EvaluateRecordFormulaValueInOrgWithOptions(formula, field, org, definition, record, FormulaEvaluationOptions{})
}

// FormulaEvaluationOptions carries per-instance options without changing the
// defaults used by stored formulas, validation rules and workflow evaluation.
type FormulaEvaluationOptions struct {
	PreserveNumericNull bool
	// flowNumberNulls marks a formula of a flow: with an empty number or date it has no
	// value (flow_empty_numbers, 62.0). It does not reach the formula fields it reads.
	flowNumberNulls     bool
	DefaultValueFormula bool
	// QueryBlankNumber preserves null through ROUND, ABS, FLOOR, MOD, MIN and
	// MAX on queried numeric calculated fields with an explicit BlankAsBlank
	// policy. Other callers keep the prior null-as-zero behavior.
	QueryBlankNumber     bool
	Template             bool
	UserID               storage.ID
	PermissionUserFields map[string]storage.Value
	// PermissionSources, when set, returns the permission sets that count for a
	// user, for $Permission. Without it the rows and the clock of the org decide.
	PermissionSources func(storage.ID) []storage.GrantSource
	// SetupUserID selects hierarchy settings without changing other global variables.
	SetupUserID storage.ID
	// FormulaSurface selects FormulaEval/recalculateFormulas result semantics.
	// Validation rules and workflow formulas retain their existing defaults.
	FormulaSurface bool
	// TriggerRecord selects the Trigger.new/Trigger.old read surface (org
	// captures blank_text_formula and trigger_record_formulas, API 62 and
	// 67): a text result keeps its whitespace, so a single space stays one
	// space, only an empty result is null, and BR() reads as the text
	// _BR_ENCODED_ (SOQL and the stored value trim the result and render
	// <br>). The record's own roll-ups are read from the record, which holds
	// the old or the new ones, not from the stored children
	// (two_parent_rollup, API 50, 62, 67 and 68).
	TriggerRecord bool
	// LineFeedBR finishes BR() as a line feed instead of <br> (org capture
	// flow_br_surfaces, API 62 and 67): a flow formula, a workflow field
	// update formula and a field default value formula store and return a
	// line feed. BR() is still the 12-character _BR_ENCODED_ text while the
	// formula evaluates.
	LineFeedBR bool
	// FlowContext evaluates for a flow: LineFeedBR, and a stored formula field
	// a flow formula references reads as its finished value (org capture
	// flow_br_surfaces: LEN of $Record.<formula with BR()> is 3 in an after-save flow).
	FlowContext bool
	// FlowRecordID gives a flow the Id of its record, with 18 characters.
	FlowRecordID                  bool
	capturedAfterSaveSystemFields bool
	capturedAfterSavePrior        *storage.Record
	Error                         *FormulaError
}

func EvaluateRecordFormulaValueInOrgWithOptions(formula string, field storage.Field, org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, options FormulaEvaluationOptions) (storage.Value, bool, bool) {
	if options.UserID == "" && org != nil {
		userID, fields := org.FormulaContext()
		options.UserID = userID
		if options.PermissionUserFields == nil {
			options.PermissionUserFields = fields
		}
	}
	if options.Template {
		options.Template = false
		var out strings.Builder
		for {
			start := strings.Index(formula, "{!")
			if start < 0 {
				out.WriteString(formula)
				return storage.StringValue(out.String()), false, true
			}
			out.WriteString(formula[:start])
			formula = formula[start+2:]
			end := formulaTemplateExpressionEnd(formula)
			if end < 0 {
				return storage.Value{}, false, false
			}
			textField := field
			textField.Type = storage.FieldString
			value, isNull, ok := EvaluateRecordFormulaValueInOrgWithOptions(formula[:end], textField, org, definition, record, options)
			if !ok {
				return storage.Value{}, false, false
			}
			if !isNull {
				out.WriteString(value.String)
			}
			formula = formula[end+1:]
		}
	}
	value, ok := parseRecordFormulaValue(formula, field, org, definition, record, options)
	if !ok {
		return storage.Value{}, false, false
	}
	return finishRecordFormulaValue(formula, field, value, options)
}

func parseRecordFormulaValue(formula string, field storage.Field, org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, options FormulaEvaluationOptions) (formulaValue, bool) {
	parser := formulaParser{
		tokens:                        tokenizeFormula(html.UnescapeString(formula)),
		record:                        record,
		org:                           org,
		definition:                    definition,
		evaluating:                    make(map[string]bool),
		namespace:                     formulaFieldSourceNamespace("", definition, field),
		preserveNumericNull:           options.PreserveNumericNull || options.flowNumberNulls,
		flowNumberNulls:               options.flowNumberNulls,
		queryBlankNumber:              options.QueryBlankNumber,
		blankNumericAsZero:            currencyFormulaBlankAsZero(field) && !options.PreserveNumericNull,
		formulaSurface:                options.FormulaSurface,
		flowFinishFields:              options.FlowContext,
		flowRecordID:                  options.FlowRecordID,
		prior:                         options.capturedAfterSavePrior,
		capturedAfterSaveSystemFields: options.capturedAfterSaveSystemFields,
		failure:                       options.Error,
		storedFormula:                 options.FormulaSurface && field.Type == storage.FieldCalculated,
		userID:                        options.UserID,
		permissionUserFields:          options.PermissionUserFields,
		permissionSources:             options.PermissionSources,
		setupUserID:                   options.SetupUserID,
		defaultValueFormula:           options.DefaultValueFormula,
		triggerRecord:                 options.TriggerRecord,
	}
	if options.FormulaSurface {
		parser.blankNumericAsZero = !options.PreserveNumericNull
	}
	value, ok := parser.parseExpression()
	if !ok || parser.peek().typ != formulaTokenEOF || (options.Error != nil && options.Error.Type != "") {
		return formulaValue{}, false
	}
	return value, true
}

func finishRecordFormulaValue(formula string, field storage.Field, value formulaValue, options FormulaEvaluationOptions) (storage.Value, bool, bool) {
	if value.kind == formulaNull {
		if !options.FormulaSurface && field.Type == storage.FieldCalculated &&
			strings.EqualFold(field.DisplayType, "BOOLEAN") &&
			strings.EqualFold(field.FormulaTreatBlanksAs, "BlankAsZero") && value.missingRelationship && value.fieldType == storage.FieldBoolean &&
			formulaIsDirectReference(formula) {
			return storage.BooleanValue(false), false, true
		}
		return storage.NullValue(), true, true
	}
	value = percentFormulaResult(formula, field, value)
	if options.TriggerRecord && isTextCalculatedField(field) && value.kind == formulaString {
		if value.text == "" {
			return storage.NullValue(), true, true
		}
		return storage.StringValue(value.text), false, true
	}
	value = renderFormulaBR(value, options.LineFeedBR || options.FlowContext)
	if calculatedStringFormulaBlankValue(field, value) {
		return storage.NullValue(), true, true
	}
	if options.FormulaSurface {
		return materializedFormulaSurfaceValue(field, value)
	}
	return materializedFormulaFieldValue(field, value)
}

// percentFormulaResult is the result of a percent formula field as every reader of a record
// has it, SOQL, REST, a trigger, a flow: 5 for 5 percent. Inside a formula the same field is
// the fraction 0.05, and there it does not come through here.
//
// NATIVE flow_in_not_in/org.tsv Ni4T and flow_filter_collections_and_percent/org.tsv K_soql,
// istest 62.0.
func percentFormulaResult(formula string, field storage.Field, value formulaValue) formulaValue {
	if value.kind != formulaNumber || strings.TrimSpace(formula) == "" || formula != field.Formula || !strings.EqualFold(field.DisplayType, "PERCENT") {
		return value
	}
	number, ok := formulaNumberRat(value)
	if !ok {
		return value
	}
	// The digits after the twelfth are those of the binary number, not of the result.
	text := new(big.Rat).Mul(number, big.NewRat(100, 1)).FloatString(12)
	value.numberText = strings.TrimSuffix(strings.TrimRight(text, "0"), ".")
	value.number, _ = strconv.ParseFloat(value.numberText, 64)
	return value
}

func formulaIsDirectReference(formula string) bool {
	tokens := tokenizeFormula(html.UnescapeString(formula))
	start, end := 0, len(tokens)-1
	for end-start >= 3 && tokens[start].text == "(" && tokens[end-1].text == ")" {
		start++
		end--
	}
	return end-start == 1 && tokens[start].typ == formulaTokenIdent && tokens[len(tokens)-1].typ == formulaTokenEOF
}

// formulaBRText is the value of BR() inside a formula (org capture
// trigger_record_formulas, API 62 and 67: LEN(BR()) is 12 from SOQL and on a
// trigger record, and a nested formula's BR() reads as this text on a trigger
// record). The stored (SOQL) surface renders it as <br> when the result is
// finished; a Trigger.new or Trigger.old record reads the text as it is.
const formulaBRText = "_BR_ENCODED_"

// FlowResourceFormulaFunction wraps the expansion of a flow formula resource
// that contains BR() where another flow formula references it. It is internal
// to the flow loader and not a Salesforce function.
const FlowResourceFormulaFunction = "GLADEFLOWRESOURCE"

// FlowInternalFormulaMarker prefixes an internal function name in loader
// output (FlowResourceFormulaCall). It is a control character that metadata
// XML 1.0 cannot contain.
const FlowInternalFormulaMarker = '\x1f'

// FlowResourceFormulaCall is the name the flow loader writes for
// FlowResourceFormulaFunction.
const FlowResourceFormulaCall = string(FlowInternalFormulaMarker) + FlowResourceFormulaFunction

func renderFormulaBR(value formulaValue, lineFeed bool) formulaValue {
	if value.kind == formulaString && strings.Contains(value.text, formulaBRText) {
		rendered := "<br>"
		if lineFeed {
			rendered = "\n"
		}
		value.text = strings.ReplaceAll(value.text, formulaBRText, rendered)
	}
	return value
}

// FormulaSurfaces holds one formula result on the stored (SOQL) surface and on
// the trigger record surface.
type FormulaSurfaces struct {
	Stored      storage.Value
	StoredNull  bool
	Trigger     storage.Value
	TriggerNull bool
	// Differs reports that the trigger surface reads differently.
	Differs bool
}

// EvaluateRecordFormulaSurfacesInOrg evaluates a formula once and finishes the
// result on both read surfaces.
func EvaluateRecordFormulaSurfacesInOrg(formula string, field storage.Field, org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, options FormulaEvaluationOptions) (FormulaSurfaces, bool) {
	options.TriggerRecord = true
	value, ok := parseRecordFormulaValue(formula, field, org, definition, record, options)
	if !ok {
		return FormulaSurfaces{}, false
	}
	var out FormulaSurfaces
	options.TriggerRecord = false
	out.Stored, out.StoredNull, ok = finishRecordFormulaValue(formula, field, value, options)
	if !ok {
		return FormulaSurfaces{}, false
	}
	options.TriggerRecord = true
	out.Trigger, out.TriggerNull, ok = finishRecordFormulaValue(formula, field, value, options)
	if !ok {
		return FormulaSurfaces{}, false
	}
	out.Differs = out.StoredNull != out.TriggerNull || out.Stored.Kind != out.Trigger.Kind || out.Stored.String != out.Trigger.String
	return out, true
}

// FormulaReferencedFields uses the same tokens and template boundaries as evaluation.
func FormulaReferencedFields(formula string, template bool) []string {
	expressions := []string{formula}
	if template {
		expressions = nil
		for {
			start := strings.Index(formula, "{!")
			if start < 0 {
				break
			}
			formula = formula[start+2:]
			end := formulaTemplateExpressionEnd(formula)
			if end < 0 {
				break
			}
			expressions = append(expressions, formula[:end])
			formula = formula[end+1:]
		}
	}
	seen := make(map[string]bool)
	var fields []string
	for _, expression := range expressions {
		tokens := tokenizeFormula(html.UnescapeString(expression))
		for i, token := range tokens {
			if token.typ != formulaTokenIdent {
				continue
			}
			if i+1 < len(tokens) && tokens[i+1].text == "(" {
				continue
			}
			key := strings.ToLower(token.text)
			switch key {
			case "null", "true", "false", "and", "or", "not":
				continue
			}
			if !seen[key] {
				seen[key] = true
				fields = append(fields, token.text)
			}
		}
	}
	sort.Strings(fields)
	return fields
}

// FormulaHasHTMLFunction identifies HTML-producing calls without evaluating the formula.
// The shared lexer keeps quoted text and comments separate from function identifiers.
func FormulaHasHTMLFunction(formula string) bool {
	tokens := tokenizeFormula(html.UnescapeString(formula))
	for i, token := range tokens {
		if token.typ == formulaTokenIdent && i+1 < len(tokens) && tokens[i+1].text == "(" &&
			(strings.EqualFold(token.text, "HYPERLINK") || strings.EqualFold(token.text, "IMAGE")) {
			return true
		}
	}
	return false
}

// ValidateFormula checks formula syntax without requiring a concrete record or
// org schema. Field references evaluate as null during this syntax-only pass;
// the parser result and end-of-input check still catch malformed expressions.
func ValidateFormula(formula string) bool {
	parser := formulaParser{tokens: tokenizeFormula(html.UnescapeString(formula)), record: storage.Record{}}
	_, ok := parser.parseExpression()
	return ok && parser.peek().typ == formulaTokenEOF
}

// ValidateFormulaTemplate validates the formula expressions embedded in a
// template while allowing literal text outside those expressions.
func ValidateFormulaTemplate(formula string) bool {
	if formula == "" {
		return false
	}
	for {
		start := strings.Index(formula, "{!")
		if start < 0 {
			return true
		}
		formula = formula[start+2:]
		end := formulaTemplateExpressionEnd(formula)
		if end < 0 || !ValidateFormula(formula[:end]) {
			return false
		}
		formula = formula[end+1:]
	}
}

// ValidateFormulaForDefinition applies schema checks to direct field
// references while retaining ValidateFormula's syntax-only contract for
// callers that do not have a concrete SObject context. Relationship paths are
// left to the evaluator, which resolves their intermediate relationship names
// against the complete object graph.
func ValidateFormulaForDefinition(formula string, definition storage.ObjectDefinition) bool {
	return validateFormulaForDefinition(formula, definition, false)
}

// ValidateFormulaTemplateForDefinition applies schema checks to expressions
// embedded in a template while allowing its surrounding literal text.
func ValidateFormulaTemplateForDefinition(formula string, definition storage.ObjectDefinition) bool {
	return validateFormulaForDefinition(formula, definition, true)
}

func validateFormulaForDefinition(formula string, definition storage.ObjectDefinition, template bool) bool {
	if template {
		if !ValidateFormulaTemplate(formula) {
			return false
		}
	} else if !ValidateFormula(formula) {
		return false
	}
	for _, field := range FormulaReferencedFields(formula, template) {
		if strings.HasPrefix(field, "$") || strings.Contains(field, ".") {
			continue
		}
		if _, ok := storage.ResolveFieldName(definition, "", field); !ok {
			return false
		}
	}
	return true
}

func formulaTemplateExpressionEnd(text string) int {
	var quote byte
	for i := 0; i < len(text); i++ {
		if quote != 0 {
			if text[i] == '\\' {
				i++
				continue
			}
			if text[i] == quote {
				quote = 0
			}
			continue
		}
		if text[i] == '\'' || text[i] == '"' {
			quote = text[i]
		} else if text[i] == '}' {
			return i
		}
	}
	return -1
}

// A text formula whose result is empty or only whitespace is blank and stored
// as null (org capture blank_text_formula: SOQL reads null for an empty result
// and for a result of one space, API 62 and 67).
func calculatedStringFormulaBlankValue(field storage.Field, value formulaValue) bool {
	return isTextCalculatedField(field) &&
		value.kind == formulaString &&
		strings.TrimSpace(value.text) == ""
}

func isTextCalculatedField(field storage.Field) bool {
	return field.Type == storage.FieldCalculated &&
		(strings.EqualFold(field.DisplayType, "STRING") || strings.EqualFold(field.DisplayType, "TEXT"))
}

type formulaTokenType int

const (
	formulaTokenEOF formulaTokenType = iota
	formulaTokenIdent
	formulaTokenString
	formulaTokenNumber
	formulaTokenSymbol
)

type formulaToken struct {
	typ  formulaTokenType
	text string
	// internal marks an identifier the flow loader wrote with the
	// FlowInternalFormulaMarker prefix. Metadata XML cannot carry that control
	// character, so a user-written formula never produces one.
	internal bool
	// unterminated marks a string literal whose closing quote is absent. The
	// FormulaEval build rejects it with a syntax diagnostic (62.0/66.0
	// formula_expression_length rows); other surfaces keep their behavior.
	unterminated bool
}

func tokenizeFormula(input string) []formulaToken {
	tokens := []formulaToken(nil)
	for i := 0; i < len(input); {
		ch := input[i]
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			i++
			continue
		}
		if ch == '/' && i+1 < len(input) && input[i+1] == '*' {
			i += 2
			for i+1 < len(input) && !(input[i] == '*' && input[i+1] == '/') {
				i++
			}
			if i+1 < len(input) {
				i += 2
			}
			continue
		}
		if ch == '/' && i+1 < len(input) && input[i+1] == '/' {
			i += 2
			for i < len(input) && input[i] != '\n' && input[i] != '\r' {
				i++
			}
			continue
		}
		if ch == '\'' || ch == '"' {
			quote := ch
			start := i + 1
			i++
			var b strings.Builder
			for i < len(input) {
				if input[i] == '\\' && i+1 < len(input) && (input[i+1] == quote || input[i+1] == '\\') {
					b.WriteByte(input[i+1])
					i += 2
					continue
				}
				if input[i] == quote {
					break
				}
				b.WriteByte(input[i])
				i++
			}
			if i < len(input) && input[i] == quote {
				i++
			} else {
				b.WriteString(input[start:i])
				tokens = append(tokens, formulaToken{typ: formulaTokenString, text: b.String(), unterminated: true})
				continue
			}
			tokens = append(tokens, formulaToken{typ: formulaTokenString, text: b.String()})
			continue
		}
		if ch == FlowInternalFormulaMarker && i+1 < len(input) && isFormulaIdentStart(input[i+1]) {
			i++
			start := i
			for i < len(input) && isFormulaIdentPart(input[i]) {
				i++
			}
			tokens = append(tokens, formulaToken{typ: formulaTokenIdent, text: input[start:i], internal: true})
			continue
		}
		if isFormulaIdentStart(ch) {
			start := i
			i++
			// A lookup to several objects names the one that it reads:
			// Owner:User.Email is one path.
			for i < len(input) && (isFormulaIdentPart(input[i]) || input[i] == ':' && i+1 < len(input) && isFormulaIdentStart(input[i+1])) {
				i++
			}
			tokens = append(tokens, formulaToken{typ: formulaTokenIdent, text: input[start:i]})
			continue
		}
		if ch >= '0' && ch <= '9' {
			start := i
			i++
			for i < len(input) && ((input[i] >= '0' && input[i] <= '9') || input[i] == '.') {
				i++
			}
			tokens = append(tokens, formulaToken{typ: formulaTokenNumber, text: input[start:i]})
			continue
		}
		if i+1 < len(input) {
			pair := input[i : i+2]
			if pair == "&&" || pair == "||" || pair == "==" || pair == "!=" || pair == "<>" || pair == "<=" || pair == ">=" {
				tokens = append(tokens, formulaToken{typ: formulaTokenSymbol, text: pair})
				i += 2
				continue
			}
		}
		tokens = append(tokens, formulaToken{typ: formulaTokenSymbol, text: input[i : i+1]})
		i++
	}
	return append(tokens, formulaToken{typ: formulaTokenEOF})
}

func isFormulaIdentStart(ch byte) bool {
	return (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || ch == '_' || ch == '$'
}

func isFormulaIdentPart(ch byte) bool {
	return isFormulaIdentStart(ch) || (ch >= '0' && ch <= '9') || ch == '.'
}

type formulaParser struct {
	tokens              []formulaToken
	pos                 int
	record              storage.Record
	org                 *storage.OrgState
	definition          storage.ObjectDefinition
	namespace           string
	evaluating          map[string]bool
	prior               *storage.Record
	isNew               bool
	validationRule      bool
	validationError     bool
	preserveNumericNull bool
	queryBlankNumber    bool
	blankNumericAsZero  bool
	formulaSurface      bool
	validating          bool
	validationMessage   string
	failure             *FormulaError
	storedFormula       bool
	flowTextNulls       bool
	flowRecordContext   bool
	flowRecordID        bool
	// flowNumberNulls gives a comparison of an empty number or date with a value no
	// value. It comes with preserveNumericNull in the formulas of a flow.
	flowNumberNulls bool
	flowActionInput bool
	// flowFinishFields reads a stored formula field as its finished value
	// (BR() as a line feed) when a flow formula references it.
	flowFinishFields              bool
	capturedAfterSaveSystemFields bool
	flowReference                 func(string) (formulaValue, bool, bool)
	userID                        storage.ID
	permissionUserFields          map[string]storage.Value
	permissionSources             func(storage.ID) []storage.GrantSource
	setupUserID                   storage.ID
	defaultValueFormula           bool
	// triggerRecord reads the record's own roll-ups from the record.
	triggerRecord bool
	// globals names the FormulaEval globals the caller enabled at build
	// validation (upper-cased enum names, e.g. "USER"). It is nil on every
	// other formula surface.
	globals map[string]bool
}

func (p *formulaParser) setupActor() storage.ID {
	if p.setupUserID != "" {
		return p.setupUserID
	}
	return p.userID
}

func (p *formulaParser) resolutionNamespace(definition storage.ObjectDefinition) string {
	return formulaSourceNamespace(p.namespace, definition)
}

func formulaSourceNamespace(namespace string, definition storage.ObjectDefinition) string {
	if namespace = strings.TrimSpace(namespace); namespace != "" {
		return namespace
	}
	return namespaceFromAPIName(definition.APIName)
}

func formulaFieldSourceNamespace(fallback string, definition storage.ObjectDefinition, field storage.Field) string {
	if namespace := namespaceFromAPIName(field.APIName); namespace != "" {
		return namespace
	}
	return formulaSourceNamespace(fallback, definition)
}

func namespaceFromAPIName(name string) string {
	first := strings.Index(name, "__")
	last := strings.LastIndex(name, "__")
	if first <= 0 || first >= last {
		return ""
	}
	return name[:first]
}

func (p *formulaParser) parseExpression() (formulaValue, bool) {
	return p.parseOr()
}

func (p *formulaParser) parseOr() (formulaValue, bool) {
	left, ok := p.parseAnd()
	if !ok {
		return formulaValue{}, false
	}
	for p.matchSymbol("||") {
		right, ok := p.parseAnd()
		if !ok {
			return formulaValue{}, false
		}
		left = formulaValue{kind: formulaBool, bool: left.truthy() || right.truthy()}
	}
	return left, true
}

func (p *formulaParser) parseAnd() (formulaValue, bool) {
	left, ok := p.parseComparison()
	if !ok {
		return formulaValue{}, false
	}
	for p.matchSymbol("&&") {
		right, ok := p.parseComparison()
		if !ok {
			return formulaValue{}, false
		}
		left = formulaValue{kind: formulaBool, bool: left.truthy() && right.truthy()}
	}
	return left, true
}

func (p *formulaParser) parseComparison() (formulaValue, bool) {
	left, ok := p.parseConcat()
	if !ok {
		return formulaValue{}, false
	}
	for {
		op := p.peek().text
		if p.peek().typ != formulaTokenSymbol || (op != "=" && op != "==" && op != "!=" && op != "<>" && op != "<" && op != ">" && op != "<=" && op != ">=") {
			return left, true
		}
		p.pos++
		right, ok := p.parseConcat()
		if !ok {
			return formulaValue{}, false
		}
		comparison := compareFormulaValues(left, right, op)
		if p.flowTextNulls {
			if value, handled := compareFlowTextNulls(left, right, op); handled {
				comparison = value
			}
		}
		if p.flowNumberNulls && flowComparisonWithoutValue(left, right) {
			left = formulaValue{kind: formulaNull}
			continue
		}
		left = formulaValue{kind: formulaBool, bool: comparison}
	}
}

func (p *formulaParser) parseConcat() (formulaValue, bool) {
	left, ok := p.parseAdditive()
	if !ok {
		return formulaValue{}, false
	}
	for p.matchSymbol("&") {
		right, ok := p.parseAdditive()
		if !ok {
			return formulaValue{}, false
		}
		left = formulaValue{kind: formulaString, text: left.asString() + right.asString()}
	}
	return left, true
}

func (p *formulaParser) parseAdditive() (formulaValue, bool) {
	left, ok := p.parseMultiplicative()
	if !ok {
		return formulaValue{}, false
	}
	for {
		op := p.peek().text
		if p.peek().typ != formulaTokenSymbol || (op != "+" && op != "-") {
			return left, true
		}
		p.pos++
		right, ok := p.parseMultiplicative()
		if !ok {
			return formulaValue{}, false
		}
		if p.validating {
			left, ok = p.formulaOperatorType(op, left, right)
			if !ok {
				return formulaValue{}, false
			}
			continue
		}
		if p.flowNumberNulls && flowComparisonWithoutValue(left, right) {
			left = formulaValue{kind: formulaNull}
			continue
		}
		leftNumber, leftOK := left.asNumber()
		rightNumber, rightOK := right.asNumber()
		// A missing Date stays null when adding days. Numeric blank-as-zero
		// coercion must not manufacture an invalid Date from the day count.
		if op == "+" && left.kind == formulaNull && rightOK &&
			(left.fieldType == storage.FieldDate || left.display == "DATE") {
			continue
		}
		if op == "-" && left.kind == formulaDate && right.kind == formulaNull &&
			(right.fieldType == storage.FieldDate || right.display == "DATE") {
			left = formulaValue{kind: formulaNull}
			continue
		}
		if op == "-" && left.kind == formulaDate && right.kind == formulaDate {
			if days, ok := formulaDateDiffDays(left.asString(), right.asString()); ok {
				left = formulaValue{kind: formulaNumber, number: days}
				continue
			}
		}
		if left.kind == formulaDate && rightOK {
			if updated, ok := formulaDateAddDays(left.asString(), rightNumber, op); ok {
				left = updated
				continue
			}
		}
		if op == "+" && (left.kind == formulaString || right.kind == formulaString) {
			left = formulaValue{kind: formulaString, text: left.asString() + right.asString()}
			continue
		}
		if p.preserveNumericNull && (left.kind == formulaNull || right.kind == formulaNull) {
			left = formulaValue{kind: formulaNull}
			continue
		}
		if !leftOK || !rightOK {
			return formulaValue{}, false
		}
		if exact, ok := p.preciseNumberBinary(op, left, right); ok {
			left = exact
		} else if op == "+" {
			left = formulaNumberValue(leftNumber + rightNumber)
		} else {
			left = formulaNumberValue(leftNumber - rightNumber)
		}
	}
}

func (p *formulaParser) parseMultiplicative() (formulaValue, bool) {
	left, ok := p.parseUnary()
	if !ok {
		return formulaValue{}, false
	}
	for {
		op := p.peek().text
		if p.peek().typ != formulaTokenSymbol || (op != "*" && op != "/") {
			return left, true
		}
		p.pos++
		right, ok := p.parseUnary()
		if !ok {
			return formulaValue{}, false
		}
		if p.validating {
			left, ok = p.formulaOperatorType(op, left, right)
			if !ok {
				return formulaValue{}, false
			}
			continue
		}
		// Native custom-validation rows establish null propagation for division.
		// Other operators retain the existing blank-number coercion.
		if (p.preserveNumericNull || (p.validationRule && op == "/")) && (left.kind == formulaNull || right.kind == formulaNull) {
			left = formulaValue{kind: formulaNull}
			continue
		}
		leftNumber, leftOK := left.asNumber()
		rightNumber, rightOK := right.asNumber()
		if !leftOK || !rightOK {
			return formulaValue{}, false
		}
		if op == "*" {
			if exact, ok := p.preciseNumberBinary(op, left, right); ok {
				left = exact
			} else {
				left = formulaNumberValue(leftNumber * rightNumber)
			}
			continue
		}
		if rightNumber == 0 {
			if p.validationRule {
				p.validationError = true
				left = formulaValue{kind: formulaNull}
				continue
			}
			if p.formulaSurface {
				message := "Division by zero"
				if leftNumber == 0 {
					message = "Division undefined"
				}
				p.formulaFailure("FormulaEvaluationException", message)
			}
			return formulaValue{kind: formulaNull}, true
		}
		left = formulaNumberValue(leftNumber / rightNumber)
	}
}

func (p *formulaParser) parseUnary() (formulaValue, bool) {
	if p.matchSymbol("+") {
		return p.parseUnary()
	}
	if p.matchSymbol("-") {
		value, ok := p.parseUnary()
		if !ok {
			return formulaValue{}, false
		}
		if p.validating {
			return value, value.kind == formulaNumber
		}
		if p.preserveNumericNull && value.kind == formulaNull {
			return value, true
		}
		number, ok := value.asNumber()
		if !ok {
			return formulaValue{}, false
		}
		value.number = -number
		if value.numberText != "" {
			if strings.HasPrefix(value.numberText, "-") {
				value.numberText = value.numberText[1:]
			} else {
				value.numberText = "-" + value.numberText
			}
		}
		return value, true
	}
	if p.matchSymbol("!") {
		value, ok := p.parseUnary()
		if !ok {
			return formulaValue{}, false
		}
		return formulaValue{kind: formulaBool, bool: !value.truthy()}, true
	}
	return p.parsePower()
}

func (p *formulaParser) parsePower() (formulaValue, bool) {
	left, ok := p.parsePrimary()
	if !ok {
		return formulaValue{}, false
	}
	for p.matchSymbol("^") {
		right, ok := p.parsePrimary()
		if !ok {
			return formulaValue{}, false
		}
		if p.validating {
			left, ok = p.formulaOperatorType("^", left, right)
			if !ok {
				return formulaValue{}, false
			}
			continue
		}
		if p.preserveNumericNull && (left.kind == formulaNull || right.kind == formulaNull) {
			left = formulaValue{kind: formulaNull}
			continue
		}
		a, aOK := left.asNumber()
		b, bOK := right.asNumber()
		if !aOK || !bOK {
			return formulaValue{}, false
		}
		left = formulaNumberValue(stablemath.PowStable(a, b))
	}
	return left, true
}

func (p *formulaParser) parsePrimary() (formulaValue, bool) {
	token := p.peek()
	switch token.typ {
	case formulaTokenString:
		p.pos++
		return formulaValue{kind: formulaString, text: token.text}, true
	case formulaTokenNumber:
		p.pos++
		number, err := strconv.ParseFloat(token.text, 64)
		if err != nil {
			return formulaValue{}, false
		}
		text := normalizeFormulaNumberText(token.text)
		if p.formulaSurface {
			text = token.text
		}
		return formulaValue{kind: formulaNumber, number: number, numberText: text}, true
	case formulaTokenIdent:
		p.pos++
		if p.matchSymbol("(") {
			if strings.EqualFold(token.text, FlowResourceFormulaFunction) && !token.internal {
				// Only the flow loader's expansion may call the internal
				// function; a user-written call is an unknown function.
				p.validationMessage = "Unknown function " + strings.ToUpper(token.text) + ". Check spelling."
				return formulaValue{}, false
			}
			if p.validating {
				args, ok := p.parseArguments()
				if !ok {
					return formulaValue{}, false
				}
				return p.formulaFunctionType(token.text, args)
			}
			if strings.EqualFold(token.text, "IF") {
				return p.parseIfFunction()
			}
			if strings.EqualFold(token.text, "PRIORVALUE") {
				return p.parsePriorValueFunction()
			}
			if strings.EqualFold(token.text, "ISCHANGED") {
				return p.parseIsChangedFunction()
			}
			args, ok := p.parseArguments()
			if !ok {
				return formulaValue{}, false
			}
			return p.evaluateFormulaFunction(token.text, args)
		}
		switch strings.ToUpper(token.text) {
		case "TRUE":
			return formulaValue{kind: formulaBool, bool: true}, true
		case "FALSE":
			return formulaValue{kind: formulaBool, bool: false}, true
		case "NULL":
			return formulaValue{kind: formulaNull}, true
		}
		if p.flowReference != nil {
			if value, handled, ok := p.flowReference(token.text); handled {
				return value, ok
			}
		}
		return p.flowPercent(token.text, p.fieldValue(token.text)), true
	case formulaTokenSymbol:
		if p.matchSymbol("(") {
			value, ok := p.parseExpression()
			if !ok || !p.matchSymbol(")") {
				return formulaValue{}, false
			}
			return value, true
		}
	}
	return formulaValue{}, false
}

func (p *formulaParser) parseArguments() ([]formulaValue, bool) {
	args := []formulaValue(nil)
	if p.matchSymbol(")") {
		return args, true
	}
	for {
		arg, ok := p.parseExpression()
		if !ok {
			return nil, false
		}
		args = append(args, arg)
		if p.matchSymbol(")") {
			return args, true
		}
		if !p.matchSymbol(",") {
			return nil, false
		}
	}
}

func (p *formulaParser) parseIfFunction() (formulaValue, bool) {
	condition, ok := p.parseExpression()
	if !ok || !p.matchSymbol(",") {
		return formulaValue{}, false
	}
	if condition.truthy() {
		value, ok := p.parseExpression()
		if !ok {
			return formulaValue{}, false
		}
		if p.matchSymbol(",") {
			if !p.skipFormulaArgument() {
				return formulaValue{}, false
			}
		}
		if !p.matchSymbol(")") {
			return formulaValue{}, false
		}
		return value, true
	}
	if !p.skipFormulaArgument() || !p.matchSymbol(",") {
		return formulaValue{}, false
	}
	value, ok := p.parseExpression()
	if !ok || !p.matchSymbol(")") {
		return formulaValue{}, false
	}
	return value, true
}

func (p *formulaParser) parsePriorValueFunction() (formulaValue, bool) {
	token := p.peek()
	if token.typ != formulaTokenIdent {
		return formulaValue{}, false
	}
	p.pos++
	if !p.matchSymbol(")") {
		return formulaValue{}, false
	}
	if p.prior == nil {
		return p.flowPercent(token.text, p.valueForRecordField(p.record, token.text)), true
	}
	return p.flowPercent(token.text, p.valueForRecordField(*p.prior, token.text)), true
}

func (p *formulaParser) parseIsChangedFunction() (formulaValue, bool) {
	token := p.peek()
	if token.typ != formulaTokenIdent {
		return formulaValue{}, false
	}
	p.pos++
	if !p.matchSymbol(")") {
		return formulaValue{}, false
	}
	if p.prior == nil {
		return formulaValue{kind: formulaBool, bool: false}, true
	}
	current := p.valueForRecordField(p.record, token.text)
	prior := p.valueForRecordField(*p.prior, token.text)
	return formulaValue{kind: formulaBool, bool: !compareFormulaValues(current, prior, "=")}, true
}

func (p *formulaParser) skipFormulaArgument() bool {
	depth := 0
	for {
		token := p.peek()
		if token.typ == formulaTokenEOF {
			return false
		}
		if token.typ == formulaTokenSymbol {
			switch token.text {
			case "(":
				depth++
			case ")":
				if depth == 0 {
					return true
				}
				depth--
			case ",":
				if depth == 0 {
					return true
				}
			}
		}
		p.pos++
	}
}

func (p *formulaParser) peek() formulaToken {
	if p.pos >= len(p.tokens) {
		return formulaToken{typ: formulaTokenEOF}
	}
	return p.tokens[p.pos]
}

func (p *formulaParser) matchSymbol(symbol string) bool {
	if p.peek().typ == formulaTokenSymbol && p.peek().text == symbol {
		p.pos++
		return true
	}
	return false
}

func (p *formulaParser) fieldValue(field string) formulaValue {
	if p.validating {
		return p.formulaFieldType(field)
	}
	return p.valueForRecordField(p.record, field)
}

func (p *formulaParser) valueForRecordField(record storage.Record, field string) formulaValue {
	if record.Object == "" {
		record.Object = p.definition.APIName
	}
	if p.flowRecordContext && len(field) > len("$Record.") && strings.EqualFold(field[:len("$Record.")], "$Record.") {
		field = field[len("$Record."):]
	}
	if p.flowRecordID && strings.EqualFold(field, "Id") && record.ID != "" {
		return formulaValue{kind: formulaString, text: storage.ID18(string(record.ID))}
	}
	if strings.EqualFold(field, "$User.Id") {
		id := p.userID
		if id == "" {
			id = storage.DefaultUserID
		}
		return formulaValue{kind: formulaString, text: string(id)}
	}
	if len(field) > len("$Permission.") && strings.EqualFold(field[:len("$Permission.")], "$Permission.") {
		return formulaValue{kind: formulaBool, bool: p.customPermissionGranted(field[len("$Permission."):])}
	}
	if p.org == nil {
		return formulaFieldValue(record, field)
	}
	if value, ok := p.customLabelValue(field); ok {
		return value
	}
	if strings.EqualFold(field, "$Profile.Name") {
		return p.profileNameValue()
	}
	namespace := p.resolutionNamespace(p.definition)
	if field == "$RecordType.Name" || field == "$RecordType.DeveloperName" {
		return formulaValue{kind: formulaString, text: formulaRecordTypeValue(p.definition, record, field, p.org.FormulaScratchUngrantedRecordTypes())}
	}
	if value, ok := p.setupFieldValue(field); ok {
		return value
	}
	if value, ok := p.objectTypeFieldValue(field); ok {
		return value
	}
	if strings.Contains(field, ".") {
		if value, ok := formulaRelationshipFieldValue(p.org, p.definition, record, field, namespace, p.evaluating, p.userID, p.permissionUserFields, p.setupActor()); ok {
			return p.formulaSurfaceFieldValue(value)
		}
	}
	if resolved, ok := storage.ResolveFieldName(p.definition, namespace, field); ok {
		field = resolved
	}
	if p.definition.APIName != "" {
		if fieldDef, ok := p.definition.Fields[field]; ok {
			if fieldDef.Type == storage.FieldSummary {
				if value, ok := record.GetField(field); ok && p.triggerRecord && value.Kind != storage.ValueNull {
					return formulaStorageValue(value)
				}
				// A MIN or MAX that a trigger row does not hold is empty
				// (summary_first_child, API 50, 62, 67 and 68).
				if op := strings.ToLower(strings.TrimSpace(fieldDef.SummaryOperation)); p.triggerRecord && (op == "min" || op == "max") {
					return formulaStorageValue(storage.NullValue())
				}
				engine := Engine{Org: p.org}
				if value, ok := engine.evaluateSummaryField(p.record, fieldDef); ok {
					return formulaStorageValue(value)
				}
			}
			if strings.TrimSpace(fieldDef.Formula) != "" {
				if p.evaluating == nil {
					p.evaluating = make(map[string]bool)
				}
				if p.evaluating[field] {
					return formulaValue{kind: formulaNull}
				}
				p.evaluating[field] = true
				nested := formulaParser{
					tokens:               tokenizeFormula(html.UnescapeString(fieldDef.Formula)),
					record:               record,
					org:                  p.org,
					definition:           p.definition,
					namespace:            formulaFieldSourceNamespace(p.namespace, p.definition, fieldDef),
					evaluating:           p.evaluating,
					prior:                p.prior,
					isNew:                p.isNew,
					userID:               p.userID,
					permissionUserFields: p.permissionUserFields,
					permissionSources:    p.permissionSources,
					blankNumericAsZero:   currencyFormulaBlankAsZero(fieldDef),
					setupUserID:          p.setupUserID,
					flowFinishFields:     p.flowFinishFields,
					triggerRecord:        p.triggerRecord,
				}
				value, ok := nested.parseExpression()
				delete(p.evaluating, field)
				if ok && nested.peek().typ == formulaTokenEOF {
					if p.flowFinishFields {
						value = renderFormulaBR(value, true)
					}
					return value
				}
			}
		}
	}
	if p.definition.APIName != "" {
		if fieldDef, ok := p.definition.Fields[field]; ok {
			if value, ok := p.validationSystemFieldValue(record, field, fieldDef); ok {
				return value
			}
			value := formulaFieldValueForDefinition(record, field, fieldDef, p.definition)
			if p.storedFormula && value.kind == formulaString && strings.TrimSpace(value.text) == "" {
				value = formulaValue{kind: formulaNull, fieldType: fieldDef.Type}
			}
			value = p.formulaSurfaceFieldValue(value)
			if p.blankNumericAsZero && value.kind == formulaNull && (fieldDef.Type == storage.FieldDecimal || fieldDef.Type == storage.FieldInteger) {
				return formulaValue{kind: formulaNumber, numberText: "0"}
			}
			return value
		}
	}
	return formulaFieldValue(record, field)
}

// validationSystemFieldValue answers the audit and owner fields that a record
// keeps in its system fields for a custom validation rule. Native
// (record_save_residuals at API 62.0 and 67.0, Task and a custom object):
// OwnerId is the record's owner, or the running user when an insert names
// none; CreatedById, CreatedDate and LastModifiedById are blank on insert and
// set on update. A value the record carries in its fields wins.
func (p *formulaParser) validationSystemFieldValue(record storage.Record, field string, fieldDef storage.Field) (formulaValue, bool) {
	if (!p.validationRule && !(p.capturedAfterSaveSystemFields && strings.EqualFold(field, "CreatedDate"))) || record.HasExplicitNull(field) {
		return formulaValue{}, false
	}
	if _, present := formulaRecordField(record, field); present {
		return formulaValue{}, false
	}
	var value storage.Value
	switch strings.ToLower(field) {
	case "ownerid":
		owner := record.System.OwnerID
		if owner == "" && p.isNew {
			owner = p.userID
			if owner == "" {
				owner = storage.DefaultUserID
			}
		}
		if owner == "" {
			return formulaValue{}, false
		}
		value = storage.IDValue(owner)
	case "createdbyid", "lastmodifiedbyid":
		id := record.System.CreatedByID
		if strings.EqualFold(field, "LastModifiedById") {
			id = record.System.LastModifiedByID
		}
		if p.isNew || id == "" {
			return formulaValue{}, false
		}
		value = storage.IDValue(id)
	case "createddate":
		// LastModifiedDate and SystemModstamp have no captured row yet.
		stamp := record.System.CreatedDate
		if p.isNew || stamp == "" {
			return formulaValue{}, false
		}
		value = storage.DateTimeValue(stamp)
	default:
		return formulaValue{}, false
	}
	return p.formulaSurfaceFieldValue(formulaStorageValueForDefinition(value, fieldDef)), true
}

// EvaluateFieldDefaultGlobal resolves standalone global references in text
// defaults from field metadata. Native field defaults spell Ids in 15
// characters. The other formula surfaces retain their own Id semantics.
func EvaluateFieldDefaultGlobal(org *storage.OrgState, field storage.Field, runningUser func() string) (storage.Value, bool) {
	if org == nil || !field.DefaultValueFromMetadata || field.Type != storage.FieldString {
		return storage.Value{}, false
	}
	reference := strings.ToLower(strings.TrimSpace(field.DefaultValue))
	switch reference {
	case "$user.id", "$profile.name":
		userID := storage.ID(runningUser())
		if userID == "" {
			userID, _ = org.FormulaContext()
		}
		if userID == "" {
			userID = storage.DefaultUserID
		}
		if reference == "$user.id" {
			return storage.StringValue(string(storage.IDIdentityKey(userID))), true
		}
		parser := formulaParser{org: org, userID: userID}
		if profile := parser.profileNameValue(); profile.kind == formulaString {
			return storage.StringValue(profile.text), true
		}
		return storage.NullValue(), true
	case "$organization.id", "$organization.name":
		orgID := storage.ID(strings.TrimSpace(org.OrgID))
		if orgID == "" {
			orgID = storage.DefaultOrgID
		}
		if reference == "$organization.id" {
			return storage.StringValue(string(storage.IDIdentityKey(orgID))), true
		}
		_, organization, ok := storage.LookupRecordByID(org.Objects["Organization"].Records, orgID)
		if !ok {
			return storage.NullValue(), true
		}
		if name, ok := organization.GetField("Name"); ok {
			return name, true
		}
		return storage.NullValue(), true
	default:
		return storage.Value{}, false
	}
}

func (p *formulaParser) profileNameValue() formulaValue {
	userID := p.userID
	if userID == "" {
		userID = storage.DefaultUserID
	}
	_, user, found := storage.LookupRecordByID(p.org.Objects["User"].Records, userID)
	if !found {
		return formulaValue{kind: formulaNull}
	}
	profileID, found := formulaRecordField(user, "ProfileId")
	if !found {
		return formulaValue{kind: formulaNull}
	}
	_, profile, found := storage.LookupRecordByID(p.org.Objects["Profile"].Records, idFromStorageValue(profileID))
	if !found {
		return formulaValue{kind: formulaNull}
	}
	return formulaFieldValue(profile, "Name")
}

// objectTypeFieldValue answers $ObjectType.<object>.Fields.<field>. Native
// (record_save_residuals at API 62.0 and 67.0): in a validation rule it is
// neither null nor blank for a field the org defines, on the rule's own object
// and on another object. Only that is captured; the text is the field's API
// name. An object or field the org does not define keeps the null answer.
// Native rejects $ObjectType at deploy in formula fields, default values,
// workflow rules and field updates, and flow formulas, and FormulaEval
// rejects it (activity_account_derivation deploy and F rows), so only a
// validation rule gets this answer.
func (p *formulaParser) objectTypeFieldValue(field string) (formulaValue, bool) {
	if p.org == nil || !p.validationRule || !formulaObjectTypeReference(field) {
		return formulaValue{}, false
	}
	parts := strings.Split(field, ".")
	if len(parts) != 4 || !strings.EqualFold(parts[2], "Fields") {
		return formulaValue{}, false
	}
	objectName, ok := storage.ResolveObjectName(*p.org, parts[1])
	if !ok {
		return formulaValue{kind: formulaNull}, true
	}
	resolved, ok := storage.ResolveFieldName(p.org.Objects[objectName].Definition, p.resolutionNamespace(p.org.Objects[objectName].Definition), parts[3])
	if !ok {
		return formulaValue{kind: formulaNull}, true
	}
	return formulaValue{kind: formulaString, text: resolved}, true
}

func formulaObjectTypeReference(field string) bool {
	return len(field) > len("$ObjectType.") && strings.EqualFold(field[:len("$ObjectType.")], "$ObjectType.")
}

func (p *formulaParser) setupFieldValue(field string) (formulaValue, bool) {
	if p.org == nil || !strings.HasPrefix(field, "$Setup.") {
		return formulaValue{}, false
	}
	parts := strings.Split(field, ".")
	if len(parts) != 3 || strings.TrimSpace(parts[1]) == "" || strings.TrimSpace(parts[2]) == "" {
		return formulaValue{kind: formulaNull}, true
	}
	objectName, ok := storage.ResolveObjectName(*p.org, parts[1])
	if !ok {
		return formulaValue{kind: formulaNull}, true
	}
	object := p.org.Objects[objectName]
	definition := object.Definition
	if !storage.IsCustomSettingDefinition(definition) {
		return formulaValue{kind: formulaNull}, true
	}
	fieldName := parts[2]
	if resolved, ok := storage.ResolveFieldName(definition, p.resolutionNamespace(definition), fieldName); ok {
		fieldName = resolved
	}
	fieldDef, hasField := definition.Fields[fieldName]
	if !hasField {
		return formulaValue{kind: formulaNull}, true
	}
	record, found := setupCustomSettingRecord(*p.org, object, p.setupActor(), fieldName)
	if found {
		return formulaFieldValueForDefinition(record, fieldName, fieldDef, definition), true
	}
	if value, ok := defaultValueForRecordField(p.org, definition, storage.Record{Object: objectName, Fields: map[string]storage.Value{}}, fieldDef); ok {
		return formulaStorageValueForDefinition(value, fieldDef), true
	}
	return formulaValue{kind: formulaNull, fieldType: fieldDef.Type, display: strings.ToUpper(fieldDef.DisplayType)}, true
}

func setupCustomSettingRecord(org storage.OrgState, object storage.ObjectState, userID storage.ID, fieldName string) (storage.Record, bool) {
	orgID := strings.TrimSpace(org.OrgID)
	if orgID == "" {
		orgID = storage.DefaultOrgID
	}
	records := make([]storage.Record, 0, len(object.Records))
	for _, record := range object.Records {
		records = append(records, record)
	}
	sort.Slice(records, func(i, j int) bool {
		return string(records[i].ID) < string(records[j].ID)
	})
	if !strings.EqualFold(object.Definition.Metadata["customSettingsType"], "Hierarchy") {
		for _, record := range records {
			if !record.System.IsDeleted {
				return record, true
			}
		}
		return storage.Record{}, false
	}
	if userID == "" {
		userID = storage.ID(storage.DefaultUserID)
	}
	ownerIDs := []storage.ID{userID}
	if _, user, ok := storage.LookupRecordByID(org.Objects["User"].Records, userID); ok {
		if profile, ok := user.GetField("ProfileId"); ok {
			if id := idFromStorageValue(profile); id != "" {
				ownerIDs = append(ownerIDs, id)
			}
		}
	}
	ownerIDs = append(ownerIDs, storage.ID(orgID))
	var fallback storage.Record
	found := false
	for _, ownerID := range ownerIDs {
		for _, record := range records {
			if record.System.IsDeleted {
				continue
			}
			matches := false
			if value, ok := record.GetField("SetupOwnerId"); ok && (value.Kind == storage.ValueString || value.Kind == storage.ValueID) {
				matches = storage.IDsEqual(storage.ID(strings.TrimSpace(string(idFromStorageValue(value)))), ownerID)
			}
			if !matches && storage.IDsEqual(ownerID, storage.ID(orgID)) {
				if value, ok := record.GetField("Name"); ok && value.Kind == storage.ValueString && strings.TrimSpace(value.String) == orgID {
					matches = true
				}
			}
			if !matches {
				continue
			}
			if !found {
				fallback, found = record, true
			}
			if value, ok := formulaStoredField(record, object.Definition, fieldName); ok && value.Kind != storage.ValueNull {
				return record, true
			}
		}
	}
	if found {
		return fallback, true
	}
	return storage.Record{}, false
}

// formulaRecordTypeValue reads $RecordType for the record. Scratch-ungranted
// record types count as unavailable only when scratchUngranted is set (the
// reader runs for an Apex chain at a captured API); otherwise they keep their
// baseline availability.
func formulaRecordTypeValue(definition storage.ObjectDefinition, record storage.Record, field string, scratchUngranted bool) string {
	if !scratchUngranted {
		definition = WithoutScratchUngrantedRecordTypes(definition)
	}
	recordTypeID := ""
	if value, ok := record.GetField("RecordTypeId"); ok {
		recordTypeID = strings.TrimSpace(workflowValueString(value))
	}
	if recordTypeID == "" && UsesImplicitMasterRecordType(definition) {
		return ""
	}
	for _, recordType := range definition.RecordTypes {
		if recordTypeID != "" && string(recordType.ID) != recordTypeID {
			continue
		}
		if field == "$RecordType.DeveloperName" {
			return recordType.DeveloperName
		}
		if recordType.Name != "" {
			return recordType.Name
		}
		return recordType.DeveloperName
	}
	return ""
}

func (p *formulaParser) evaluateFormulaFunction(name string, args []formulaValue) (formulaValue, bool) {
	if p.flowNumberNulls && flowNumberFunctionWithoutValue(name, args) {
		return formulaValue{kind: formulaNull}, true
	}
	if value, handled, ok := p.evaluateExtendedFormulaFunction(name, args); handled {
		return value, ok
	}
	switch strings.ToUpper(name) {
	case "AND":
		for _, arg := range args {
			if !arg.truthy() {
				return formulaValue{kind: formulaBool, bool: false}, true
			}
		}
		return formulaValue{kind: formulaBool, bool: true}, true
	case "OR":
		for _, arg := range args {
			if arg.truthy() {
				return formulaValue{kind: formulaBool, bool: true}, true
			}
		}
		return formulaValue{kind: formulaBool, bool: false}, true
	case "NOT":
		if len(args) != 1 {
			return formulaValue{}, false
		}
		return formulaValue{kind: formulaBool, bool: !args[0].truthy()}, true
	case "ISNEW":
		if len(args) != 0 {
			return formulaValue{}, false
		}
		return formulaValue{kind: formulaBool, bool: p.isNew}, true
	case "ISBLANK":
		if len(args) != 1 {
			return formulaValue{}, false
		}
		blank := args[0].blank()
		if p.formulaSurface && args[0].kind == formulaString && args[0].fieldType == storage.FieldString {
			blank = false
		}
		return formulaValue{kind: formulaBool, bool: blank}, true
	case "BLANKVALUE":
		if len(args) != 2 {
			return formulaValue{}, false
		}
		blank := args[0].blank()
		if p.formulaSurface && args[0].kind == formulaString {
			blank = false
		}
		if blank {
			return args[1], true
		}
		return args[0], true
	case "ISNULL":
		if len(args) != 1 {
			return formulaValue{}, false
		}
		return formulaValue{kind: formulaBool, bool: args[0].isNull()}, true
	case "NULLVALUE":
		if len(args) != 2 {
			return formulaValue{}, false
		}
		if args[0].isNull() {
			return args[1], true
		}
		return args[0], true
	case "CONTAINS":
		if len(args) != 2 {
			return formulaValue{}, false
		}
		if p.formulaApexTypeContainsNull(args) {
			return formulaValue{kind: formulaNull}, true
		}
		return formulaValue{kind: formulaBool, bool: strings.Contains(args[0].asString(), args[1].asString())}, true
	case "BEGINS":
		if len(args) != 2 {
			return formulaValue{}, false
		}
		return formulaValue{kind: formulaBool, bool: strings.HasPrefix(args[0].asString(), args[1].asString())}, true
	case "FIND":
		if len(args) != 2 && len(args) != 3 {
			return formulaValue{}, false
		}
		start := 1
		if len(args) == 3 {
			var ok bool
			start, ok = formulaIntArg(args[2])
			if !ok {
				return formulaValue{}, false
			}
		}
		text := []rune(args[1].asString())
		// Native FIND treats a zero start as the first character.
		if start == 0 {
			start = 1
		}
		if start < 0 || start > len(text) {
			return formulaNumberValue(0), true
		}
		suffix := string(text[start-1:])
		match := strings.Index(suffix, args[0].asString())
		if match < 0 {
			return formulaNumberValue(0), true
		}
		return formulaNumberValue(float64(start + utf8.RuneCountInString(suffix[:match]))), true
	case "LEFT":
		if len(args) != 2 {
			return formulaValue{}, false
		}
		count, ok := formulaIntArg(args[1])
		if !ok {
			return formulaValue{}, false
		}
		text := args[0].asString()
		if count < 0 {
			count = 0
		}
		if count > len(text) {
			count = len(text)
		}
		return formulaValue{kind: formulaString, text: text[:count]}, true
	case "RIGHT":
		if len(args) != 2 {
			return formulaValue{}, false
		}
		count, ok := formulaIntArg(args[1])
		if !ok {
			return formulaValue{}, false
		}
		text := args[0].asString()
		if count < 0 {
			count = 0
		}
		if count > len(text) {
			count = len(text)
		}
		return formulaValue{kind: formulaString, text: text[len(text)-count:]}, true
	case "MID":
		if len(args) != 3 {
			return formulaValue{}, false
		}
		start, ok := formulaIntArg(args[1])
		if !ok {
			return formulaValue{}, false
		}
		count, ok := formulaIntArg(args[2])
		if !ok {
			return formulaValue{}, false
		}
		text := args[0].asString()
		start--
		if start < 0 {
			start = 0
		}
		if start > len(text) {
			start = len(text)
		}
		if count < 0 {
			count = 0
		}
		end := start + count
		if end > len(text) {
			end = len(text)
		}
		return formulaValue{kind: formulaString, text: text[start:end]}, true
	case "CASESAFEID":
		if len(args) != 1 {
			return formulaValue{}, false
		}
		return formulaValue{kind: formulaString, text: formulaCaseSafeID(args[0].asString())}, true
	case "SUBSTITUTE":
		if len(args) != 3 {
			return formulaValue{}, false
		}
		return formulaValue{kind: formulaString, text: strings.ReplaceAll(args[0].asString(), args[1].asString(), args[2].asString())}, true
	case "BR":
		if len(args) != 0 {
			return formulaValue{}, false
		}
		return formulaValue{kind: formulaString, text: formulaBRText}, true
	case FlowResourceFormulaFunction:
		// A flow formula resource that another flow formula references reads as
		// the finished value, so BR() is already a line feed (org capture
		// flow_br_surfaces: LEN of such a reference is 3, not 14).
		if len(args) != 1 {
			return formulaValue{}, false
		}
		return renderFormulaBR(args[0], true), true
	case "CASE":
		if len(args) < 4 {
			return formulaValue{}, false
		}
		probe := args[0]
		hasDefault := len(args)%2 == 0
		end := len(args)
		if hasDefault {
			end--
		}
		for i := 1; i+1 < end; i += 2 {
			if compareFormulaValues(probe, args[i], "=") {
				return args[i+1], true
			}
		}
		if hasDefault {
			return args[len(args)-1], true
		}
		return formulaValue{kind: formulaNull}, true
	case "REGEX":
		if len(args) != 2 {
			return formulaValue{}, false
		}
		// REGEX matches the entire text, as Java's String.matches does;
		// native rows: native_formula_permission_regex/org.tsv (CodeShape, CodeDigitsMatch).
		matches, err := regexp.MatchString(`^(?:`+args[1].asString()+`)$`, args[0].asString())
		if err != nil {
			return formulaValue{}, false
		}
		return formulaValue{kind: formulaBool, bool: matches}, true
	case "INCLUDES":
		if len(args) != 2 {
			return formulaValue{}, false
		}
		if args[0].isNull() {
			return formulaValue{kind: formulaBool}, true
		}
		for _, part := range strings.Split(args[0].asString(), ";") {
			if strings.EqualFold(part, args[1].asString()) {
				return formulaValue{kind: formulaBool, bool: true}, true
			}
		}
		return formulaValue{kind: formulaBool}, true
	case "ISPICKVAL":
		if len(args) != 2 {
			return formulaValue{}, false
		}
		return formulaValue{kind: formulaBool, bool: args[0].asString() == args[1].asString()}, true
	case "TEXT":
		if len(args) != 1 {
			return formulaValue{}, false
		}
		if args[0].kind == formulaDate {
			if value, err := time.Parse(time.RFC3339Nano, args[0].text); err == nil {
				return formulaValue{kind: formulaString, text: value.UTC().Format("2006-01-02 15:04:05Z")}, true
			}
		}
		return formulaValue{kind: formulaString, text: args[0].asString()}, true
	case "LOWER":
		if len(args) != 1 {
			return formulaValue{}, false
		}
		if args[0].isNull() {
			return formulaValue{kind: formulaNull}, true
		}
		return formulaValue{kind: formulaString, text: strings.ToLower(args[0].asString())}, true
	case "UPPER":
		if len(args) != 1 {
			return formulaValue{}, false
		}
		if args[0].isNull() {
			return formulaValue{kind: formulaNull}, true
		}
		return formulaValue{kind: formulaString, text: strings.ToUpper(args[0].asString())}, true
	case "TODAY":
		if len(args) != 0 {
			return formulaValue{}, false
		}
		return formulaValue{kind: formulaDate, text: formulaToday(p.org)}, true
	case "NOW":
		if len(args) != 0 {
			return formulaValue{}, false
		}
		now := time.Now().UTC()
		if p.org != nil && p.org.Now != nil {
			now = p.org.Now().UTC()
		}
		return formulaValue{kind: formulaDate, text: now.Format(time.RFC3339Nano)}, true
	case "MINUTE":
		if !p.defaultValueFormula || len(args) != 1 || args[0].fieldType != storage.FieldTime {
			return formulaValue{}, false
		}
		value, err := time.Parse("15:04:05.999Z", args[0].text)
		if err != nil {
			return formulaValue{}, false
		}
		return formulaValue{kind: formulaNumber, number: float64(value.Minute())}, true
	case "DATE":
		if len(args) != 3 {
			return formulaValue{}, false
		}
		year, ok := formulaIntArg(args[0])
		if !ok {
			return formulaValue{}, false
		}
		month, ok := formulaIntArg(args[1])
		if !ok {
			return formulaValue{}, false
		}
		day, ok := formulaIntArg(args[2])
		if !ok {
			return formulaValue{}, false
		}
		date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
		return formulaValue{kind: formulaDate, text: date.Format("2006-01-02")}, true
	case "DAY", "DAYOFYEAR", "MONTH", "YEAR":
		if len(args) != 1 {
			return formulaValue{}, false
		}
		date, ok := parseFormulaDate(args[0].asString())
		if !ok {
			return formulaValue{}, false
		}
		switch strings.ToUpper(name) {
		case "DAY":
			return formulaValue{kind: formulaNumber, number: float64(date.Day())}, true
		case "DAYOFYEAR":
			return formulaValue{kind: formulaNumber, number: float64(date.YearDay())}, true
		case "MONTH":
			return formulaValue{kind: formulaNumber, number: float64(int(date.Month()))}, true
		default:
			return formulaValue{kind: formulaNumber, number: float64(date.Year())}, true
		}
	case "FLOOR":
		if len(args) != 1 {
			return formulaValue{}, false
		}
		if p.queryBlankNumber && args[0].kind == formulaNull {
			return args[0], true
		}
		number, ok := args[0].asNumber()
		if !ok {
			return formulaValue{}, false
		}
		if p.formulaSurface {
			return formulaNumberValue(math.Trunc(number)), true
		}
		return formulaValue{kind: formulaNumber, number: math.Floor(number)}, true
	case "ROUND":
		if len(args) != 2 {
			return formulaValue{}, false
		}
		if p.queryBlankNumber && args[0].kind == formulaNull {
			return args[0], true
		}
		number, ok := args[0].asNumber()
		if !ok {
			return formulaValue{}, false
		}
		scale, ok := formulaIntArg(args[1])
		if !ok {
			return formulaValue{}, false
		}
		rounded, ok := formulaRound(number, scale)
		if !ok {
			return formulaValue{}, false
		}
		return formulaValue{kind: formulaNumber, number: rounded}, true
	case "ABS":
		if len(args) != 1 {
			return formulaValue{}, false
		}
		if p.queryBlankNumber && args[0].kind == formulaNull {
			return args[0], true
		}
		number, ok := args[0].asNumber()
		if !ok {
			return formulaValue{}, false
		}
		return formulaValue{kind: formulaNumber, number: math.Abs(number)}, true
	case "MOD":
		if len(args) != 2 {
			return formulaValue{}, false
		}
		if p.queryBlankNumber && (args[0].kind == formulaNull || args[1].kind == formulaNull) {
			return formulaValue{kind: formulaNull}, true
		}
		dividend, ok := args[0].asNumber()
		if !ok {
			return formulaValue{}, false
		}
		divisor, ok := args[1].asNumber()
		if !ok {
			return formulaValue{}, false
		}
		if divisor == 0 {
			if p.formulaSurface {
				p.formulaFailure("FormulaEvaluationException", "Division by zero")
			}
			return formulaValue{kind: formulaNull}, true
		}
		return formulaValue{kind: formulaNumber, number: math.Mod(dividend, divisor)}, true
	case "LEN":
		if len(args) != 1 {
			return formulaValue{}, false
		}
		return formulaValue{kind: formulaNumber, number: float64(len(args[0].asString()))}, true
	case "IMAGE":
		if len(args) < 2 || len(args) > 4 {
			return formulaValue{}, false
		}
		src := args[0].asString()
		alt := args[1].asString()
		if len(args) == 2 {
			return formulaValue{kind: formulaString, text: `<img src="` + html.EscapeString(src) + `" alt="` + html.EscapeString(alt) + `" />`}, true
		}
		height := args[2].asString()
		width := ""
		if len(args) == 4 {
			width = args[3].asString()
		}
		text := `<img src="` + html.EscapeString(src) + `" alt="` + html.EscapeString(alt) + `"`
		if height != "" {
			text += ` height="` + html.EscapeString(height) + `"`
		}
		if width != "" {
			text += ` width="` + html.EscapeString(width) + `"`
		}
		return formulaValue{kind: formulaString, text: text + ` />`}, true
	default:
		return formulaValue{}, false
	}
}

func formulaRelationshipFieldValue(org *storage.OrgState, definition storage.ObjectDefinition, record storage.Record, fieldPath, namespace string, evaluating map[string]bool, userID storage.ID, permissionUserFields map[string]storage.Value, setupUserID storage.ID) (formulaValue, bool) {
	parts := strings.Split(fieldPath, ".")
	if org == nil || len(parts) < 2 {
		return formulaValue{}, false
	}
	currentDefinition := definition
	currentRecord := record
	for index, relationship := range parts[:len(parts)-1] {
		resolutionNamespace := formulaSourceNamespace(namespace, currentDefinition)
		lookupField, ok := relationshipLookupField(currentDefinition, resolutionNamespace, relationship)
		if !ok {
			return formulaValue{}, false
		}
		value, ok := formulaStoredField(currentRecord, currentDefinition, lookupField.APIName)
		if !ok && !currentRecord.HasExplicitNull(lookupField.APIName) {
			value, ok = existingSystemFieldValue(currentRecord, lookupField.APIName)
			if !ok && lookupField.APIName == "OwnerId" && currentRecord.System.OwnerID != "" {
				value, ok = storage.IDValue(currentRecord.System.OwnerID), true
			}
		}
		if ok && value.Kind != storage.ValueNull {
			parentID := idFromStorageValue(value)
			if parentID == "" {
				return formulaMissingRelationshipValue(*org, lookupField, parts[index+1:], namespace), true
			}
			if parentRecord, parentDefinition, ok := formulaParentRecord(*org, lookupField, parentID); ok {
				currentRecord = parentRecord
				currentDefinition = parentDefinition
				continue
			}
		}
		if parentRecord, parentDefinition, ok := formulaParentRelationshipRecord(*org, currentRecord, lookupField, relationship, resolutionNamespace); ok {
			currentRecord = parentRecord
			currentDefinition = parentDefinition
			continue
		}
		return formulaMissingRelationshipValue(*org, lookupField, parts[index+1:], namespace), true
	}
	last := parts[len(parts)-1]
	if currentRecord.Object == "" {
		currentRecord.Object = currentDefinition.APIName
	}
	resolutionNamespace := formulaSourceNamespace(namespace, currentDefinition)
	if resolved, ok := storage.ResolveFieldName(currentDefinition, resolutionNamespace, last); ok {
		last = resolved
	}
	if fieldDef, ok := currentDefinition.Fields[last]; ok {
		if fieldDef.Type == storage.FieldSummary {
			engine := Engine{Org: org}
			if value, ok := engine.evaluateSummaryField(currentRecord, fieldDef); ok {
				return formulaStorageValue(value), true
			}
		}
		if strings.TrimSpace(fieldDef.Formula) != "" {
			if evaluating == nil {
				evaluating = make(map[string]bool)
			}
			key := currentDefinition.APIName + "." + string(currentRecord.ID) + "." + last
			if evaluating[key] {
				return formulaValue{kind: formulaNull}, true
			}
			evaluating[key] = true
			nested := formulaParser{
				tokens:               tokenizeFormula(html.UnescapeString(fieldDef.Formula)),
				record:               currentRecord,
				org:                  org,
				definition:           currentDefinition,
				namespace:            formulaFieldSourceNamespace(namespace, currentDefinition, fieldDef),
				evaluating:           evaluating,
				userID:               userID,
				permissionUserFields: permissionUserFields,
				setupUserID:          setupUserID,
			}
			value, ok := nested.parseExpression()
			delete(evaluating, key)
			if ok && nested.peek().typ == formulaTokenEOF {
				return value, true
			}
		}
	}
	if fieldDef, ok := currentDefinition.Fields[last]; ok {
		if value, ok := formulaStoredField(currentRecord, currentDefinition, last); ok && value.Kind != storage.ValueNull {
			return formulaStorageValueForDefinition(value, fieldDef), true
		}
	}
	if fieldDef, ok := currentDefinition.Fields[last]; ok && strings.TrimSpace(fieldDef.DefaultValue) != "" {
		if value, ok := defaultValueForRecordFieldWithOptions(org, currentDefinition, currentRecord, fieldDef, FormulaEvaluationOptions{UserID: userID, PermissionUserFields: permissionUserFields, SetupUserID: setupUserID}); ok {
			return formulaStorageValueForDefinition(value, fieldDef), true
		}
	}
	if fieldDef, ok := currentDefinition.Fields[last]; ok {
		return formulaFieldValueForDefinition(currentRecord, last, fieldDef, currentDefinition), true
	}
	return formulaFieldValue(currentRecord, last), true
}

// A missing related record is null, but its field still has a schema type.
// Do not evaluate defaults or formulas on that nonexistent record.
func formulaMissingRelationshipValue(org storage.OrgState, lookup storage.Field, remaining []string, namespace string) formulaValue {
	if field, name, ok := formulaRelationshipFieldDefinition(org, lookup, remaining, namespace); ok {
		// A parent formula that reads no field still evaluates through an
		// empty lookup (flow_assign_routes, API 62.0 and 67.0: SOQL and an
		// after-save flow read Account.<'a' & BR() & 'b'> on an orphan).
		if formula := strings.TrimSpace(field.Formula); formula != "" && field.Type == storage.FieldCalculated && len(FormulaReferencedFields(formula, false)) == 0 {
			nested := formulaParser{tokens: tokenizeFormula(html.UnescapeString(formula)), org: &org}
			if value, ok := nested.parseExpression(); ok && nested.peek().typ == formulaTokenEOF {
				return value
			}
		}
		value := formulaFieldValueForDefinition(storage.Record{}, name, field, storage.ObjectDefinition{})
		value.missingRelationship = true
		return value
	}
	return formulaValue{kind: formulaNull}
}

// Resolve the terminal schema field without evaluating a related record. Both
// missing-record evaluation and FormulaBuilder validation use this same walk.
func formulaRelationshipFieldDefinition(org storage.OrgState, lookup storage.Field, remaining []string, namespace string) (storage.Field, string, bool) {
	for index, part := range remaining {
		definition, ok := formulaRelationshipRecordDefinition(org, lookup, storage.Record{})
		if !ok {
			break
		}
		resolutionNamespace := formulaSourceNamespace(namespace, definition)
		if index == len(remaining)-1 {
			if canonical, ok := storage.ResolveFieldName(definition, resolutionNamespace, part); ok {
				return definition.Fields[canonical], canonical, true
			}
			break
		}
		lookup, ok = relationshipLookupField(definition, resolutionNamespace, part)
		if !ok {
			break
		}
	}
	return storage.Field{}, "", false
}

// relationshipLookupField finds the lookup behind a relationship of a formula.
// Owner:User reads a lookup to several objects as that one: the owner is empty
// when it is a queue. A queue is a Group.
//
// NATIVE owner_fields/org.tsv OfTest.formulaQuery, formulaTrigger istest 50.0, 62.0, 67.0, 68.0
func relationshipLookupField(definition storage.ObjectDefinition, namespace, relationship string) (storage.Field, bool) {
	if name, target, typed := strings.Cut(relationship, ":"); typed {
		if strings.EqualFold(target, "Queue") {
			target = "Group"
		}
		field, ok := relationshipLookupField(definition, namespace, name)
		if !ok || !slices.ContainsFunc(field.ReferenceTo, func(allowed string) bool { return strings.EqualFold(allowed, target) }) {
			return storage.Field{}, false
		}
		field.ReferenceTo = []string{target}
		return field, true
	}
	for _, lookupName := range relationshipLookupCandidates(relationship) {
		if canonical, ok := storage.ResolveFieldName(definition, namespace, lookupName); ok {
			field := definition.Fields[canonical]
			if field.APIName == "" {
				field.APIName = canonical
			}
			if len(field.ReferenceTo) > 0 {
				return field, true
			}
		}
	}
	names := make([]string, 0, len(definition.Fields))
	for name := range definition.Fields {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		field := definition.Fields[name]
		if field.APIName == "" {
			field.APIName = name
		}
		if len(field.ReferenceTo) == 0 {
			continue
		}
		if relationshipNameMatches(namespace, field, relationship) {
			return field, true
		}
	}
	return storage.Field{}, false
}

func relationshipLookupCandidates(relationship string) []string {
	relationship = strings.TrimSpace(relationship)
	if relationship == "" {
		return nil
	}
	candidates := []string(nil)
	if strings.HasSuffix(relationship, "__r") {
		candidates = append(candidates, strings.TrimSuffix(relationship, "__r")+"__c")
	}
	if !strings.HasSuffix(relationship, "__r") && !strings.HasSuffix(relationship, "Id") {
		candidates = append(candidates, relationship+"Id")
	}
	return candidates
}

func relationshipNameMatches(namespace string, field storage.Field, relationship string) bool {
	for _, candidate := range formulaRelationshipNames(field) {
		if strings.EqualFold(candidate, relationship) ||
			strings.EqualFold(storage.NamespaceTokenName(namespace, candidate), relationship) ||
			strings.EqualFold(storage.StripNamespaceToken(namespace, candidate), relationship) {
			return true
		}
	}
	return false
}

func formulaRelationshipNames(field storage.Field) []string {
	names := []string(nil)
	if field.RelationshipName != "" {
		names = append(names, field.RelationshipName)
	}
	apiName := field.APIName
	switch {
	case strings.HasSuffix(apiName, "__c"):
		names = append(names, strings.TrimSuffix(apiName, "__c")+"__r")
	case strings.HasSuffix(apiName, "Id") && len(apiName) > len("Id"):
		names = append(names, strings.TrimSuffix(apiName, "Id"))
	}
	return names
}

func formulaParentRecord(org storage.OrgState, lookupField storage.Field, id storage.ID) (storage.Record, storage.ObjectDefinition, bool) {
	for _, targetName := range lookupField.ReferenceTo {
		canonical, ok := storage.ResolveObjectName(org, targetName)
		if !ok {
			continue
		}
		target := org.Objects[canonical]
		_, record, ok := storage.LookupRecordByID(target.Records, id)
		if ok && !record.System.IsDeleted {
			return record, target.Definition, true
		}
	}
	return storage.Record{}, storage.ObjectDefinition{}, false
}

func formulaParentRelationshipRecord(org storage.OrgState, record storage.Record, lookupField storage.Field, relationship, namespace string) (storage.Record, storage.ObjectDefinition, bool) {
	if len(record.ParentRelationships) == 0 {
		return storage.Record{}, storage.ObjectDefinition{}, false
	}
	for name, parent := range record.ParentRelationships {
		if !formulaRelationshipAliasMatches(namespace, lookupField, relationship, name) {
			continue
		}
		if definition, ok := formulaRelationshipRecordDefinition(org, lookupField, parent); ok {
			return parent, definition, true
		}
	}
	return storage.Record{}, storage.ObjectDefinition{}, false
}

func formulaRelationshipRecordDefinition(org storage.OrgState, lookupField storage.Field, record storage.Record) (storage.ObjectDefinition, bool) {
	if strings.TrimSpace(record.Object) != "" {
		if canonical, ok := storage.ResolveObjectName(org, record.Object); ok {
			return org.Objects[canonical].Definition, true
		}
	}
	for _, targetName := range lookupField.ReferenceTo {
		if canonical, ok := storage.ResolveObjectName(org, targetName); ok {
			return org.Objects[canonical].Definition, true
		}
	}
	return storage.ObjectDefinition{}, false
}

func formulaRelationshipAliasMatches(namespace string, lookupField storage.Field, relationship, stored string) bool {
	candidates := append([]string{relationship}, formulaRelationshipNames(lookupField)...)
	for _, candidate := range candidates {
		if formulaRelationshipNameEqual(namespace, stored, candidate) {
			return true
		}
	}
	return false
}

func formulaRelationshipNameEqual(namespace, left, right string) bool {
	return storage.MatchesAPIName(namespace, left, right)
}

func formulaFieldValue(record storage.Record, field string) formulaValue {
	if field == "Id" {
		if record.ID == "" {
			return formulaValue{kind: formulaNull}
		}
		return formulaValue{kind: formulaString, text: string(record.ID)}
	}
	if record.ExplicitNulls[field] {
		return formulaValue{kind: formulaNull}
	}
	value, ok := formulaRecordField(record, field)
	if !ok || value.Kind == storage.ValueNull {
		return formulaValue{kind: formulaNull}
	}
	return formulaStorageValue(value)
}

func formulaFieldValueForDefinition(record storage.Record, field string, fieldDef storage.Field, definition storage.ObjectDefinition) formulaValue {
	if field == "Id" {
		value := formulaFieldValue(record, field)
		value.fieldType = fieldDef.Type
		value.display = strings.ToUpper(fieldDef.DisplayType)
		return value
	}
	if record.ExplicitNulls[field] {
		return formulaValue{kind: formulaNull, fieldType: fieldDef.Type, display: strings.ToUpper(fieldDef.DisplayType)}
	}
	value, ok := formulaStoredField(record, definition, field)
	if !ok || value.Kind == storage.ValueNull {
		return formulaValue{kind: formulaNull, fieldType: fieldDef.Type, display: strings.ToUpper(fieldDef.DisplayType)}
	}
	return formulaStorageValueForDefinition(value, fieldDef)
}

func formulaRecordField(record storage.Record, field string) (storage.Value, bool) {
	return formulaStoredField(record, storage.ObjectDefinition{}, field)
}

func formulaStoredField(record storage.Record, definition storage.ObjectDefinition, field string) (storage.Value, bool) {
	if value, ok := record.GetField(field); ok {
		return value, true
	}
	// Legacy records without an object type store fields by short name.
	if local := storage.StripAnyNamespaceToken(field); local != field {
		if record.Object == "" && len(definition.Fields) == 0 {
			return record.GetField(local)
		}
		return record.LegacyPackageField(definition, field)
	}
	for candidate, value := range record.Fields {
		if storage.MatchesAPIName("", candidate, field) {
			if storage.HasExactFieldName(definition, field) && storage.HasExactFieldName(definition, candidate) {
				continue
			}
			return value, true
		}
	}
	return storage.Value{}, false
}

func formulaStorageValue(value storage.Value) formulaValue {
	if value.Kind == storage.ValueNull {
		return formulaValue{kind: formulaNull}
	}
	switch value.Kind {
	case storage.ValueString:
		return formulaValue{kind: formulaString, text: value.String}
	case storage.ValueDate, storage.ValueDateTime:
		return formulaValue{kind: formulaDate, text: value.String}
	case storage.ValueDecimal:
		number, err := strconv.ParseFloat(value.Decimal, 64)
		if err != nil {
			return formulaValue{kind: formulaString, text: value.Decimal}
		}
		return formulaValue{kind: formulaNumber, number: number, numberText: normalizeFormulaNumberText(value.Decimal)}
	case storage.ValueID:
		return formulaValue{kind: formulaString, text: string(value.ID)}
	case storage.ValueInteger:
		return formulaValue{kind: formulaNumber, number: float64(value.Integer), numberText: strconv.FormatInt(value.Integer, 10)}
	case storage.ValueBoolean:
		return formulaValue{kind: formulaBool, bool: value.Boolean}
	default:
		return formulaValue{kind: formulaString, text: fmt.Sprint(value)}
	}
}

func formulaStorageValueForDefinition(value storage.Value, fieldDef storage.Field) formulaValue {
	out := formulaStorageValue(value)
	out.fieldType = fieldDef.Type
	out.display = strings.ToUpper(fieldDef.DisplayType)
	if out.kind == formulaNumber && out.display == "PERCENT" {
		out.number = out.number / 100
		out.numberText = normalizeFormulaNumberText(strconv.FormatFloat(out.number, 'f', -1, 64))
	}
	return out
}

func validationFieldBlank(record storage.Record, field string) bool {
	return formulaFieldValue(record, field).blank()
}

func validationFieldEquals(record storage.Record, field, want string) bool {
	return compareFormulaValues(formulaFieldValue(record, field), formulaValue{kind: formulaString, text: want}, "=")
}

func compareFormulaValues(left, right formulaValue, op string) bool {
	// A blank text field compares as empty text while retaining its null
	// representation for field projection and NULLVALUE/ISNULL semantics.
	if left.kind == formulaNull && left.fieldType == storage.FieldString {
		left.kind = formulaString
	}
	if right.kind == formulaNull && right.fieldType == storage.FieldString {
		right.kind = formulaString
	}
	if left.kind == formulaNull || right.kind == formulaNull {
		switch op {
		case "=":
			return left.kind == formulaNull && right.kind == formulaNull
		case "!=", "<>":
			return false
		default:
			return false
		}
	}
	if (left.kind == formulaNumber || right.kind == formulaNumber) && left.kind != formulaNull && right.kind != formulaNull {
		ln, lok := left.asNumber()
		rn, rok := right.asNumber()
		if lok && rok {
			switch op {
			case "=", "==":
				return ln == rn
			case "!=", "<>":
				return ln != rn
			case "<":
				return ln < rn
			case ">":
				return ln > rn
			case "<=":
				return ln <= rn
			case ">=":
				return ln >= rn
			}
		}
	}
	if left.kind == formulaBool || right.kind == formulaBool {
		lb := left.truthy()
		rb := right.truthy()
		switch op {
		case "=", "==":
			return lb == rb
		case "!=", "<>":
			return lb != rb
		default:
			return false
		}
	}
	ls := left.asString()
	rs := right.asString()
	if (left.idLike() || right.idLike()) && (op == "=" || op == "==" || op == "!=" || op == "<>") {
		if equal, ok := formulaIDTextEqual(ls, rs); ok {
			switch op {
			case "=", "==":
				return equal
			case "!=", "<>":
				return !equal
			}
		}
	}
	switch op {
	case "=", "==":
		return ls == rs
	case "!=", "<>":
		return ls != rs
	case "<":
		return ls < rs
	case ">":
		return ls > rs
	case "<=":
		return ls <= rs
	case ">=":
		return ls >= rs
	default:
		return false
	}
}

func (v formulaValue) idLike() bool {
	return v.fieldType == storage.FieldID || v.fieldType == storage.FieldReference || strings.EqualFold(v.display, "ID")
}

func formulaIDTextEqual(left, right string) (bool, bool) {
	left = strings.TrimSpace(left)
	right = strings.TrimSpace(right)
	if storage.ValidateID(storage.ID(left)) != nil || storage.ValidateID(storage.ID(right)) != nil {
		return false, false
	}
	if len(left) >= 15 && len(right) >= 15 {
		return left[:15] == right[:15], true
	}
	return left == right, true
}

func (v formulaValue) truthy() bool {
	switch v.kind {
	case formulaBool:
		return v.bool
	case formulaNumber:
		return v.number != 0
	case formulaString:
		return v.text != ""
	default:
		return false
	}
}

func (v formulaValue) blank() bool {
	return v.kind == formulaNull || (v.kind == formulaString && v.text == "")
}

func (v formulaValue) isNull() bool {
	if v.fieldType == storage.FieldString || v.fieldType == storage.FieldReference {
		return false
	}
	return v.kind == formulaNull
}

func (v formulaValue) asString() string {
	switch v.kind {
	case formulaBool:
		if v.bool {
			return "true"
		}
		return "false"
	case formulaNumber:
		if v.numberText != "" {
			return v.numberText
		}
		return strconv.FormatFloat(v.number, 'f', -1, 64)
	case formulaString:
		return v.text
	case formulaDate:
		return v.text
	default:
		return ""
	}
}

func formulaNumberValue(number float64) formulaValue {
	return formulaValue{kind: formulaNumber, number: number}
}

func formulaNumberValueFromText(text string) (formulaValue, bool) {
	text = normalizeFormulaNumberText(text)
	number, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return formulaValue{}, false
	}
	return formulaValue{kind: formulaNumber, number: number, numberText: text}, true
}

func normalizeFormulaNumberText(text string) string {
	text = strings.TrimSpace(text)
	if strings.Contains(text, ".") {
		text = strings.TrimRight(text, "0")
		text = strings.TrimRight(text, ".")
	}
	if text == "" || text == "-0" {
		return "0"
	}
	return text
}

func preciseFormulaNumberBinary(op string, left, right formulaValue) (formulaValue, bool) {
	leftRat, ok := formulaNumberRat(left)
	if !ok {
		return formulaValue{}, false
	}
	rightRat, ok := formulaNumberRat(right)
	if !ok {
		return formulaValue{}, false
	}
	result := new(big.Rat)
	scale := 0
	switch op {
	case "+":
		result.Add(leftRat, rightRat)
		scale = max(formulaNumberScale(left), formulaNumberScale(right))
	case "-":
		result.Sub(leftRat, rightRat)
		scale = max(formulaNumberScale(left), formulaNumberScale(right))
	case "*":
		result.Mul(leftRat, rightRat)
		scale = formulaNumberScale(left) + formulaNumberScale(right)
	default:
		return formulaValue{}, false
	}
	return formulaNumberValueFromText(result.FloatString(scale))
}

func formulaNumberRat(value formulaValue) (*big.Rat, bool) {
	text := strings.TrimSpace(value.numberText)
	if text == "" {
		text = strconv.FormatFloat(value.number, 'f', -1, 64)
	}
	rat, ok := new(big.Rat).SetString(text)
	return rat, ok
}

func formulaNumberScale(value formulaValue) int {
	text := strings.TrimSpace(value.numberText)
	if text == "" {
		text = strconv.FormatFloat(value.number, 'f', -1, 64)
	}
	if i := strings.IndexByte(text, '.'); i >= 0 {
		return len(text) - i - 1
	}
	return 0
}

func (v formulaValue) asNumber() (float64, bool) {
	switch v.kind {
	case formulaNull:
		return 0, true
	case formulaNumber:
		return v.number, true
	case formulaString:
		number, err := strconv.ParseFloat(v.text, 64)
		return number, err == nil
	default:
		return 0, false
	}
}

func formulaIntArg(value formulaValue) (int, bool) {
	number, ok := value.asNumber()
	if !ok {
		return 0, false
	}
	return int(number), true
}

func formulaCaseSafeID(text string) string {
	if len(text) != 15 {
		return text
	}
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ012345"
	var suffix strings.Builder
	for chunk := 0; chunk < 3; chunk++ {
		bits := 0
		for offset := 0; offset < 5; offset++ {
			ch := text[chunk*5+offset]
			if ch >= 'A' && ch <= 'Z' {
				bits |= 1 << offset
			}
		}
		suffix.WriteByte(alphabet[bits])
	}
	return text + suffix.String()
}

func formulaRound(number float64, scale int) (float64, bool) {
	if math.IsNaN(number) || math.IsInf(number, 0) {
		return 0, false
	}
	factor := math.Pow10(absInt(scale))
	if factor == 0 || math.IsInf(factor, 0) {
		return 0, false
	}
	if scale >= 0 {
		return math.Round(number*factor) / factor, true
	}
	return math.Round(number/factor) * factor, true
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}

func formulaToday(org *storage.OrgState) string {
	if org != nil && org.Today != nil {
		return org.Today().Format(time.DateOnly)
	}
	if org != nil && org.Now != nil {
		return org.Now().UTC().Format(time.DateOnly)
	}
	return time.Now().UTC().Format(time.DateOnly)
}

func formulaDateAddDays(dateText string, days float64, op string) (formulaValue, bool) {
	if op == "-" {
		days = -days
	}
	if date, ok := parseFormulaDateTime(dateText); ok && formulaDateTextIncludesTime(dateText) {
		return formulaValue{kind: formulaDate, text: date.Add(formulaDayDuration(days)).UTC().Format(time.RFC3339)}, true
	}
	date, ok := parseFormulaDate(dateText)
	if !ok {
		return formulaValue{}, false
	}
	return formulaValue{kind: formulaDate, text: date.Add(formulaDayDuration(days)).Format("2006-01-02")}, true
}

func formulaDayDuration(days float64) time.Duration {
	milliseconds := math.Round(days * 24 * 60 * 60 * 1000)
	return time.Duration(milliseconds) * time.Millisecond
}

func formulaDateDiffDays(leftText, rightText string) (float64, bool) {
	left, ok := parseFormulaDate(leftText)
	if !ok {
		return 0, false
	}
	right, ok := parseFormulaDate(rightText)
	if !ok {
		return 0, false
	}
	return left.Sub(right).Hours() / 24, true
}

func parseFormulaDate(text string) (time.Time, bool) {
	text = strings.TrimSpace(text)
	if len(text) >= len("2006-01-02") {
		text = text[:len("2006-01-02")]
	}
	date, err := time.Parse("2006-01-02", text)
	if err != nil {
		return time.Time{}, false
	}
	return date, true
}

func parseFormulaDateTime(text string) (time.Time, bool) {
	text = strings.TrimSpace(text)
	for _, layout := range []string{
		time.RFC3339Nano,
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
	} {
		if value, err := time.Parse(layout, text); err == nil {
			return value, true
		}
	}
	return time.Time{}, false
}

func formulaDateTextIncludesTime(text string) bool {
	return strings.ContainsAny(strings.TrimSpace(text), "Tt ")
}

func looksLikeFormulaDate(text string) bool {
	_, ok := parseFormulaDate(text)
	return ok
}

// materializedFormulaFieldValue applies declared currency formula scale only at
// the field-result boundary. Formula inputs and Decimal arithmetic retain their
// original precision and rounding behavior.
func materializedFormulaFieldValue(field storage.Field, value formulaValue) (storage.Value, bool, bool) {
	if field.Type == storage.FieldCalculated &&
		strings.TrimSpace(field.Formula) != "" &&
		strings.EqualFold(strings.TrimSpace(field.DisplayType), "CURRENCY") &&
		value.kind == formulaNumber && field.Scale >= 0 && (field.ScaleSpecified || field.Scale > 0) {
		if rational, ok := formulaNumberRat(value); ok {
			return storage.DecimalValue(rational.FloatString(field.Scale)), false, true
		}
	}
	if value.kind == formulaString && field.Type == storage.FieldString && strings.EqualFold(strings.TrimSpace(value.text), "null") {
		// A text result spelled null is text, not the workflow NULL keyword
		// (flow_assign_routes, API 62.0 and 67.0: a flow assigns "null").
		return storage.StringValue(value.text), false, true
	}
	return workflowLiteralValue(field, value.asString())
}

// Only an explicitly declared Currency formula policy changes typed numeric
// operands. Literal NULL, missing text and unknown fields remain null.
func currencyFormulaBlankAsZero(field storage.Field) bool {
	return field.Type == storage.FieldCalculated && strings.TrimSpace(field.Formula) != "" &&
		strings.EqualFold(strings.TrimSpace(field.DisplayType), "CURRENCY") &&
		strings.EqualFold(strings.TrimSpace(field.FormulaTreatBlanksAs), "BlankAsZero")
}

func firstPermissionFields(fields []map[string]storage.Value) map[string]storage.Value {
	if len(fields) > 0 {
		return fields[0]
	}
	return nil
}

func (e *Engine) formulaEvaluationOptions() FormulaEvaluationOptions {
	if e == nil {
		return FormulaEvaluationOptions{}
	}
	userID, fields := e.UserID, e.PermissionUserFields
	if userID == "" && e.Org != nil {
		userID, fields = e.Org.FormulaContext()
	}
	if userID == "" {
		userID = storage.DefaultUserID
	}
	return FormulaEvaluationOptions{UserID: userID, PermissionUserFields: fields, PermissionSources: e.formulaPermissionSources}
}

// setupFormulaEvaluationOptions adds the system setup actor (small-clusters
// $Setup hierarchy lookups) to the current principal (q1formula).
func (e *Engine) setupFormulaEvaluationOptions() FormulaEvaluationOptions {
	options := e.formulaEvaluationOptions()
	if e != nil {
		options.SetupUserID = e.systemUserID()
	}
	return options
}

// The mixed after-save rows reference prior fields directly in Flow formulas.
// The matcher limits these references to simple field names outside literals.
var capturedAfterSavePriorReference = regexp.MustCompile(`(?i)\$Record__Prior\.([A-Za-z_][A-Za-z0-9_]*)`)

// flowFormulaEvaluationOptions is setupFormulaEvaluationOptions for a flow.
func (e *Engine) flowFormulaEvaluationOptions() FormulaEvaluationOptions {
	options := e.setupFormulaEvaluationOptions()
	options.FlowContext = true
	options.FlowRecordID = e != nil && !e.EarlierRefusalsOnly
	options.flowNumberNulls = true
	options.capturedAfterSaveSystemFields = e != nil && e.capturedMixedAfterSave
	return options
}

// QueryBlanks makes the options treat an empty number in the formula of a field as a query
// does. The queries of SOQL and the filters of a flow ask here.
func (options *FormulaEvaluationOptions) QueryBlanks(field storage.Field) {
	if field.Type != storage.FieldCalculated || !strings.EqualFold(strings.TrimSpace(field.FormulaTreatBlanksAs), "BlankAsBlank") {
		return
	}
	switch strings.ToUpper(strings.TrimSpace(field.DisplayType)) {
	case "DOUBLE", "DECIMAL", "CURRENCY":
		options.PreserveNumericNull, options.QueryBlankNumber = true, true
	}
}

func firstFormulaOptions(options []FormulaEvaluationOptions) FormulaEvaluationOptions {
	if len(options) > 0 {
		return options[0]
	}
	return FormulaEvaluationOptions{}
}

// customLabelValue reads $Label.Name and $Label.namespace.Name from the project
// labels (load_defaults_formula_text: a loadDefaults construction evaluates a
// Text formula that concatenates a label, API 62 and 67).
func (p *formulaParser) customLabelValue(field string) (formulaValue, bool) {
	const prefix = "$Label."
	if p.org == nil || len(field) <= len(prefix) || !strings.EqualFold(field[:len(prefix)], prefix) {
		return formulaValue{}, false
	}
	namespace, name := "", field[len(prefix):]
	if dot := strings.Index(name, "."); dot > 0 {
		namespace, name = name[:dot], name[dot+1:]
	}
	labelNamespaces := []string{namespace}
	if namespace == "" && p.org.Namespace != "" {
		labelNamespaces = append(labelNamespaces, p.org.Namespace)
	}
	for _, wanted := range labelNamespaces {
		fallback, found := "", false
		for _, label := range p.org.Metadata.Labels {
			if !strings.EqualFold(strings.TrimSpace(label.Name), name) || !strings.EqualFold(strings.TrimSpace(label.Namespace), wanted) {
				continue
			}
			if language := strings.TrimSpace(label.Language); language == "" || strings.EqualFold(language, "en_US") {
				return formulaValue{kind: formulaString, text: label.Value}, true
			}
			if !found {
				fallback, found = label.Value, true
			}
		}
		if found {
			return formulaValue{kind: formulaString, text: fallback}, true
		}
	}
	return formulaValue{}, false
}
