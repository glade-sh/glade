package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testutil"
)

func TestSOAPApexNamedDMLExceptionNative(t *testing.T) {
	const dir = "../apextest/testdata/conformance/standard_emailmessage_input_fields/"
	const api = "68.0"
	const caseName = "toids-list-insert"
	raw, err := os.ReadFile(dir + "observations.json")
	if err != nil {
		t.Fatal(err)
	}
	var templates []struct {
		API, Case, Route, Source string
		ClassName                string `json:"class_name"`
	}
	if err := json.Unmarshal(raw, &templates); err != nil {
		t.Fatal(err)
	}
	var name, source string
	for _, p := range templates {
		if p.API == "62.0" && p.Case == caseName && p.Route == "named" {
			name = strings.Replace(p.ClassName, "EmailInput62", "EmailInput68", 1)
			source = strings.Replace(p.Source, p.ClassName, name, 1)
		}
	}
	table := testutil.ReadCaptureTSV(t, dir+"org.tsv")
	for _, row := range table[1:] {
		if row[0] != api || row[1] != caseName || row[2] != "named" {
			continue
		}
		if sum := sha256.Sum256([]byte(source)); source == "" || hex.EncodeToString(sum[:]) != row[6] {
			t.Fatal("native named source hash mismatch")
		}
		t.Logf("NATIVE named DML exception %sorg.tsv:309 named Apex SOAP %s", dir, api)
		handler := newToolingFaultServer(t, map[string]string{name: source})
		got := toolingDeclarationResponse(t, handler, "tooling-soap", api, []byte(name+".sample();"))
		if got["compiled"] != row[3] || got["success"] != row[4] || got["exceptionMessage"] != row[5] {
			t.Fatalf("SOAP compiled=%s success=%s exceptionMessage=%q, want %v", got["compiled"], got["success"], got["exceptionMessage"], row[3:6])
		}
		return
	}
	t.Fatal("missing API 68 named ToIds insert observation")
}
