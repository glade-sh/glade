package dwgo

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestDataWeaveSyntaxReview(t *testing.T) {
	const rows = `[{"id":1,"active":true},{"id":2,"active":false}]`
	const codes = `[{"code":"A"},{"code":"B"}]`
	const active = `[{"id":1,"active":true}]`
	const labels = `["Ada",1]`
	nestedDivision := "fun divisor(text, value) = value\nvar matches = 4\n---\n" +
		strings.Repeat(`2 match {case matches / divisor("a/->", `, 24) +
		"2" + strings.Repeat(`) -> 2 else -> 0}`, 24)
	for _, api := range []string{"62.0", "67.0"} {
		for _, tc := range []struct {
			name, source, input, want string
			module                    bool
		}{
			{"guardCall", "fun matches(row) = row.active\n---\npayload filter ((row) -> row match {case if matches($) -> true else -> false})", rows, active, false},
			{"namedGuard", "fun matches(row) = row.active\n---\npayload filter ((row) -> row match {case item if matches(item) -> true else -> false})", rows, active, false},
			{"guardIndex", "var matches = [true]\n---\npayload filter ((row) -> row match {case if matches[0] -> true else -> false})", rows, rows, false},
			{"guardBuiltin", `payload filter ((row) -> row match {case if matches($.code, /^A$/) -> true else -> false})`, codes, `[{"code":"A"}]`, false},
			{"divisionWithSlashInArgument", "fun divisor(s) = 2\nvar matches = 4\n---\n2 match {case matches / divisor(\"a/\") -> 1 else -> 0}", "", "1", false},
			{"divisionWithArrowInArgument", "fun divisor(s) = 2\nvar matches = 4\n---\n2 match {case matches / divisor(\"a/->\") -> 1 else -> 0}", "", "1", false},
			{"nestedDivisionWithArrowInArgument", nestedDivision, "", "2", false},
			{"namedRegexWithContextualName", `"Ada" match {case matches matches /(Ada)/ -> matches[1] else -> null}`, "", `"Ada"`, false},
			{"builtinType", `payload filter ($ is String)`, labels, `["Ada"]`, false},
			{"unknownTypeKeepsBaseBehavior", `payload filter ($ is Unknown)`, labels, `[]`, false},
			{"temporalFormatOption", "input spare application/json unused=|2024-01-01|\n---\n1", "", "1", false},
			{"wildcardModuleType", "import * from Labels\n---\npayload filter ($ is Label)", labels, "", true},
			{"qualifiedModuleType", "import Labels\n---\npayload filter ($ is Labels::Label)", labels, "", true},
			{"aliasedModuleType", "import Labels as L\n---\npayload filter ($ is L::Label)", labels, "", true},
			{"explicitModuleType", "import Label from Labels\n---\npayload filter ($ is Label)", labels, "", true},
			{"matchModuleType", "import * from Labels\n---\npayload filter ((x) -> x match {case is Label -> true else -> false})", labels, "", true},
			{"forwardAlias", "fun keep(x) = x is Label\ntype Label = String\n---\npayload filter keep", labels, "", false},
			{"forwardCast", "fun convert(x) = x as Label\ntype Label = String\n---\nconvert(payload[0])", labels, "", false},
			{"genericType", "fun keep<T>(x:T) = x is T\n---\npayload filter keep", labels, "", false},
			{"genericTypeArgument", "fun keep<T>(x:T) = [x] is Array<T>\n---\npayload filter keep", labels, "", false},
			{"genericCast", "fun convert<T>(x:T) = x as T\n---\nconvert(payload[0])", labels, "", false},
			{"genericScopeEnds", "fun id<T>(x:T) = x\n---\n[id(payload[0]), payload[0] is T]", labels, `["Ada",false]`, false},
		} {
			t.Run(api+"/"+tc.name, func(t *testing.T) {
				request := dataweave.Request{APIVersion: api, Source: tc.source}
				if tc.input != "" {
					request.Inputs = map[string]dataweave.Input{
						"payload": {MIMEType: "application/json", Data: []byte(tc.input)},
					}
				}
				if tc.module {
					request.Modules = map[string]dataweave.Module{
						"Labels": {APIVersion: api, Source: "type Label = String"},
					}
				}
				got, err := Execute(t.Context(), request)
				if tc.want != "" {
					var compact bytes.Buffer
					if err != nil || json.Compact(&compact, got.Data) != nil || compact.String() != tc.want {
						t.Fatalf("output = %s, error = %v, want %s", got.Data, err, tc.want)
					}
					return
				}
				var host *dataweave.HostError
				if !errors.As(err, &host) || host.Kind != "unsupported-feature" || len(got.Data) != 0 || got.Typed != nil {
					t.Fatalf("expected unsupported-feature and no output, got %v and %s", err, got.Data)
				}
			})
		}
	}
}
