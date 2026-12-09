package server

import (
	"encoding/csv"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/project"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/typesys"
)

func TestApexRestUpdateCountNativeConformance(t *testing.T) {
	fixture := filepath.Join("..", "apextest", "testdata", "conformance", "rest_status_update")
	paths := make(map[[2]string]string)
	for _, row := range readApexRestUpdateCountRows(t, filepath.Join(fixture, "cases.tsv")) {
		if strings.HasPrefix(row[0], "count-patch") {
			paths[[2]string{row[0], row[1]}] = "/services/apexrest" + row[4]
		}
	}
	rows := readApexRestUpdateCountRows(t, filepath.Join(fixture, "org.tsv"))
	for _, version := range []string{"62.0", "67.0", "68.0"} {
		t.Run(version, func(t *testing.T) {
			index := loadApexRestUpdateCountProject(t, filepath.Join(fixture, "project"), version)
			checked := 0
			for _, row := range rows {
				if row[1] != version || !strings.HasPrefix(row[0], "count-patch") {
					continue
				}
				path := paths[[2]string{row[0], version}]
				if path == "" {
					t.Fatalf("missing request path for %v", row)
				}
				checked++
				t.Run(row[0], func(t *testing.T) {
					org := testOrg()
					handler := New(&org)
					handler.SetProjectIndex(index)
					accounts := "/services/data/v" + version + "/sobjects/Account"
					request := func(method, path, body string) *httptest.ResponseRecorder {
						rec := httptest.NewRecorder()
						req := httptest.NewRequest(method, path, strings.NewReader(body))
						req.Header.Set("Content-Type", "application/json")
						handler.ServeHTTP(rec, req)
						return rec
					}
					ids := []*string{nil, nil, nil}
					for _, i := range []int{0, 2} {
						rec := request(http.MethodPost, accounts, `{"Name":"Status count example"}`)
						var result struct{ ID string }
						if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || rec.Code != http.StatusCreated || result.ID == "" {
							t.Fatalf("create Account: HTTP %d %s", rec.Code, rec.Body)
						}
						ids[i] = &result.ID
					}
					body, err := json.Marshal(ids)
					if err != nil {
						t.Fatal(err)
					}
					rec := request(http.MethodPatch, path, string(body))
					persisted := 0
					for _, i := range []int{0, 2} {
						record := request(http.MethodGet, accounts+"/"+*ids[i]+"?fields=Description", "")
						var account struct{ Description string }
						if err := json.Unmarshal(record.Body.Bytes(), &account); err != nil || record.Code != http.StatusOK {
							t.Fatalf("read Account: HTTP %d %s", record.Code, record.Body)
						}
						if account.Description == "Updated" {
							persisted++
						}
					}
					wantStatus, wantCount, wantPersisted := row[6], row[9], row[10]
					count := strings.TrimSpace(rec.Body.String())
					if strconv.Itoa(rec.Code) != wantStatus || count != wantCount || strconv.Itoa(persisted) != wantPersisted {
						t.Errorf("HTTP status, returned count, persisted count = %d, %s, %d; native = %s, %s, %s",
							rec.Code, count, persisted, wantStatus, wantCount, wantPersisted)
					}
				})
			}
			if checked != 3 {
				t.Fatalf("checked %d PATCH cases, want 3", checked)
			}
		})
	}
}

func readApexRestUpdateCountRows(t *testing.T, path string) [][]string {
	t.Helper()
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) < 2 {
		t.Fatalf("invalid capture table %s: %v", path, err)
	}
	return rows[1:]
}

func loadApexRestUpdateCountProject(t *testing.T, source, version string) typesys.Index {
	t.Helper()
	root := t.TempDir()
	if err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		writeServerTestFile(t, filepath.Join(root, rel), strings.NewReplacer("68.0", version, "__API__", version).Replace(string(data)))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	p, err := project.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	sch, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	return typesys.Build(p, sch)
}
