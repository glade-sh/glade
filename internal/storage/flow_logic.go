package storage

import (
	"strconv"
	"strings"
)

// FlowLogicHolds evaluates the condition logic of a decision's outcome over its numbered
// conditions: "and", "or" and expressions such as "1 AND (2 OR NOT(3))". An empty logic
// is "and". holds says whether a condition, counted from 0, is met; its second result is
// false for one that cannot be evaluated. It is asked only for conditions that can still
// change the result. ok is false for a logic that is not well formed.
func FlowLogicHolds(logic string, count int, holds func(int) (bool, bool)) (result, ok bool) {
	return flowLogicEvaluate(logic, count, holds, false)
}

// FlowLogicValid reports a logic that FlowLogicHolds can evaluate.
func FlowLogicValid(logic string, count int) bool {
	_, ok := flowLogicEvaluate(logic, count, func(int) (bool, bool) { return true, true }, true)
	return ok
}

func flowLogicEvaluate(logic string, count int, holds func(int) (bool, bool), all bool) (bool, bool) {
	logic = strings.TrimSpace(logic)
	either := strings.EqualFold(logic, "or")
	if logic == "" || either || strings.EqualFold(logic, "and") {
		for i := range count {
			value, ok := holds(i)
			if !ok {
				return false, false
			}
			if value == either && !all {
				return either, true
			}
		}
		return !either || count == 0, true
	}
	p := flowLogic{text: logic, count: count, holds: holds, all: all}
	value, ok := p.either(true)
	p.space()
	return value, ok && p.at == len(p.text)
}

type flowLogic struct {
	text  string
	at    int
	count int
	holds func(int) (bool, bool)
	all   bool
}

// needed is false where the result is settled; the text is still read.
func (p *flowLogic) either(needed bool) (bool, bool) {
	value, ok := p.both(needed)
	for ok && p.word("OR") {
		var right bool
		right, ok = p.both(needed && (!value || p.all))
		value = value || right
	}
	return value, ok
}

func (p *flowLogic) both(needed bool) (bool, bool) {
	value, ok := p.one(needed)
	for ok && p.word("AND") {
		var right bool
		right, ok = p.one(needed && (value || p.all))
		value = value && right
	}
	return value, ok
}

func (p *flowLogic) one(needed bool) (bool, bool) {
	if p.word("NOT") {
		value, ok := p.one(needed)
		return !value, ok
	}
	if p.sign('(') {
		value, ok := p.either(needed)
		return value, ok && p.sign(')')
	}
	p.space()
	start := p.at
	for p.at < len(p.text) && p.text[p.at] >= '0' && p.text[p.at] <= '9' {
		p.at++
	}
	number, err := strconv.Atoi(p.text[start:p.at])
	if err != nil || number < 1 || number > p.count {
		return false, false
	}
	if !needed {
		return false, true
	}
	return p.holds(number - 1)
}

func (p *flowLogic) space() {
	for p.at < len(p.text) && strings.IndexByte(" \t\r\n", p.text[p.at]) >= 0 {
		p.at++
	}
}

func (p *flowLogic) sign(sign byte) bool {
	p.space()
	if p.at >= len(p.text) || p.text[p.at] != sign {
		return false
	}
	p.at++
	return true
}

func (p *flowLogic) word(word string) bool {
	p.space()
	end := p.at + len(word)
	if end > len(p.text) || !strings.EqualFold(p.text[p.at:end], word) {
		return false
	}
	if end < len(p.text) && (p.text[end]|0x20 >= 'a' && p.text[end]|0x20 <= 'z') {
		return false
	}
	p.at = end
	return true
}

// HasTextLiteral reports an assignment of a fixed text. The text "null" is stored as a
// formula, as the literal alone means no value.
func (assignment FlowAssignment) HasTextLiteral() bool {
	return assignment.LiteralValue != "" && assignment.Formula == "" || strings.EqualFold(assignment.Formula, `"null"`)
}
