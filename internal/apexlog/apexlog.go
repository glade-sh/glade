// Package apexlog renders a glade execution result into a Salesforce-style
// debug log. The output mirrors the text format the Apex platform produces
// (the familiar "HH:MM:SS.mmm (nanos)|EVENT|details" stream) so developers get
// a recognizable log and can diff glade's behavior against a real org running
// the same code.
//
// The formatter is structurally faithful rather than byte-identical: it emits
// the high-signal events developers recognize (EXECUTION_STARTED,
// CODE_UNIT_STARTED, USER_DEBUG, SOQL_EXECUTE_*, DML_*, exceptions, and the
// cumulative limit usage block) in true execution order. It consumes the
// existing trace stream plus the ordering-anchored debug events without
// mutating either, so the parity/oracle tooling is unaffected.
package apexlog

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/glade-sh/glade/internal/trace"
	"github.com/glade-sh/glade/internal/vm"
)

// Options controls debug-log rendering.
type Options struct {
	// APIVersion is the api version shown in the header line. Defaults to "64.0".
	APIVersion string
	// CodeUnit is the code-unit label. Defaults to "execute_anonymous_apex".
	CodeUnit string
	// AnonymousSource supplies the submitted Apex for a SOAP Debugonly log.
	AnonymousSource string
	// LimitCaps supplies the effective transaction caps for a SOAP profile.
	LimitCaps *vm.LimitCaps
	// NoLimits leaves out the limit block, as the log of a Queueable or a
	// Finalizer does (soap_job_logs).
	NoLimits bool
	// RepeatFatal writes FATAL_ERROR twice, as the log of a failed batch,
	// future or event trigger does.
	RepeatFatal bool
	// MaxBytes bounds the log while it is written; zero is no bound. A longer
	// one loses the end of its body, says so, and keeps its limits and error.
	MaxBytes int
	// User identity rendered on the USER_INFO line. Neutral local-runner
	// defaults are used when empty.
	UserID    string
	Username  string
	TimeZone  string
	GMTOffset string
}

const (
	defaultAPIVersion = "64.0"
	defaultCodeUnit   = "execute_anonymous_apex"
	headerCategories  = "APEX_CODE,DEBUG;APEX_PROFILING,INFO;CALLOUT,INFO;DB,INFO;NBA,INFO;SYSTEM,DEBUG;VALIDATION,INFO;VISUALFORCE,INFO;WAVE,INFO;WORKFLOW,INFO"

	defaultUserID    = "005000000000000AAA"
	defaultUsername  = "glade@local.run"
	defaultTimeZone  = "Greenwich Mean Time (GMT)"
	defaultGMTOffset = "GMT+00:00"
)

const (
	debugEscapeHeaderSuffix     = " glade-debug-escapes=1"
	exceptionEscapeHeaderSuffix = " glade-exception-escapes=1"
	escapedLogPipe              = "&#124;"
	escapedLogAmpersand         = "&#38;"
)

// Glade writes pipes as &#124; and adds a #38; after the leading
// ampersand of literal forms so they round-trip.
// Match already nested forms too, and leave other ampersands alone.
var logPipeEscape = regexp.MustCompile(`&((?:#38;)*#124;)`)

func escapeLogPipes(message string) string {
	if strings.Contains(message, "&#") {
		message = logPipeEscape.ReplaceAllString(message, escapedLogAmpersand+"${1}")
	}
	return strings.ReplaceAll(message, "|", escapedLogPipe)
}

func encodeLogMessage(message string, debugOnly bool) string {
	if debugOnly {
		return strings.ReplaceAll(message, "|", escapedLogPipe)
	}
	return escapeLogPipes(message)
}

// JobOptions are the options that follow from the kind of a job, for its log.
//
// NATIVE job_log_kinds internal/server/testdata/job_log_kinds/org.tsv batch,future,event,queueable,scheduled 62.0,68.0
func JobOptions(job vm.JobLog) Options {
	return Options{
		CodeUnit:    job.Name,
		NoLimits:    job.Kind == "Queueable" || job.Kind == "Finalizer",
		RepeatFatal: job.Kind == "BatchApex" || job.Kind == "Future" || job.Kind == "ApexTrigger",
		Username:    job.Username,
	}
}

