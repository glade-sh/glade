package dwgo

import (
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestImportAndPeriodControls(t *testing.T) {
	for _, tc := range []struct {
		name, header, body, want string
	}{
		{"project", "import * from Helpers", "[exp(2),fromString(3),1 combine 2]", "[3,3,3]"},
		{"local", "import * from Helpers\nfun sqrt(x) = x", "sqrt(3)", "3"},
		{"core", "import sqrt as root from dw::Core", "[root(4),sqrt(9),dw::Core::sqrt(0.25)]", "[2,3,0.5]"},
		{"period", "", `["P1D" as Period, |2024-03-01| - ("P1D" as Period)]`, `["P1D","2024-02-29"]`},
		{"unavailable", "import * from Helpers\nimport * from dw::module::Mime", `if (true) 0 else fromString("text/plain")`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			module := "fun identity(x) = x"
			if tc.name == "project" {
				module = "fun exp(x) = x+1\nfun fromString(x) = x\nfun combine(a,b) = a+b"
			}
			got, err := Execute(t.Context(), dataweave.Request{
				APIVersion: "50.0",
				Source:     tc.header + "\noutput application/json indent=false\n---\n" + tc.body,
				Modules:    map[string]dataweave.Module{"Helpers": {Source: module, APIVersion: "50.0"}},
			})
			if (err != nil) != (tc.want == "") || string(got.Data) != tc.want {
				t.Fatalf("got %q, %v, want %q", got.Data, err, tc.want)
			}
		})
	}
}
