package visualforce

import (
	"fmt"
	"html"
	"net/url"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/resource"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

var errNoExpression = fmt.Errorf("no expression")

type expressionText struct {
	plain string
	pdf   string
}

func (text expressionText) display() string {
	if text.pdf != "" {
		return text.pdf
	}
	return text.plain
}

func EvaluateExpression(raw string, ctx *ExpressionContext) (string, error) {
	text, err := evaluateExpressionText(raw, ctx, false)
	return text.plain, err
}

func evaluateExpressionText(raw string, ctx *ExpressionContext, displayText bool) (expressionText, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return expressionText{}, nil
	}
	var expr Expression
	var err error
	if ctx != nil && ctx.syntax != nil {
		expr, err = ctx.syntax.parse(raw)
	} else {
		expr, err = parseExpression(raw)
	}
	if err != nil {
		if err.Error() == errNoExpression.Error() {
			return expressionText{plain: raw}, nil
		}
		return expressionText{}, err
	}
	if global := unsupportedVisualforceGlobal(expr); global != "" {
		return expressionText{}, vm.NewUnsupportedFeatureError(fmt.Sprintf("%s: unsupported Visualforce global", global))
	}
	value, err := evaluateExpressionNode(expr, ctx)
	if err != nil {
		return expressionText{}, err
	}
	switch value.Kind {
	case vm.ValueNull:
		return expressionText{}, nil
	case vm.ValueString:
		return expressionText{plain: value.Text}, nil
	case vm.ValueDecimal:
		text := value.String()
		// Direct StandardController fields use numeric display (for example,
		// AnnualRevenue: 12.50 -> 12.5). Apex Decimal bindings and formula
		// results retain their captured scale (decimals and SQRT/EXP/LN).
		if standardControllerFieldOutput(expr, ctx) && !strings.EqualFold(value.Runtime, "Double") && !strings.EqualFold(value.Static, "Double") && strings.Contains(text, ".") && !strings.ContainsAny(text, "eE") {
			text = strings.TrimSuffix(strings.TrimRight(text, "0"), ".")
		}
		return expressionText{plain: text}, nil
	}
	text := expressionText{plain: value.String()}
	if displayText && ctx != nil && ctx.pdfOutput && value.Kind == vm.ValueObject && (value.Type == "Date" || value.Type == "Datetime") {
		// A PDF text merge displays typed temporal values in GMT.
		if formatted, err := formatOutputTextDate(value, "EEE MMM dd HH:mm:ss z yyyy"); err == nil {
			text.pdf = formatted
		}
	}
	return text, nil
}

func standardControllerFieldOutput(expr Expression, ctx *ExpressionContext) bool {
	if ctx == nil || ctx.standardRecordRoot == "" {
		return false
	}
	if parts, static := standardStaticFieldPath(expr); static {
		return len(parts) > 1 && strings.EqualFold(parts[0], ctx.standardRecordRoot)
	}
	if indexed, ok := expr.(indexExpr); ok {
		parts, static := standardStaticFieldPath(indexed.target)
		return static && len(parts) == 1 && strings.EqualFold(parts[0], ctx.standardRecordRoot)
	}
	return false
}

func RenderExpressionTemplate(raw string, ctx *ExpressionContext) (string, error) {
	text, err := renderExpressionTemplate(raw, ctx, false)
	return text.plain, err
}

func renderDisplayTemplate(raw string, ctx *ExpressionContext) (string, error) {
	text, err := renderExpressionTemplate(raw, ctx, true)
	return text.display(), err
}

func renderExpressionTemplate(raw string, ctx *ExpressionContext, displayText bool) (expressionText, error) {
	if !strings.Contains(raw, "{!") {
		return expressionText{plain: raw}, nil
	}
	var plain, pdf strings.Builder
	writeLiteral := func(literal string) {
		plain.WriteString(literal)
		if pdf.Len() != 0 {
			pdf.WriteString(literal)
		}
	}
	pos := 0
	for pos < len(raw) {
		next := strings.Index(raw[pos:], "{!")
		if next < 0 {
			writeLiteral(raw[pos:])
			break
		}
		start := pos + next
		writeLiteral(raw[pos:start])
		end := findExpressionTemplateEnd(raw, start+2)
		if end < 0 {
			writeLiteral(raw[start:])
			break
		}
		text, err := evaluateExpressionText(raw[start+2:end], ctx, displayText)
		if err != nil {
			return expressionText{}, err
		}
		if pdf.Len() != 0 {
			pdf.WriteString(text.display())
		} else if text.pdf != "" {
			pdf.WriteString(plain.String())
			pdf.WriteString(text.pdf)
		}
		plain.WriteString(text.plain)
		pos = end + 1
	}
	return expressionText{plain: plain.String(), pdf: pdf.String()}, nil
}