// Format renders the result of an anonymous Apex execution as a
// Salesforce-style debug log. runErr is the error returned by execution (nil on
// success). Apex failures with a source location include the throw and fatal
// events followed by the Apex stack.
func Format(result *vm.Result, runErr error, opts Options) string {
	if result == nil {
		result = &vm.Result{}
	}
	if opts.APIVersion == "" {
		opts.APIVersion = defaultAPIVersion
	}
	if opts.CodeUnit == "" {
		opts.CodeUnit = defaultCodeUnit
	}
	if opts.UserID == "" {
		opts.UserID = defaultUserID
	}
	if opts.Username == "" {
		opts.Username = defaultUsername
	}
	if opts.TimeZone == "" {
		opts.TimeZone = defaultTimeZone
	}
	if opts.GMTOffset == "" {
		opts.GMTOffset = defaultGMTOffset
	}

	var b strings.Builder
	c := &clock{}
	fault := locatedApexFault(runErr)

	debugOnly := opts.AnonymousSource != ""
	if debugOnly {
		b.WriteString(opts.APIVersion + " APEX_CODE,DEBUG;APEX_PROFILING,INFO\n")
		source := normalizeLogNewlines(opts.AnonymousSource)
		for line := range strings.SplitSeq(strings.TrimSuffix(source, "\n"), "\n") {
			b.WriteString("Execute Anonymous: " + line + "\n")
		}
	} else {
		b.WriteString(opts.APIVersion + " " + headerCategories)
		if fault != nil {
			b.WriteString(exceptionEscapeHeaderSuffix)
		}
		b.WriteString(debugEscapeHeaderSuffix + "\n")
	}
	writeLine(&b, c, fmt.Sprintf("USER_INFO|[EXTERNAL]|%s|%s|%s|%s", opts.UserID, opts.Username, opts.TimeZone, opts.GMTOffset))
	writeLine(&b, c, "EXECUTION_STARTED")
	writeLine(&b, c, "CODE_UNIT_STARTED|[EXTERNAL]|"+opts.CodeUnit)

	// An eighth stays free for the error and the limits.
	bodyBytes := 0
	if opts.MaxBytes > 0 {
		bodyBytes = opts.MaxBytes - opts.MaxBytes/8
	}
	if emitBody(&b, c, result, debugOnly, bodyBytes) {
		writeLine(&b, c, fmt.Sprintf("GLADE_LOG_TRUNCATED|*** Glade, not Salesforce: the rest of this log is left out. A kept log holds at most %d bytes.", opts.MaxBytes))
	}

	// The error text has a bound of its own: a log writes it twice.
	textBytes := 0
	if opts.MaxBytes > 0 {
		textBytes = opts.MaxBytes / 32
	}
	if fault != nil {
		writeApexFailure(&b, c, fault, debugOnly, textBytes, opts.RepeatFatal)
	} else if runErr != nil {
		writeLine(&b, c, "FATAL_ERROR|"+boundedText(runErr.Error(), textBytes, sanitize))
		if opts.RepeatFatal {
			writeLine(&b, c, "FATAL_ERROR|"+boundedText(runErr.Error(), textBytes, sanitize))
		}
	}

	usage, caps := result.Limits, result.LimitCaps
	defaultCaps, _ := vm.LimitCapsForProfile("default")
	if debugOnly {
		caps = defaultCaps
		if opts.LimitCaps != nil {
			caps = *opts.LimitCaps
		}
	} else {
		if result.LimitMode == "" {
			caps = defaultCaps
		}
		// The anonymous logs in email_field_case.json capture the synchronous heap cap at other versions.
		if caps == defaultCaps && opts.APIVersion != "62.0" && opts.APIVersion != "67.0" && opts.APIVersion != "68.0" {
			caps.HeapSize = 6_000_000
		}
	}
	if !opts.NoLimits {
		writeLimitBlock(&b, c, usage, caps)
	}
	writeLine(&b, c, "CODE_UNIT_FINISHED|"+opts.CodeUnit)
	writeLine(&b, c, "EXECUTION_FINISHED")
	if out := b.String(); opts.MaxBytes <= 0 || len(out) <= opts.MaxBytes {
		return out
	}
	// Only an error text larger than the free eighth gets here: it loses its
	// middle, and the limits after it stay.
	out := b.String()
	tail := min(opts.MaxBytes/2, 2<<10)
	return strings.ToValidUTF8(out[:opts.MaxBytes-tail]+out[len(out)-tail:], "")
}

