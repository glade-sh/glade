package vm

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestOpportunityLinePriceGateNative(t *testing.T) {
	const dir = "../apextest/testdata/conformance/g2p_line_prices"
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	rows := strings.Split(strings.TrimSpace(read("org.tsv")), "\n")
	manifest := csv.NewReader(strings.NewReader(read("cases.tsv")))
	manifest.Comma = '\t'
	manifest.FieldsPerRecord = 6
	cases, err := manifest.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	apex, trigger := read("price.apex"), read("price.trigger")
	for api := 50; api <= 68; api++ {
		version := fmt.Sprintf("%d.0", api)
		t.Run(version, func(t *testing.T) {
			keys := map[string][]string{}
			for _, row := range cases {
				if row[1] == version {
					keys[row[2]] = append(keys[row[2]], row[0])
				}
			}
			for route, want := range map[string]string{"Apex update": "1173", "REST PATCH": "1174"} {
				if !slices.Equal(keys[route], []string{want}) {
					t.Errorf("cases.tsv: %s %s has ledger keys %v, want [%s]", version, route, keys[route], want)
				}
			}
			opts := CompileOptions{APIVersion: version}
			body := trigger[strings.IndexByte(trigger, '{')+1 : strings.LastIndexByte(trigger, '}')]
			tp, err := CompileAnonymousWithOptions(strings.ReplaceAll(body, "G244 trigger API", fmt.Sprintf("G244 trigger %d", api)), opts)
			if err != nil {
				t.Fatal(err)
			}
			machine := newFinanceOrderProbeVM(version)
			if err := machine.RegisterTrigger(Trigger{Name: fmt.Sprintf("G244Price%d", api), Object: "OpportunityLineItem", Timing: triggerTimingAfter, Operation: "insert", Program: tp}); err != nil {
				t.Fatal(err)
			}
			program, err := CompileAnonymousWithOptions(strings.ReplaceAll(apex, "G244 trigger API", fmt.Sprintf("G244 trigger %d", api)), opts)
			if err != nil {
				t.Fatal(err)
			}
			_, err = machine.Execute(program)
			if err == nil {
				t.Fatal("missing assertion observation")
			}
			_, marker, ok := strings.Cut(err.Error(), "G244DATA=")
			values, _, end := strings.Cut(marker, "=END")
			if !ok || !end {
				t.Fatalf("missing G244DATA observation: %v", err)
			}
			actual := strings.Split(values, "|")
			pos := 0
			for i, line := range rows[1:] {
				row := strings.Split(line, "\t")
				if len(row) != 4 {
					t.Fatal("invalid price evidence at line", i+2)
				}
				if row[0] != version || strings.HasPrefix(row[1], "REST-") {
					continue
				}
				if pos >= len(actual) {
					t.Fatalf("missing price value for %s", row[2])
				}
				citation := fmt.Sprintf("NATIVE %s internal/apextest/testdata/conformance/g2p_line_prices/org.tsv:%d %s %s", row[2], i+2, row[1], version)
				t.Log(citation)
				if actual[pos] != row[3] {
					t.Errorf("%s: got %q, want %q", citation, actual[pos], row[3])
				}
				pos++
			}
			if pos != 8 || pos != len(actual) {
				t.Fatalf("replayed %d oracle rows with %d observations", pos, len(actual))
			}
		})
	}
}

func TestOpportunityLinePriceErrorsNative(t *testing.T) {
	const fixture = "../apextest/testdata/conformance/g2p_line_price_errors/"
	source, err := os.ReadFile(fixture + "errors.apex")
	if err != nil {
		t.Fatal(err)
	}
	program, err := CompileAnonymousWithOptions(string(source), CompileOptions{APIVersion: "68.0"})
	if err != nil {
		t.Fatal(err)
	}
	machine := newFinanceOrderProbeVM("68.0")
	_, err = machine.Execute(program)
	if err == nil {
		t.Fatal("missing Apex diagnostic observation")
	}
	_, tail, found := strings.Cut(err.Error(), "G244DIAG=")
	text, _, end := strings.Cut(tail, "=END")
	var actual []json.RawMessage
	if !found || !end || json.Unmarshal([]byte(text), &actual) != nil || len(actual) != 2 {
		t.Fatalf("invalid diagnostic observation: %v", err)
	}
	data, err := os.ReadFile(fixture + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	for i, route := range []string{"Apex-update", "Apex-insert"} {
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		if len(lines) != 5 {
			t.Fatal("incomplete price diagnostics")
		}
		row := strings.Split(lines[i+1], "\t")
		if len(row) != 4 || row[0] != "68.0" || row[1] != route || row[3] != string(actual[i]) {
			t.Errorf("NATIVE price validation internal/apextest/testdata/conformance/g2p_line_price_errors/org.tsv:%d %s 68.0: got %s, row %v", i+2, route, actual[i], row)
		}
	}
}

func TestOpportunityLinePartialPriceRollback(t *testing.T) {
	seed, err := os.ReadFile("../apextest/testdata/conformance/g2p_line_prices/seed.apex")
	if err != nil {
		t.Fatal(err)
	}
	opts := CompileOptions{APIVersion: "68.0"}
	trigger, err := CompileAnonymousWithOptions(`for (OpportunityLineItem row : Trigger.new) {
		insert new Account(Name=row.Description);
	}`, opts)
	if err != nil {
		t.Fatal(err)
	}
	const setup = `
	OpportunityLineItem line = new OpportunityLineItem(OpportunityId=deal.Id, PricebookEntryId=entry.Id, Quantity=2, UnitPrice=10);
	insert line;
	OpportunityLineItem bad = new OpportunityLineItem(Id=line.Id, UnitPrice=17, TotalPrice=32, Description='failed price');
	`
	for name, probe := range map[string]string{
		"single": `Database.SaveResult failed = Database.update(bad, false);`,
		"mixed": `
			OpportunityLineItem good = new OpportunityLineItem(OpportunityId=deal.Id, PricebookEntryId=entry.Id, Quantity=2, UnitPrice=10);
			insert good;
			List<Database.SaveResult> saved = Database.update(new List<OpportunityLineItem>{
				bad, new OpportunityLineItem(Id=good.Id, UnitPrice=11, Description='valid price')}, false);
			Database.SaveResult failed = saved[0];
			System.assert(saved[1].isSuccess());
			System.assertEquals(22, [SELECT TotalPrice FROM OpportunityLineItem WHERE Id=:good.Id].TotalPrice);
			System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='valid price']);`,
	} {
		t.Run(name, func(t *testing.T) {
			machine := newFinanceOrderProbeVM(opts.APIVersion)
			if err := machine.RegisterTrigger(Trigger{Name: "PriceWrite", Object: "OpportunityLineItem", Timing: triggerTimingBefore, Operation: "update", Program: trigger}); err != nil {
				t.Fatal(err)
			}
			program, err := CompileAnonymousWithOptions(string(seed)+setup+probe+`
				System.assertEquals(false, failed.isSuccess());
				System.assertEquals(StatusCode.INVALID_FIELD, failed.getErrors()[0].getStatusCode());
				System.assertEquals(20, [SELECT TotalPrice FROM OpportunityLineItem WHERE Id=:line.Id].TotalPrice);
				System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name='failed price']);
				System.assert(Database.upsert(bad, false).isSuccess(), 'matched upsert');
				System.assertEquals(32, [SELECT TotalPrice FROM OpportunityLineItem WHERE Id=:line.Id].TotalPrice);
				System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='failed price']);`, opts)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