func findExpressionTemplateEnd(raw string, offset int) int {
	var quote rune
	escaped := false
	for i, r := range raw[offset:] {
		pos := offset + i
		if quote != 0 {
			if escaped {
				escaped = false
				continue
			}
			if r == '\\' {
				escaped = true
				continue
			}
			if r == quote {
				quote = 0
			}
			continue
		}
		if r == '\'' || r == '"' {
			quote = r
			continue
		}
		if r == '}' {
			return pos
		}
	}
	return -1
}

type ExpressionContext struct {
	Controller               vm.Value
	Extensions               []vm.Value
	StandardController       vm.Value
	AuthorizedStandardFields map[string]storage.Value
	CurrentPage              vm.Value
	VM                       *vm.VM
	Variables                map[string]vm.Value
	Records                  map[string][]vm.Value
	Scope                    *ScopeStack
	ProjectNamespace         string
	ComponentReferenceScope  *componentReferenceScope
	pdfOutput                bool
	escapeLiteralAmpersands  bool
	evaluationError          error
	repetitionFieldAccess    bool
	standardRecordRoot       string
	syntax                   *expressionSyntaxCache
	messageChannelTokens     map[string]string
}

type expressionSyntaxEntry struct {
	expr Expression
	err  error
}

// The cache stores syntax only, never evaluated values. It is bounded to one
// render and populated lazily so hidden branches retain their existing behavior.
type expressionSyntaxCache struct {
	entries map[string]expressionSyntaxEntry
	bytes   int
}

func (c *expressionSyntaxCache) parse(raw string) (Expression, error) {
	if entry, ok := c.entries[raw]; ok {
		return entry.expr, entry.err
	}
	expr, err := parseExpression(raw)
	if len(c.entries) < 256 && c.bytes+len(raw) <= 64*1024 {
		if c.entries == nil {
			c.entries = make(map[string]expressionSyntaxEntry)
		}
		c.entries[raw] = expressionSyntaxEntry{expr: expr, err: err}
		c.bytes += len(raw)
	}
	return expr, err
}

func (ctx *ExpressionContext) beginEvaluation() {
	if ctx != nil {
		ctx.evaluationError = nil
		ctx.standardRecordRoot = ""
	}
}

func (ctx *ExpressionContext) takeEvaluationError() error {
	if ctx == nil {
		return nil
	}
	err := ctx.evaluationError
	ctx.evaluationError = nil
	return err
}

func evaluateExpressionNode(expr Expression, ctx *ExpressionContext) (vm.Value, error) {
	if ctx == nil {
		ctx = &ExpressionContext{}
	}
	ctx.beginEvaluation()
	value := evalExpressionValue(expr, ctx)
	if err := ctx.takeEvaluationError(); err != nil {
		return vm.Null, err
	}
	return value, nil
}

type Expression interface {
	Eval(ctx *ExpressionContext) *vm.Value
}

type literalExpr struct {
	value vm.Value
}

func (expr literalExpr) Eval(ctx *ExpressionContext) *vm.Value {
	_ = ctx
	return &expr.value
}

type identifierExpr struct {
	parts []string
}

func (expr identifierExpr) Eval(ctx *ExpressionContext) *vm.Value {
	if ctx == nil {
		return &vm.Null
	}
	if len(expr.parts) == 0 {
		return &vm.Null
	}
	if strings.EqualFold(expr.parts[0], "$label") {
		label := resolveLabel(expr.parts, ctx)
		return &label
	}
	if strings.EqualFold(expr.parts[0], "$resource") {
		resourceValue := resolveResource(expr.parts, ctx)
		return &resourceValue
	}
	if strings.EqualFold(expr.parts[0], "$currentpage") {
		value := resolveValueByIdentifier(ctx, expr.parts)
		return &value
	}
	value := resolveValueByIdentifier(ctx, expr.parts)
	return &value
}

type functionExpr struct {
	name string
	args []Expression
}

