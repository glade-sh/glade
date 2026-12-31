package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// Salesforce adds a number for its support to some errors of a flow over REST.
var salesforceErrorNumber = regexp.MustCompile(` Error ID: -?\d+-\d+ \(-?\d+\)`)

// A collection whose second record gets a value that its field cannot hold, from a flow
// before or after the save or from a workflow: who is refused, with which text, and what
// is stored. The rows of Apex are in apextest (TestStoredValueFormsNativeConformance).
// NATIVE save_ends_values/rest-org.tsv 50.0 62.0.
func TestStoredValueChecksOverRESTNativeConformance(t *testing.T) {
	const capture = "../apextest/testdata/conformance/save_ends_values"
	table, err := os.ReadFile(capture + "/rest-org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(filepath.Join(root, "force-app"), os.DirFS(capture+"/force-app")); err != nil {
		t.Fatal(err)
	}
	if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(path, ".cls") {
			return os.Remove(path) // The Apex of the other rows.
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sfdx-project.json"), []byte(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"62.0"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s := observationProjectServer(t, root)
	send := func(method, api, body string) (int, []collectionRow) {
		request := httptest.NewRequest(method, "/services/data/v"+api+"/composite/sobjects", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		s.ServeHTTP(response, request)
		var rows []collectionRow
		if err := json.Unmarshal(response.Body.Bytes(), &rows); err != nil {
			t.Fatalf("%s: %d %s", body[:60], response.Code, response.Body)
		}
		return response.Code, rows
	}
	texts := ""
	for i, letter := range []string{"x", "y", "x", "y", "x"} {
		texts += fmt.Sprintf(`"B%d__c":%q,`, i+1, strings.Repeat(letter, 250))
	}
	record := func(fields string) string {
		return `{"attributes":{"type":"SvRow__c"},` + fields + `}`
	}
	full := func(mode string) string {
		return record(texts + `"N__c":123456.789,` + mode + `"Name":"c"`)
	}
	long := regexp.MustCompile(`(x{250}|y{250})+`)
	answer := func(code int, rows []collectionRow) string {
		parts := make([]string, len(rows))
		for i, row := range rows {
			parts[i] = "ok"
			if !row.Success {
				var errors []string
				for _, e := range row.Errors {
					fields := strings.ReplaceAll(fmt.Sprintf("%q", e.Fields), `"`, "'")
					errors = append(errors, e.StatusCode+` "`+long.ReplaceAllString(e.Message, "<long>")+`" `+strings.ReplaceAll(fields, "' '", "', '"))
				}
				parts[i] = strings.Join(errors, " + ")
				if row.ID != "" {
					parts[i] += " id"
				}
			}
		}
		return fmt.Sprintf("HTTP %d %s", code, strings.Join(parts, " / "))
	}
	stored := func(id string) string {
		_, row, _ := storage.LookupRecordByID(s.Org.Objects["SvRow__c"].Records, storage.ID(id))
		var fields []string
		for _, name := range []string{"Short__c", "Num__c", "Pick__c", "Multi__c", "Other__c"} {
			value, found := row.GetField(name)
			switch {
			case !found || value.Kind == storage.ValueNull:
			case value.Kind == storage.ValueDecimal:
				text := value.Decimal
				if !strings.Contains(text, ".") {
					text += ".0"
				}
				fields = append(fields, strings.TrimSuffix(name, "__c")+"="+text)
			case len(value.String) > 60:
				fields = append(fields, fmt.Sprintf("%s=%d", strings.TrimSuffix(name, "__c"), len(value.String)))
			default:
				fields = append(fields, strings.TrimSuffix(name, "__c")+"="+value.String)
			}
		}
		if len(fields) == 0 {
			return "nothing"
		}
		return strings.Join(fields, " ")
	}
	seen := 0
	for _, line := range strings.Split(strings.TrimSpace(string(table)), "\n")[1:] {
		row := strings.Split(line, "\t")
		name, api, want := strings.Split(row[0], "."), row[1], strings.ReplaceAll(row[5], `\n`, "\n")
		mode, all := `"Mode__c":"`+name[1]+`",`, name[3] == "all"
		got := ""
		if name[2] == "insert" {
			got = answer(send("POST", api, fmt.Sprintf(`{"allOrNone":%t,"records":[%s,%s,%s]}`, all, full(""), full(mode), full(""))))
		} else {
			_, saved := send("POST", "62.0", fmt.Sprintf(`{"allOrNone":true,"records":[%s,%s,%s]}`, full(""), full(""), full("")))
			change := func(i int, field string) string { return record(fmt.Sprintf(`"id":%q,%s`, saved[i].ID, field)) }
			got = answer(send("PATCH", api, fmt.Sprintf(`{"allOrNone":%t,"records":[%s,%s,%s]}`, all, change(0, `"Other__c":"n"`), change(1, strings.TrimSuffix(mode, ",")), change(2, `"Other__c":"n"`))))
			got += " | stored " + stored(saved[0].ID) + " ; " + stored(saved[1].ID) + " ; " + stored(saved[2].ID)
		}
		if want = salesforceErrorNumber.ReplaceAllString(want, ""); got != want {
			t.Errorf("%s %s:\nnative %s\nGlade  %s", row[0], api, want, got)
		}
		seen++
	}
	if seen != 88 {
		t.Errorf("%d rows", seen)
	}
}

type collectionRow struct {
	ID      string `json:"id"`
	Success bool   `json:"success"`
	Errors  []struct {
		StatusCode string   `json:"statusCode"`
		Message    string   `json:"message"`
		Fields     []string `json:"fields"`
	} `json:"errors"`
}