func locatedApexFault(runErr error) *vm.RuntimeError {
	var fault *vm.RuntimeError
	if !errors.As(runErr, &fault) || fault.Type == "" || fault.Type == "RuntimeError" ||
		fault.Type == "UnsupportedFeature" || len(fault.Stack) == 0 || fault.Stack[0].Line <= 0 {
		return nil
	}
	return fault
}

// boundedText encodes an error text, cut to maxBytes and marked when it is
// longer. It is cut before encoding, which copies it, and again after, which
// lengthens it.
func boundedText(text string, maxBytes int, encode func(string) string) string {
	cut := maxBytes > 0 && len(text) > maxBytes
	if cut {
		text = strings.ToValidUTF8(text[:maxBytes], "")
	}
	text = encode(text)
	if maxBytes > 0 && len(text) > maxBytes {
		text, cut = strings.ToValidUTF8(text[:maxBytes], ""), true
	}
	if cut {
		text += " *** Glade, not Salesforce: the rest of this error text is left out."
	}
	return text
}

func writeApexFailure(b *strings.Builder, c *clock, fault *vm.RuntimeError, debugOnly bool, textBytes int, repeat bool) {
	// Native writes a multiline exception message across raw log lines; the
	// parser reads the continuation lines back before the first stack frame.
	message := boundedText(fault.Type+": "+fault.ExceptionMessage(), textBytes, func(text string) string {
		return encodeLogMessage(normalizeLogNewlines(text), debugOnly)
	})
	writeLine(b, c, fmt.Sprintf("EXCEPTION_THROWN|[%d]|%s", fault.Stack[0].Line, message))
	times := 1
	if repeat {
		times = 2
	}
	for range times {
		writeLine(b, c, "FATAL_ERROR|"+message)
		b.WriteByte('\n')
		b.WriteString(fault.ApexStackTraceString())
		b.WriteByte('\n')
	}
}

// emitBody walks the trace stream and interleaves debug events at their
// recorded trace positions, rendering each into the recognizable SF events.
// A maxBytes above zero stops the body once the log holds that much, and
// reports that it left something out.
func emitBody(b *strings.Builder, c *clock, result *vm.Result, debugOnly bool, maxBytes int) (truncated bool) {
	full := func() bool {
		truncated = truncated || maxBytes > 0 && b.Len() >= maxBytes
		return truncated
	}
	debugByPos := groupDebugByPos(result.DebugEvents)

	emitDebugAt := func(pos int) {
		for _, d := range debugByPos[pos] {
			if debugOnly && (d.Level == "FINE" || d.Level == "FINER" || d.Level == "FINEST") {
				continue
			}
			if full() {
				return
			}
			// Cut before escaping, which copies the message, and again after,
			// which lengthens it.
			room := maxBytes - b.Len()
			if maxBytes > 0 && len(d.Message) > room {
				d.Message, truncated = strings.ToValidUTF8(d.Message[:room], ""), true
			}
			line := d.Line
			if debugOnly && d.CallLine > 0 {
				line = d.CallLine
			}
			if line == 0 {
				line = nearestLine(result.Trace, pos)
			}
			message := encodeLogMessage(sanitize(d.Message), debugOnly)
			if maxBytes > 0 && len(message) > room {
				message, truncated = strings.ToValidUTF8(message[:room], ""), true
			}
			writeLine(b, c, fmt.Sprintf("USER_DEBUG|[%d]|%s|%s", line, levelOrDefault(d.Level), message))
		}
	}

	for i := range result.Trace {
		emitDebugAt(i)
		event := result.Trace[i]
		if full() {
			return
		}
		if !debugOnly {
			emitTraceEvent(b, c, event)
			continue
		}
		switch event.Name {
		case "apex.log.code_unit_started":
			unit := argString(event.Args, "name")
			if id := argString(event.Args, "id"); id != "" {
				unit = id + "|" + unit
			}
			writeLine(b, c, "CODE_UNIT_STARTED|[EXTERNAL]|"+unit)
		case "apex.log.code_unit_finished":
			limits, hasLimits := event.Args["limits"].(vm.Limits)
			caps, hasCaps := event.Args["caps"].(vm.LimitCaps)
			if hasLimits && hasCaps {
				writeLimitBlock(b, c, limits, caps)
			}
			writeLine(b, c, "CODE_UNIT_FINISHED|"+argString(event.Args, "name"))
		}
	}
	emitDebugAt(len(result.Trace))
	return truncated
}