func (expr functionExpr) Eval(ctx *ExpressionContext) *vm.Value {
	if expr.name == "" {
		return &vm.Null
	}
	switch strings.ToUpper(expr.name) {
	case "IF":
		if len(expr.args) < 2 {
			return &vm.Null
		}
		condition := evalExpressionValue(expr.args[0], ctx)
		if expressionEvaluationFailed(ctx) {
			return &vm.Null
		}
		truthy := isTruthy(&condition)
		if truthy {
			if len(expr.args) >= 2 {
				return evalExpressionPointer(expr.args[1], ctx)
			}
			return &vm.Null
		}
		if len(expr.args) >= 3 {
			return evalExpressionPointer(expr.args[2], ctx)
		}
		return &vm.Null
	case "CASESAFEID", "TEXT":
		if len(expr.args) == 0 {
			return &vm.Null
		}
		value := evalExpressionValue(expr.args[0], ctx)
		if expressionEvaluationFailed(ctx) {
			return &vm.Null
		}
		return &value
	case "UPPER":
		return evalVisualforceStringFunction(ctx, expr.args, strings.ToUpper)
	case "LOWER":
		return evalVisualforceStringFunction(ctx, expr.args, strings.ToLower)
	case "URLENCODE":
		return evalVisualforceStringFunction(ctx, expr.args, url.QueryEscape)
	case "URLDECODE":
		return evalVisualforceURLDecodeFunction(ctx, expr.args)
	case "JSENCODE":
		return evalVisualforceStringFunction(ctx, expr.args, escapeVisualforceFormulaJavaScript)
	case "HTMLENCODE":
		return evalVisualforceStringFunction(ctx, expr.args, html.EscapeString)
	case "JSINHTMLENCODE":
		return evalVisualforceStringFunction(ctx, expr.args, escapeVisualforceFormulaJSInHTML)
	case "ISNULL":
		if len(expr.args) == 0 {
			return &vm.Null
		}
		value := evalExpressionValue(expr.args[0], ctx)
		if expressionEvaluationFailed(ctx) {
			return &vm.Null
		}
		out := vm.Bool(value.Kind == vm.ValueNull)
		return &out
	case "ISBLANK":
		if len(expr.args) == 0 {
			out := vm.Bool(true)
			return &out
		}
		value := evalExpressionValue(expr.args[0], ctx)
		if expressionEvaluationFailed(ctx) {
			return &vm.Null
		}
		out := vm.Bool(isValueNullOrBlank(value))
		// Native r_fn_isblank_empty distinguishes a non-null empty Apex
		// String from the null returned by r_fn_isblank_null.
		if value.Kind == vm.ValueString && value.Text == "" {
			out = vm.Bool(false)
		}
		return &out
	case "NOT":
		if len(expr.args) == 0 {
			return &vm.Null
		}
		value := evalExpressionValue(expr.args[0], ctx)
		if expressionEvaluationFailed(ctx) {
			return &vm.Null
		}
		out := vm.Bool(!isTruthy(&value))
		return &out
	case "AND":
		for _, arg := range expr.args {
			value := evalExpressionValue(arg, ctx)
			if expressionEvaluationFailed(ctx) {
				return &vm.Null
			}
			if !isTruthy(&value) {
				out := vm.Bool(false)
				return &out
			}
		}
		out := vm.Bool(true)
		return &out
	case "OR":
		for _, arg := range expr.args {
			value := evalExpressionValue(arg, ctx)
			if expressionEvaluationFailed(ctx) {
				return &vm.Null
			}
			if isTruthy(&value) {
				out := vm.Bool(true)
				return &out
			}
		}
		out := vm.Bool(false)
		return &out
	default:
		if value, handled := evalVisualforceFormulaFunction(ctx, expr.name, expr.args); handled {
			return value
		}
		if len(expr.args) == 0 {
			return &vm.Null
		}
		return evalExpressionPointer(expr.args[0], ctx)
	}
}

func evalVisualforceStringFunction(ctx *ExpressionContext, args []Expression, transform func(string) string) *vm.Value {
	if len(args) == 0 {
		return &vm.Null
	}
	value := evalExpressionValue(args[0], ctx)
	if expressionEvaluationFailed(ctx) || value.Kind == vm.ValueNull {
		return &vm.Null
	}
	out := vm.String(transform(value.String()))
	return &out
}

func evalVisualforceURLDecodeFunction(ctx *ExpressionContext, args []Expression) *vm.Value {
	if len(args) == 0 {
		return &vm.Null
	}
	value := evalExpressionValue(args[0], ctx)
	if expressionEvaluationFailed(ctx) || value.Kind == vm.ValueNull {
		return &vm.Null
	}
	decoded, err := url.QueryUnescape(value.String())
	if err != nil {
		return &value
	}
	out := vm.String(decoded)
	return &out
}

func isTruthy(raw *vm.Value) bool {
	if raw == nil {
		return false
	}
	value := *raw
	switch value.Kind {
	case vm.ValueString:
		return strings.TrimSpace(value.Text) != ""
	case vm.ValueBool:
		return value.Bool
	case vm.ValueInt:
		return value.Int != 0
	case vm.ValueDecimal:
		return value.Decimal != 0
	case vm.ValueNull:
		return false
	default:
		if value.Kind == vm.ValueObject {
			return value.Text != "" || len(value.Fields) > 0 || len(value.Coll.GetList()) > 0
		}
	}
	return false
}

type exprParser struct {
	source string
	pos    int
}

