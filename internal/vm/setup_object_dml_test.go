package vm

import (
	"errors"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestSetupObjectPartialInsertCPUGovernor(t *testing.T) {
	const refusedRows = 2000
	for _, tc := range []struct {
		name         string
		cpuCap       int
		wantAccounts int
	}{
		{name: "over CPU cap", cpuCap: 3, wantAccounts: 0},
		{name: "within CPU cap", cpuCap: 4, wantAccounts: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			org := testDataOrg()
			org.APIVersion = "62.0"
			storage.EnsureStandardObject(&org, "ChatterExtension")
			machine := New(nil)
			machine.SetOrg(&org)
			machine.SetToolingExecuteAnonymous(true)
			machine.currentMethod.APIVersion = org.APIVersion
			caps := defaultLimitCaps()
			caps.CPUTimeMS = tc.cpuCap
			machine.SetLimitCaps(caps)
			machine.SetLimitMode(LimitModeStrict)

			records := make([]Value, refusedRows+1)
			records[0] = Object("Account")
			records[0].Fields["Name"] = String("Governor probe")
			for i := 1; i < len(records); i++ {
				records[i] = Object("ChatterExtension")
			}

			_, err := machine.executeDatabaseDML("insert", []Value{List(records...), Bool(false)}, &Result{})
			if tc.wantAccounts == 0 {
				var limit *RuntimeError
				if !errors.As(err, &limit) || limit.Type != "System.LimitException" {
					t.Errorf("want a CPU limit exception, got %v", err)
				}
			} else if err != nil {
				t.Errorf("mixed insert within CPU cap: %v", err)
			}
			if machine.limits.DMLStatements != 1 || machine.limits.DMLRows != len(records) {
				t.Errorf("charged %d statements and %d rows, want 1 statement and %d rows",
					machine.limits.DMLStatements, machine.limits.DMLRows, len(records))
			}
			// The statement finishes the first millisecond and uses one more.
			if got, want := machine.cpuBudgetUsed, len(records)+2*cpuBudgetUnitsPerMillisecond; got != want {
				t.Errorf("charged %d CPU-budget units, want %d", got, want)
			}
			if got := len(org.Objects["Account"].Records); got != tc.wantAccounts {
				t.Errorf("saved %d Accounts, want %d", got, tc.wantAccounts)
			}
		})
	}
}

func TestSetupInsertRowRefusalClassification(t *testing.T) {
	org := testDataOrg()
	org.APIVersion = "62.0"
	for _, name := range []string{"ChatterExtension", "EmailServicesFunction", "AuthProvider", "Profile"} {
		storage.EnsureStandardObject(&org, name)
	}
	machine := New(nil)
	machine.SetOrg(&org)
	rows := func(names ...string) Value {
		values := make([]Value, len(names))
		for i, name := range names {
			values[i] = Object(name)
		}
		return List(values...)
	}
	for _, tc := range []struct {
		name          string
		api           string
		op            string
		records       Value
		allOrNone     bool
		wantRefused   []string // per row: the refused object, or ""
		wantRemaining int
		wantMessage   string // setupObjectDMLRefusal message when the row path does not apply
		wantRaises    bool
	}{
		{name: "mixed list", api: "62.0", op: "insert", records: rows("Account", "ChatterExtension", "Account", "AuthProvider"),
			wantRefused: []string{"", "ChatterExtension", "", "AuthProvider"}, wantRemaining: 2},
		{name: "refused rows only", api: "62.0", op: "insert", records: rows("EmailServicesFunction", "ChatterExtension"),
			wantRefused: []string{"EmailServicesFunction", "ChatterExtension"}},
		{name: "ordinary list", api: "62.0", op: "insert", records: rows("Account", "Account")},
		{name: "every setup object fails its own row", api: "62.0", op: "insert", records: rows("ChatterExtension", "Account", "Profile"),
			wantRefused: []string{"ChatterExtension", "", "Profile"}, wantRemaining: 1},
		{name: "update list keeps the list refusal", api: "62.0", op: "update", records: rows("Account", "Profile"),
			wantMessage: "DML not allowed on Profile"},
		{name: "all or none", api: "62.0", op: "insert", records: rows("Account", "ChatterExtension"), allOrNone: true,
			wantMessage: "DML not allowed on ChatterExtension", wantRaises: true},
		{name: "scalar before API 67", api: "66.0", op: "insert", records: Object("AuthProvider"),
			wantMessage: "DML not allowed on AuthProvider", wantRaises: true},
		{name: "scalar from API 67", api: "67.0", op: "insert", records: Object("AuthProvider"),
			wantMessage: "DML not allowed on AuthProvider"},
		{name: "insert-only refusals leave updates alone", api: "62.0", op: "update", records: rows("Account", "ChatterExtension")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine.currentMethod.APIVersion = tc.api
			refusals, remaining := machine.setupInsertRowRefusals(tc.op, tc.records, tc.allOrNone, false, "SYSTEM_MODE")
			if len(refusals) != len(tc.wantRefused) || remaining != tc.wantRemaining {
				t.Fatalf("row refusals = %+v remaining %d, want %v remaining %d", refusals, remaining, tc.wantRefused, tc.wantRemaining)
			}
			for i, object := range tc.wantRefused {
				want := ""
				if object != "" {
					want = "DML not allowed on " + object
				}
				if refusals[i].Error != want || (want != "" && refusals[i].StatusCode != "CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY") {
					t.Errorf("row %d refusal = %+v, want %q", i, refusals[i], want)
				}
			}
			if refusals != nil {
				kept := setupInsertRowsRemaining(tc.records, refusals)
				if len(kept.Coll.GetList()) != tc.wantRemaining || kept.Ref != 0 {
					t.Errorf("remaining rows = %d (ref %d), want %d detached rows", len(kept.Coll.GetList()), kept.Ref, tc.wantRemaining)
				}
				return
			}
			failures, err := machine.setupObjectDMLRefusal(tc.op, tc.records, tc.allOrNone, false, machine.defaultAccessLevelMode())
			message := ""
			partialRow := len(failures) > 0
			if err != nil {
				message = err.Error()
			} else if partialRow {
				message = failures[0].Error
			}
			if message != tc.wantMessage || (err != nil) != tc.wantRaises || partialRow != (tc.wantMessage != "" && !tc.wantRaises) {
				t.Errorf("list refusal = %q partial %v err %v, want %q raises %v", message, partialRow, err, tc.wantMessage, tc.wantRaises)
			}
		})
	}
}

