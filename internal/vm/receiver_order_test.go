package vm

import "testing"

func TestPlainIndexEvaluatedOnce(t *testing.T) {
	for _, rhs := range []string{"7", "i + 7", "I + 7"} {
		program, err := CompileAnonymous("xs[i + 1] = " + rhs + ";")
		if err != nil {
			t.Fatal(err)
		}
		m := New(nil)
		m.Globals["xs"], m.VarTypes["xs"] = List(Int(0), Int(0)), "List<Integer>"
		m.Globals["i"], m.VarTypes["i"] = Int(0), "Integer"
		m.testExecutionEntry = &testExecutionEntry{}
		for depth := 0; depth <= 1; depth++ {
			m.callStack = make([]callFrame, depth)
			before := m.heapEvalSeq
			value, err := m.eval(program.Instructions[0].Expr, &Result{})
			if err != nil || value.Kind != ValueInt || value.Int != 7 {
				t.Fatalf("depth %d, rhs %s got %v, %v", depth, rhs, value, err)
			}
			// The assignment, the list, three expressions in i + 1 and the RHS.
			want := uint64(6)
			if rhs != "7" {
				want += 2
			}
			if got := m.heapEvalSeq - before; got != want {
				t.Errorf("depth %d, rhs %s evaluated %d expressions, want %d", depth, rhs, got, want)
			}
		}
	}
}

func TestIndexGetterHiddenByLocal(t *testing.T) {
	m := New(nil)
	read, _, err := compileExpressionPrefix("xs[POSITION]")
	if err != nil {
		t.Fatal(err)
	}
	if m.expressionsRun(read.Args) {
		t.Fatal("plain index reported a getter")
	}
	if err := m.RegisterClass(Class{Name: "Cursor", Fields: map[string]Field{
		"position": {Name: "position", Type: "Integer", Getter: &Method{Name: "Cursor.position.get", ClassName: "Cursor", ReturnType: "Integer"}},
	}}); err != nil {
		t.Fatal(err)
	}
	if !m.expressionsRun(read.Args) {
		t.Fatal("missed the registered getter")
	}
	m.Globals["position"] = Int(0)
	if m.expressionsRun(read.Args) || !ofLocals(&read.Args[0], m.isLocal) {
		t.Fatal("a local should hide the getter regardless of spelling")
	}
	delete(m.Globals, "position")
	if !m.expressionsRun(read.Args) {
		t.Fatal("the getter should be visible again")
	}
}

func TestStaticCallsSkipReceiverOrder(t *testing.T) {
	m := New(nil)
	if err := m.RegisterClass(Class{Name: "Totals"}); err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{"Totals.sum(nextValue())", "Math.abs(nextValue())"} {
		call, _, err := compileExpressionPrefix(source)
		if err != nil {
			t.Fatal(err)
		}
		if first, err := m.receiverBeforeArguments(call.Callee, call.Args); err != nil || first != nil {
			t.Errorf("%s got receiver %v, error %v", source, first, err)
		}
	}
	m.Globals["totals"] = String("old")
	call, _, err := compileExpressionPrefix("Totals.startsWith(TOTALS = 'new')")
	if err != nil {
		t.Fatal(err)
	}
	first, err := m.receiverBeforeArguments(call.Callee, call.Args)
	if err != nil || first == nil || first.value.Text != "old" {
		t.Fatalf("local sharing a class name got receiver %v, error %v", first, err)
	}
}

func TestDirectHeapReadingWithLocalReceiver(t *testing.T) {
	m := New(nil)
	for _, source := range []string{"Limits.getHeapSize()", "limits.GETHEAPSIZE()"} {
		call, _, err := compileExpressionPrefix(source)
		if err != nil {
			t.Fatal(err)
		}
		if !m.directHeapReading(&call) {
			t.Errorf("%s missed the platform call", source)
		}
		m.Globals["limits"] = Null
		if m.directHeapReading(&call) {
			t.Errorf("%s ignored the local receiver", source)
		}
		delete(m.Globals, "limits")
	}
}

func BenchmarkEvaluationOrder(b *testing.B) {
	for _, source := range []string{"Math.abs(i + 1);", "xs[i + 1] = 7;", "xs[i + 1] += 1;"} {
		b.Run(source, func(b *testing.B) {
			program, err := CompileAnonymous(source)
			if err != nil {
				b.Fatal(err)
			}
			m := New(nil)
			m.Globals["xs"], m.VarTypes["xs"] = List(Int(0), Int(0)), "List<Integer>"
			m.Globals["i"], m.VarTypes["i"] = Int(0), "Integer"
			m.testExecutionEntry = &testExecutionEntry{}
			e := program.Instructions[0].Expr
			result := &Result{}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := m.eval(e, result); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestBoundAdditionUsesDeclaredOperands(t *testing.T) {
	for _, typ := range []string{"Integer", "Long", "Decimal", "Double", "String", "Date", "Datetime", "Boolean", "Object", "Fragment", ""} {
		for _, source := range []string{"'' + part", "part + ''", "'' + PART", "PART + ''"} {
			expr, _, err := compileExpressionPrefix(source)
			if err != nil {
				t.Fatal(err)
			}
			m := New(nil)
			m.Globals["part"], m.VarTypes["part"] = Null, typ
			c := binder{vm: m, method: &m.currentMethod, visible: []int32{0}, unit: &bunit{slots: []bslot{{name: "part", static: typ}}}}
			want := typ != "Object" && typ != "Fragment" && typ != ""
			if got := c.onlyReads(&expr); got != want {
				t.Errorf("%q with part declared %q is read-only %t, want %t", source, typ, got, want)
			}
			if got := c.mayRunApex(&expr); got != !want {
				t.Errorf("bound %q with part declared %q may run Apex %t, want %t", source, typ, got, !want)
			}
			if got := m.mayRunApex(&expr); got != !want {
				t.Errorf("interpreted %q with part declared %q may run Apex %t, want %t", source, typ, got, !want)
			}
		}
	}
}