func parseExpression(source string) (Expression, error) {
	p := &exprParser{source: strings.TrimSpace(source)}
	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	p.skipSpace()
	if p.pos != len(p.source) {
		return nil, fmt.Errorf("unexpected token at %d", p.pos)
	}
	return expr, nil
}

func (p *exprParser) parsePrimary() (Expression, error) {
	p.skipSpace()
	if p.pos >= len(p.source) {
		return nil, errNoExpression
	}
	ch := p.source[p.pos]
	if p.matchWord("TRUE") {
		return literalExpr{value: vm.Bool(true)}, nil
	}
	if p.matchWord("FALSE") {
		return literalExpr{value: vm.Bool(false)}, nil
	}
	if p.matchWord("NULL") {
		return literalExpr{value: vm.Null}, nil
	}
	switch {
	case ch == '\'' || ch == '"':
		return p.parseString()
	case ch == '(':
		p.pos++
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		p.skipSpace()
		if p.pos >= len(p.source) || p.source[p.pos] != ')' {
			return nil, fmt.Errorf("missing ')' in expression")
		}
		p.pos++
		return expr, nil
	case isDigit(ch):
		return p.parseNumber()
	case isAlpha(ch) || ch == '_' || ch == '$':
		return p.parseIdentifierOrCall()
	}
	return nil, fmt.Errorf("unsupported expression: %q", p.source[p.pos:])
}

func (p *exprParser) parseIdentifierOrCall() (Expression, error) {
	parts, err := p.parseIdentifierParts()
	if err != nil {
		return nil, err
	}
	p.skipSpace()
	if p.pos < len(p.source) && p.source[p.pos] == '(' {
		p.pos++
		args, err := p.parseArgList()
		if err != nil {
			return nil, err
		}
		p.skipSpace()
		if p.pos >= len(p.source) || p.source[p.pos] != ')' {
			return nil, fmt.Errorf("missing ')' in function expression")
		}
		p.pos++
		return functionExpr{name: strings.ToLower(parts[0]), args: args}, nil
	}
	return identifierExpr{parts: parts}, nil
}

func evalVisualforceURLFor(ctx *ExpressionContext, args []Expression) *vm.Value {
	if len(args) == 0 {
		return &vm.Null
	}
	target := evalExpressionValue(args[0], ctx)
	if target.Kind == vm.ValueNull {
		return failVisualforceFormula(ctx, "")
	}
	base := target.String()
	if target.Kind == vm.ValueObject && strings.EqualFold(target.Type, "PageReference") {
		// Apex String.valueOf of a PageReference reads System.PageReference[url];
		// URLFOR addresses the page URL.
		if pageURL := vm.PageReferenceURL(target); pageURL.Kind == vm.ValueString {
			base = pageURL.Text
		}
	}
	if len(args) >= 2 {
		path := evalExpressionValue(args[1], ctx)
		if path.Kind != vm.ValueNull && strings.TrimSpace(path.String()) != "" {
			base = strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path.String(), "/")
		}
	}
	base = urlforEncodeQueryText(base)
	if len(args) >= 3 {
		if len(args) >= 4 {
			override := evalExpressionValue(args[3], ctx)
			if isTruthy(&override) {
				base = appendURLForParams(base, vm.NewStringMapValue(map[string]string{"nooverride": "1"}))
			}
		}
		params := evalExpressionValue(args[2], ctx)
		base = appendURLForParams(base, params)
	}
	out := vm.String(base)
	return &out
}

// urlforEncodeQueryText percent-encodes, as UTF-8, each character above
// U+007F in the query of a URLFOR target; the path keeps them as typed (row
// LinkUniUrlforAbs: /a/€b?x=€ gives /a/%ACb?x=%E2%82%AC once outputLink
// writes the path).
func urlforEncodeQueryText(base string) string {
	q := strings.IndexByte(base, '?')
	if q < 0 {
		return base
	}
	end := len(base)
	if f := strings.IndexByte(base[q:], '#'); f >= 0 {
		end = q + f
	}
	var out strings.Builder
	changed := false
	for i := q; i < end; i++ {
		if c := base[i]; c >= 0x80 {
			fmt.Fprintf(&out, "%%%02X", c)
			changed = true
		} else {
			out.WriteByte(c)
		}
	}
	if !changed {
		return base
	}
	return base[:q] + out.String() + base[end:]
}

func appendURLForParams(base string, params vm.Value) string {
	if params.Kind != vm.ValueMap {
		return base
	}
	entries := vm.StringValueMapEntries(params)
	if len(entries) == 0 {
		return base
	}
	values := url.Values{}
	keys := make([]string, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		values.Add(key, entries[key].String())
	}
	encoded := values.Encode()
	if encoded == "" {
		return base
	}
	separator := "?"
	if strings.Contains(base, "?") {
		separator = "&"
	}
	return base + separator + encoded
}