// NATIVE setup_insert_row_refusal/org.tsv:99,105,109 and :122,128,132.
// The saved and anonymous default-mode rows bracket the same API 52/53
// boundary as the explicit user-mode insert in PIUserW-istest.
func TestProfilePartialInsertRefusalMessageByAPIModeAndRoute(t *testing.T) {
	const short = "DML not allowed on Profile"
	const long = "DML operation INSERT not allowed on Profile"
	for _, tc := range []struct {
		api, mode string
		anonymous bool
		want      string
	}{
		{"52.0", "USER_MODE", false, long},
		{"52.0", "SYSTEM_MODE", false, short},
		{"52.0", "SYSTEM_MODE", true, long},
		{"53.0", "USER_MODE", false, short},
		{"53.0", "SYSTEM_MODE", false, short},
		{"53.0", "SYSTEM_MODE", true, short},
	} {
		machine := New(nil)
		machine.currentMethod.APIVersion = tc.api
		if tc.anonymous {
			machine.SetToolingExecuteAnonymous(true)
		} else {
			machine.EnableTestContext()
		}
		msg, refused := machine.setupInsertRowDMLMessage("Profile", tc.mode)
		if !refused || msg != tc.want {
			t.Errorf("API %s %s anonymous=%v: refused=%v message=%q, want %q", tc.api, tc.mode, tc.anonymous, refused, msg, tc.want)
		}
	}
}

func TestBusinessHoursInsertDMLRefusal(t *testing.T) {
	const businessHours = `SObject hours = BusinessHours.SObjectType.newSObject(null, true);`
	const expectedMessage = "DML not allowed on BusinessHours"
	for _, api := range []string{"62.0", "67.0", "68.0"} {
		for _, scenario := range []struct {
			name   string
			source string
		}{
			{"scalar", `
Boolean refused = false;
try { Database.insert(hours, false); } catch (TypeException ex) {
	refused = true;
	System.assertEquals('` + expectedMessage + `', ex.getMessage());
}
System.assert(refused);
`},
			{"partial_list", `
Account first = new Account(Name='First');
Account last = new Account(Name='Last');
List<Database.SaveResult> results = Database.insert(new List<SObject>{first, hours, last}, false);
System.assertEquals(3, results.size());
System.assertEquals(first.Id, results[0].getId());
System.assert(results[0].isSuccess());
System.assertEquals(null, results[1].getId());
System.assert(!results[1].isSuccess());
System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY', String.valueOf(results[1].getErrors()[0].getStatusCode()));
System.assertEquals('` + expectedMessage + `', results[1].getErrors()[0].getMessage());
System.assertEquals(last.Id, results[2].getId());
System.assert(results[2].isSuccess());
`},
			{"partial_list_before_channel", `
List<Database.SaveResult> results = Database.insert(new List<SObject>{hours}, false);
System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY', String.valueOf(results[0].getErrors()[0].getStatusCode()));
MessagingChannel channel = new MessagingChannel(DeveloperName='Synthetic', MasterLabel='Synthetic',
	MessageType='Text', MessagingPlatformKey='Synthetic');
insert channel;
System.assertNotEquals(null, channel.Id);
`},
		} {
			t.Run(api+"/"+scenario.name, func(t *testing.T) {
				org := storage.NewOrgState()
				org.APIVersion = api
				storage.ApplyOrgShape(&org, []string{"LiveMessageEnabled"})
				for _, object := range []string{"Account", "BusinessHours", "MessagingChannel"} {
					storage.EnsureStandardObject(&org, object)
				}
				machine := New(nil)
				machine.SetOrg(&org)
				program, err := CompileAnonymousWithOptions(businessHours+scenario.source, CompileOptions{APIVersion: api})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := machine.Execute(program); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
