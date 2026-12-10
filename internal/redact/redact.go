// Package redact masks the secrets Glade knows about in Glade's own
// operational output: log files, stderr diagnostics about Glade itself, crash
// reports, progress lines and the output of helper processes Glade starts.
//
// A secret is a value Glade has registered: the credential environment
// variables in secretEnv, the values in the Salesforce CLI's auth files, and
// values a command passes to New. Registered URLs also contribute their
// credential components. Complete operational messages also mask unfinished
// braced credential assignments, whose remaining text belongs to the value.
//
// AssertionKeys masks known credentials in serialized assertion map keys.
// Other program output is outside this package. That
// covers everything that represents what the user's program did or how
// Salesforce would describe it: Apex results and debug output, exception,
// assertion and compile messages, debug logs, traces, profiles, test reports,
// and the payloads of the exec, playground, Tooling and debug adapter APIs.
// Those sinks write their text verbatim so it matches native Salesforce.
package redact

import (
	"bytes"
	"encoding/json"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const marker = "[REDACTED]"

// A shorter value is too likely to be part of ordinary text to mask.
const minSecretLength = 8

var (
	keySeparators = strings.NewReplacer("_", "", "-", "", " ", "")
	jsonString    = regexp.MustCompile(`^"(?:[^"\\]|\\.)*"`)
)

// A doubled closing brace is a literal brace in a braced connection value.
// A single closing brace ends the value, so only unfinished values match.
const credentialName = `(?:(?:sf(?:dx)?[-_])?access[-_ ]?token|refresh[-_ ]?token|session[-_ ]?(?:id|token)|sid|password|passwd|pwd|client[-_ ]?secret|sfdx[-_ ]?auth[-_ ]?url)`

const assignmentHead = `(?i)(?:^|[;\s])(?:` + credentialName + `[ \t]*[:=][ \t]*|--` + credentialName + `(?:=[ \t]*|[ \t]+))`

var unfinishedCredential = regexp.MustCompile(assignmentHead + `(\{(?:[^}]|\}\})*\z)`)

// secretEnv names every environment variable from which Glade or a helper it
// starts reads a credential. Add a variable here when a new one is read.
var secretEnv = []string{
	"SF_ACCESS_TOKEN", "SFDX_ACCESS_TOKEN", "SF_SESSION_ID", "SFDX_SESSION_ID", "SF_AUTH_URL", "SFDX_AUTH_URL",
	"GLADE_SERVER_CAPABILITY",
	"GLADE_GITHUB_TOKEN", "GH_TOKEN", "GITHUB_TOKEN",
}

// commonWords are placeholder and status words of at least minSecretLength
// that a misconfigured variable may hold. Masking one would damage ordinary
// output without protecting anything.
var commonWords = map[string]bool{
	"password": true, "changeme": true, "redacted": true, "undefined": true,
	"username": true, "localhost": true, "disabled": true, "production": true, "development": true,
	"complete": true, "completed": true, "finished": true, "succeeded": true, "internal": true,
	"external": true, "security": true, "document": true, "function": true, "position": true,
	"category": true, "severity": true, "advisory": true, "advisories": true, "recovery": true,
	"suggestions": true, "diagnostic": true, "diagnostics": true, "progress": true, "warnings": true,
	"testtest": true, "12345678": true, "00000000": true,
}

// structuralFields are JSON members whose string value selects how a consumer
// reads the rest of the document. They are never changed.
var structuralFields = map[string]bool{
	"kind": true, "type": true, "event": true, "status": true, "level": true, "phase": true,
	"schema": true, "schemaVersion": true, "version": true, "apiVersion": true,
	"at": true, "time": true, "timestamp": true,
}

// registrable reports whether a value can be masked wherever it appears
// without damaging ordinary output.
func registrable(value string) bool {
	return len(value) >= minSecretLength && value != marker && !commonWords[strings.ToLower(value)]
}

// Redactor keeps a snapshot of the registered secrets. It can be shared by
// concurrent output writers.
type Redactor struct {
	exact []string
	short []string
	kept  []string
}

// New registers the secrets in the environment and the Salesforce CLI state.
// Extra values are credentials the caller acquired during a command.
func New(extra ...string) Redactor {
	return WithAuthDir("", extra...)
}

// WithAuthDir also registers the values stored in a command-specific auth directory.
func WithAuthDir(dir string, extra ...string) Redactor {
	dirs := []string{dir, os.Getenv("SF_CONFIG_DIR")}
	if home, _ := os.UserHomeDir(); home != "" {
		dirs = append(dirs, filepath.Join(home, ".sf"), filepath.Join(home, ".sfdx"))
	}
	return fromAuthDirs(dirs, extra...)
}

func fromAuthDirs(dirs []string, extra ...string) Redactor {
	values := make(map[string]bool)
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	add := func(value string) {
		if !registrable(value) {
			return
		}
		values[value] = true
		// Go-quoted and JSON strings use different escapes.
		quoted := strconv.Quote(value)
		values[quoted[1:len(quoted)-1]] = true
		raw, _ := json.Marshal(value)
		values[string(raw[1:len(raw)-1])] = true
		if strings.ContainsAny(value, "<>&") {
			_ = encoder.Encode(value)
			values[string(encoded.Bytes()[1:encoded.Len()-2])] = true
			encoded.Reset()
		}
	}
	addCredential := func(value string) {
		add(value)
		registerURLCredentials(value, add, nil)
	}
	for _, key := range secretEnv {
		addCredential(os.Getenv(key))
	}
	// A database URL can be a public endpoint with no credentials.
	var short []string
	addShort := func(value string) {
		if value != "" && value != marker && !slices.Contains(short, value) {
			short = append(short, value)
		}
	}
	registerConnectionCredentials(os.Getenv("DATABASE_URL"), add, addShort)
	registerURLCredentials(os.Getenv("GLADE_PLUGIN_REGISTRY_URL"), add, nil)
	for _, value := range extra {
		addCredential(value)
	}
	seenDirs := make(map[string]bool)
	for _, dir := range dirs {
		if dir == "" || seenDirs[dir] {
			continue
		}
		seenDirs[dir] = true
		entries, _ := os.ReadDir(dir)
		for _, entry := range entries {
			if !entry.Type().IsRegular() || filepath.Ext(entry.Name()) != ".json" {
				continue
			}
			for key, value := range readAuthFields(filepath.Join(dir, entry.Name())) {
				switch authKey(key) {
				case "password", "passwd", "pwd", "sslpassword":
					if registrable(value) {
						add(value)
					} else {
						addShort(value)
					}
				case "username", "orgid", "organizationid":
					add(value)
					add(url.QueryEscape(value))
				case "connectionurl", "connectionstring", "databaseurl":
					registerConnectionCredentials(value, add, addShort)
				case "instanceurl", "loginurl", "authurl", "sfauthurl":
					registerURLCredentials(value, add, nil)
				default:
					if isCredentialKey(key) {
						addCredential(value)
					}
				}
			}
		}
	}
	ordered := make([]string, 0, len(values))
	for value := range values {
		ordered = append(ordered, value)
	}
	slices.SortFunc(ordered, func(a, b string) int {
		if len(a) != len(b) {
			return len(b) - len(a)
		}
		return strings.Compare(a, b)
	})
	return Redactor{exact: ordered, short: short}
}

// WithCredentials adds another snapshot, so overlapping old and newly
// persisted values are masked in the same pass.
func (r Redactor) WithCredentials(other Redactor) Redactor {
	r.short = slices.Concat(r.short, other.short)
	r.exact = slices.Concat(r.exact, other.exact)
	slices.Sort(r.exact)
	r.exact = slices.Compact(r.exact)
	return r
}

// Keeping returns a redactor that leaves a registered secret unmasked where it
// lies inside a longer occurrence of one of literals. Literals are values that
// Glade reports about the local machine, such as a project path, which must
// stay usable even when a directory shares a secret's name. A literal that is
// no more than the secret itself, such as a directory named after it, keeps
// nothing, since it cannot tell the path from any other occurrence.
func (r Redactor) Keeping(literals ...string) Redactor {
	kept := slices.Clone(r.kept)
	for _, literal := range literals {
		if literal != "" && !slices.Contains(kept, literal) {
			kept = append(kept, literal)
		}
	}
	r.kept = kept
	return r
}

func readAuthFields(path string) map[string]string {
	const maxAuthFileSize = 256 << 10
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxAuthFileSize+1))
	if err != nil || len(data) > maxAuthFileSize {
		return nil
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(data, &fields) != nil {
		return nil
	}
	out := make(map[string]string)
	for key, raw := range fields {
		var value string
		if json.Unmarshal(raw, &value) == nil {
			out[key] = value
		}
	}
	return out
}

