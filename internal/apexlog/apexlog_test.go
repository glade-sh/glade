package apexlog

import (
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/trace"
	"github.com/glade-sh/glade/internal/vm"
)

func TestFormatHeaderAndFraming(t *testing.T) {
	out := Format(&vm.Result{}, nil, Options{})
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")

	if !strings.HasPrefix(lines[0], "64.0 APEX_CODE,DEBUG;") {
		t.Fatalf("unexpected header line: %q", lines[0])
	}
	mustContainInOrder(t, out,
		"|USER_INFO|[EXTERNAL]|",
		"|EXECUTION_STARTED",
		"|CODE_UNIT_STARTED|[EXTERNAL]|execute_anonymous_apex",
		"|CUMULATIVE_LIMIT_USAGE",
		"|CODE_UNIT_FINISHED|execute_anonymous_apex",
		"|EXECUTION_FINISHED",
	)
}

func TestFormatInterleavesDebugWithTrace(t *testing.T) {
	result := &vm.Result{
		Trace: []trace.Event{
			{Name: "apex.statement.declare", Args: map[string]any{"line": 1}},
			{Name: "apex.soql", Args: map[string]any{"query": "SELECT Id FROM Account", "rows": 2, "line": 2}},
			{Name: "apex.dml.insert", Args: map[string]any{"operation": "insert", "rows": 1, "objects": []string{"Account"}, "line": 3}},
		},
		// debug before soql (pos 1) and after everything (pos 3)
		DebugEvents: []vm.DebugEvent{
			{Level: "DEBUG", Message: "before query", TracePos: 1, Line: 2},
			{Level: "INFO", Message: "done", TracePos: 3, Line: 3},
		},
	}

	out := Format(result, nil, Options{})

	mustContainInOrder(t, out,
		"USER_DEBUG|[2]|DEBUG|before query",
		"SOQL_EXECUTE_BEGIN|[2]|Aggregations:0|SELECT Id FROM Account",
		"SOQL_EXECUTE_END|[2]|Rows:2",
		"DML_BEGIN|[3]|Op:Insert|Type:Account|Rows:1",
		"DML_END|[3]",
		"USER_DEBUG|[3]|INFO|done",
	)
}

func TestFormatDebugOnlyFiltersVerboseDebug(t *testing.T) {
	result := &vm.Result{DebugEvents: []vm.DebugEvent{
		{Level: "FINE", Message: "fine", Line: 1},
		{Level: "DEBUG", Message: "debug", Line: 2},
	}}
	out := Format(result, nil, Options{AnonymousSource: "System.debug(LoggingLevel.FINE, 'fine');\nSystem.debug('debug');"})
	if strings.Contains(out, "USER_DEBUG|[1]|FINE|fine") {
		t.Error("Debugonly log contains the FINE message")
	}
	if !strings.Contains(out, "USER_DEBUG|[2]|DEBUG|debug") {
		t.Error("Debugonly log is missing the DEBUG message")
	}
}

func TestFormatFatalError(t *testing.T) {
	out := Format(&vm.Result{}, errors.New("System.NullPointerException: boom"), Options{})
	if !strings.Contains(out, "FATAL_ERROR|System.NullPointerException: boom") {
		t.Fatalf("expected FATAL_ERROR line, got:\n%s", out)
	}
}

func TestFormatDirectAnonymousCustomThrowNativeConformance(t *testing.T) {
	// The API 62.0 and 67.0 display-controls capture-002 logs report
	// AnonymousBlock at the direct custom throw on line 12.
	source := strings.Repeat("\n", 11) + "throw new FamilyProbeTransportException('capture');"
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			program, err := vm.CompileAnonymousWithOptions(source, vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := vm.New(nil)
			if err := machine.RegisterClass(vm.Class{Name: "FamilyProbeTransportException", SuperClass: "Exception", APIVersion: api}); err != nil {
				t.Fatal(err)
			}
			result, runErr := machine.Execute(program)
			log, err := Parse(strings.NewReader(Format(&result, runErr, Options{APIVersion: api})))
			if err != nil {
				t.Fatal(err)
			}
			fatal := findEntry(log, EntryFatalError)
			if fatal.Data.ExceptionType != "FamilyProbeTransportException" || fatal.Data.ExceptionText != "capture" {
				t.Fatalf("fatal payload = %q: %q", fatal.Data.ExceptionType, fatal.Data.ExceptionText)
			}
			want := StackFrame{Line: 12, Raw: "AnonymousBlock: line 12, column 1"}
			if frames := fatal.Data.StackFrames; len(frames) != 1 || frames[0] != want {
				t.Fatalf("fatal frames = %+v, want %+v", frames, want)
			}
		})
	}
}

