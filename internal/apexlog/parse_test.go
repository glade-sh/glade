package apexlog

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/vm"
)

func TestParseCoreDebugLog(t *testing.T) {
	log := mustReadLog(t, "core.log")

	if log.APIVersion != "64.0" {
		t.Fatalf("api version = %q, want 64.0", log.APIVersion)
	}
	if got := findEntry(log, EntryUserDebug).Data.DebugMessage; got != "start work" {
		t.Fatalf("debug message = %q, want start work", got)
	}
	if got := findEntry(log, EntryDMLBegin).Data.DMLType; got != "Account" {
		t.Fatalf("dml type = %q, want Account", got)
	}
	if got := findEntry(log, EntrySOQLExecuteBegin).Data.SOQLQuery; got != "SELECT Id, Name FROM Account WHERE Name = 'Acme'" {
		t.Fatalf("soql query = %q", got)
	}
	if got := limitByName(log, "Maximum CPU time").Used; got != 7 {
		t.Fatalf("cpu used = %d, want 7", got)
	}
}

func TestParseDebugMessageEscapes(t *testing.T) {
	const markedHeader = "62.0 APEX_CODE,DEBUG;APEX_PROFILING,INFO glade-debug-escapes=1\r\n"
	const prefix = "00:00:00.001 (1000000)|USER_DEBUG|[1]|DEBUG|"
	t.Run("marked pipe escape", func(t *testing.T) {
		assertDebugMessage(t, markedHeader+prefix+"OBS&#124;A&B &amp; &#38; &lt; &#x7c; &amp;#124;\n", "OBS|A&B &amp; &#38; &lt; &#x7c; &amp;#124;")
	})
	t.Run("unmarked excerpt", func(t *testing.T) {
		const message = "OBS&#124;A&B &amp; &#38; &lt; &#x7c; &amp;#124;"
		assertDebugMessage(t, prefix+message+"\n", message)
	})
	t.Run("local literal pipe escape", func(t *testing.T) {
		assertDebugMessage(t, markedHeader+prefix+"before&#38;#124;after&#124;end\n", "before&#124;after|end")
	})
	t.Run("raw pipes", func(t *testing.T) {
		assertDebugMessage(t, prefix+"before|after||end\n", "before|after||end")
	})
}

func TestParseLegacyDebugLog(t *testing.T) {
	// Header and debug events emitted by the formatter before payload escaping.
	const header = "62.0 APEX_CODE,DEBUG;APEX_PROFILING,INFO;CALLOUT,INFO;DB,INFO;NBA,INFO;SYSTEM,DEBUG;VALIDATION,INFO;VISUALFORCE,INFO;WAVE,INFO;WORKFLOW,INFO\n"
	const prefix = "00:00:00.003 (3000000)|USER_DEBUG|[1]|DEBUG|"
	for _, message := range []string{"before&#124;after|end", "&#38;#124;"} {
		t.Run(message, func(t *testing.T) {
			assertDebugMessage(t, header+prefix+message+"\n", message)
		})
	}
}

func assertDebugMessage(t *testing.T, input, want string) {
	t.Helper()
	log, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if got := findEntry(log, EntryUserDebug).Data.DebugMessage; got != want {
		t.Errorf("parsed debug message = %q, want %q", got, want)
	}
	for _, event := range TraceDocument(log).TraceEvents {
		if event.Name == "apex.debug" {
			if got := event.Args["message"]; got != want {
				t.Errorf("debug trace message = %q, want %q", got, want)
			}
			return
		}
	}
	t.Fatal("missing debug trace event")
}

func TestParseSOQLQueryContainingPipe(t *testing.T) {
	log := mustReadLog(t, "pipe_query.log")
	if got := findEntry(log, EntrySOQLExecuteBegin).Data.SOQLQuery; got != "SELECT Id FROM Account WHERE Name = 'A|B'" {
		t.Fatalf("pipe query = %q", got)
	}
}

func TestParseExecuteAnonymousSource(t *testing.T) {
	log := mustReadLog(t, "anonymous.log")
	want := "System.debug(\n    TestProcessor.run()\n);"
	if log.AnonymousApex != want {
		t.Fatalf("anonymous apex = %q, want %q", log.AnonymousApex, want)
	}
}

