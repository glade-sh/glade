package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuthFlowDefaultFieldPresenceNativeRoutes(t *testing.T) {
	const fixture = "testdata/conformance/auth_flow_default_presence"
	f, err := os.Open(filepath.Join(fixture, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.Comma = '\t'
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	wantRows := 2 * len(conformanceAPIs50Through68())
	if len(rows) != 1+wantRows {
		t.Fatalf("native observations=%d, want %d", len(rows)-1, wantRows)
	}
	anon, err := os.Open(filepath.Join(fixture, "anonymous.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer anon.Close()
	ar := csv.NewReader(anon)
	ar.Comma = '\t'
	anonymous, err := ar.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(anonymous) != 13 {
		t.Fatalf("original anonymous observations=%d, want 12", len(anonymous)-1)
	}
	facts, err := os.ReadFile(filepath.Join(fixture, "RUN-FACTS.txt"))
	if err != nil {
		t.Fatal(err)
	}
	_, supplemental, ok := strings.Cut(string(facts), "\nSupplemental anonymous observations (TSV)\n")
	if !ok {
		t.Fatal("supplemental anonymous observations missing")
	}
	sr := csv.NewReader(strings.NewReader(supplemental))
	sr.Comma = '\t'
	sr.FieldsPerRecord = len(anonymous[0])
	extra, err := sr.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	anonymous = append(anonymous, extra...)
	if len(anonymous) != len(rows) {
		t.Fatalf("anonymous observations=%d, want %d", len(anonymous)-1, len(rows)-1)
	}
	observed := make(map[string]string, len(anonymous)-1)
	for _, row := range anonymous[1:] {
		observed[row[0]+"/"+row[2]] = row[3]
	}
	for _, row := range rows[1:] {
		if got := observed[row[0]+"/"+row[2]]; got != row[3] {
			t.Fatalf("anonymous %s/%s=%q, named test=%q", row[0], row[2], got, row[3])
		}
	}
	for i := 1; i < len(rows); i += 2 {
		a, b := rows[i], rows[i+1]
		if a[0] != b[0] || a[3] != b[3] {
			t.Fatalf("inconsistent native pair: %v %v", a, b)
		}
		t.Run(a[0], func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"`+a[0]+`","packageDirectories":[{"path":"force-app","default":true}]}`)
			body := `Map<String,Schema.SObjectField> fields=Schema.getGlobalDescribe().get('AuthProvider').getDescribe().fields.getMap(); System.assertEquals(` + a[3] + `,fields.containsKey('FlowDefaultAccountId')); System.assertEquals(` + b[3] + `,fields.containsKey('FlowDefaultProfileId'));`
			runStandardFieldEvidenceRoutes(t, root, a[0], body)
		})
	}
}