func TestFormatExceptionMessageEscapes(t *testing.T) {
	for _, tc := range []struct {
		message string
		wire    string
	}{
		{"a|b", "a&#124;b"},
		{"a&#124;b", "a&#38;#124;b"},
		{"a&#38;#124;b", "a&#38;#38;#124;b"},
	} {
		t.Run(tc.message, func(t *testing.T) {
			fault := &vm.RuntimeError{
				Type:    "System.AssertException",
				Message: tc.message,
				Stack:   []vm.StackFrame{{Symbol: "AnonymousBlock", Line: 2}},
			}
			out := Format(nil, fault, Options{})
			mustContainInOrder(t, out,
				"|EXCEPTION_THROWN|[2]|System.AssertException: "+tc.wire+"\n",
				"|FATAL_ERROR|System.AssertException: "+tc.wire+"\n",
			)
		})
	}
}

// Native R218 logs (APIs 62.0, 67.0) continue a multiline exception message
// on raw log lines. A formatted log must read back with the same text on both
// exception events, and the stack must stay separate from the message.
func TestFormatMultilineExceptionMessageRoundTrips(t *testing.T) {
	for _, tc := range []struct{ name, message, want string }{
		{"newline", "Unexpected character\nPosition: 64;", "Unexpected character\nPosition: 64;"},
		{"carriage return newline", "Unexpected character\r\nPosition: 64;", "Unexpected character\nPosition: 64;"},
		{"blank line", "first\n\nthird", "first\n\nthird"},
		{"pipe after break", "first\na|b", "first\na|b"},
		{"leading break", "\nfirst", "\nfirst"},
		{"trailing breaks and spaces", "first  \nsecond \n\n", "first  \nsecond \n\n"},
		{"stack lead line", "first\n(System Code)\nafter", "first\n(System Code)\nafter"},
		{"frame-shaped line", "first\nClass.A.b: line 3, column 1\nafter", "first\nClass.A.b: line 3, column 1\nafter"},
		{"anonymous source line", "first\nExecute Anonymous: x;", "first\nExecute Anonymous: x;"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fault := &vm.RuntimeError{
				Type:    "System.JSONException",
				Message: tc.message,
				Stack:   []vm.StackFrame{{Symbol: "AnonymousBlock", Line: 1, Column: 1}},
			}
			out := Format(nil, fault, Options{APIVersion: "62.0"})
			log, err := Parse(strings.NewReader(out))
			if err != nil {
				t.Fatal(err)
			}
			for _, kind := range []EntryKind{EntryExceptionThrown, EntryFatalError} {
				if data := findEntry(log, kind).Data; data.ExceptionType != "System.JSONException" || data.ExceptionText != tc.want {
					t.Errorf("%s exception = %q: %q, want %q\n%s", kind, data.ExceptionType, data.ExceptionText, tc.want, out)
				}
			}
			want := StackFrame{Line: 1, Raw: "AnonymousBlock: line 1, column 1"}
			if frames := findEntry(log, EntryFatalError).Data.StackFrames; len(frames) != 1 || frames[0] != want {
				t.Errorf("fatal frames = %+v, want %+v\n%s", frames, want, out)
			}
		})
	}
}

// NATIVE apextest/testdata/conformance/test_runner_stacks/org.tsv T014-T017
// (APIs 62.0, 67.0): the formatted stack of a Test state failure leads with
// "(System Code)", and the parser keeps it out of the exception message.
func TestFormatTestStateFailureRoundTrips(t *testing.T) {
	for _, api := range []string{"62.0", "67.0"} {
		t.Run(api, func(t *testing.T) {
			program, err := vm.CompileAnonymousWithOptions("Test.startTest();\nTest.startTest();", vm.CompileOptions{APIVersion: api})
			if err != nil {
				t.Fatal(err)
			}
			machine := vm.New(nil)
			machine.EnableTestContext()
			result, runErr := machine.Execute(program)
			out := Format(&result, runErr, Options{APIVersion: api})
			if !strings.Contains(out, "\n(System Code)\n") {
				t.Fatalf("formatted log lacks the (System Code) lead:\n%s", out)
			}
			log, err := Parse(strings.NewReader(out))
			if err != nil {
				t.Fatal(err)
			}
			for _, kind := range []EntryKind{EntryExceptionThrown, EntryFatalError} {
				if text := findEntry(log, kind).Data.ExceptionText; strings.Contains(text, "System Code") || strings.Contains(text, "\n") {
					t.Errorf("%s message = %q, want the message without the stack lead", kind, text)
				}
			}
			frames := findEntry(log, EntryFatalError).Data.StackFrames
			if len(frames) < 2 || frames[0].Raw != "(System Code)" || frames[1].Line != 2 {
				t.Errorf("fatal frames = %+v, want (System Code) then the line 2 frame", frames)
			}
		})
	}
}

func TestFormatLimitUsageReflectsResult(t *testing.T) {
	out := Format(&vm.Result{Limits: vm.Limits{Queries: 3, DMLStatements: 1, CPUTimeMS: 42}}, nil, Options{})
	mustContain(t, out, "Number of SOQL queries: 3 out of 100")
	mustContain(t, out, "Number of DML statements: 1 out of 150")
	mustContain(t, out, "Maximum CPU time: 42 out of 10000")
}