func TestParseExceptionStackFrames(t *testing.T) {
	log := mustReadLog(t, "exception.log")
	entry := findEntry(log, EntryExceptionThrown)
	if entry.Data.ExceptionType != "System.AuraHandledException" {
		t.Fatalf("exception type = %q", entry.Data.ExceptionType)
	}
	if len(entry.Data.StackFrames) != 2 {
		t.Fatalf("stack frames = %d, want 2", len(entry.Data.StackFrames))
	}
	if entry.Data.StackFrames[0].Class != "TestProcessor" || entry.Data.StackFrames[0].Method != "fail" || entry.Data.StackFrames[0].Line != 21 {
		t.Fatalf("first stack frame = %#v", entry.Data.StackFrames[0])
	}
}

func TestParseFormattedExceptionBlock(t *testing.T) {
	for _, message := range []string{"a|b", "a&#124;b", "a&#38;#124;b", " a|b: c "} {
		t.Run(message, func(t *testing.T) {
			fault := &vm.RuntimeError{
				Type:    "System.AssertException",
				Message: message,
				Stack: []vm.StackFrame{
					{Symbol: "Probe.fail", Line: 2},
					{Symbol: "AnonymousBlock", Line: 4},
				},
			}
			log, err := Parse(strings.NewReader(Format(nil, fault, Options{})))
			if err != nil {
				t.Fatal(err)
			}
			thrown := findEntry(log, EntryExceptionThrown)
			fatal := findEntry(log, EntryFatalError)
			for _, entry := range []Entry{thrown, fatal} {
				if entry.Data.ExceptionType != fault.Type || entry.Data.ExceptionText != message {
					t.Errorf("%s exception = %q: %q, want %q: %q", entry.Kind, entry.Data.ExceptionType, entry.Data.ExceptionText, fault.Type, message)
				}
			}
			if thrown.Data.SourceLine != 2 || fatal.Data.SourceLine != 0 || len(thrown.Data.StackFrames) != 0 {
				t.Errorf("wrong throw or fatal location: throw=%+v, fatal=%+v", thrown.Data, fatal.Data)
			}
			frames := fatal.Data.StackFrames
			if len(frames) != 2 {
				t.Fatalf("fatal frames = %+v, want class and anonymous frames", frames)
			}
			if frame := frames[0]; frame.Class != "Probe" || frame.Method != "fail" || frame.Line != 2 {
				t.Errorf("class frame = %+v", frame)
			}
			if frame := frames[1]; frame.Raw != "AnonymousBlock: line 4, column 1" || frame.Line != 4 {
				t.Errorf("anonymous frame = %+v", frame)
			}
		})
	}
}

func TestParseFormattedAnonymousThrow(t *testing.T) {
	program, err := vm.CompileAnonymous("throw new IllegalArgumentException('bad');")
	if err != nil {
		t.Fatal(err)
	}
	result, runErr := vm.New(nil).Execute(program)
	if runErr == nil {
		t.Fatal("anonymous throw succeeded")
	}
	raw := Format(&result, runErr, Options{})
	const want = "throw: line 1, column 1"
	if !strings.Contains(raw, "\n"+want+"\n") {
		t.Fatalf("formatted log missing %q:\n%s", want, raw)
	}
	log, err := Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	if frames := findEntry(log, EntryFatalError).Data.StackFrames; len(frames) != 1 || frames[0] != (StackFrame{Line: 1, Raw: want}) {
		t.Fatalf("fatal frames = %+v, want a source-only frame for %q", frames, want)
	}
}

func TestParseTruncatedExceptionLocation(t *testing.T) {
	for _, kind := range []EntryKind{EntryExceptionThrown, EntryFatalError} {
		t.Run(string(kind), func(t *testing.T) {
			log, err := Parse(strings.NewReader("00:00:00.001 (1000000)|" + string(kind) + "|[21]"))
			if err != nil {
				t.Fatal(err)
			}
			if data := findEntry(log, kind).Data; data.SourceLine != 21 || data.ExceptionType != "" || data.ExceptionText != "" {
				t.Errorf("truncated event = %+v, want line 21 with no exception detail", data)
			}
		})
	}
}

func TestParseFatalErrorPayloads(t *testing.T) {
	const header = "62.0 APEX_CODE,DEBUG;SYSTEM,DEBUG glade-debug-escapes=1\n"
	for _, tc := range []struct {
		payload string
		line    int
		kind    string
		message string
	}{
		{"System.AssertException: a&#124;b|c", 0, "System.AssertException", "a&#124;b|c"},
		{"[3]|System.AssertException: a|b", 3, "System.AssertException", "a|b"},
		{"[EXTERNAL]|System.AssertException: a|b", 0, "System.AssertException", "a|b"},
		{"plain failure|details", 0, "", "plain failure|details"},
	} {
		t.Run(tc.payload, func(t *testing.T) {
			input := header + "00:00:00.001 (1000000)|FATAL_ERROR|" + tc.payload + "\nExternal entry point\n"
			log, err := Parse(strings.NewReader(input))
			if err != nil {
				t.Fatal(err)
			}
			fatal := findEntry(log, EntryFatalError)
			if data := fatal.Data; data.SourceLine != tc.line || data.ExceptionType != tc.kind || data.ExceptionText != tc.message {
				t.Errorf("fatal payload = %+v, want line %d, type %q, message %q", data, tc.line, tc.kind, tc.message)
			}
			if frames := fatal.Data.StackFrames; len(frames) != 1 || frames[0].Raw != "External entry point" {
				t.Errorf("fatal frames = %+v, want external entry point", frames)
			}
		})
	}
}

