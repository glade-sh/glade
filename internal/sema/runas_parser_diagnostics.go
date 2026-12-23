package sema

import (
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/ir"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

var semaRunAsBlockStart = regexp.MustCompile(`(?i)\bsystem\s*\.\s*runas\s*\(`)

// refineRunAsArgumentParserDiagnostics replaces a generic parser error only
// when every argument is independently syntactically valid and the entire
// source parses after retaining each one in turn. This preserves errors from
// unrelated malformed source. Native rows cover two and three arguments.
func (a *Analyzer) refineRunAsArgumentParserDiagnostics(index typesys.Index, input []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	if a.sources == nil {
		return input
	}
	seen := map[string]bool{}
	replaced := map[string]bool{}
	out := make([]diagnostic.Diagnostic, 0, len(input))
	for _, item := range input {
		if item.Severity != diagnostic.Error || item.Code != "APEXPARSE001" || item.Message != "syntax error" || item.File == "" {
			out = append(out, item)
			continue
		}
		if seen[item.File] {
			if !replaced[item.File] {
				out = append(out, item)
			}
			continue
		}
		seen[item.File] = true
		source, ok := a.sources.normalizedForType(typesys.TypeSymbol{File: item.File, SourceRoot: index.Project.Root, Namespace: index.Project.Namespace})
		if ok {
			if start, end, valid := semaMultipleRunAsCall(item.File, source); valid {
				replaced[item.File] = true
				out = append(out, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "GLADESEMA023", Message: semaRunAsArgumentMessage, NativeMessage: semaRunAsArgumentMessage, File: item.File, Range: semaRange(source, start, end)})
				continue
			}
		}
		out = append(out, item)
	}
	return out
}

// semaRunAsCall finds the end of the argument list of the runAs call at start
// and the end of the block that follows it.
func semaRunAsCall(source string, start int) (argument, block int, ok bool) {
	source = source[start:]
	masked := maskSemaBindingText(source, newSemaCodeSpans(source))
	list, open, ok := semaBalancedUntil(masked, strings.IndexByte(masked, '('), '(', ')')
	if !ok {
		return 0, 0, false
	}
	argument = open + len(list) + 1
	brace := argument + len(masked[argument:]) - len(strings.TrimLeft(masked[argument:], " \t\r\n"))
	body, open, ok := semaBalancedUntil(masked, brace, '{', '}')
	return start + argument, start + open + len(body) + 1, ok
}

type semaRunAsPart struct{ start, end int }

func semaMultipleRunAsCall(path, source string) (int, int, bool) {
	spans := newSemaCodeSpans(source)
	var start, end int
	var parts []semaRunAsPart
	found := false
	for _, match := range semaRunAsBlockStart.FindAllStringIndex(source, -1) {
		if !spans.contains(match[0]) {
			continue
		}
		open := match[1] - 1
		partStart := open + 1
		var stack []byte
		var current []semaRunAsPart
		closeAt := -1
		for i := open + 1; i < len(source); i++ {
			if !spans.contains(i) {
				continue
			}
			switch source[i] {
			case '(', '[', '{':
				stack = append(stack, source[i])
			case ')', ']', '}':
				if len(stack) == 0 {
					if source[i] == ')' {
						closeAt = i
					}
					break
				}
				top := stack[len(stack)-1]
				if !((top == '(' && source[i] == ')') || (top == '[' && source[i] == ']') || (top == '{' && source[i] == '}')) {
					return 0, 0, false
				}
				stack = stack[:len(stack)-1]
			case ',':
				if len(stack) == 0 {
					current = append(current, semaRunAsPart{partStart, i})
					partStart = i + 1
				}
			}
			if closeAt >= 0 {
				break
			}
		}
		if closeAt < 0 {
			continue
		}
		current = append(current, semaRunAsPart{partStart, closeAt})
		if len(current) < 2 || len(current) > 3 {
			continue
		}
		after := closeAt + 1
		for after < len(source) && (source[after] == ' ' || source[after] == '\t' || source[after] == '\r' || source[after] == '\n') {
			after++
		}
		if after == len(source) || source[after] != '{' || found {
			return 0, 0, false
		}
		for _, part := range current {
			if strings.TrimSpace(source[part.start:part.end]) == "" {
				return 0, 0, false
			}
		}
		found, start, end, parts = true, match[0], closeAt+1, current
	}
	if !found {
		return 0, 0, false
	}
	for _, keep := range parts {
		repaired := []byte(source)
		for i := parts[0].start; i < parts[len(parts)-1].end; i++ {
			if (i < keep.start || i >= keep.end) && repaired[i] != '\n' && repaired[i] != '\r' {
				repaired[i] = ' '
			}
		}
		for _, d := range apexast.ParseSource(path, string(repaired)).Diagnostics {
			if d.Severity == diagnostic.Error {
				return 0, 0, false
			}
		}
	}
	return start, end, true
}

