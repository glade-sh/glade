// Package overload chooses the signature a call binds to. It reads declared
// types only, never a value or an object, so one call site has one answer. The
// checker and both ways of running a method body use it.
package overload

import (
	"slices"
	"strings"
)

// Null is the declared type of the literal null. A typed null has its type,
// and an empty type is one Glade does not know.
const Null = "null"

// Conversion ranks one argument for one parameter; higher is closer.
type Conversion int

const (
	NoFit     Conversion = -1
	ToObject  Conversion = 10
	ToDecimal Conversion = 600
	ToDouble  Conversion = 610
	ToLong    Conversion = 620
	Widening  Conversion = 700
	Exact     Conversion = 1000
)

// Types answers what the caller knows about declared types.
type Types interface {
	// Same reports two spellings of one type.
	Same(left, right string) bool
	// Assignable reports an implicit conversion of an argument.
	Assignable(from, to string) bool
}

// Candidate is one declaration with the name that the call uses.
type Candidate struct {
	// Params are the parameter types, resolved where the method is declared.
	Params []string
	// Scope is 0 for the class with everything it inherits, then 1 and up for
	// the statics of each enclosing class, from the inside out.
	Scope int
	// Depth counts the superclass steps from the class of the scope.
	Depth  int
	Static bool
	// Platform marks a method that Salesforce supplies. One closest method can
	// be chosen there even when every argument is the literal null.
	Platform bool
	// Constructor candidates follow the platform rule for null.
	Constructor bool
}

// Kind says which declarations a call can reach.
type Kind uint8

const (
	Instance    Kind = iota // a method of a value
	Static                  // Type.name(...)
	Constructor             // new Type(...), this(...) and super(...)
	Plain                   // name(...) inside a class body
)

type Outcome uint8

const (
	None       Outcome = iota // no candidate accepts the arguments
	Chosen                    // Index is the declaration
	Ambiguous                 // Tied are the declarations that fit equally well
	NotVisible                // set by a caller: the chosen declaration is not visible to it
	Unknown                   // the choice depends on an argument type nobody knows
)

func (o Outcome) String() string {
	return [...]string{"none", "chosen", "ambiguous", "not visible", "unknown"}[o]
}

type Choice struct {
	Outcome Outcome
	Index   int
	Tied    []int
}

// Choose applies the native rules, captured at API 50.0, 62.0, 67.0 and 68.0:
//
//   - the declared types of the arguments decide, never their values;
//   - own and inherited instance methods are one set and the closest wins;
//   - a static method counts only if no nearer class has a method that fits;
//   - an enclosing class is asked only when the class itself has nothing that
//     fits, and only for its static methods;
//   - visibility is checked after the choice, by the caller: a private method
//     that is closest is an error and is not skipped.
//
// Candidates are listed from the class of the call outwards: an override comes
// before the declaration it overrides, and hides it.
func Choose(candidates []Candidate, args []string, types Types) Choice {
	fitting := make([]int, 0, 8)
	if slices.Contains(args, "") {
		for i := range candidates {
			if fits(candidates[i].Params, args, types) {
				fitting = append(fitting, i)
			}
		}
		if unknownDecides(candidates, fitting, args, types) {
			return Choice{Outcome: Unknown, Index: -1}
		}
	}
	for start := 0; start < len(candidates); {
		scope := candidates[start].Scope
		end := start
		fitting = fitting[:0]
		for ; end < len(candidates) && candidates[end].Scope == scope; end++ {
			if fits(candidates[end].Params, args, types) {
				fitting = appendUnlessHidden(fitting, end, candidates, types)
			}
		}
		if len(fitting) != 0 {
			return chooseFitting(candidates, fitting, args, types)
		}
		start = end
	}
	return Choice{Index: -1}
}

func fits(params, args []string, types Types) bool {
	if len(params) != len(args) {
		return false
	}
	for i, param := range params {
		if args[i] != "" && Convert(param, args[i], types) < 0 {
			return false
		}
	}
	return true
}

// appendUnlessHidden leaves out what a nearer class hides: the overridden
// declaration of a signature, and each static when a nearer class has any
// method that fits (overload_inherited_set, mixed and statics).
func appendUnlessHidden(fitting []int, index int, candidates []Candidate, types Types) []int {
	candidate := candidates[index]
	for _, other := range fitting {
		nearer := candidates[other]
		if candidate.Static && nearer.Depth < candidate.Depth || sameParams(nearer.Params, candidate.Params, types) {
			return fitting
		}
	}
	return append(fitting, index)
}

