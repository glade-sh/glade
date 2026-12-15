package dwgo

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestProjectBuiltinRegistry(t *testing.T) {
	for _, module := range []string{"dw::core::Strings", "dw::Runtime"} {
		if !slices.Contains(projectBuiltinModules, module) {
			t.Errorf("missing module %s", module)
		}
	}
	for _, entry := range [][2]string{
		{"dw::unknown", "reverse"},
		{"dw::Runtime", "reverse"},
		{"dw::core::Strings", "try"},
		{"dw::Runtime", "prop"},
		{"dw::Runtime", "wait"},
	} {
		if _, ok := projectBuiltin(entry[0], entry[1]); ok {
			t.Errorf("unexpected export %s::%s", entry[0], entry[1])
		}
	}
}

func TestProjectBuiltinStrings(t *testing.T) {
	for _, test := range []struct {
		name string
		args []value
		want value
	}{
		{"substringBefore", []value{evalText("é::犬::終"), evalText("::")}, evalText("é")},
		{"substringAfter", []value{evalText("é::犬::終"), evalText("::")}, evalText("犬::終")},
		{"substringBefore", []value{evalText("alpha"), evalText("x")}, evalText("")},
		{"substringAfter", []value{evalText("alpha"), evalText("x")}, evalText("")},
		{"substringBefore", []value{evalText("alpha"), evalText("")}, evalText("")},
		{"substringAfter", []value{evalText("alpha"), evalText("")}, evalText("alpha")},
		{"substringAfter", []value{evalNull(), evalText("/")}, evalNull()},
		{"reverse", []value{evalText("é犬🙂")}, evalText("🙂犬é")},
		{"reverse", []value{evalNull()}, evalNull()},
		{"capitalize", []value{evalText("account_owner NAME")}, evalText("Account Owner Name")},
		{"capitalize", []value{evalText("accountOwner")}, evalText("Account Owner")},
		{"capitalize", []value{evalText("a*b_c’s")}, evalText("A*B C’S")},
		{"camelize", []value{evalText("__account_owner_name_")}, evalText("accountOwnerName")},
		{"camelize", []value{evalText("___")}, evalText("")},
		{"camelize", []value{evalNull()}, evalNull()},
		{"dasherize", []value{evalText("account_owner NAME")}, evalText("account-owner-name")},
		{"dasherize", []value{evalText("accountOwner")}, evalText("account-owner")},
		{"dasherize", []value{evalText("NAME")}, evalText("NAME")},
		{"dasherize", []value{evalNull()}, evalNull()},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := projectTestCall(t, "dw::core::Strings", test.name, test.args...)
			if err != nil || !reflect.DeepEqual(got, test.want) {
				t.Errorf("got %+v, %v, want %+v", got, err, test.want)
			}
		})
	}
	for _, args := range [][]value{{}, {evalText("alpha")}, {evalText("alpha"), evalNull()}} {
		if _, err := projectTestCall(t, "dw::core::Strings", "substringBefore", args...); err == nil {
			t.Errorf("substringBefore accepted %+v", args)
		}
	}
	if _, err := projectTestCall(t, "dw::core::Strings", "reverse", evalBool(false)); err == nil {
		t.Error("reverse accepted a Boolean")
	}
}

func TestProjectBuiltinStringGrowthLimit(t *testing.T) {
	input := evalText(strings.Repeat("aA", evalMaxBytes/2))
	if _, err := projectTestCall(t, "dw::core::Strings", "dasherize", input); err == nil || !strings.Contains(err.Error(), "byte limit") {
		t.Fatalf("expanding dasherize returned %v", err)
	}
}

