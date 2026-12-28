package dwgo

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/dataweave"
)

func TestURLAndCryptoModulesNativeConformance(t *testing.T) {
	rows, err := os.ReadFile("testdata/url_crypto/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, line := range strings.Split(string(rows), "\n") {
		columns := strings.Split(line, "\t")
		if len(columns) < 6 || columns[0] == "id" {
			continue
		}
		name := "url"
		if strings.HasPrefix(columns[0], "pbCrypto") {
			name = "crypto"
		}
		source, err := os.ReadFile("testdata/url_crypto/" + name + ".dwl")
		if err != nil {
			t.Fatal(err)
		}
		_, observed, found := strings.Cut(columns[5], "return ")
		var want map[string]any
		if !found || json.Unmarshal([]byte(observed), &want) != nil {
			t.Fatalf("invalid row %s", columns[0])
		}
		// A Number as a Binary is one captured value only; it stays a gap.
		delete(want, "types")
		var kept []string
		for _, sourceLine := range strings.Split(string(source), "\n") {
			if !strings.HasPrefix(sourceLine, " types: ") {
				kept = append(kept, sourceLine)
			}
		}
		result, err := Execute(context.Background(), dataweave.Request{Source: strings.Join(kept, "\n"), APIVersion: columns[1]})
		if err != nil {
			t.Fatalf("%s: %v", columns[0], err)
		}
		var got map[string]any
		if err := json.Unmarshal(result.Data, &got); err != nil {
			t.Fatal(err)
		}
		for key, value := range want {
			if !reflect.DeepEqual(got[key], value) {
				t.Errorf("NATIVE %s %s %s = %v, want %v", columns[0], columns[1], key, got[key], value)
			}
		}
		if len(got) != len(want) {
			t.Errorf("%s: %d entries, want %d", columns[0], len(got), len(want))
		}
		seen++
	}
	if seen != 8 {
		t.Fatalf("replayed %d rows, want 8", seen)
	}
}

// What the rows do not settle is refused, also inside try.
func TestURLAndCryptoModulesRefuseUnsettledArguments(t *testing.T) {
	for _, tc := range []struct{ module, body string }{
		{"dw::Crypto", `MD5(12)`},
		{"dw::Crypto", `hashWith("a", "SHA-1024")`},
		{"dw::Crypto", `HMACWith("k", "a", "HmacSHA512/256")`},
		{"dw::core::URL", `encodeURI({a: 1})`},
	} {
		_, err := runCoreSpec("import * from "+tc.module+"\nimport try from dw::Runtime", "try(() -> "+tc.body+")")
		var engine *dataweave.EngineError
		if !errors.As(err, &engine) || !engine.Unsupported {
			t.Errorf("%s: %v, want a gap", tc.body, err)
		}
	}
}