func TestFormatLimitUsageReflectsEffectiveCaps(t *testing.T) {
	program, err := vm.CompileAnonymousWithOptions("System.debug('limits');", vm.CompileOptions{APIVersion: "62.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := vm.New(nil)
	result, err := machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	check := func(api, name string, used, cap int) {
		t.Helper()
		log, err := Parse(strings.NewReader(Format(&result, nil, Options{APIVersion: api})))
		if err != nil {
			t.Fatal(err)
		}
		if got := limitByName(log, name); got.Name != name || got.Used != used || got.Limit != cap {
			t.Errorf("%s %s: got %d out of %d, want %d out of %d", api, name, got.Used, got.Limit, used, cap)
		}
	}
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		check(api, "Maximum heap size", result.Limits.HeapSize, 10_000_000)
	}
	check("64.0", "Maximum heap size", result.Limits.HeapSize, 6_000_000)

	caps, _ := vm.LimitCapsForProfile("custom")
	caps.Queries = 11
	caps.HeapSize = 123456
	caps.SOSLQueries = 9
	caps.PublishImmediateDML = 7
	caps.Callouts = 0
	machine.SetLimitCaps(caps)
	result, err = machine.Execute(program)
	if err != nil {
		t.Fatal(err)
	}
	result.Limits.SOSLQueries = 2
	result.Limits.PublishImmediateDML = 3
	check("62.0", "Number of SOQL queries", 0, 11)
	check("62.0", "Maximum heap size", result.Limits.HeapSize, 123456)
	check("62.0", "Number of SOSL queries", 2, 9)
	check("62.0", "Number of Publish Immediate DML", 3, 7)
	check("62.0", "Number of callouts", 0, 0)
	check("64.0", "Maximum heap size", result.Limits.HeapSize, 123456)
}

func TestFormatSanitizesNewlinesInDebug(t *testing.T) {
	result := &vm.Result{
		DebugEvents: []vm.DebugEvent{{Level: "DEBUG", Message: "line one\nline two", TracePos: 0, Line: 5}},
	}
	out := Format(result, nil, Options{})
	mustContain(t, out, "USER_DEBUG|[5]|DEBUG|line one line two")
	if strings.Contains(out, "line one\nline two") {
		t.Fatalf("debug message newline not sanitized:\n%s", out)
	}
}

func TestFormatDebugLineFallsBackToNearestStatement(t *testing.T) {
	result := &vm.Result{
		Trace: []trace.Event{
			{Name: "apex.statement.declare", Args: map[string]any{"line": 7}},
		},
		// Line unset -> should fall back to the nearest preceding statement line.
		DebugEvents: []vm.DebugEvent{{Level: "DEBUG", Message: "hi", TracePos: 1}},
	}
	out := Format(result, nil, Options{})
	mustContain(t, out, "USER_DEBUG|[7]|DEBUG|hi")
}

func TestDebugMessageRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name    string
		message string
	}{
		{"pipe", "before|after"},
		{"literal pipe escape", "before&#124;after|end"},
		{"adjacent escapes and pipes", "&#124;|&#38;#124;||&#38;#38;#124;"},
		{"other ampersands", "A&B &amp; &#38; &lt; &#x7c; &amp;#124; | next||last"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := &vm.Result{
				DebugEvents: []vm.DebugEvent{{Level: "DEBUG", Message: tc.message, Line: 1}},
			}
			assertDebugMessage(t, Format(result, nil, Options{}), tc.message)
		})
	}
}

func mustContain(t *testing.T, haystack, needle string) {
	t.Helper()
	if !strings.Contains(haystack, needle) {
		t.Fatalf("expected output to contain %q, got:\n%s", needle, haystack)
	}
}

func mustContainInOrder(t *testing.T, haystack string, needles ...string) {
	t.Helper()
	idx := 0
	for _, n := range needles {
		pos := strings.Index(haystack[idx:], n)
		if pos < 0 {
			t.Fatalf("expected %q after position %d, full output:\n%s", n, idx, haystack)
		}
		idx += pos + len(n)
	}
}

func TestFormatStructuredDebugNativeConformance(t *testing.T) {
	// The Account name-field observation was captured with an escaped pipe
	// in native USER_DEBUG logs at API 50.0, 62.0 and 68.0.
	const payload = `{"selected_value":"Owned meadow","selected_name":"Name","LastName":true,"FirstName":true,"Name":true,"direct_name":true,"describe_names":"FirstName,LastName,Name"}`
	result := &vm.Result{
		DebugEvents: []vm.DebugEvent{{Level: "DEBUG", Message: "OBS|" + payload, Line: 1}},
	}
	out := Format(result, nil, Options{})
	mustContain(t, out, "USER_DEBUG|[1]|DEBUG|OBS&#124;"+payload+"\n")
}