func emitTraceEvent(b *strings.Builder, c *clock, e trace.Event) {
	name := e.Name
	switch {
	case e.Category == "apex.trigger" || e.Category == "apex.trigger.finished":
		trigger := argString(e.Args, trace.ArgEntryPoint)
		if namespace := argString(e.Args, trace.ArgNamespace); namespace != "" {
			trigger = namespace + "." + trigger
		}
		timing := titleOp(argString(e.Args, "timing"))
		object := strings.TrimSuffix(argString(e.Args, trace.ArgObject), "__c")
		operation := titleOp(argString(e.Args, trace.ArgOperation))
		unit := fmt.Sprintf("%s on %s trigger event %s%s|__sfdc_trigger/%s",
			trigger, object, timing, operation, trigger)
		if e.Category == "apex.trigger" {
			writeLine(b, c, "CODE_UNIT_STARTED|[EXTERNAL]|"+unit)
		} else {
			writeLine(b, c, "CODE_UNIT_FINISHED|"+unit)
		}
	case name == "apex.soql" || name == "apex.soql.stub" || name == "apex.sosl":
		line := argInt(e.Args, "line")
		query := argString(e.Args, "query")
		rows := argInt(e.Args, "rows")
		writeLine(b, c, fmt.Sprintf("SOQL_EXECUTE_BEGIN|[%d]|Aggregations:0|%s", line, query))
		writeLine(b, c, fmt.Sprintf("SOQL_EXECUTE_END|[%d]|Rows:%d", line, rows))
	case strings.HasPrefix(name, "apex.dml."):
		line := argInt(e.Args, "line")
		op := titleOp(argString(e.Args, "operation"))
		rows := argInt(e.Args, "rows")
		typ := firstObject(argStrings(e.Args, "objects"))
		writeLine(b, c, fmt.Sprintf("DML_BEGIN|[%d]|Op:%s|Type:%s|Rows:%d", line, op, typ, rows))
		writeLine(b, c, fmt.Sprintf("DML_END|[%d]", line))
	case strings.HasPrefix(name, "apex.callout."):
		writeLine(b, c, "CALLOUT_REQUEST|[0]|"+argString(e.Args, "endpoint"))
		writeLine(b, c, "CALLOUT_RESPONSE|[0]|"+argString(e.Args, "status"))
	case name == "apex.trace.truncated" && argInt(e.Args, "dropped") > 0:
		// Glade's own line: no captured Salesforce log was too long.
		writeLine(b, c, fmt.Sprintf("GLADE_TRACE_TRUNCATED|*** Glade, not Salesforce: %d trace events after the first %d were not recorded. SOQL, DML, trigger and callout lines among them are missing. glade exec --trace-limit <events> raises the limit.", argInt(e.Args, "dropped"), argInt(e.Args, "limit")))
	}
}

