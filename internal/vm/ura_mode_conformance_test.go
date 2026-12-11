package vm

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestG2NamedRecordAccessAnonymousModes(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_ura_modes"
	file, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1+19*8 {
		t.Fatalf("native rows = %d, want %d", len(rows)-1, 19*8)
	}
	for i, row := range rows[1:] {
		api, name := row[0], row[2]
		t.Run(api+"/"+name, func(t *testing.T) {
			evidence := fmt.Sprintf("NATIVE %s %s/org.tsv:%d %s %s", name, fixture, i+2, row[1], api)
			source, err := os.ReadFile(filepath.Join(fixture, name+".apex"))
			if err != nil {
				t.Fatal(err)
			}
			program, err := CompileAnonymousWithOptions(string(source), CompileOptions{APIVersion: api})
			if row[3] == "false" {
				if err == nil || !strings.Contains(err.Error(), row[4]) {
					t.Fatalf("%s: compile error = %v, want %q", evidence, err, row[4])
				}
				return
			}
			if err != nil {
				t.Fatalf("%s: %v", evidence, err)
			}
			org := storage.NewOrgState()
			storage.EnsureDeterministicPlatformData(&org)
			for _, obj := range []string{"Account", "UserRecordAccess"} {
				storage.EnsureStandardObject(&org, obj)
			}
			org.APIVersion = api
			machine := New(nil)
			machine.SetOrg(&org)
			_, err = machine.Execute(program)
			if err == nil {
				t.Fatalf("%s: missing observation", evidence)
			}
			_, got, ok := strings.Cut(err.Error(), "Assertion Failed: G2URA ")
			if !ok || got != row[4] {
				t.Fatalf("%s: Glade = %v, native = %q", evidence, err, row[4])
			}
		})
	}
}
