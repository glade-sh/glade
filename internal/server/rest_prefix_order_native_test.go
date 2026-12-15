package server

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

const restPrefixDir = "../apextest/testdata/conformance/g2p_rest_prefix/"

func prefixEvidence(t *testing.T, file string) [][]string {
	t.Helper()
	f, err := os.Open(restPrefixDir + file)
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
	return rows[1:]
}

type prefixPage struct {
	Done           bool
	NextRecordsURL string
	Records        []struct {
		Name, LastName string
		Contacts       *prefixPage
	}
}

func TestRESTPrefixOrderNative(t *testing.T) {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Account")
	storage.EnsureStandardObject(&org, "Contact")
	parent := storage.ID("001000000000001")
	addAccountForTest(&org, parent, "WRestPrefixParent")
	for i := 0; i < 211; i++ {
		suffix := fmt.Sprintf("Qzr%03d", (i*73)%211)
		aid := storage.ID(fmt.Sprintf("001%012d", i+2))
		addAccountForTest(&org, aid, suffix)
		fields := org.Objects["Account"].Records[aid].Fields
		fields["ParentId"] = storage.IDValue(parent)
		fields["Phone"] = storage.StringValue("555-0100")
		cid := storage.ID(fmt.Sprintf("003%012d", i+1))
		contacts := org.Objects["Contact"]
		contacts.PutRecord(cid, storage.Record{ID: cid, Object: "Contact", Fields: map[string]storage.Value{"LastName": storage.StringValue(suffix), "AccountId": storage.IDValue(parent)}})
		org.Objects["Contact"] = contacts
	}
	h := New(&org)
	t.Cleanup(func() { h.Close() })
	cases := make(map[string][]string)
	for _, c := range prefixEvidence(t, "cases.tsv") {
		cases[c[0]] = c
	}
	rows := prefixEvidence(t, "org.tsv")
	if len(rows) != len(cases)*19*2 {
		t.Fatalf("incomplete capture: %d rows", len(rows))
	}
	seen := map[string]bool{}
	for i, row := range rows {
		api, route, name := row[0], row[1], row[2]
		key := api + "/" + route + "/" + name
		if seen[key] {
			t.Fatalf("duplicate %s", key)
		}
		seen[key] = true
		c := cases[name]
		if len(c) != 3 {
			t.Fatalf("unknown case %s", name)
		}
		t.Run(key, func(t *testing.T) {
			t.Logf("NATIVE %s internal/apextest/testdata/conformance/g2p_rest_prefix/org.tsv:%d %s %s", name, i+2, route, api)
			next := restQueryPath(api, route, c[1])
			var names, sizes []string
			var parentPages string
			for next != "" {
				rec := restQueryRequest(h, next, "batchSize=200")
				if strconv.Itoa(rec.Code) != row[3] {
					t.Fatalf("HTTP %d, want %s", rec.Code, row[3])
				}
				if rec.Code != 200 {
					var errors []salesforceError
					if err := json.Unmarshal(rec.Body.Bytes(), &errors); err != nil || len(errors) != 1 || errors[0].ErrorCode != row[4] {
						t.Fatalf("error %s, want %s", rec.Body.String(), row[4])
					}
					return
				}
				var page prefixPage
				if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
					t.Fatal(err)
				}
				if len(sizes) == 0 && c[2] == "LastName" {
					if len(page.Records) != 1 || page.Records[0].Contacts == nil {
						t.Fatal("missing child result")
					}
					child := page.Records[0].Contacts
					parentPages = "1"
					for !page.Done {
						if page.NextRecordsURL == "" {
							t.Fatal("missing parent locator")
						}
						more := restQueryRequest(h, page.NextRecordsURL, "batchSize=200")
						if more.Code != 200 {
							t.Fatalf("parent continuation HTTP %d", more.Code)
						}
						page = prefixPage{}
						if err := json.Unmarshal(more.Body.Bytes(), &page); err != nil {
							t.Fatal(err)
						}
						if len(page.Records) != 0 || !page.Done {
							t.Fatal("expected a terminal empty parent page")
						}
						parentPages += ",0"
					}
					parentPages += "/"
					page = *child
				}
				for _, r := range page.Records {
					if c[2] == "LastName" {
						names = append(names, r.LastName)
					} else {
						names = append(names, r.Name)
					}
				}
				sizes = append(sizes, strconv.Itoa(len(page.Records)))
				next = page.NextRecordsURL
				if page.Done != (next == "") || len(sizes) > 211 {
					t.Fatal("invalid pagination")
				}
			}
			gotHash := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(names, ","))))
			pageSizes := parentPages + strings.Join(sizes, ",")
			if gotHash != row[5] || pageSizes != row[4] {
				t.Fatalf("pages %s, order %s; want %s, %s", pageSizes, gotHash, row[4], row[5])
			}
		})
	}
}
