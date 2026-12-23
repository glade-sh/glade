package server

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func stockFixtureOrg() storage.OrgState {
	org := storage.NewOrgState()
	storage.EnsureDeterministicPlatformData(&org)
	return org
}

func orgWithAccounts(count int) storage.OrgState {
	org := stockFixtureOrg()
	account, _ := storage.EnsureMutableObjectRecords(&org, "Account")
	for i := range count {
		id := storage.ID(fmt.Sprintf("001%012d", i+1))
		account.PutRecord(id, storage.Record{ID: id, Object: "Account", Fields: map[string]storage.Value{
			"Name":        storage.StringValue(fmt.Sprintf("Account %05d", i)),
			"Description": storage.StringValue(strings.Repeat("d", 320)),
		}})
	}
	org.Objects["Account"] = *account
	return org
}

func indentedFixture(t *testing.T, org storage.OrgState) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := storage.WriteFixture(&out, storage.FixtureFromOrg(org)); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// The stock org needs its own room in a posted fixture. When this fails, raise
// fixtureStockOrgBytes: a user's export must not lose space to stock rows.
func TestStockOrgFitsFixtureAllowance(t *testing.T) {
	org := stockFixtureOrg()
	records := 0
	for _, object := range org.Objects {
		records += len(object.Records)
	}
	if records < 1000 {
		t.Fatalf("stock org has %d records; this test must measure the full one", records)
	}
	if size := len(indentedFixture(t, org)); size > fixtureStockOrgBytes {
		t.Fatalf("stock org exports %d bytes, allowance %d", size, fixtureStockOrgBytes)
	}
}

// v0.4.3 accepted 4,000,000 bytes, of which its stock org took 224,620 in the
// server's export and 467,537 in the one of glade db export. An export that fit
// then must be accepted with today's stock org.
func TestFixtureExportRoundTripKeepsUserRoom(t *testing.T) {
	compact := func(t *testing.T, org storage.OrgState) []byte {
		rec := httptest.NewRecorder()
		New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, serverTestDataPath+"/glade/fixture", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("export: %d %s", rec.Code, rec.Body)
		}
		return rec.Body.Bytes()
	}
	for _, form := range []struct {
		name     string
		oldStock int
		export   func(*testing.T, storage.OrgState) []byte
	}{
		{"server export", 224_620, compact},
		{"db export", 467_537, indentedFixture},
	} {
		t.Run(form.name, func(t *testing.T) {
			stock := len(form.export(t, stockFixtureOrg()))
			first := len(form.export(t, orgWithAccounts(1)))
			perAccount := (len(form.export(t, orgWithAccounts(101))) - first + 99) / 100
			accounts := (maxLocalRequestBodyBytes - form.oldStock - (first - stock)) / perAccount
			body := form.export(t, orgWithAccounts(accounts))
			old := len(body) - stock + form.oldStock
			if accounts < 5600 || old > maxLocalRequestBodyBytes || len(body) <= maxLocalRequestBodyBytes {
				t.Fatalf("%d accounts export as %d bytes, %d with the v0.4.3 stock org; want an export that only fit then", accounts, len(body), old)
			}
			for _, public := range []bool{false, true} {
				for _, mode := range []string{"merge", "replace"} {
					for _, known := range []bool{true, false} {
						target := stockFixtureOrg()
						s := New(&target)
						s.PublicDemo = public
						req := httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/fixture?mode="+mode, bytes.NewReader(body))
						if !known {
							req.ContentLength = -1
							req.Body = io.NopCloser(bytes.NewReader(body))
						}
						rec := httptest.NewRecorder()
						s.ServeHTTP(rec, req)
						if rec.Code != http.StatusOK || len(s.Org.Objects["Account"].Records) != accounts {
							t.Fatalf("public %t, %s, known length %t: %d %s, %d accounts", public, mode, known, rec.Code, rec.Body, len(s.Org.Objects["Account"].Records))
						}
					}
				}
			}
		})
	}
}

// The limit counts the whole body, not only its first JSON value. Within the
// limit, data after that value is ignored.
func TestFixtureLimitCountsWholeBody(t *testing.T) {
	doc := indentedFixture(t, orgWithAccounts(1))
	padded := func(size int) []byte {
		return append(bytes.Clone(doc), bytes.Repeat([]byte(" "), size-len(doc))...)
	}
	for _, c := range []struct {
		name             string
		body             []byte
		status, accounts int
	}{
		{"over the limit", padded(maxFixtureRequestBodyBytes + 1), http.StatusRequestEntityTooLarge, 0},
		{"at the limit", padded(maxFixtureRequestBodyBytes), http.StatusOK, 1},
		{"other data after the document", append(bytes.Clone(doc), "not json"...), http.StatusOK, 1},
	} {
		for _, public := range []bool{false, true} {
			for _, known := range []bool{true, false} {
				target := stockFixtureOrg()
				s := New(&target)
				s.PublicDemo = public
				rec := postFixture(s, "merge", c.body, known)
				if got := len(s.Org.Objects["Account"].Records); rec.Code != c.status || got != c.accounts {
					t.Errorf("%s, public %t, known length %t: %d %.200s, %d accounts", c.name, public, known, rec.Code, rec.Body, got)
				}
			}
		}
	}
}

// The file holds GET /glade/fixture of the published v0.4.3 Linux server: its
// stock org, with that release's permission rows, plus three accounts.
func TestFixtureImportsV043Export(t *testing.T) {
	file, err := os.Open("../storage/testdata/v0.4.3_fixture_export.json.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	unzipped, err := gzip.NewReader(file)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(unzipped)
	if err != nil {
		t.Fatal(err)
	}
	export, err := storage.ReadFixture(bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for _, public := range []bool{false, true} {
		for _, mode := range []string{"merge", "replace"} {
			target := stockFixtureOrg()
			s := New(&target)
			s.PublicDemo = public
			if rec := postFixture(s, mode, body, true); rec.Code != http.StatusOK {
				t.Fatalf("public %t, %s: %d %.500s", public, mode, rec.Code, rec.Body)
			}
			checked := map[string]int{}
			for _, object := range export.Objects {
				switch object.Name {
				case "Account", "PermissionSet", "PermissionSetAssignment", "ObjectPermissions", "FieldPermissions":
				default:
					continue
				}
				for _, record := range object.Records {
					if _, ok := s.Org.Objects[object.Name].Records[record.ID]; !ok {
						t.Fatalf("public %t, %s: %s %s was not imported", public, mode, object.Name, record.ID)
					}
					checked[object.Name]++
				}
			}
			if len(checked) != 5 || checked["Account"] != 3 {
				t.Fatalf("export rows checked: %v", checked)
			}
		}
	}
}

func postFixture(s *Server, mode string, body []byte, knownLength bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, serverTestDataPath+"/glade/fixture?mode="+mode, bytes.NewReader(body))
	if !knownLength {
		req.ContentLength = -1
		req.Body = io.NopCloser(bytes.NewReader(body))
	}
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}

// The larger limit belongs to the fixture import alone.
func TestFixtureLimitLeavesOtherRoutesAlone(t *testing.T) {
	padding := strings.Repeat("x", maxLocalRequestBodyBytes+1)
	for _, path := range []string{"/glade/reset", "/composite", "/composite/batch", "/glade/db-manager/objects/Account/records", "/ui-api/records"} {
		org := testOrg()
		body, _ := json.Marshal(map[string]string{"padding": padding})
		rec := httptest.NewRecorder()
		New(&org).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, serverTestDataPath+path, bytes.NewReader(body)))
		if rec.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("%s: %d %.200s, want 413", path, rec.Code, rec.Body)
		}
	}
}