// Native R218 logs at APIs 62.0 and 67.0 continue the exception message on
// the next line ("Position: 64;") before the blank line and stack frames.
func TestParseMultilineExceptionMessage(t *testing.T) {
	input := strings.Join([]string{
		"62.0 APEX_CODE,DEBUG;SYSTEM,DEBUG",
		"00:00:00.001 (1000000)|EXCEPTION_THROWN|[1]|System.JSONException: Unexpected character",
		"Position: 64;",
		"00:00:00.002 (2000000)|FATAL_ERROR|System.JSONException: Unexpected character",
		"Position: 64;",
		"",
		"AnonymousBlock: line 1, column 1",
		"AnonymousBlock: line 1, column 1",
		"",
	}, "\n")
	log, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	const want = "Unexpected character\nPosition: 64;"
	for _, kind := range []EntryKind{EntryExceptionThrown, EntryFatalError} {
		if data := findEntry(log, kind).Data; data.ExceptionType != "System.JSONException" || data.ExceptionText != want {
			t.Errorf("%s exception = %q: %q, want %q", kind, data.ExceptionType, data.ExceptionText, want)
		}
	}
	if frames := findEntry(log, EntryFatalError).Data.StackFrames; len(frames) != 2 || frames[0].Line != 1 {
		t.Errorf("fatal frames = %+v, want two anonymous frames", frames)
	}
}

// NATIVE apextest/testdata/conformance/test_runner_stacks/org.tsv T014-T017
// (APIs 62.0, 67.0): a Test state failure leads its stack with "(System
// Code)". The marker is a stack line, never part of the exception message.
func TestParseSystemCodeStackLead(t *testing.T) {
	input := strings.Join([]string{
		"62.0 APEX_CODE,DEBUG;SYSTEM,DEBUG",
		"00:00:00.001 (1000000)|EXCEPTION_THROWN|[3]|System.FinalException: Testing already started",
		"00:00:00.002 (2000000)|FATAL_ERROR|System.FinalException: Testing already started",
		"",
		"(System Code)",
		"Class.StateTest.run: line 3, column 1",
		"",
	}, "\n")
	log, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []EntryKind{EntryExceptionThrown, EntryFatalError} {
		if data := findEntry(log, kind).Data; data.ExceptionType != "System.FinalException" || data.ExceptionText != "Testing already started" {
			t.Errorf("%s exception = %q: %q", kind, data.ExceptionType, data.ExceptionText)
		}
	}
	frames := findEntry(log, EntryFatalError).Data.StackFrames
	if len(frames) != 2 || frames[0].Raw != "(System Code)" || frames[0].Class != "" || frames[1].Class != "StateTest" || frames[1].Method != "run" || frames[1].Line != 3 {
		t.Errorf("fatal frames = %+v, want (System Code) then StateTest.run line 3", frames)
	}
}

func TestParseLimitUsage(t *testing.T) {
	log := mustReadLog(t, "core.log")
	tests := []string{
		"Number of SOQL queries",
		"Maximum CPU time",
		"Maximum heap size",
	}
	for _, name := range tests {
		limit := limitByName(log, name)
		if limit.Name == "" {
			t.Fatalf("limit missing: %q", name)
		}
	}
	if got := limitByName(log, "Maximum CPU time").Used; got != 7 {
		t.Fatalf("cpu used = %d, want 7", got)
	}
}

