// Package dwgo implements the standalone local DataWeave engine.
package dwgo

import "fmt"

type position struct {
	line, column int
}

type expressionKind uint8

const (
	exprLiteral expressionKind = iota
	exprName
	exprArray
	exprObject
	exprUnary
	exprBinary
	exprCall
	exprSelect
	exprIndex
	exprLambda
	exprIf
	exprCast
	exprMatch
	exprDo
	exprInterpolation
	exprInfixCall
	exprUpdateField
	exprConditionalElement
	exprDescendant
	exprKeyPair
	exprCollectionPattern
	exprRegexPattern
)

type expression struct {
	kind  expressionKind
	at    position
	text  string
	value value
	args  []*expression
	names []string
	// defaults holds lambda parameter default values aligned with names, or
	// nil when no parameter has one.
	defaults []*expression
	items    []objectItem
	multi    bool
}

type objectItem struct {
	key, value *expression
	condition  *expression
	attrs      []objectItem
	spread     bool
}

type value struct {
	kind                string
	text                string
	class               string
	flag                bool
	infixCallback       bool
	prefixCallbackArity int
	items               []value
	fields              []field
	call                func([]value) (value, error)
	// defaultArg evaluates a user function's default for one parameter. It
	// is nil for functions without parameter defaults.
	defaultArg func(index int) (value, bool, error)
	// userFunction identifies the lexical function instance for self tail calls.
	userFunction *userFunction
}

type field struct {
	name  string
	value value
	attrs []field
}

type format struct {
	mime    string
	options map[string]value
}

type declaration struct {
	name       string
	params     []string
	paramTypes []string
	defaults   []*expression
	body       *expression
	isFunc     bool
}

type importDecl struct {
	module, name, alias string
}

type program struct {
	outputAt       position
	legacy         bool
	hasTypeAliases bool
	inputs         map[string]format
	output         format
	imports        []importDecl
	declarations   []declaration
	body           *expression
}

type diagnostic struct {
	at      position
	message string
	cause   error
}

func (d *diagnostic) Unwrap() error { return d.cause }

func (d *diagnostic) Error() string {
	if d.at.line == 0 {
		return d.message
	}
	return fmt.Sprintf("%s (%d:%d)", d.message, d.at.line, d.at.column)
}

// gapError marks a failure that is a gap or private ceiling of this engine,
// not an error the DataWeave language defines. The host surfaces it as an
// unsupported feature instead of a catchable script exception.
type gapError struct {
	err         error
	recoverable bool // An operation error that dw::Runtime::try may handle.
}

func (g *gapError) Error() string { return g.err.Error() }
func (g *gapError) Unwrap() error { return g.err }

func gapf(format string, args ...any) error {
	return &gapError{err: fmt.Errorf(format, args...)}
}
