package ir

type Program struct {
	Instructions []Instruction `json:"instructions"`
	Source       string        `json:"source,omitempty"`
	APIVersion   string        `json:"apiVersion,omitempty"`
	Trigger      bool          `json:"trigger,omitempty"`
	// TrimmedLines counts the file lines before the first text of a saved class
	// or trigger. Salesforce does not count them in the positions it reports.
	TrimmedLines int `json:"trimmedLines,omitempty"`
	// LocalMethods are the method declarations of an execute-anonymous body.
	LocalMethods []LocalMethod `json:"localMethods,omitempty"`
	safeWrites   []int
}

// SafeWrites are the offsets of writes through a safe step that are refused
// only from API 50 (see the compiler's safeWrite). Semantic analysis reads them
// from the program it just compiled. No run does, so the saved format of a
// compiled program leaves them out.
func (p *Program) SafeWrites() []int { return p.safeWrites }

// SetSafeWrites records the offsets SafeWrites returns.
func (p *Program) SetSafeWrites(offsets []int) { p.safeWrites = offsets }

// LocalMethod is a method declared at the top level of an anonymous block.
type LocalMethod struct {
	Name       string        `json:"name"`
	ReturnType string        `json:"returnType"`
	Params     []LocalParam  `json:"params,omitempty"`
	Modifiers  []string      `json:"modifiers,omitempty"`
	Body       []Instruction `json:"body,omitempty"`
	Pos        int           `json:"pos,omitempty"`
	NamePos    int           `json:"namePos,omitempty"`
	// BodyStart and BodyEnd bound the body's braces in the source.
	BodyStart int `json:"bodyStart,omitempty"`
	BodyEnd   int `json:"bodyEnd,omitempty"`
}

type LocalParam struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type Instruction struct {
	Op         Op            `json:"op"`
	Type       string        `json:"type,omitempty"`
	Final      bool          `json:"final,omitempty"`
	CatchTypes []string      `json:"catchTypes,omitempty"`
	Name       string        `json:"name,omitempty"`
	Expr       Expr          `json:"expr,omitempty"`
	DMLMode    DMLMode       `json:"dmlMode,omitempty"`
	Field      string        `json:"field,omitempty"`
	Init       *Instruction  `json:"init,omitempty"`
	Inits      []Instruction `json:"inits,omitempty"`
	Update     *Instruction  `json:"update,omitempty"`
	Updates    []Instruction `json:"updates,omitempty"`
	Then       []Instruction `json:"then,omitempty"`
	Else       []Instruction `json:"else,omitempty"`
	Catch      []Instruction `json:"catch,omitempty"`
	Catches    []CatchClause `json:"catches,omitempty"`
	Finally    []Instruction `json:"finally,omitempty"`
	Cases      []SwitchCase  `json:"cases,omitempty"`
	Pos        int           `json:"pos,omitempty"`
}

type CatchClause struct {
	Types []string      `json:"types,omitempty"`
	Name  string        `json:"name,omitempty"`
	Body  []Instruction `json:"body,omitempty"`
	Pos   int           `json:"pos,omitempty"`
}

type Op string

type DMLMode uint8

const (
	DMLModeDefault DMLMode = iota
	DMLModeUser
	DMLModeSystem
)

const (
	OpDeclare   Op = "declare"
	OpAssign    Op = "assign"
	OpExpr      Op = "expr"
	OpReturn    Op = "return"
	OpBlock     Op = "block"
	OpDeclGroup Op = "declGroup"
	OpIf        Op = "if"
	OpWhile     Op = "while"
	OpDoWhile   Op = "doWhile"
	OpFor       Op = "for"
	OpForEach   Op = "forEach"
	OpBreak     Op = "break"
	OpContinue  Op = "continue"
	OpThrow     Op = "throw"
	OpTry       Op = "try"
	OpSwitch    Op = "switch"
	OpRunAs     Op = "runAs"
	OpDML       Op = "dml"
)

type Expr struct {
	Kind      ExprKind   `json:"kind"`
	Value     string     `json:"value,omitempty"`
	Name      string     `json:"name,omitempty"`
	Callee    string     `json:"callee,omitempty"`
	Operator  string     `json:"operator,omitempty"`
	Args      []Expr     `json:"args,omitempty"`
	NamedArgs []NamedArg `json:"namedArgs,omitempty"`
	Left      *Expr      `json:"left,omitempty"`
	Right     *Expr      `json:"right,omitempty"`

	// Pos locates a call name, constructor new token, field access, or final
	// identifier of a qualified or saved variable read. Class literals omit it.
	// Stack frames use the call site.
	Pos int `json:"pos,omitempty"`

	// NamePos locates the first identifier of a parsed name, or the opening
	// parenthesis of a cast, for source diagnostics.
	NamePos int32 `json:"-"`

	// TokenPos locates the expression's first token inside its own grouping
	// parentheses, for source diagnostics. It never affects evaluation.
	TokenPos int32 `json:"-"`

	// OperatorPos locates a postfix ++ or -- for source diagnostics.
	OperatorPos int32 `json:"-"`

	// FieldPos locates a postfix field's name for diagnostics. Zero means unknown.
	FieldPos int `json:"fieldPos,omitempty"`

	// InstanceofOperandPos locates the tested expression for diagnostics.
	InstanceofOperandPos int `json:"instanceofOperandPos,omitempty"`

	// CastQueryOperand distinguishes a directly enclosed query expression
	// from a stored result or an Object bridge before runtime values erase it.
	CastQueryOperand bool `json:"castQueryOperand,omitempty"`

	// StartPos is the source offset of the expression's first token, set only
	// on an operand that runs conditionally: the right side of && || ?? and
	// each ternary branch. Code coverage attributes the operand's lines when
	// it runs. Zero means unknown. It never affects evaluation.
	StartPos int32 `json:"startPos,omitempty"`
}

type NamedArg struct {
	Name string `json:"name"`
	Expr Expr   `json:"expr"`
}

type SwitchCase struct {
	Exprs []Expr        `json:"exprs,omitempty"`
	Body  []Instruction `json:"body,omitempty"`
	Else  bool          `json:"else,omitempty"`
	Pos   int           `json:"pos,omitempty"`
}

type ExprKind string

const (
	ExprLiteral  ExprKind = "literal"
	ExprVariable ExprKind = "variable"
	ExprCall     ExprKind = "call"
	ExprUnary    ExprKind = "unary"
	ExprBinary   ExprKind = "binary"
	ExprSOQL     ExprKind = "soql"
)