func TestParseEditorEventsAndOffsets(t *testing.T) {
	input := strings.Join([]string{
		"10:12:14.1 (123456)|METHOD_ENTRY|[7]|01p000000000001|AccountService.run(String)",
		"10:12:14.2 (123457)|VARIABLE_SCOPE_BEGIN|[7]|name|String|false|false",
		"10:12:14.3 (123458)|VARIABLE_ASSIGNMENT|[7]|name|\"Acme\"",
		"10:12:14.4 (123459)|STATEMENT_EXECUTE|[8]",
		"10:12:14.5 (123460)|HEAP_ALLOCATE|[9]|Bytes:44",
		"10:12:14.6 (123461)|SOQL_EXECUTE_BEGIN|[10]|Aggregations:0|SELECT Id, Name FROM Account WHERE Name = :name",
		"10:12:14.7 (123462)|SOQL_EXECUTE_END|[10]|Rows:1",
		"10:12:14.8 (123463)|METHOD_EXIT|[7]|AccountService.run(String)",
		"",
	}, "\n")

	log, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	if len(log.Entries) != 8 {
		t.Fatalf("entries = %d, want 8", len(log.Entries))
	}

	method := log.Entries[0]
	if method.Kind != EntryMethodEntry {
		t.Fatalf("method kind = %q, want %q", method.Kind, EntryMethodEntry)
	}
	if method.Line != 1 || method.ByteStart != 0 || method.ByteEnd <= method.ByteStart {
		t.Fatalf("method position = line %d bytes %d-%d", method.Line, method.ByteStart, method.ByteEnd)
	}
	if method.Data.SourceLine != 7 || method.Data.MethodSymbol != "AccountService.run(String)" {
		t.Fatalf("method data = %#v", method.Data)
	}

	scope := log.Entries[1]
	if scope.Kind != EntryVariableScopeBegin {
		t.Fatalf("scope kind = %q, want %q", scope.Kind, EntryVariableScopeBegin)
	}
	if scope.Data.VariableName != "name" || scope.Data.VariableType != "String" {
		t.Fatalf("scope data = %#v", scope.Data)
	}

	assign := log.Entries[2]
	if assign.Kind != EntryVariableAssignment {
		t.Fatalf("assignment kind = %q, want %q", assign.Kind, EntryVariableAssignment)
	}
	if assign.Data.VariableName != "name" || assign.Data.VariableValue != "\"Acme\"" {
		t.Fatalf("assignment data = %#v", assign.Data)
	}

	statement := log.Entries[3]
	if statement.Kind != EntryStatementExecute || statement.Data.SourceLine != 8 {
		t.Fatalf("statement = %#v", statement)
	}

	heap := log.Entries[4]
	if heap.Kind != EntryHeapAllocate || heap.Data.HeapBytes != 44 {
		t.Fatalf("heap = %#v", heap)
	}

	soql := log.Entries[5]
	if soql.Data.SourceLine != 10 || soql.Data.SOQLQuery != "SELECT Id, Name FROM Account WHERE Name = :name" {
		t.Fatalf("soql = %#v", soql.Data)
	}

	exit := log.Entries[7]
	if exit.Kind != EntryMethodExit || exit.Data.MethodSymbol != "AccountService.run(String)" {
		t.Fatalf("exit = %#v", exit)
	}
}

func mustReadLog(t *testing.T, name string) Log {
	t.Helper()
	path := filepath.Join("testdata", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	log, err := Parse(strings.NewReader(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	return log
}

func findEntry(log Log, kind EntryKind) Entry {
	for _, entry := range log.Entries {
		if entry.Kind == kind {
			return entry
		}
	}
	return Entry{}
}

func limitByName(log Log, name string) LimitUsage {
	for _, limit := range log.Limits {
		if limit.Name == name {
			return limit
		}
	}
	return LimitUsage{}
}

func TestParseExceptionContinuationAllocation(t *testing.T) {
	continuations := strings.Repeat(strings.Repeat("a", 63)+"\n", 1024)
	want := "first line\n" + strings.TrimSuffix(continuations, "\n")
	for _, tc := range []struct{ name, suffix string }{
		{"native", ""},
		{"escaped", exceptionEscapeHeaderSuffix + debugEscapeHeaderSuffix},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := "67.0 APEX_CODE,DEBUG;SYSTEM,DEBUG" + tc.suffix + "\n" +
				"00:00:00.001 (1)|EXCEPTION_THROWN|[1]|ProbeException: first line\n" + continuations
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			log, err := Parse(strings.NewReader(input))
			runtime.ReadMemStats(&after)
			if err != nil {
				t.Fatal(err)
			}
			if got := findEntry(log, EntryExceptionThrown).Data.ExceptionText; got != want {
				t.Errorf("parsed continuation differs from input (got %d bytes, want %d)", len(got), len(want))
			}
			// Allow space for line reads, tokenization and message assembly.
			if allocated := after.TotalAlloc - before.TotalAlloc; allocated > uint64(len(input))*32 {
				t.Errorf("allocated %d bytes parsing a %d-byte multiline exception", allocated, len(input))
			}
		})
	}
}
