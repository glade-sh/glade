package apextest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestSavedLookupWriteAccessNative(t *testing.T) {
	testHistoricalLookupTraces(t, "write-access.tsv", []string{
		"ApexEmailNotification_UserId",
		"ApexTestResult_AsyncApexJobId",
		"ApexTestResult_QueueItemId",
		"ApexTestRunResult_AsyncApexJobId",
		"ApexTestRunResult_UserId",
		"TransactionSecurityPolicy_ExecutionUserId",
		"Account_ParentId",
	})
}

func TestSavedCompanyLookupNative(t *testing.T) {
	testHistoricalLookupTraces(t, "company-lookup.tsv", []string{"Account_DandbCompanyId", "Lead_DandbCompanyId"})
}

func TestSavedRequiredLookupInputsNative(t *testing.T) {
	testHistoricalLookupTraces(t, "required-inputs.tsv", []string{
		"PaymentLineInvoice_AssociatedAccountId",
		"PaymentLineInvoice_AssociatedPaymentLineId",
		"RefundLinePayment_AssociatedAccountId",
		"RefundLinePayment_AssociatedRefundLinePaymentId",
	})
}

func TestSavedLookupConstructorInputsNative(t *testing.T) {
	const fixture = "testdata/conformance/historical_lookup_debug"
	const class = "LookupConstructorInputs"
	classes := readVersionOracleClasses(t, fixture, class)
	rows := tier2NativeRows(t, fixture+"/constructor-inputs.tsv")
	if len(rows) != 19 {
		t.Fatalf("expected 19 constructor observations, got %d", len(rows))
	}
	for i, row := range rows {
		api := fmt.Sprintf("%d.0", 50+i)
		t.Run(api, func(t *testing.T) {
			var want []string
			if len(row) != 3 || row[0] != api || row[1] != "constructorDefaults" || json.Unmarshal([]byte(row[2]), &want) != nil || len(want) != 2 {
				t.Fatal("invalid native constructor observation")
			}
			got, problem := runTier2SavedProbe(t, api, classes, class, row[1])
			if problem != nil || !slices.Equal(got, want) {
				t.Fatalf("problem %v, debug %q, native %q", problem, got, want)
			}
		})
	}
}

// The saved_lookup_inputs constructor rows record these read-only defaults in
// native error order. Repeated inserts must retain the same ordered fields.
func TestSavedUserModeInsertDefaultFieldOrder(t *testing.T) {
	const class = "LoadedOrderProbe"
	const source = `
@IsTest private class LoadedOrderProbe {
    @IsTest static void probe() {
        Schema.SObjectType token = Schema.getGlobalDescribe().get('%s');
        for (Integer i = 0; i < 8; i++) {
            Database.SaveResult result = Database.insert(token.newSObject(null, true), false, AccessLevel.USER_MODE);
            System.debug('OBS|' + JSON.serialize(result.getErrors()[0].getFields()));
        }
    }
}`
	for _, tc := range []struct {
		api, object, fields string
	}{
		{"62.0", "ContentVersion", `["NegativeRatingCount","ContentSize","IsLatest","PositiveRatingCount","RatingCount","PublishStatus"]`},
		{"67.0", "User", `["HasUserVerifiedPhone","HasUserVerifiedEmail","IsExtIndicatorVisible","IsProfilePhotoActive"]`},
	} {
		t.Run(tc.object, func(t *testing.T) {
			classes := map[string]string{class: fmt.Sprintf(source, tc.object)}
			debug, problem := runTier2SavedProbe(t, tc.api, classes, class, "probe")
			if problem != nil || len(debug) != 8 {
				t.Fatalf("problem %v, got %d observations, want 8", problem, len(debug))
			}
			for _, line := range debug {
				compareTier2DebugJSON(t, line, "OBS|"+tc.fields)
			}
		})
	}
}

func TestSavedAppointmentTopicLookupNative(t *testing.T) {
	testHistoricalLookupTraces(t, "appointment-topic.tsv", []string{
		"AppointmentTopicTimeSlot_WorkTypeGroupId",
		"AppointmentTopicTimeSlot_WorkTypeId",
	})
}

