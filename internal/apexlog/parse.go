package apexlog

import (
	"bufio"
	"io"
	"strconv"
	"strings"
)

// Parse reads a Salesforce-style debug log stream and returns a structured log
// model with best-effort parsing for known event kinds.
func Parse(r io.Reader) (Log, error) {
	reader := bufio.NewReader(r)
	log := Log{}
	lineNum := 0
	inLimits := false
	var limitNamespace string
	lastExceptionIndex := -1
	exceptionBreaks := 0
	var exceptionText strings.Builder
	// exceptionBlock holds the raw lines after an exception event in a
	// Glade-escaped log until the next event line resolves them.
	var exceptionBlock []string
	headerSeen := false
	decodeDebugEscapes := false
	decodeExceptionEscapes := false
	var anonymousLines []string
	byteOffset := 0

	for {
		rawLine, readErr := reader.ReadString('\n')
		done := readErr != nil
		if len(rawLine) == 0 {
			if done && readErr != io.EOF {
				return log, readErr
			}
			if done {
				break
			}
			continue
		}

		byteStart := byteOffset
		byteOffset += len(rawLine)
		byteEnd := byteOffset
		lineNum++
		line := strings.TrimSuffix(rawLine, "\n")
		line = strings.TrimSuffix(line, "\r")

		if isHeaderLine(line) && !headerSeen {
			log.APIVersion = strings.Fields(line)[0]
			log.Header = line
			headerSeen = true
			// Older Glade logs could contain these escape sequences as literal text.
			header := strings.TrimSpace(line)
			decodeDebugEscapes = strings.HasSuffix(header, debugEscapeHeaderSuffix)
			decodeExceptionEscapes = strings.HasSuffix(strings.TrimSuffix(header, debugEscapeHeaderSuffix), exceptionEscapeHeaderSuffix)
			goto consume
		}

		if decodeExceptionEscapes && lastExceptionIndex >= 0 {
			// Escaped messages and stacks carry no pipe, so every line before
			// the next event belongs to this exception block.
			if _, ok := parseEventLine(line, lineNum, byteStart, byteEnd, decodeDebugEscapes, decodeExceptionEscapes); !ok {
				exceptionBlock = append(exceptionBlock, line)
				goto consume
			}
		}

		if source, ok := parseExecuteAnonymousLine(line); ok {
			anonymousLines = append(anonymousLines, source)
			goto consume
		}

		if entry, ok := parseEventLine(line, lineNum, byteStart, byteEnd, decodeDebugEscapes, decodeExceptionEscapes); ok {
			if decodeExceptionEscapes && lastExceptionIndex >= 0 {
				log.Entries[lastExceptionIndex] = resolveEscapedExceptionBlock(log.Entries[lastExceptionIndex], exceptionBlock)
				exceptionBlock = nil
			}
			lastExceptionIndex = -1
			exceptionText.Reset()
			exceptionBreaks = 0
			switch entry.Kind {
			case EntryExceptionThrown, EntryFatalError:
				lastExceptionIndex = len(log.Entries)
			case EntryCumulativeLimitUsage:
				inLimits = true
				limitNamespace = strings.TrimSpace(entry.Data.Namespace)
			case EntryLimitUsageForNamespace:
				if entry.Data.Namespace != "" {
					limitNamespace = strings.TrimSpace(entry.Data.Namespace)
				}
			case EntryCumulativeLimitUsageEnd:
				inLimits = false
				limitNamespace = ""
			}
			log.Entries = append(log.Entries, entry)
			goto consume
		}

		if inLimits {
			if limit, ok := parseLimitLine(line, limitNamespace); ok {
				limit.line = lineNum
				log.Limits = append(log.Limits, limit)
			}
			goto consume
		}

		if lastExceptionIndex >= 0 {
			entry := &log.Entries[lastExceptionIndex]
			if frame, ok := parseStackFrame(line); ok {
				entry.Data.StackFrames = append(entry.Data.StackFrames, frame)
			} else if len(entry.Data.StackFrames) == 0 && entry.Data.ExceptionText != "" {
				// A multiline exception message continues on the lines
				// before its first stack frame.
				if text := strings.TrimRight(line, " \t"); text == "" {
					exceptionBreaks++
				} else {
					entry.Data.appendExceptionLine(&exceptionText, exceptionBreaks+1, text)
					exceptionBreaks = 0
				}
			}
		}

	consume:
		if done {
			if readErr == io.EOF {
				break
			}
			return log, readErr
		}
	}

	if decodeExceptionEscapes && lastExceptionIndex >= 0 {
		log.Entries[lastExceptionIndex] = resolveEscapedExceptionBlock(log.Entries[lastExceptionIndex], exceptionBlock)
	}

	if len(anonymousLines) > 0 {
		log.AnonymousApex = strings.TrimRight(strings.Join(anonymousLines, "\n"), "\n")
	}

	return log, nil
}

