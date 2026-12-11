package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/vm"
)

func TestOpportunityLineRESTPriceGateNative(t *testing.T) {
	const dir = "../apextest/testdata/conformance/g2p_line_prices/"
	oracle, err := os.ReadFile(dir + "org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	apex, err := os.ReadFile(dir + "seed.apex")
	if err != nil {
		t.Fatal(err)
	}
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
	org.EnableLazyStandardSpread()
	setup, err := vm.CompileAnonymous(string(apex) + `insert new OpportunityLineItem(OpportunityId=deal.Id, PricebookEntryId=entry.Id, Quantity=2, UnitPrice=10);`)
	if err != nil {
		t.Fatal(err)
	}
	changes := map[string]string{
		"scale-only-unit":  `{"UnitPrice":10,"TotalPrice":26}`,
		"scale-only-total": `{"UnitPrice":9,"TotalPrice":26}`,
		"unit-only":        `{"UnitPrice":11}`,
		"total-only":       `{"TotalPrice":30}`,
		"both-changed":     `{"UnitPrice":17,"TotalPrice":32}`,
	}
	rows := strings.Split(strings.TrimSpace(string(oracle)), "\n")
	if rows[0] != "api\troute\tcase\tobservation" {
		t.Fatal("unexpected native price evidence header")
	}
	for api := 50; api <= 68; api++ {
		version := fmt.Sprintf("%d.0", api)
		t.Run(version, func(t *testing.T) {
			copy := org.CloneCopyOnWrite()
			handler := New(&copy)
			t.Cleanup(func() { handler.Close() })
			base := "/services/data/v" + version + "/sobjects/OpportunityLineItem"
			request := func(method, path string, body io.Reader) *httptest.ResponseRecorder {
				req := httptest.NewRequest(method, path, body)
				req.Header.Set("Content-Type", "application/json")
				res := httptest.NewRecorder()
				handler.ServeHTTP(res, req)
				return res
			}
			diagnostics := map[string]string{}
			status := func(route string, res *httptest.ResponseRecorder) string {
				t.Helper()
				if res.Code >= 200 && res.Code < 300 {
					return "OK"
				}
				var errors []struct {
					ErrorCode, Message string
					Fields             []string
				}
				if err := json.Unmarshal(res.Body.Bytes(), &errors); err != nil || len(errors) == 0 {
					t.Fatalf("unexpected HTTP %d: %s", res.Code, res.Body)
				}
				first := errors[0]
				data, err := json.Marshal([]any{first.ErrorCode, first.Message, first.Fields})
				if err != nil {
					t.Fatal(err)
				}
				diagnostics[route] = string(data)
				return first.ErrorCode
			}
			if _, installed := copy.Objects["OpportunityLineItem"]; installed {
				t.Fatal("expected an uninstalled line item before REST requests")
			}
			missingParents := status("REST-POST", request(http.MethodPost, base, strings.NewReader(`{"Quantity":2,"UnitPrice":1}`)))
			desc := request(http.MethodGet, base+"/describe", nil)
			scales := opportunityLineDescribeScales(t, desc)
			machine := vm.New(nil)
			machine.SetOrg(&copy)
			if _, err := machine.Execute(setup); err != nil {
				t.Fatal(err)
			}
			var id storage.ID
			for k := range copy.Objects["OpportunityLineItem"].Records {
				id = k
			}
			if id == "" {
				t.Fatal("seed line missing")
			}
			record := base + "/" + string(id)
			n := 0
			for i, line := range rows[1:] {
				row := strings.Split(line, "\t")
				if len(row) != 4 {
					t.Fatal("invalid price evidence at line", i+2)
				}
				if row[0] != version || !strings.HasPrefix(row[1], "REST-") {
					continue
				}
				var got string
				switch row[1] {
				case "REST-describe":
					got = "absent"
					if scale, ok := scales[row[2]]; ok {
						got = fmt.Sprint(scale)
					}
				case "REST-PATCH":
					body, ok := changes[row[2]]
					if !ok {
						t.Fatal("unknown update case", row[2])
					}
					outcome := status("REST-PATCH", request(http.MethodPatch, record, strings.NewReader(body)))
					r := request(http.MethodGet, record+"?fields=UnitPrice,TotalPrice", nil)
					if r.Code != http.StatusOK {
						t.Fatalf("readback HTTP %d: %s", r.Code, r.Body)
					}
					var prices struct{ UnitPrice, TotalPrice *json.Number }
					if err := json.Unmarshal(r.Body.Bytes(), &prices); err != nil || prices.UnitPrice == nil || prices.TotalPrice == nil {
						t.Fatalf("invalid price readback %s", r.Body)
					}
					unit, unitErr := prices.UnitPrice.Float64()
					total, totalErr := prices.TotalPrice.Float64()
					if unitErr != nil || totalErr != nil {
						t.Fatalf("invalid price pair in %s", r.Body)
					}
					got = fmt.Sprintf("%s,%.2f,%.2f", outcome, unit, total)
				case "REST-POST":
					got = missingParents
				default:
					t.Fatal("unknown REST price route", row[1])
				}
				citation := fmt.Sprintf("NATIVE %s internal/apextest/testdata/conformance/g2p_line_prices/org.tsv:%d %s %s", row[2], i+2, row[1], version)
				t.Log(citation)
				if got != row[3] {
					t.Errorf("%s: got %q, want %q", citation, got, row[3])
				}
				n++
			}
			if api == 68 {
				data, err := os.ReadFile(dir + "../g2p_line_price_errors/org.tsv")
				if err != nil {
					t.Fatal(err)
				}
				all := strings.Split(strings.TrimSpace(string(data)), "\n")
				if len(all) != 5 {
					t.Fatal("incomplete price diagnostics")
				}
				for i, route := range []string{"REST-PATCH", "REST-POST"} {
					row := strings.Split(all[i+3], "\t")
					if len(row) != 4 || row[0] != version || row[1] != route || diagnostics[route] != row[3] {
						t.Errorf("NATIVE price validation internal/apextest/testdata/conformance/g2p_line_price_errors/org.tsv:%d %s %s: got %s, row %v", i+4, route, version, diagnostics[route], row)
					}
				}
			}
			if n != 10 {
				t.Fatalf("replayed %d REST rows, want 10", n)
			}
		})
	}
}

func TestOpportunityLineRESTDescribePreFixQuantity(t *testing.T) {
	org := storage.NewOrgState()
	storage.ApplyProjectOrgShape(&org, []string{project.StandardFieldEditionDeveloper})
	storage.EnsureStandardObject(&org, "OpportunityLineItem")
	item := org.Objects["OpportunityLineItem"]
	item.Definition = item.Definition.Clone()
	quantity := item.Definition.Fields["Quantity"]
	quantity.Precision, quantity.Scale, quantity.ScaleSpecified = 0, 0, false
	item.Definition.Fields["Quantity"] = quantity
	org.Objects["OpportunityLineItem"] = item

	handler := New(&org)
	t.Cleanup(func() { handler.Close() })
	desc := httptest.NewRecorder()
	handler.ServeHTTP(desc, httptest.NewRequest(http.MethodGet, "/services/data/v62.0/sobjects/OpportunityLineItem/describe", nil))
	if got := opportunityLineDescribeScales(t, desc)["Quantity"]; got != 2 {
		t.Fatalf("NATIVE Quantity internal/apextest/testdata/conformance/g2p_line_prices/org.tsv:4 REST-describe 62.0: got scale %d, want 2", got)
	}
}

func opportunityLineDescribeScales(t *testing.T, desc *httptest.ResponseRecorder) map[string]int {
	t.Helper()
	if desc.Code != http.StatusOK {
		t.Fatalf("describe: HTTP %d %s", desc.Code, desc.Body)
	}
	var describe struct {
		Fields []struct {
			Name  string
			Scale *int
		}
	}
	if err := json.Unmarshal(desc.Body.Bytes(), &describe); err != nil {
		t.Fatal(err)
	}
	scales := map[string]int{}
	for _, field := range describe.Fields {
		if field.Scale != nil {
			scales[field.Name] = *field.Scale
		} else {
			scales[field.Name] = -1
		}
	}
	return scales
}
