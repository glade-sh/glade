package server

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

// A JSON number has no decimal places of its own. A Bulk query and a serialized
// record answer 10.0 and 3.50 as in 0.5.5, with a trigger and without one. The
// numbers of a Bulk cell and of Apex keep their places, also as in 0.5.5.
func TestSentPlacesOfNumbers(t *testing.T) {
	for _, trigger := range []bool{false, true} {
		s, org := numberFormServer(t, false)
		if !trigger {
			s.runtime = nil
		}
		for name, number := range map[string]string{"A": "10.0", "B": "3.50", "C": "7", "D": "1e1"} {
			if got := sendAccount(s, "POST", "sobjects/Account", `{"Name":"`+name+`","Num__c":`+number+`}`); !strings.Contains(got, "success") {
				t.Fatal(got)
			}
		}
		stored := map[string]storage.Value{}
		for _, row := range org.Objects["Account"].Records {
			stored[row.Fields["Name"].String] = row.Fields["Num__c"]
		}
		const query = "SELECT Name, Num__c FROM Account ORDER BY Name"
		const base = "/services/data/v62.0"
		rec := fieldServiceRouteRequest(s, http.MethodPost, base+"/jobs/query", "application/json", `{"operation":"query","query":"`+query+`"}`)
		_, job, _ := strings.Cut(rec.Body.String(), `"id":"`)
		job, _, _ = strings.Cut(job, `"`)
		csv := fieldServiceRouteRequest(s, http.MethodGet, base+"/jobs/query/"+job+"/results", "", "").Body.String()
		if want := "\"A\",\"10\"\n\"B\",\"3.5\"\n\"C\",\"7\"\n\"D\",\"10\"\n"; !strings.HasSuffix(csv, want) {
			t.Errorf("trigger=%t: Bulk query %q, want %q, stored %+v", trigger, csv, want, stored)
		}
		if got := sendAccount(s, "GET", "query?q="+url.QueryEscape(query), ""); strings.Count(got, `"Num__c":10.0`) != 2 || !strings.Contains(got, `"Num__c":3.5,`) || !strings.Contains(got, `"Num__c":7.0`) {
			t.Errorf("trigger=%t: REST query %s", trigger, got)
		}
	}
}