// resolveEscapedExceptionBlock reads the lines that follow an exception event
// in a Glade-escaped log. writeApexFailure writes the message continuation
// raw after both events, then one blank line and the stack after FATAL_ERROR
// only. The stack has no blank line, so the last blank line ends the message.
func resolveEscapedExceptionBlock(entry Entry, block []string) Entry {
	message := block
	var stack []string
	if entry.Kind == EntryFatalError {
		for i := len(block) - 1; i >= 0; i-- {
			if block[i] == "" {
				message, stack = block[:i], block[i+1:]
				break
			}
		}
	}
	var text strings.Builder
	for _, line := range message {
		entry.Data.appendExceptionLine(&text, 1, unescapeLogPipes(line))
	}
	for _, line := range stack {
		if frame, ok := parseStackFrame(line); ok {
			entry.Data.StackFrames = append(entry.Data.StackFrames, frame)
		}
	}
	return entry
}

func (data *EntryData) appendExceptionLine(text *strings.Builder, breaks int, line string) {
	if text.Len() == 0 {
		text.WriteString(data.ExceptionText)
	}
	for range breaks {
		text.WriteByte('\n')
	}
	text.WriteString(line)
	data.ExceptionText = text.String()
}

func isHeaderLine(line string) bool {
	parts := strings.Fields(strings.TrimSpace(line))
	if len(parts) < 2 {
		return false
	}
	if _, err := strconv.ParseFloat(parts[0], 64); err != nil {
		return false
	}
	return strings.Contains(line, ",") || strings.Contains(line, ";")
}

func parseExecuteAnonymousLine(line string) (string, bool) {
	const prefix = "Execute Anonymous:"
	if !strings.HasPrefix(line, prefix) {
		return "", false
	}
	source := strings.TrimPrefix(line, prefix)
	if strings.HasPrefix(source, " ") {
		source = strings.TrimPrefix(source, " ")
	}
	return source, true
}