func TestProjectBuiltinRuntime(t *testing.T) {
	const runtime = "dw::Runtime"
	callback := func(run func() (value, error)) value {
		return value{kind: "function", class: "0", call: func(args []value) (value, error) {
			if len(args) != 0 {
				t.Fatalf("delegate received %d arguments", len(args))
			}
			return run()
		}}
	}
	success, err := projectTestCall(t, runtime, "try", callback(func() (value, error) {
		return evalNull(), nil
	}))
	if want := (value{kind: "map", fields: []field{{name: "success", value: evalBool(true)}, {name: "result", value: evalNull()}}}); err != nil || !reflect.DeepEqual(success, want) {
		t.Fatalf("successful try got %+v, %v, want %+v", success, err, want)
	}
	fallbackCalls := 0
	fallback := callback(func() (value, error) {
		fallbackCalls++
		return evalText("recovered"), nil
	})
	if got, err := projectTestCall(t, runtime, "orElse", success, fallback); err != nil || got.kind != "null" || fallbackCalls != 0 {
		t.Fatalf("orElse after success got %+v, %v, fallback called %d times", got, err, fallbackCalls)
	}
	failure, err := projectTestCall(t, runtime, "try", callback(func() (value, error) {
		_, err := projectTestCall(t, runtime, "fail", evalText("invalid record"))
		return value{}, &diagnostic{at: position{line: 1, column: 4}, message: err.Error(), cause: err}
	}))
	wantError := value{kind: "map", fields: []field{{name: "kind", value: evalText("UserException")}, {name: "message", value: evalText("invalid record")}}}
	wantFailure := value{kind: "map", fields: []field{{name: "success", value: evalBool(false)}, {name: "error", value: wantError}}}
	if err != nil || !reflect.DeepEqual(failure, wantFailure) {
		t.Fatalf("failed try got %+v, %v, want %+v", failure, err, wantFailure)
	}
	if got, err := projectTestCall(t, runtime, "orElse", failure, fallback); err != nil || got.kind != "string" || got.text != "recovered" || fallbackCalls != 1 {
		t.Fatalf("orElse after failure got %+v, %v, fallback called %d times", got, err, fallbackCalls)
	}
	if _, err := projectTestCall(t, runtime, "fail"); err == nil || err.Error() != "Error" {
		t.Errorf("default fail returned %v", err)
	}
	if _, err := projectTestCall(t, runtime, "try", evalText("not callable")); err == nil {
		t.Error("try accepted a String")
	}
	if _, err := projectTestCall(t, runtime, "try", value{kind: "function", class: "1", call: fallback.call}); err == nil {
		t.Error("try accepted a function with a required argument")
	}
	if _, err := projectTestCall(t, runtime, "orElse", evalNull(), fallback); err == nil {
		t.Error("orElse accepted Null instead of a Result")
	}
	invalid := value{kind: "map", fields: []field{{name: "success", value: evalBool(true)}}}
	if _, err := projectTestCall(t, runtime, "orElse", invalid, fallback); err == nil {
		t.Error("orElse accepted a successful Result without a result field")
	}
	delegateErr := errors.New("invalid input")
	delegate := callback(func() (value, error) { return value{}, delegateErr })
	ordinaryFailure, err := projectTestCall(t, runtime, "try", delegate)
	wantError.fields = []field{{name: "kind", value: evalText("EvaluationError")}, {name: "message", value: evalText("invalid input")}}
	wantFailure.fields[1].value = wantError
	if err != nil || !reflect.DeepEqual(ordinaryFailure, wantFailure) {
		t.Fatalf("try got %+v, %v, want %+v", ordinaryFailure, err, wantFailure)
	}
	if _, err := projectTestCall(t, runtime, "orElse", ordinaryFailure, delegate); !errors.Is(err, delegateErr) {
		t.Errorf("orElse changed its fallback error: %v", err)
	}
	for _, fatal := range []error{context.Canceled, context.DeadlineExceeded, outputLimit(), errors.New("evaluation work limit exceeded"), gapf("XML directives and DTDs are unsupported")} {
		wrapped := &diagnostic{at: position{line: 1, column: 4}, message: fatal.Error(), cause: fatal}
		if _, err := projectTestCall(t, runtime, "try", callback(func() (value, error) { return value{}, wrapped })); !errors.Is(err, fatal) {
			t.Errorf("try converted %v into a result: %v", fatal, err)
		}
	}
}

func projectTestCall(t *testing.T, module, name string, args ...value) (value, error) {
	t.Helper()
	fn, ok := projectBuiltin(module, name)
	if !ok || fn.kind != "function" || fn.call == nil {
		t.Fatalf("%s::%s did not resolve to a function", module, name)
	}
	return fn.call(args)
}