const semaRunAsArgumentMessage = "runAs requires a single argument of type 'User' or 'Version'"

// settleRunAsArguments drops the argument problem of a runAs whose argument or
// block fails. The org then names only the first cause.
// NATIVE deployed_missing_type_operands/deploy.tsv HmA00-HmA19, HmX00-HmX09.
func (a *Analyzer) settleRunAsArguments(index typesys.Index, diagnostics []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	argument := func(d diagnostic.Diagnostic) bool {
		return d.Message == semaRunAsArgumentMessage && d.Severity == diagnostic.Error && d.Range != nil
	}
	if a.sources == nil || !slices.ContainsFunc(diagnostics, argument) {
		return diagnostics
	}
	inFile := make(map[string][]diagnostic.Diagnostic)
	var calls []diagnostic.Diagnostic
	for _, d := range diagnostics {
		if argument(d) {
			calls = append(calls, d)
		} else if d.Severity == diagnostic.Error && d.Range != nil {
			inFile[d.File] = append(inFile[d.File], d)
		}
	}
	// A problem that stands in an inner block settles the outer call.
	slices.SortStableFunc(calls, func(x, y diagnostic.Diagnostic) int { return y.Range.Start.Offset - x.Range.Start.Offset })
	type call struct {
		file string
		at   int
	}
	fails := make(map[call]bool)
	for _, d := range calls {
		at := call{d.File, d.Range.Start.Offset}
		if _, judged := fails[at]; judged {
			continue
		}
		source, ok := a.sources.normalizedForType(typesys.TypeSymbol{File: d.File, SourceRoot: index.Project.Root, Namespace: index.Project.Namespace})
		if fails[at] = ok && semaRunAsFails(source, at.at, inFile[d.File]); !fails[at] {
			inFile[d.File] = append(inFile[d.File], d)
		}
	}
	return slices.DeleteFunc(diagnostics, func(d diagnostic.Diagnostic) bool {
		return argument(d) && fails[call{d.File, d.Range.Start.Offset}]
	})
}

// semaRunAsFails reports whether a problem lies in the argument or in the block
// of the runAs at start.
func semaRunAsFails(source string, start int, problems []diagnostic.Diagnostic) bool {
	argument, end, ok := semaRunAsCall(source, start)
	if !ok {
		return false
	}
	var inside []diagnostic.Diagnostic
	for _, d := range problems {
		switch at := d.Range.Start.Offset; {
		// A statement contract at start judges the runAs as a whole.
		case at >= start && at < argument && d.Code != "GLADESEMA030":
			return true
		case at >= argument && at < end:
			inside = append(inside, d)
		}
	}
	if len(inside) == 0 {
		return false
	}
	program, err := vm.CompileAnonymousWithOptions(source[start:end], vm.CompileOptions{PrefixStatementCandidates: true, NoLocalMethods: true})
	return err == nil && len(program.Instructions) == 1 && semaRunAsBlockFails(program.Instructions[0].Then, start, inside)
}

// semaRunAsBlockFails reports whether a statement in the block of a runAs is
// invalid. The org checks the argument only after a valid block. A variable
// declaration with a known type stays valid when its initializer fails.
func semaRunAsBlockFails(block []ir.Instruction, base int, diagnostics []diagnostic.Diagnostic) bool {
	type statement struct {
		pos      int
		declares bool
	}
	var statements []statement
	var walk func([]ir.Instruction)
	walk = func(items []ir.Instruction) {
		for _, inst := range items {
			statements = append(statements, statement{base + inst.Pos, inst.Op == ir.OpDeclare})
			if inst.Init != nil && len(inst.Inits) == 0 {
				walk([]ir.Instruction{*inst.Init})
			}
			if inst.Update != nil && len(inst.Updates) == 0 {
				walk([]ir.Instruction{*inst.Update})
			}
			for _, nested := range [][]ir.Instruction{inst.Inits, inst.Updates, inst.Then, inst.Else, inst.Finally} {
				walk(nested)
			}
			for _, clause := range catchClauses(inst) {
				statements = append(statements, statement{pos: base + clause.Pos})
				walk(clause.Body)
			}
			for _, branch := range inst.Cases {
				statements = append(statements, statement{pos: base + branch.Pos})
				walk(branch.Body)
			}
		}
	}
	walk(block)
	if len(statements) == 0 {
		return false
	}
	slices.SortStableFunc(statements, func(a, b statement) int { return a.pos - b.pos })
	for _, d := range diagnostics {
		if d.Severity != diagnostic.Error || d.Range == nil || d.Range.Start.Offset < statements[0].pos {
			continue
		}
		at := d.Range.Start.Offset
		i := sort.Search(len(statements), func(i int) bool { return statements[i].pos > at })
		if !statements[i-1].declares || missingTypeNamed(d) != "" {
			return true
		}
	}
	return false
}