func groupDebugByPos(events []vm.DebugEvent) map[int][]vm.DebugEvent {
	if len(events) == 0 {
		return nil
	}
	out := make(map[int][]vm.DebugEvent, len(events))
	for _, d := range events {
		out[d.TracePos] = append(out[d.TracePos], d)
	}
	return out
}

func writeLimitBlock(b *strings.Builder, c *clock, l vm.Limits, caps vm.LimitCaps) {
	type govLimit struct {
		label string
		used  int
		cap   int
	}
	limits := []govLimit{
		{"Number of SOQL queries", l.Queries, caps.Queries},
		{"Number of query rows", l.QueryRows, caps.QueryRows},
		{"Number of SOSL queries", l.SOSLQueries, caps.SOSLQueries},
		{"Number of DML statements", l.DMLStatements, caps.DMLStatements},
		{"Number of Publish Immediate DML", l.PublishImmediateDML, caps.PublishImmediateDML},
		{"Number of DML rows", l.DMLRows, caps.DMLRows},
		{"Maximum CPU time", l.CPUTimeMS, caps.CPUTimeMS},
		{"Maximum heap size", l.HeapSize, caps.HeapSize},
		{"Number of callouts", l.Callouts, caps.Callouts},
		{"Number of Email Invocations", l.EmailInvokes, caps.EmailInvokes},
		{"Number of future calls", l.FutureCalls, caps.FutureCalls},
		{"Number of queueable jobs added to the queue", l.QueueableJobs, caps.QueueableJobs},
		{"Number of Mobile Apex push calls", 0, 10},
	}

	writeLine(b, c, "CUMULATIVE_LIMIT_USAGE")
	writeLine(b, c, "LIMIT_USAGE_FOR_NS|(default)|")
	for _, g := range limits {
		b.WriteString(fmt.Sprintf("  %s: %d out of %d\n", g.label, g.used, g.cap))
	}
	writeLine(b, c, "CUMULATIVE_LIMIT_USAGE_END")
}

// clock synthesizes monotonic timestamps from a sequence counter so the log is
// deterministic (trace timestamps are sequence numbers, not real nanoseconds).
type clock struct {
	step int64
}

func (c *clock) next() string {
	nanos := c.step * 1_000_000
	c.step++
	totalMs := nanos / 1_000_000
	ms := totalMs % 1000
	totalS := totalMs / 1000
	s := totalS % 60
	m := (totalS / 60) % 60
	h := (totalS / 3600) % 24
	return fmt.Sprintf("%02d:%02d:%02d.%03d (%d)", h, m, s, ms, nanos)
}

func writeLine(b *strings.Builder, c *clock, body string) {
	b.WriteString(c.next() + "|" + body + "\n")
}

func levelOrDefault(level string) string {
	if level == "" {
		return "DEBUG"
	}
	return level
}

func nearestLine(events []trace.Event, pos int) int {
	for i := pos - 1; i >= 0 && i < len(events); i-- {
		if v := argInt(events[i].Args, "line"); v > 0 {
			return v
		}
	}
	return 1
}

func titleOp(op string) string {
	switch strings.ToLower(op) {
	case "insert":
		return "Insert"
	case "update":
		return "Update"
	case "delete":
		return "Delete"
	case "upsert":
		return "Upsert"
	case "undelete":
		return "Undelete"
	case "merge":
		return "Merge"
	case "":
		return "Unknown"
	default:
		return strings.ToUpper(op[:1]) + strings.ToLower(op[1:])
	}
}

func firstObject(objects []string) string {
	if len(objects) == 0 {
		return "Unknown"
	}
	return objects[0]
}

// normalizeLogNewlines preserves each line break as a single newline.
func normalizeLogNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

func sanitize(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return s
}

func argString(args map[string]any, key string) string {
	if args == nil {
		return ""
	}
	if v, ok := args[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func argInt(args map[string]any, key string) int {
	if args == nil {
		return 0
	}
	switch v := args[key].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	default:
		return 0
	}
}

func argStrings(args map[string]any, key string) []string {
	if args == nil {
		return nil
	}
	switch v := args[key].(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}