func authKey(key string) string {
	return strings.ToLower(keySeparators.Replace(key))
}

func isCredentialKey(key string) bool {
	switch authKey(key) {
	case "accesstoken", "sfaccesstoken", "sfdxaccesstoken", "refreshtoken", "sessionid", "sessiontoken", "sid", "sslpassword", "password", "passwd", "pwd", "clientsecret", "sfdxauthurl":
		return true
	}
	return false
}

// Text masks registered values and the entire value of an unfinished braced
// credential assignment in a complete operational message.
func (r Redactor) Text(s string) string {
	return maskSpans(s, r.textSpans(s))
}

func (r Redactor) textSpans(s string) []textSpan {
	spans, _ := r.labelledPasswords(s, "", true, r.spans(s))
	if strings.Contains(s, "{") {
		if match := unfinishedCredential.FindStringSubmatchIndex(s); match != nil {
			spans = mergeSpans(append(spans, textSpan{match[2], match[3]}))
		}
	}
	return spans
}

func maskSpans(s string, spans []textSpan) string {
	if len(spans) == 0 {
		return s
	}
	var out strings.Builder
	last := 0
	for _, span := range spans {
		out.WriteString(s[last:span.start])
		out.WriteString(marker)
		last = span.end
	}
	out.WriteString(s[last:])
	return out.String()
}