func testHistoricalLookupTraces(t *testing.T, nativeFile string, methods []string, sourceAPIs ...int) {
	t.Helper()
	const fixture = "testdata/conformance/historical_lookup_debug"
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	helper := read("LookupVersionXX.cls.in")
	lines := strings.Split(strings.TrimSpace(read(nativeFile)), "\n")
	if lines[0] != "method\tfirst_api\tlast_api\toutcome\tdebug" {
		t.Fatal("invalid native header")
	}
	traces := make(map[int]map[string][]string)
	for i, line := range lines[1:] {
		cells := strings.SplitN(line, "\t", 5)
		if len(cells) != 5 || !slices.Contains(methods, cells[0]) || cells[3] != "Pass" {
			t.Fatalf("unexpected native outcome on line %d", i+2)
		}
		var events [][]string
		first, errFirst := strconv.Atoi(strings.TrimSuffix(cells[1], ".0"))
		last, errLast := strconv.Atoi(strings.TrimSuffix(cells[2], ".0"))
		if errFirst != nil || errLast != nil || first < 50 || last > 68 || last < first || json.Unmarshal([]byte(cells[4]), &events) != nil || len(events) == 0 {
			t.Fatalf("invalid native trace on line %d", i+2)
		}
		var debug []string
		for _, e := range events {
			if len(e) != 2 {
				t.Fatalf("invalid debug entry on line %d", i+2)
			}
			debug = append(debug, e[0]+"|"+e[1])
		}
		for api := first; api <= last; api++ {
			if traces[api] == nil {
				traces[api] = make(map[string][]string)
			}
			if _, duplicate := traces[api][cells[0]]; duplicate {
				t.Fatalf("duplicate native trace on line %d", i+2)
			}
			traces[api][cells[0]] = debug
		}
	}
	for api := 50; api <= 68; api++ {
		if len(sourceAPIs) > 0 && !slices.Contains(sourceAPIs, api) {
			continue
		}
		t.Run(strconv.Itoa(api), func(t *testing.T) {
			expected := traces[api]
			if len(expected) != len(methods) {
				t.Fatal("incomplete native lookup roster")
			}
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), "{\"packageDirectories\":[{\"path\":\"force-app\",\"default\":true}],\"sourceApiVersion\":\"68.0\"}")
			writeFile(t, filepath.Join(root, "config/project-scratch-def.json"), "{\"edition\":\"Developer\"}")
			dir := filepath.Join(root, "force-app/main/default/classes")
			meta := fmt.Sprintf("<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>%d.0</apiVersion><status>Active</status></ApexClass>", api)
			write := func(name, body string) {
				f := filepath.Join(dir, name+".cls")
				writeFile(t, f, body)
				writeFile(t, f+"-meta.xml", meta)
			}
			version := fmt.Sprintf("LookupVersion%d", api)
			write(version, strings.ReplaceAll(helper, "LookupVersionXX", version))
			var observer strings.Builder
			observer.WriteString("@isTest private class LookupObserver {\n")
			for _, method := range methods {
				object, field, _ := strings.Cut(method, "_")
				fmt.Fprintf(&observer, "@isTest static void %s() { %s.probe('%s','%s'); }\n", method, version, object, field)
			}
			observer.WriteString("}")
			write("LookupObserver", observer.String())
			results := Run(loadTestIndex(t, root), Options{NoDiskCache: true, Parallelism: 1, debugSink: func(class, method string, actual []string) {
				if want, ok := expected[method]; !ok || class != "LookupObserver" || !slices.Equal(actual, want) {
					t.Errorf("%s: got %q, native %q", method, actual, want)
				}
				delete(expected, method)
			}})
			passed := make(map[string]bool, len(methods))
			for _, suite := range results.Suites {
				for _, c := range suite.Cases {
					if c.Status != testreport.StatusPass || c.Problem != nil {
						t.Errorf("%s: expected native Pass, got %s", c.MethodName, c.Status)
					}
					if passed[c.MethodName] || !slices.Contains(methods, c.MethodName) {
						t.Errorf("unexpected method result: %s", c.MethodName)
					}
					passed[c.MethodName] = true
				}
			}
			if len(passed) != len(methods) {
				t.Errorf("expected %d native method outcomes, got %d", len(methods), len(passed))
			}
			if len(expected) != 0 {
				t.Fatalf("%d methods did not report a trace", len(expected))
			}
		})
	}
}