func parseEventLine(raw string, lineNum, byteStart, byteEnd int, decodeDebugEscapes, decodeExceptionEscapes bool) (Entry, bool) {
	parts := strings.SplitN(raw, "|", 3)
	if len(parts) < 2 {
		return Entry{}, false
	}

	entry := Entry{
		Raw:       raw,
		Timestamp: strings.TrimSpace(parts[0]),
		Line:      lineNum,
		ByteStart: byteStart,
		ByteEnd:   byteEnd,
		Kind:      EntryKind(strings.TrimSpace(parts[1])),
	}
	if len(parts) == 3 {
		entry.Payload = parts[2]
	}

	payload := entry.Payload
	tokens := strings.Split(payload, "|")

	switch entry.Kind {
	case EntryOther:
		entry.Kind = EntryOther
	case EntryUserInfo:
		// Keep payload and best-effort user metadata for downstream users.
	case EntryExecutionStarted, EntryExecutionFinished,
		EntryCodeUnitFinished, EntryEnteringManagedPackage,
		EntryCumulativeLimitUsage, EntryCumulativeLimitUsageEnd:
		// No structured payload fields expected.
	case EntryCodeUnitStarted:
		if len(tokens) > 0 {
			entry.Data.SourceLine = parseSourceLine(tokens[0])
		}
		if len(tokens) > 1 {
			entry.Data.CodeUnit = strings.TrimSpace(tokens[len(tokens)-1])
		}
	case EntryMethodEntry, EntryMethodExit, EntryConstructorEntry, EntryConstructorExit,
		EntrySystemMethodEntry, EntrySystemMethodExit:
		if len(tokens) > 0 {
			entry.Data.SourceLine = parseSourceLine(tokens[0])
		}
		if len(tokens) > 0 {
			entry.Data.MethodSymbol = strings.TrimSpace(tokens[len(tokens)-1])
		}
	case EntryVariableScopeBegin:
		if len(tokens) > 0 {
			entry.Data.SourceLine = parseSourceLine(tokens[0])
		}
		if len(tokens) > 1 {
			entry.Data.VariableName = strings.TrimSpace(tokens[1])
		}
		if len(tokens) > 2 {
			entry.Data.VariableType = strings.TrimSpace(tokens[2])
		}
	case EntryVariableAssignment:
		if len(tokens) > 0 {
			entry.Data.SourceLine = parseSourceLine(tokens[0])
		}
		if len(tokens) > 1 {
			entry.Data.VariableName = strings.TrimSpace(tokens[1])
		}
		if len(tokens) > 2 {
			entry.Data.VariableValue = strings.TrimSpace(strings.Join(tokens[2:], "|"))
		}
	case EntryStatementExecute:
		if len(tokens) > 0 {
			entry.Data.SourceLine = parseSourceLine(tokens[0])
		}
	case EntryHeapAllocate:
		if len(tokens) > 0 {
			entry.Data.SourceLine = parseSourceLine(tokens[0])
		}
		values := parseKeyValuePayload(payload)
		if bytes, ok := values["Bytes"]; ok {
			entry.Data.HeapBytes = mustParseInt(bytes, 0)
		}
	case EntryUserDebug:
		if len(tokens) > 0 {
			entry.Data.SourceLine = parseSourceLine(tokens[0])
		}
		if len(tokens) > 1 {
			entry.Data.DebugLevel = strings.TrimSpace(tokens[1])
		}
		if len(tokens) > 2 {
			message := strings.TrimSpace(strings.Join(tokens[2:], "|"))
			if decodeDebugEscapes {
				message = unescapeLogPipes(message)
			}
			entry.Data.DebugMessage = message
		}
	case EntrySOQLExecuteBegin:
		if len(tokens) > 0 {
			entry.Data.SourceLine = parseSourceLine(tokens[0])
		}
		if len(tokens) > 2 {
			entry.Data.SOQLQuery = strings.TrimSpace(strings.Join(tokens[2:], "|"))
		} else if len(tokens) > 1 {
			entry.Data.SOQLQuery = strings.TrimSpace(tokens[1])
		}
		fields := parseKeyValuePayload(payload)
		if value, ok := fields["Rows"]; ok {
			if rows, err := strconv.Atoi(value); err == nil {
				entry.Data.SOQLRows = rows
			}
		}
	case EntrySOQLExecuteEnd:
		if len(tokens) > 0 {
			entry.Data.SourceLine = parseSourceLine(tokens[0])
		}
		values := parseKeyValuePayload(payload)
		if rows, ok := values["Rows"]; ok {
			entry.Data.SOQLRows = mustParseInt(rows, entry.Data.SOQLRows)
		}
		if entry.Data.SOQLQuery == "" {
			entry.Data.SOQLQuery = ""
		}
	case EntryDMLBegin:
		if len(tokens) > 0 {
			entry.Data.SourceLine = parseSourceLine(tokens[0])
		}
		values := parseKeyValuePayload(payload)
		entry.Data.DMLOperation = values["Op"]
		entry.Data.DMLType = values["Type"]
		if rows, ok := values["Rows"]; ok {
			entry.Data.DMLRows = mustParseInt(rows, 0)
		}
	case EntryDMLEnd:
		if len(tokens) > 0 {
			entry.Data.SourceLine = parseSourceLine(tokens[0])
		}
	case EntryValidationRule:
		if len(tokens) > 0 {
			entry.Data.SourceLine = parseSourceLine(tokens[0])
		}
		if len(tokens) > 1 {
			entry.Data.ValidationRule = strings.TrimSpace(strings.Join(tokens[1:], "|"))
		}
	case EntryExceptionThrown, EntryFatalError:
		source, detail, hasSeparator := strings.Cut(payload, "|")
		line := parseSourceLine(source)
		source = strings.TrimSpace(source)
		if line != 0 || source == "[EXTERNAL]" || source == "[0]" || (entry.Kind == EntryExceptionThrown && hasSeparator) {
			entry.Data.SourceLine = line
			payload = detail
		}
		kind, message, hasType := strings.Cut(payload, ":")
		if hasType {
			entry.Data.ExceptionType = strings.TrimSpace(kind)
		} else {
			message = kind
		}
		if decodeExceptionEscapes {
			// The formatter writes one space between the type and message.
			entry.Data.ExceptionText = unescapeLogPipes(strings.TrimPrefix(message, " "))
		} else {
			entry.Data.ExceptionText = strings.TrimSpace(message)
		}
	case EntryLimitUsageForNamespace:
		entry.Data.Namespace = ""
		if len(tokens) > 0 {
			entry.Data.Namespace = strings.TrimSpace(tokens[0])
		}
		if len(tokens) > 1 {
			// Some variants include namespace in the same payload token slot.
			if entry.Data.Namespace == "" {
				entry.Data.Namespace = strings.TrimSpace(tokens[1])
			}
		}
	case EntryCalloutRequest:
		if len(tokens) > 0 {
			entry.Data.SourceLine = parseSourceLine(tokens[0])
		}
		if len(tokens) > 1 {
			entry.Data.CalloutEndpoint = strings.TrimSpace(strings.Join(tokens[1:], "|"))
		}
	case EntryCalloutResponse:
		if len(tokens) > 0 {
			entry.Data.SourceLine = parseSourceLine(tokens[0])
		}
		if len(tokens) > 1 {
			entry.Data.CalloutStatus = strings.TrimSpace(strings.Join(tokens[1:], "|"))
		}
	default:
		entry.Kind = EntryOther
	}

	// Keep unknown kinds with their payload preserved.
	if entry.Kind == "" {
		entry.Kind = EntryOther
	}
	return entry, true
}