// Error returns an error whose message has registered secrets masked and
// which still unwraps to err, so callers can test for its cause.
func (r Redactor) Error(err error) error {
	if err == nil {
		return nil
	}
	return maskedError{text: r.Text(err.Error()), cause: err}
}

type maskedError struct {
	text  string
	cause error
}

func (e maskedError) Error() string { return e.text }
func (e maskedError) Unwrap() error { return e.cause }

type textSpan struct {
	start, end int
}

// spans returns the merged, ordered occurrences of registered secrets in s.
func (r Redactor) spans(s string) []textSpan {
	var spans []textSpan
	for _, value := range r.exact {
		for offset := 0; offset < len(s); {
			start := strings.Index(s[offset:], value)
			if start < 0 {
				break
			}
			start += offset
			spans = append(spans, textSpan{start, start + len(value)})
			offset = start + 1
		}
	}
	if len(spans) == 0 || len(r.kept) == 0 {
		return mergeSpans(spans)
	}
	var keep []textSpan
	for _, literal := range r.kept {
		for offset := 0; offset < len(s); {
			start := strings.Index(s[offset:], literal)
			if start < 0 {
				break
			}
			start += offset
			keep = append(keep, textSpan{start, start + len(literal)})
			offset = start + 1
		}
	}
	spans = slices.DeleteFunc(spans, func(span textSpan) bool {
		return slices.ContainsFunc(keep, func(k textSpan) bool {
			return k.start <= span.start && span.end <= k.end && k.end-k.start > span.end-span.start
		})
	})
	return mergeSpans(spans)
}