func unsupportedVisualforceGlobal(expr Expression) string {
	switch typed := expr.(type) {
	case visualforceIdentifierExpr:
		return unsupportedVisualforceGlobalName(typed.parts)
	case identifierExpr:
		return unsupportedVisualforceGlobalName(typed.parts)
	case binaryExpr:
		if global := unsupportedVisualforceGlobal(typed.left); global != "" {
			return global
		}
		return unsupportedVisualforceGlobal(typed.right)
	case unaryExpr:
		return unsupportedVisualforceGlobal(typed.value)
	case indexExpr:
		if global := unsupportedVisualforceGlobal(typed.target); global != "" {
			return global
		}
		return unsupportedVisualforceGlobal(typed.key)
	case memberExpr:
		return unsupportedVisualforceGlobal(typed.target)
	case methodCallExpr:
		if global := unsupportedVisualforceGlobal(typed.target); global != "" {
			return global
		}
		for _, arg := range typed.args {
			if global := unsupportedVisualforceGlobal(arg); global != "" {
				return global
			}
		}
	case visualforceFunctionExpr:
		for _, arg := range typed.args {
			if global := unsupportedVisualforceGlobal(arg); global != "" {
				return global
			}
		}
	case functionExpr:
		for _, arg := range typed.args {
			if global := unsupportedVisualforceGlobal(arg); global != "" {
				return global
			}
		}
	case parameterMapExpr:
		for _, value := range typed.values {
			if global := unsupportedVisualforceGlobal(value); global != "" {
				return global
			}
		}
	}
	return ""
}

func unsupportedVisualforceGlobalName(parts []string) string {
	if len(parts) == 0 || !strings.HasPrefix(parts[0], "$") {
		return ""
	}
	if supportedVisualforceGlobal(parts[0]) {
		return ""
	}
	return parts[0]
}

func supportedVisualforceGlobal(name string) bool {
	switch strings.ToLower(name) {
	case "$currentpage", "$page", "$label", "$resource", "$objecttype", "$user", "$profile", "$organization", "$permission", "$setup", "$site", "$component", "$remoteaction", "$messagechannel":
		return true
	default:
		return false
	}
}

func (p *exprParser) parseArgList() ([]Expression, error) {
	args := make([]Expression, 0)
	for {
		p.skipSpace()
		if p.pos >= len(p.source) {
			return nil, fmt.Errorf("missing ')' in function expression")
		}
		if p.source[p.pos] == ')' {
			return args, nil
		}
		arg, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
		p.skipSpace()
		if p.pos >= len(p.source) {
			return nil, fmt.Errorf("missing ')' in function expression")
		}
		if p.source[p.pos] == ',' {
			p.pos++
			continue
		}
		if p.source[p.pos] == ')' {
			return args, nil
		}
		return nil, fmt.Errorf("expected ',' or ')' in expression")
	}
}

func (p *exprParser) parseIdentifierParts() ([]string, error) {
	part := p.readIdent()
	if part == "" {
		return nil, fmt.Errorf("expected identifier")
	}
	parts := []string{part}
	for {
		p.skipSpace()
		if p.pos >= len(p.source) || p.source[p.pos] != '.' {
			break
		}
		p.pos++
		next := p.readIdent()
		if next == "" {
			return nil, fmt.Errorf("expected identifier after '.'")
		}
		parts = append(parts, next)
	}
	return parts, nil
}

func (p *exprParser) parseString() (Expression, error) {
	quote := p.source[p.pos]
	p.pos++
	start := p.pos
	for p.pos < len(p.source) && p.source[p.pos] != quote {
		if p.source[p.pos] == '\\' && p.pos+1 < len(p.source) {
			p.pos += 2
			continue
		}
		p.pos++
	}
	if p.pos >= len(p.source) {
		return nil, fmt.Errorf("unterminated string literal")
	}
	value := p.source[start:p.pos]
	p.pos++
	return literalExpr{value: vm.String(value)}, nil
}

func (p *exprParser) readIdent() string {
	start := p.pos
	for p.pos < len(p.source) {
		ch := p.source[p.pos]
		if isIdentChar(ch) {
			p.pos++
			continue
		}
		break
	}
	return p.source[start:p.pos]
}

func (p *exprParser) skipSpace() {
	for p.pos < len(p.source) && (p.source[p.pos] == ' ' || p.source[p.pos] == '\t' || p.source[p.pos] == '\n' || p.source[p.pos] == '\r') {
		p.pos++
	}
}

