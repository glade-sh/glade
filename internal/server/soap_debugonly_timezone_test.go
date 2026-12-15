package server

import (
	"os"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSOAPApexDebugOnlyExecutionUserTimeZoneNativeConformance(t *testing.T) {
	rows, err := os.ReadFile("testdata/soap_debugonly/timezone/org.tsv")
	if err != nil {
		t.Fatal(err)
	}
	header, body, _ := strings.Cut(strings.TrimSpace(string(rows)), "\n")
	lines := strings.Split(body, "\n")
	if header != "api|route|zone|display|offset" || len(lines) != 16 {
		t.Fatal("invalid SOAP USER_INFO native table")
	}
	for _, row := range lines {
		fields := strings.Split(row, "|")
		if len(fields) != 5 || fields[1] != "anonymous" {
			t.Fatalf("invalid SOAP USER_INFO row %q", row)
		}
		t.Run(fields[0]+"/"+fields[2], func(t *testing.T) {
			checkSOAPApexDebugOnlyTimeZone(t, fields[0], fields[2], fields[3], fields[4])
		})
	}
	t.Run("uncaptured version", func(t *testing.T) {
		checkSOAPApexDebugOnlyTimeZone(t, "61.0", "America/Toronto", "Greenwich Mean Time (GMT)", "GMT+00:00")
	})
	for _, zone := range []string{"", "Unknown/Zone"} {
		t.Run("fallback/"+zone, func(t *testing.T) {
			checkSOAPApexDebugOnlyTimeZone(t, "67.0", zone, "Greenwich Mean Time (GMT)", "GMT+00:00")
		})
	}
}

func checkSOAPApexDebugOnlyTimeZone(t *testing.T, api, zone, display, offset string) {
	t.Helper()
	org := testOrg()
	user := storage.Record{
		Object: "User",
		ID:     storage.DefaultUserID,
		Fields: map[string]storage.Value{
			"Username":       storage.StringValue("time-zone@example.invalid"),
			"TimeZoneSidKey": storage.StringValue(zone),
		},
	}
	org.Objects["User"] = storage.ObjectState{
		Definition: storage.ObjectDefinition{APIName: "User", KeyPrefix: "005"},
		Records:    map[storage.ID]storage.Record{user.ID: user},
	}
	// synctest starts the HTTP request in January, with the captured winter offsets.
	synctest.Test(t, func(t *testing.T) {
		handler := New(&org)
		defer handler.Close()
		log := soapAnonymousDebugLog(t, handler, api, "DEBUGONLY", "System.debug(UserInfo.getTimeZone().getID());")
		if !strings.Contains(log, "|"+display+"|"+offset+"\n") {
			t.Errorf("SOAP USER_INFO is missing %q and %q", display, offset)
		}
	})
}