// mergeSpans orders spans and joins the ones that overlap.
func mergeSpans(spans []textSpan) []textSpan {
	slices.SortFunc(spans, func(a, b textSpan) int {
		if a.start == b.start {
			return b.end - a.end
		}
		return a.start - b.start
	})
	merged := spans[:0]
	for _, span := range spans {
		if len(merged) == 0 || span.start >= merged[len(merged)-1].end {
			merged = append(merged, span)
		} else {
			last := &merged[len(merged)-1]
			last.end = max(last.end, span.end)
		}
	}
	return merged
}

// JSON masks registered secrets inside the string values of encoded
// operational JSON. Member names, structural fields, formatting and number
// encodings are preserved. Input must be complete JSON.
func (r Redactor) JSON(data []byte) []byte {
	type replacement struct {
		start, end int
		text       string
	}
	var edits []replacement
	structural := false
	passwordField := false
	for start := 0; start < len(data); {
		i := bytes.IndexByte(data[start:], '"')
		if i < 0 {
			break
		}
		start += i
		match := jsonString.FindIndex(data[start:])
		if match == nil {
			break
		}
		end := start + match[1]
		raw := data[start:end]
		value := string(raw[1 : len(raw)-1])
		if strings.Contains(value, `\`) {
			if json.Unmarshal(raw, &value) != nil {
				return data
			}
		}
		next := bytes.TrimLeft(data[end:], " \r\n\t")
		if len(next) != 0 && next[0] == ':' {
			// A member name. Its string value, if any, is the next token.
			// Only a direct scalar value selects the schema. An array
			// under this key can contain free-form diagnostic strings.
			fieldValue := bytes.TrimLeft(next[1:], " \r\n\t")
			switch authKey(value) {
			case "password", "sslpassword", "passwd", "pwd":
				passwordField = true
			default:
				passwordField = false
			}
			structural = structuralFields[value] && len(fieldValue) != 0 && fieldValue[0] == '"'
		} else {
			redacted := r.Text(value)
			if passwordField && slices.Contains(r.short, value) {
				redacted = marker
			}
			if redacted != value && !structural {
				edits = append(edits, replacement{start, end, redacted})
			}
			structural = false
			passwordField = false
		}
		start = end
	}
	if len(edits) == 0 {
		return data
	}
	var out bytes.Buffer
	last := 0
	for _, edit := range edits {
		out.Write(data[last:edit.start])
		encoded, _ := json.Marshal(edit.text)
		out.Write(encoded)
		last = edit.end
	}
	out.Write(data[last:])
	return out.Bytes()
}

// JSONWriter adapts a sink that writes one complete JSON document per Write,
// such as json.Encoder.Encode. It reports bytes consumed from the input.
func (r Redactor) JSONWriter(w io.Writer) io.Writer {
	return &outputWriter{w: w, redact: r.JSON}
}

// TextWriter adapts a sink that writes one complete message per Write,
// such as log.Logger.
func (r Redactor) TextWriter(w io.Writer) io.Writer {
	return &outputWriter{w: w, redact: func(data []byte) []byte { return []byte(r.Text(string(data))) }}
}

// outputWriter consumes each message whole. If the sink accepts only part of
// the masked message, the rest is kept and written before the next message,
// so a caller never retries from an offset inside the original text.
type outputWriter struct {
	w       io.Writer
	redact  func([]byte) []byte
	mu      sync.Mutex
	pending []byte
}

func (w *outputWriter) Write(data []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.flush(); err != nil {
		return 0, err
	}
	w.pending = w.redact(data)
	err := w.flush()
	// The caller may reuse data once Write returns.
	w.pending = bytes.Clone(w.pending)
	return len(data), err
}

func (w *outputWriter) flush() error {
	for len(w.pending) > 0 {
		n, err := w.w.Write(w.pending)
		w.pending = w.pending[min(max(n, 0), len(w.pending)):]
		if err != nil {
			return err
		}
		if n <= 0 {
			return io.ErrShortWrite
		}
	}
	w.pending = nil
	return nil
}
