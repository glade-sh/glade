package vm

import (
	"strconv"

	"github.com/glade-sh/glade/internal/ir"
)

// IsSignedIntegerIndex identifies an explicit unary sign on an Integer literal.
// The sign may apply to a parenthesized or signed literal: +(-1) reaches the
// same bounds check as -1.
// NATIVE signed and parenthesized index reaches the bounds check
// g2p_final_collection_increment/org.tsv:288 anonymous 62.0
func IsSignedIntegerIndex(expr ir.Expr) bool {
	if expr.Kind != ir.ExprUnary || (expr.Operator != "+" && expr.Operator != "-") || expr.Left == nil {
		return false
	}
	if expr.Left.Kind == ir.ExprUnary {
		return IsSignedIntegerIndex(*expr.Left)
	}
	if expr.Left.Kind != ir.ExprLiteral {
		return false
	}
	_, err := strconv.ParseInt(expr.Left.Value, 10, 64)
	return err == nil
}

// The captured rows reject the final numeric List<T>[] declaration,
// before any nested increment. Primitive arrays and List<List<T>> stay intact.
func (p *parser) finalCollectionArrayDeclaration() *ApexSyntaxError {
	if !p.peek(tokenIdent, "final") {
		return nil
	}
	look := *p
	start := look.advance()
	typ, err := look.parseTypeName()
	if err != nil {
		return nil
	}
	switch typ {
	case "List<Integer>[]", "List<Long>[]", "List<Double>[]", "List<Decimal>[]":
	default:
		return nil
	}
	if !look.peek(tokenIdent, "") {
		return nil
	}
	look.advance()
	if !look.match(tokenSymbol, "=") || !look.match(tokenIdent, "new") {
		return nil
	}
	initial, err := look.parseTypeName()
	if err != nil || initial != typ || !look.peek(tokenSymbol, "{") {
		return nil
	}
	end := start.pos
	for i := look.pos; i < len(look.tokens)-1; i++ {
		if look.tokens[i].text == ";" {
			end = look.tokens[i].pos
			break
		}
	}
	return &ApexSyntaxError{Message: "Unexpected token 'final'.", NativeMessage: "Unexpected token 'final'.", Offset: start.pos, EndOffset: end}
}

// FinalCollectionArraySyntaxError also supplies the measured text when a
// declaration parser rejects the captured local syntax before body lowering.
func FinalCollectionArraySyntaxError(source string) *ApexSyntaxError {
	tokens, err := lexWithAnnotations(source, true)
	if err != nil {
		return nil
	}
	for i := 0; i < len(tokens)-1; i++ {
		if i > 0 && tokens[i-1].text != ";" && tokens[i-1].text != "{" && tokens[i-1].text != "}" {
			continue
		}
		p := parser{tokens: tokens, pos: i}
		if syntax := p.finalCollectionArrayDeclaration(); syntax != nil {
			return syntax
		}
	}
	return nil
}