func sameParams(left, right []string, types Types) bool {
	for i := range left {
		if !strings.EqualFold(left[i], right[i]) && !types.Same(left[i], right[i]) {
			return false
		}
	}
	return true
}

func chooseFitting(candidates []Candidate, fitting []int, args []string, types Types) Choice {
	if len(fitting) == 1 {
		return Choice{Outcome: Chosen, Index: fitting[0]}
	}
	if len(args) != 0 && onlyNulls(args) {
		declared := false
		for _, index := range fitting {
			declared = declared || !candidates[index].Platform && !candidates[index].Constructor
		}
		if declared {
			return Choice{Outcome: Ambiguous, Index: -1, Tied: append([]int(nil), fitting...)}
		}
	}
	for _, index := range fitting {
		closest := true
		for _, other := range fitting {
			if other != index && Closer(candidates[index].Params, candidates[other].Params, args, types) != 1 {
				closest = false
				break
			}
		}
		if closest {
			return Choice{Outcome: Chosen, Index: index}
		}
	}
	return Choice{Outcome: Ambiguous, Index: -1, Tied: append([]int(nil), fitting...)}
}

// unknownDecides reports an argument of unknown type at a place where the
// fitting candidates differ.
func unknownDecides(candidates []Candidate, fitting []int, args []string, types Types) bool {
	if len(fitting) < 2 {
		return false
	}
	first := candidates[fitting[0]].Params
	for i, arg := range args {
		if arg != "" {
			continue
		}
		for _, index := range fitting[1:] {
			if other := candidates[index].Params[i]; !strings.EqualFold(first[i], other) && !types.Same(first[i], other) {
				return true
			}
		}
	}
	return false
}

func onlyNulls(args []string) bool {
	for _, arg := range args {
		if !IsNull(arg) {
			return false
		}
	}
	return true
}

func IsNull(arg string) bool { return strings.EqualFold(arg, Null) }

// Closer compares two fitting signatures: 1 when left is closer, -1 when right
// is, 0 when they tie. One argument against another is a tie. A literal null
// has a say only when the other arguments leave the choice open.
func Closer(left, right, args []string, types Types) int {
	order, open := 0, true
	for _, nulls := range [2]bool{false, true} {
		if !open {
			break
		}
		for i, arg := range args {
			if IsNull(arg) != nulls {
				continue
			}
			current := closerParam(left[i], right[i], arg, types)
			if current == incomparable || current != 0 && order == -current {
				return 0
			}
			if current != 0 {
				order, open = current, false
			}
		}
	}
	return order
}

const incomparable = 2

func closerParam(left, right, arg string, types Types) int {
	if strings.EqualFold(left, right) || types.Same(left, right) {
		return 0
	}
	if arg != "" && !IsNull(arg) {
		leftRank, rightRank := Convert(left, arg, types), Convert(right, arg, types)
		switch {
		case leftRank > rightRank:
			return 1
		case rightRank > leftRank:
			return -1
		}
	}
	// Neither is the argument's own type: the narrower parameter is closer.
	toRight, toLeft := Convert(right, left, types), Convert(left, right, types)
	switch {
	case toRight > toLeft:
		return 1
	case toLeft > toRight:
		return -1
	case toRight < 0:
		return incomparable
	}
	return 0
}

// Convert ranks an argument of a known declared type for a parameter.
func Convert(param, arg string, types Types) Conversion {
	switch {
	case IsNull(arg):
		return Widening
	case strings.EqualFold(arg, "void"):
		return NoFit
	case strings.EqualFold(param, arg) || types.Same(param, arg):
		return Exact
	case isObject(param):
		return ToObject
	}
	if rank, numeric := widenNumber(param, arg); numeric {
		return rank
	}
	// A List<SObject> fits a List<Account>, but an SObject no Account.
	if isRecordBase(arg) || !types.Assignable(arg, param) {
		return NoFit
	}
	return Widening
}

func isObject(typeName string) bool {
	return strings.EqualFold(typeName, "Object") || strings.EqualFold(typeName, "System.Object")
}

var numberRanks = map[string]int{"integer": 1, "long": 2, "double": 3, "decimal": 4}

// widenNumber ranks the number types. The nearest wider type is closest. A
// Double fits a Decimal parameter, but a Decimal does not fit a Double one.
func widenNumber(param, arg string) (Conversion, bool) {
	from, to := numberRanks[strings.ToLower(arg)], numberRanks[strings.ToLower(param)]
	switch {
	case from == 0 || to == 0:
		return NoFit, false
	case to < from:
		return NoFit, true
	case to == 2:
		return ToLong, true
	case to == 3:
		return ToDouble, true
	default:
		return ToDecimal, true
	}
}