func isAlpha(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func isIdentChar(ch byte) bool {
	return isAlpha(ch) || (ch >= '0' && ch <= '9') || ch == '_' || ch == '$'
}

func resolveLabel(parts []string, ctx *ExpressionContext) vm.Value {
	if ctx == nil || ctx.VM == nil || len(parts) < 2 {
		return vm.Null
	}
	namespace := ""
	name := strings.TrimSpace(parts[1])
	if len(parts) >= 3 {
		namespace = strings.TrimSpace(parts[1])
		name = strings.TrimSpace(parts[2])
	}
	if name == "" {
		return vm.Null
	}
	if strings.EqualFold(namespace, "site") {
		if value, ok := resource.SiteSystemLabel(name); ok {
			return vm.String(value)
		}
		return vm.Null
	}
	if ctx.VM.Org == nil {
		return vm.Null
	}
	value, status := resource.ResolveLabel(storage.MetadataRegistry(ctx.VM.Org.Metadata), ctx.VM.Org.Namespace, namespace, name)
	if status == resource.LabelLookupMissing {
		return vm.Null
	}
	if strings.HasSuffix(name, ".") {
		name = strings.TrimSuffix(name, ".")
	}
	if value == "" {
		value = name
	}
	return vm.String(value)
}

func resolveResource(parts []string, ctx *ExpressionContext) vm.Value {
	if len(parts) < 2 || ctx == nil || ctx.VM == nil {
		return vm.String("/resource")
	}
	if len(parts) == 2 {
		return vm.String("/resource/" + strings.TrimSpace(parts[1]))
	}
	value := strings.TrimSpace(parts[1])
	path := ""
	if len(parts) > 2 {
		path = strings.TrimSpace(strings.Join(parts[2:], "/"))
	}
	if path == "" {
		return vm.String("/resource/" + value)
	}
	return vm.String("/resource/" + value + "/" + path)
}

func resolveValueByIdentifier(ctx *ExpressionContext, parts []string) vm.Value {
	if ctx == nil {
		return vm.Null
	}
	if len(parts) == 0 {
		return vm.Null
	}
	base := parts[0]
	chain := parts[1:]
	value, ok := resolveRootValue(ctx, base)
	if !ok {
		return vm.Null
	}
	for _, field := range chain {
		next, ok := readObjectMember(ctx, value, field)
		if !ok {
			return vm.Null
		}
		value = next
	}
	return value
}

func readObjectMember(ctx *ExpressionContext, value vm.Value, field string) (vm.Value, bool) {
	if ctx != nil && ctx.VM != nil && isControllerValue(ctx, value) {
		next, ok, err := ctx.VM.ReadInstanceProperty(value, field)
		if err == nil && ok {
			return next, true
		}
	}
	if next, ok := objectFieldIgnoreCase(value, field); ok {
		return next, true
	}
	if next, ok := mapMemberIgnoreCase(value, field); ok {
		return next, true
	}
	return vm.Null, false
}

func mapMemberIgnoreCase(value vm.Value, field string) (vm.Value, bool) {
	if value.Kind != vm.ValueMap {
		return vm.Null, false
	}
	for rawKey, candidate := range value.Coll.GetMap() {
		if key, ok := value.Coll.GetMapKeys()[rawKey]; ok && key.Kind == vm.ValueString && strings.EqualFold(key.Text, field) {
			return candidate, true
		}
		if strings.EqualFold(rawKey, "string:"+field) {
			return candidate, true
		}
	}
	return vm.Null, false
}

func isControllerValue(ctx *ExpressionContext, value vm.Value) bool {
	if ctx == nil || value.Kind != vm.ValueObject {
		return false
	}
	if ctx.Controller.Kind == vm.ValueObject && valuesEqual(ctx.Controller, value) {
		return true
	}
	for _, ext := range ctx.Extensions {
		if ext.Kind == vm.ValueObject && valuesEqual(ext, value) {
			return true
		}
	}
	if ctx.StandardController.Kind == vm.ValueObject && valuesEqual(ctx.StandardController, value) {
		return true
	}
	return false
}

func valuesEqual(left, right vm.Value) bool {
	if left.Kind != right.Kind {
		return false
	}
	if left.Ref != 0 && right.Ref != 0 {
		return left.Ref == right.Ref
	}
	if left.Type != "" && right.Type != "" {
		return left.Type == right.Type
	}
	return left.Text == right.Text
}

func objectFieldIgnoreCase(value vm.Value, field string) (vm.Value, bool) {
	if value.Kind != vm.ValueObject {
		return vm.Null, false
	}
	if next, ok := value.Fields[field]; ok {
		return next, true
	}
	for key, candidate := range value.Fields {
		if strings.EqualFold(key, field) {
			return candidate, true
		}
	}
	return vm.Null, false
}

func resolveRootValue(ctx *ExpressionContext, name string) (vm.Value, bool) {
	if name == "" {
		return vm.Null, false
	}
	if value, ok := resolveVisualforceGlobal(ctx, name); ok {
		return value, true
	}
	if ctx.VM != nil && strings.EqualFold(name, "this") {
		if ctx.Controller.Kind == vm.ValueObject {
			return ctx.Controller, true
		}
	}
	if ctx.VM != nil && (strings.EqualFold(name, "currentpage") || strings.EqualFold(name, "$currentpage")) {
		if ctx.CurrentPage.Kind != "" && !isValueNullOrBlank(ctx.CurrentPage) {
			return ctx.CurrentPage, true
		}
		page := ctx.VM.CurrentPage()
		if page.Kind != vm.ValueNull {
			return page, true
		}
	}
	// An iteration binding temporarily shadows
	// the controller property, then exposes it again when its frame is popped.
	if ctx.Scope != nil {
		if value, ok := ctx.Scope.Get(name); ok {
			return value, true
		}
	}
	for _, ext := range ctx.Extensions {
		if ext.Kind == vm.ValueObject {
			if ctx.VM != nil {
				value, ok, err := ctx.VM.ReadInstanceProperty(ext, name)
				if err != nil {
					ctx.evaluationError = err
					return vm.Null, true
				}
				if ok {
					return value, true
				}
			}
			if value, ok := objectFieldIgnoreCase(ext, name); ok {
				return value, true
			}
		}
	}
	if ctx.Controller.Kind == vm.ValueObject {
		if ctx.VM != nil {
			value, ok, err := ctx.VM.ReadInstanceProperty(ctx.Controller, name)
			if err != nil {
				ctx.evaluationError = err
				return vm.Null, true
			}
			if ok {
				return normalizeNamespaceMergeValue(name, value, ctx), true
			}
		}
		if value, ok := objectFieldIgnoreCase(ctx.Controller, name); ok {
			return normalizeNamespaceMergeValue(name, value, ctx), true
		}
	}
	if ctx.StandardController.Kind == vm.ValueObject {
		if value, ok := objectFieldIgnoreCase(ctx.StandardController, name); ok {
			if ctx.VM != nil {
				ctx.VM.ObserveVisualforceStandardSetField(ctx.StandardController, name)
			}
			return value, true
		}
	}
	if ctx.Variables != nil {
		for varName, value := range ctx.Variables {
			if strings.EqualFold(varName, name) {
				return value, true
			}
		}
	}
	if record, ok := objectFieldIgnoreCase(ctx.StandardController, "record"); ok && record.Kind == vm.ValueObject {
		if strings.EqualFold(name, record.Type) {
			ctx.standardRecordRoot = name
			return record, true
		}
		if ctx.VM != nil && ctx.VM.Org != nil {
			requestedObject, requestedOK := storage.ResolveObjectName(*ctx.VM.Org, name)
			recordObject, recordOK := storage.ResolveObjectName(*ctx.VM.Org, record.Type)
			if requestedOK && recordOK && strings.EqualFold(requestedObject, recordObject) {
				ctx.standardRecordRoot = name
				return record, true
			}
		}
	}
	if strings.EqualFold(name, "namespace") {
		if ns := strings.TrimSpace(ctx.ProjectNamespace); ns != "" {
			return vm.String(ns), true
		}
	}
	return vm.Null, false
}

func resolveVisualforceGlobal(ctx *ExpressionContext, name string) (vm.Value, bool) {
	if ctx == nil || ctx.VM == nil {
		return vm.Null, false
	}
	switch strings.ToLower(name) {
	case "$user":
		user := vm.Object("User")
		if record, ok := visualforceCurrentUserRecord(ctx); ok {
			user.Fields["Id"] = storageRecordFieldValue(record, "Id")
			user.Fields["Username"] = storageRecordFieldValue(record, "Username")
			user.Fields["Email"] = storageRecordFieldValue(record, "Email")
			for _, field := range visualforceUserPicklistFields {
				user.Fields[field] = storageRecordFieldValue(record, field)
			}
		}
		return user, true
	case "$profile":
		profile := vm.Object("Profile")
		if record, ok := visualforceCurrentUserRecord(ctx); ok {
			profile.Fields["Id"] = storageRecordFieldValue(record, "ProfileId")
			profile.Fields["UserType"] = visualforceProfileUserType(ctx, record)
		}
		return profile, true
	case "$organization":
		org := vm.Object("Organization")
		if ctx.VM.Org != nil && strings.TrimSpace(ctx.VM.Org.OrgID) != "" {
			org.Fields["Id"] = vm.String(strings.TrimSpace(ctx.VM.Org.OrgID))
		}
		if record, ok := visualforceOrganizationRecord(ctx); ok {
			if org.Fields["Id"].Kind == "" || org.Fields["Id"].Kind == vm.ValueNull {
				org.Fields["Id"] = storageRecordFieldValue(record, "Id")
			}
			org.Fields["Name"] = storageRecordFieldValue(record, "Name")
		}
		return org, true
	default:
		return vm.Null, false
	}
}

// visualforceUserPicklistFields are the picklist fields $User exposes to
// Visualforce formulas (captured: EmailEncodingKey, DigestFrequency and
// DefaultGroupNotificationFrequency are not part of $User).
var visualforceUserPicklistFields = []string{"UserType", "LocaleSidKey", "TimeZoneSidKey", "LanguageLocaleKey", "GeocodeAccuracy", "StartDay", "EndDay"}

// visualforceProfileUserType reads the user license type from the running
// user's Profile row, or from the user row when no Profile row is loaded.
func visualforceProfileUserType(ctx *ExpressionContext, user storage.Record) vm.Value {
	if profileID := storageRecordFieldValue(user, "ProfileId"); profileID.Kind != vm.ValueNull {
		if profiles, ok := visualforceObjectState(ctx, "Profile"); ok {
			if profile, ok := profiles.Records[storage.ID(profileID.String())]; ok {
				return storageRecordFieldValue(profile, "UserType")
			}
		}
	}
	return storageRecordFieldValue(user, "UserType")
}

func visualforceCurrentUserRecord(ctx *ExpressionContext) (storage.Record, bool) {
	if ctx == nil || ctx.VM == nil {
		return storage.Record{}, false
	}
	record, err := ctx.VM.VisualforceExecutionUserRecord()
	if err != nil {
		ctx.evaluationError = err
		return storage.Record{}, false
	}
	return record, true
}

func visualforceOrganizationRecord(ctx *ExpressionContext) (storage.Record, bool) {
	orgs, ok := visualforceObjectState(ctx, "Organization")
	if !ok || len(orgs.Records) == 0 {
		return storage.Record{}, false
	}
	if ctx != nil && ctx.VM != nil && ctx.VM.Org != nil {
		if orgID := strings.TrimSpace(ctx.VM.Org.OrgID); orgID != "" {
			if record, ok := orgs.Records[storage.ID(orgID)]; ok {
				return record, true
			}
		}
	}
	var first storage.ID
	for id := range orgs.Records {
		if first == "" || id < first {
			first = id
		}
	}
	if first == "" {
		return storage.Record{}, false
	}
	return orgs.Records[first], true
}

func visualforceObjectState(ctx *ExpressionContext, objectName string) (storage.ObjectState, bool) {
	if ctx == nil || ctx.VM == nil || ctx.VM.Org == nil {
		return storage.ObjectState{}, false
	}
	if object, ok := ctx.VM.Org.Objects[objectName]; ok {
		return object, true
	}
	for name, object := range ctx.VM.Org.Objects {
		if strings.EqualFold(name, objectName) {
			return object, true
		}
	}
	return storage.ObjectState{}, false
}

func storageRecordFieldValue(record storage.Record, field string) vm.Value {
	if strings.EqualFold(field, "Id") && record.ID != "" {
		return vm.String(string(record.ID))
	}
	value, ok := record.GetField(field)
	if !ok {
		return vm.Null
	}
	switch value.Kind {
	case storage.ValueString, storage.ValueDate, storage.ValueDateTime, storage.ValueBlob:
		return vm.String(value.String)
	case storage.ValueID:
		return vm.String(string(value.ID))
	case storage.ValueInteger:
		return vm.Int(value.Integer)
	case storage.ValueBoolean:
		return vm.Bool(value.Boolean)
	case storage.ValueDecimal:
		return vm.String(value.Decimal)
	case storage.ValueNull:
		return vm.Null
	default:
		return vm.Null
	}
}

func storageRecordFieldEqual(record storage.Record, field string, want string) bool {
	value := storageRecordFieldValue(record, field)
	return value.Kind == vm.ValueString && strings.EqualFold(strings.TrimSpace(value.Text), want)
}

func normalizeNamespaceMergeValue(name string, value vm.Value, ctx *ExpressionContext) vm.Value {
	if !strings.EqualFold(name, "namespace") || ctx == nil {
		return value
	}
	if value.Kind == vm.ValueString {
		text := strings.TrimSpace(value.Text)
		if text != "" && !strings.EqualFold(text, "c") {
			return value
		}
	}
	if ns := strings.TrimSpace(ctx.ProjectNamespace); ns != "" {
		return vm.String(ns)
	}
	return value
}

func isValueNullOrBlank(value vm.Value) bool {
	if value.Kind == vm.ValueNull {
		return true
	}
	if value.Kind == vm.ValueString {
		return strings.TrimSpace(value.Text) == ""
	}
	return false
}
