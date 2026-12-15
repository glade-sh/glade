package dwgo

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

// Replay each Salesforce observation with the captured resource version and input.
func TestDataWeaveSyntaxNativeConformance(t *testing.T) {
	const scriptException = "System.DataWeaveScriptException"
	// Keep the original native expectations and Glade's explicit unsupported cases.
	expected := map[string]struct {
		native      string
		unsupported bool
	}{
		"descendantOrder":   {`[{"P":"Parent"},{"C":"Child"}]`, false},
		"multiOrder":        {`[{"P":"Parent"},{"C":"Child"}]`, false},
		"pairDefault":       {`{"name":"Ada"}`, false},
		"singleDefault":     {`["Ada"]`, false},
		"multiDefault":      {`["Ada"]`, false},
		"aliasType":         {`[3,"Ada"]`, true},
		"aliasUnion":        {`[3,"Ada"]`, true},
		"structuralType":    {scriptException, true},
		"genericCollection": {scriptException, false},
		"attributeEquality": {`[{"edition":"2"}]`, false},
		"keyComparison":     {`[{"book":"Weave"}]`, false},
		"keyForward":        {`[{"book":"Weave"}]`, false},
		"keyReverse":        {`[{"book":"Weave"}]`, false},
		"keyCast":           {`[{"book":"Weave"}]`, false},
		"regexUnnamed":      {`["ACME","17"]`, false},
		"regexOuter":        {`[7]`, false},
		"arrayOuter":        {`[7]`, false},
		"objectOuter":       {`[7]`, false},
		"regexNumeric":      {`[42,"42"]`, false},
		"regexNumericNamed": {`"42"`, false},
		"regexIntersection": {`["A","Z"]`, true},
		"regexUngreedy":     {`["ACME-WEST","17"]`, true},
		"regexAbsent":       {`["unspecified","II"]`, false},
		"regexUnmatched":    {scriptException, false},
		"arrayUnmatched":    {scriptException, false},
		"objectUnmatched":   {scriptException, false},
	}

	cases := make(map[string]dataweave.Request)
	for _, row := range syntaxTable(t, "cases.tsv", "id\tmedia_type\tpayload\tsource") {
		id, media := row[0], row[1]
		if _, ok := expected[id]; !ok || cases[id].Source != "" {
			t.Fatalf("unexpected or duplicate syntax case %q", id)
		}
		source := syntaxString(t, row[3])
		if source == "" || row[2] == "" || (media != "application/json" && media != "application/xml") {
			t.Fatalf("invalid script or payload for %s", id)
		}
		cases[id] = dataweave.Request{
			Source: source,
			Inputs: map[string]dataweave.Input{"payload": {Data: []byte(row[2]), MIMEType: media}},
		}
	}
	if len(cases) != len(expected) {
		t.Fatalf("got %d syntax cases, want %d", len(cases), len(expected))
	}

	versions := make(map[string]bool)
	for major := 50; major <= 68; major++ {
		versions[strconv.Itoa(major)+".0"] = true
	}
	seen := make(map[string]bool)
	for _, row := range syntaxTable(t, "org.tsv", "api\trepeat\tid\toutcome\tresult\tmessage") {
		api, repeat, id := row[0], row[1], row[2]
		key := api + "/" + id + "/" + repeat
		request, ok := cases[id]
		if !ok || !versions[api] || (repeat != "1" && repeat != "2") || seen[key] {
			t.Fatalf("invalid or duplicate observation %q", key)
		}
		seen[key] = true
		t.Run(key, func(t *testing.T) {
			native := syntaxString(t, row[4])
			message := syntaxString(t, row[5])
			switch row[3] {
			case "value":
				var compact bytes.Buffer
				if message != "" || json.Compact(&compact, []byte(native)) != nil {
					t.Fatalf("invalid native JSON observation %q, message %q", native, message)
				}
				native = compact.String()
			case "exception":
				if native != scriptException || message == "" {
					t.Fatalf("invalid native exception %q, message %q", native, message)
				}
			default:
				t.Fatalf("unexpected native outcome %q", row[3])
			}
			tc := expected[id]
			if native != tc.native {
				t.Fatalf("captured %s, want %s", native, tc.native)
			}

			request.APIVersion = api
			result, err := Execute(t.Context(), request)
			switch {
			case tc.unsupported:
				var host *dataweave.HostError
				if !errors.As(err, &host) || host.Kind != "unsupported-feature" {
					t.Fatalf("expected unsupported-feature, got %v", err)
				}
			case native == scriptException:
				var match *dataweave.EngineError
				if !errors.As(err, &match) || match.Phase != "execute" {
					t.Fatalf("expected an execution error from the captured case, got %v", err)
				}
				detail := "match cases matched"
				if id == "genericCollection" {
					detail = "cannot coerce decimal to Array"
				}
				if !strings.Contains(match.Message, detail) {
					t.Fatalf("execution error %q does not contain %q", match.Message, detail)
				}
			default:
				var actual bytes.Buffer
				if err != nil || json.Compact(&actual, result.Data) != nil || actual.String() != native {
					t.Fatalf("output = %s, error = %v, want %s", result.Data, err, native)
				}
				return
			}
			if len(result.Data) != 0 || result.Typed != nil {
				t.Fatalf("error returned output: %s, typed=%v", result.Data, result.Typed != nil)
			}
		})
	}
	if want := len(versions) * 2 * len(cases); len(seen) != want {
		t.Fatalf("got %d native observations, want %d", len(seen), want)
	}
}

func syntaxTable(t *testing.T, file, header string) [][]string {
	t.Helper()
	raw, err := os.ReadFile("testdata/syntax/" + file)
	if err != nil {
		t.Fatal(err)
	}
	contents := strings.ReplaceAll(string(raw), "\r\n", "\n")
	lines := strings.Split(strings.TrimSuffix(contents, "\n"), "\n")
	if lines[0] != header {
		t.Fatalf("%s: unexpected header %q", file, lines[0])
	}
	width := strings.Count(header, "\t") + 1
	rows := make([][]string, 0, len(lines)-1)
	for i, line := range lines[1:] {
		fields := strings.Split(line, "\t")
		if len(fields) != width {
			t.Fatalf("%s:%d: got %d fields, want %d", file, i+2, len(fields), width)
		}
		rows = append(rows, fields)
	}
	return rows
}

func syntaxString(t *testing.T, field string) string {
	t.Helper()
	var value string
	if err := json.Unmarshal([]byte(field), &value); err != nil || !strings.HasPrefix(field, "\"") {
		t.Fatalf("invalid JSON string in syntax fixture: %q", field)
	}
	return value
}