func unescapeLogPipes(message string) string {
	if !strings.Contains(message, "&#") {
		return message
	}
	return logPipeEscape.ReplaceAllStringFunc(message, func(escape string) string {
		if literal, ok := strings.CutPrefix(escape, escapedLogAmpersand); ok {
			return "&" + literal
		}
		return "|"
	})
}

func parseSourceLine(token string) int {
	token = strings.TrimSpace(token)
	if token == "" {
		return 0
	}
	if token == "[EXTERNAL]" {
		return 0
	}
	if strings.HasPrefix(token, "[") && strings.HasSuffix(token, "]") {
		value := strings.TrimSuffix(strings.TrimPrefix(token, "["), "]")
		return mustParseInt(value, 0)
	}
	return 0
}

func parseKeyValuePayload(payload string) map[string]string {
	out := make(map[string]string)
	for _, token := range strings.Split(payload, "|") {
		token = strings.TrimSpace(token)
		if token == "" {
			continue
		}
		index := strings.Index(token, ":")
		if index <= 0 {
			continue
		}
		key := strings.TrimSpace(token[:index])
		value := strings.TrimSpace(token[index+1:])
		if key == "" {
			continue
		}
		out[key] = value
	}
	return out
}

func parseLimitLine(line, namespace string) (LimitUsage, bool) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return LimitUsage{}, false
	}
	if strings.Contains(trimmed, "|") {
		return LimitUsage{}, false
	}
	index := strings.Index(trimmed, ":")
	if index <= 0 {
		return LimitUsage{}, false
	}
	name := strings.TrimSpace(trimmed[:index])
	rest := strings.TrimSpace(trimmed[index+1:])
	fields := strings.Fields(rest)
	if len(fields) < 4 || !strings.EqualFold(fields[1], "out") || !strings.EqualFold(fields[2], "of") {
		return LimitUsage{}, false
	}
	used := mustParseInt(fields[0], -1)
	if used < 0 {
		return LimitUsage{}, false
	}
	limit := mustParseInt(fields[3], -1)
	if limit < 0 {
		return LimitUsage{}, false
	}
	return LimitUsage{
		Namespace: strings.TrimSpace(namespace),
		Name:      name,
		Used:      used,
		Limit:     limit,
	}, true
}

func parseStackFrame(line string) (StackFrame, bool) {
	trimmed := strings.TrimSpace(line)
	// "(System Code)" leads the stack of a Test.startTest() or
	// Test.stopTest() state error (test_runner_stacks T014-T017).
	if trimmed == "External entry point" || trimmed == "(System Code)" {
		return StackFrame{Raw: trimmed}, true
	}

	marker := strings.Index(trimmed, ":")
	if marker < 0 {
		return StackFrame{}, false
	}
	left := strings.TrimSpace(trimmed[:marker])
	right := strings.TrimSpace(trimmed[marker+1:])
	if !strings.Contains(strings.ToLower(right), "line") {
		return StackFrame{}, false
	}
	if strings.HasPrefix(left, "Class.") {
		left = strings.TrimPrefix(left, "Class.")
	}
	lineMarker := strings.Index(strings.ToLower(right), "line")
	if lineMarker < 0 {
		return StackFrame{}, false
	}
	lineText := strings.TrimSpace(right[lineMarker+4:])
	lineText = strings.TrimPrefix(lineText, " ")
	lineText = strings.TrimPrefix(lineText, ":")
	lineText = strings.TrimSpace(lineText)
	lineText = strings.SplitN(lineText, ",", 2)[0]
	frameLine := mustParseInt(lineText, 0)
	if frameLine <= 0 {
		return StackFrame{}, false
	}

	if left == "AnonymousBlock" || left == "throw" {
		return StackFrame{Line: frameLine, Raw: trimmed}, true
	}
	parts := strings.Split(left, ".")
	if len(parts) < 2 {
		return StackFrame{}, false
	}
	method := strings.TrimSpace(parts[len(parts)-1])
	className := strings.TrimSpace(parts[len(parts)-2])
	namespace := ""
	if len(parts) > 2 {
		namespace = strings.TrimSpace(strings.Join(parts[:len(parts)-2], "."))
	}
	if method == "" || className == "" {
		return StackFrame{}, false
	}
	return StackFrame{
		Namespace: namespace,
		Class:     className,
		Method:    method,
		Line:      frameLine,
		Raw:       trimmed,
	}, true
}

func mustParseInt(raw string, fallback int) int {
	if raw == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return fallback
	}
	return parsed
}
