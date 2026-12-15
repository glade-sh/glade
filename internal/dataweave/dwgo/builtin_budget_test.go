package dwgo

import (
	"strings"
	"testing"
)

func TestBuiltinResultsConsumeEvaluatorBudget(t *testing.T) {
	for _, tc := range []struct {
		module, name string
		args         []value
	}{
		{"dw::Core", "upper", []value{evalText("owned input")}},
		{binaryModule, "toBase64", []value{evalText("input")}},
		{projectStringsModule, "reverse", []value{evalText("input")}},
		{"dw::Core", "read", []value{evalText(`{"a":[1,2,3]}`), evalText("application/json")}},
		{"dw::Core", "splitBy", []value{evalText("a,b,c"), evalText(",")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := evaluator{ctx: t.Context(), allocated: evalMaxAllocation - 1}
			fn, ok := e.standard(tc.module, tc.name)
			if !ok {
				t.Fatal("missing built-in")
			}
			if _, err := fn.call(tc.args); err == nil || !strings.Contains(err.Error(), "allocation limit") {
				t.Fatalf("built-in consumed last budget byte: %v", err)
			}
		})
	}

	// U+023F uppercases from two UTF-8 bytes to three. No-op transforms
	// retain the original text even when the remaining budget is zero.
	e := evaluator{ctx: t.Context(), allocated: evalMaxAllocation - 3}
	fn, _ := e.standard("dw::Core", "upper")
	got, err := fn.call([]value{evalText("ȿ")})
	if err != nil || got.text != "Ȿ" || e.allocated != evalMaxAllocation {
		t.Fatalf("expanding uppercase = %q, budget used %d, err %v", got.text, e.allocated, err)
	}
	if _, err := fn.call([]value{got}); err != nil {
		t.Fatalf("unchanged uppercase allocated: %v", err)
	}
	if _, err := e.operation("splitBy", evalText("a,b"), evalText(",")); err == nil || !strings.Contains(err.Error(), "allocation limit") {
		t.Fatalf("infix splitBy: %v", err)
	}
}
