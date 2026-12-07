package apextest

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexast"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/testreport"
	"github.com/glade-sh/glade/internal/vm"
)

const subqueryParentFamily = "subquery-parent-population"

func TestSubqueryParentPopulationNativeConformance(t *testing.T) {
	const probe = "VersionProbec67fee82dbc2.cls"
	const original = "anonfixture-955ca4e0fc6c0a6f40dc6994"
	const encoded = original + "-encoded"
	dir := filepath.Join("testdata", "conformance", subqueryParentFamily)
	var seen [19]bool
	for _, table := range []string{"org.tsv", "org-supplement.tsv"} {
		for _, row := range readVMCoreNativeTSV(t, dir, table)[1:] {
			id, api := row[0], row[1]
			major, err := strconv.Atoi(strings.TrimSuffix(api, ".0"))
			if err != nil || major < 50 || major > 68 || row[2] != "istest" || id != original && id != encoded {
				t.Fatalf("invalid native row %q", row)
			}
			if id == encoded {
				if seen[major-50] {
					t.Fatalf("duplicate encoded row for API %s", api)
				}
				seen[major-50] = true
			}
			var observations []vmCoreNativeObservation
			if err := json.Unmarshal([]byte(row[3]), &observations); err != nil || len(observations) != 1 || len(observations[0].Debug) != 1 {
				t.Fatalf("invalid native observation %q: %v", row, err)
			}
			t.Run(id+"/"+api, func(t *testing.T) {
				source := readFixtureFile(t, filepath.Join(dir, id, probe))
				runVMCoreSavedTestWithDebug(t, probe, []byte(source), nil, api, observations[0],
					func(want, got []string) bool {
						return maps.Equal(subqueryParentFields(t, want, id == encoded), subqueryParentFields(t, got, id == encoded))
					})
			})
		}
	}
	if slices.Contains(seen[:], false) {
		t.Fatal("incomplete saved native API coverage")
	}
}

func subqueryParentFields(t *testing.T, debug []string, encoded bool) map[string]bool {
	t.Helper()
	if len(debug) != 1 {
		t.Fatalf("expected one populated-field observation, got %q", debug)
	}
	line := html.UnescapeString(debug[0])
	if encoded {
		decoded, err := base64.StdEncoding.DecodeString(line)
		if err != nil {
			t.Fatal(err)
		}
		line = string(decoded)
	}
	fields, ok := strings.CutPrefix(line, "C11CAPTURE|")
	var result map[string]bool
	if err := json.Unmarshal([]byte(fields), &result); !ok || err != nil || len(result) != 4 {
		t.Fatalf("invalid native field map %q: %v", line, err)
	}
	return result
}

func TestSubqueryParentStaleSaveNativeConformance(t *testing.T) {
	for _, fixture := range []struct {
		family, class string
		apis          []string
	}{
		{"stale-child-update", "StaleChildUpdateTest.cls", []string{"68.0"}},
		{"stale-child-alias", "StaleChildAliasTest.cls", []string{"67.0", "68.0"}},
	} {
		source := readFixtureFile(t, filepath.Join("testdata", "conformance", subqueryParentFamily, fixture.family, fixture.class))
		for _, api := range fixture.apis {
			for _, route := range []string{"istest", "anonymous"} {
				t.Run(fixture.family+"/"+api+"/"+route, func(t *testing.T) {
					runSubqueryParentProbe(t, fixture.class, source, api, route, "probe", nil)
				})
				t.Run(fixture.family+"/write-observation/"+api+"/"+route, func(t *testing.T) {
					// Exercise the write even if a separate read observation fails.
					writeOnly := strings.NewReplacer(
						"System.assertEquals(true, projected);", "",
						"System.assertEquals('Web', stale.get('accountid'));", "",
						"System.assertEquals('Web', stale.get('AccountId'));", "",
					).Replace(source)
					runSubqueryParentProbe(t, fixture.class, writeOnly, api, route, "probe", nil)
				})
				if fixture.family == "stale-child-update" {
					t.Run("explicit-child-lookup/"+api+"/"+route, func(t *testing.T) {
						explicit := strings.Replace(source, "update snapshot;", "snapshot.AccountId = a.Id; update snapshot;", 1)
						runSubqueryParentProbe(t, fixture.class, explicit, api, route, "probe", nil)
					})
				}
			}
		}
	}
}

func TestSubqueryParentLabelAliasNativeConformance(t *testing.T) {
	dir := filepath.Join("testdata", "conformance", subqueryParentFamily)
	rows := readVMCoreNativeTSV(t, filepath.Join(dir, "exact-child-alias"), "org.tsv")
	const wantRows = 36 + 14*12 // Existing observations and all case/route pairs at each added API.
	if len(rows) != 1+wantRows {
		t.Fatalf("exact-child-alias native rows=%d, want %d", len(rows)-1, wantRows)
	}
	for _, row := range rows[1:] {
		id, api, route, native := row[0], row[1], row[2], row[3]
		t.Run(id+"/"+api+"/"+route, func(t *testing.T) {
			alias, mode := "AccountId", " WITH USER_MODE"
			switch id {
			case "lowercase-user-mode":
				alias = "accountid"
			case "distinct-alias-user-mode":
				alias = "PickLabel"
			case "exact-case-default-mode", "exact-case-default-mode-apex-catch":
				mode = ""
			case "exact-case-user-mode", "exact-case-user-mode-select-only", "exact-case-user-mode-apex-catch":
			default:
				t.Fatalf("unexpected native case %q", id)
			}
			body := fmt.Sprintf(
				"Account row = [SELECT Id, (SELECT Id, toLabel(LeadSource) %s FROM Contacts) FROM Account WHERE Id = :parent.Id%s];\n", alias, mode)
			if strings.HasSuffix(id, "-select-only") || strings.HasSuffix(id, "-apex-catch") {
				body += "System.assertEquals(1, row.Contacts.size());\n"
			}
			if strings.HasSuffix(id, "-apex-catch") {
				body = "try {\n" + body + "} catch (Exception e) { System.assert(false, 'Reached Apex catch'); }"
			}
			var fault string
			switch native {
			case "UNKNOWN_EXCEPTION":
				fault = "Internal Salesforce Error"
			case "Internal Salesforce Error":
				fault = native
			case "Web":
				body += fmt.Sprintf("System.assertEquals('Web', row.Contacts[0].get('%s'));", alias)
			default:
				t.Fatalf("unexpected native observation %q", native)
			}
			const setup = "Account parent = new Account(Name='Parent'); insert parent;\n" +
				"insert new Contact(LastName='Child', LeadSource='Web', AccountId=parent.Id);\n"
			runSubqueryParentObservation(t, "ChildLabelAliasTest.cls", subqueryAliasClass("ChildLabelAliasTest", setup+body), api, route, "probe", nil, fault)
		})
	}

	const fixture = "ChildParentAliasProbeTest.cls"
	source := readFixtureFile(t, filepath.Join(dir, fixture))
	for _, row := range readVMCoreNativeTSV(t, filepath.Join(dir, "mixed-child-alias"), "org.tsv")[1:] {
		id, api, route := row[0], row[1], row[2]
		probe := source
		switch id {
		case "opportunity-exact", "opportunity-exact-apex-catch":
			t.Run(id+"/"+api+"/"+route, func(t *testing.T) {
				const fault = "Internal Salesforce Error"
				native := row[3]
				if route == "istest" && native != fault || route == "anonymous" && native != "HTTP 500 UNKNOWN_EXCEPTION" {
					t.Fatalf("unexpected exact Opportunity native outcome %q", row)
				}
				before, query, ok := strings.Cut(source, "        Account found = ")
				if !ok {
					t.Fatal("missing Opportunity query")
				}
				query, _, _ = strings.Cut(query, "\n")
				statement := "Account found = " + strings.Replace(query, "aCcOuNtId", "AccountId", 1)
				if id == "opportunity-exact-apex-catch" {
					statement = "try {\n" + statement + "\n} catch (Exception e) { System.assert(false, 'Reached Apex catch'); }"
				}
				exact := before + statement + "\nSystem.assert(false, 'Query returned');\n}}"
				runSubqueryParentObservation(t, fixture, exact, api, route, "mixed", nil, fault)
			})
			continue
		case "opportunity-mixed":
		case "opportunity-mixed-reversed":
			probe = strings.Replace(source, "Id, toLabel(StageName) aCcOuNtId", "toLabel(StageName) aCcOuNtId, Id", 1)
			if probe == source {
				t.Fatal("missing mixed-case projection to reverse")
			}
			probe = strings.Replace(probe, "Opportunity child = found.Opportunities[0];",
				"Opportunity child = found.Opportunities[0];\n"+
					"System.assertEquals('Opportunity:{AccountId=' + parentId + ', Id=' + child.Id + ', aCcOuNtId=Prospecting}', String.valueOf(child));", 1)
		default:
			t.Fatalf("unexpected mixed-case native case %q", id)
		}
		var observations []vmCoreNativeObservation
		if err := json.Unmarshal([]byte(row[3]), &observations); err != nil || len(observations) != 1 {
			t.Fatalf("invalid mixed-case native observation: %q, %v", row, err)
		}
		t.Run(id+"/"+api+"/"+route, func(t *testing.T) {
			runSubqueryParentProbe(t, fixture, probe, api, route, observations[0].Method, observations[0].Debug)
		})
	}

	for _, route := range []string{"istest", "anonymous"} {
		t.Run("opportunity-omitted/61.0/"+route, func(t *testing.T) {
			omitted := strings.Replace(source, ", toLabel(StageName) aCcOuNtId", "", 1)
			omitted = omitted[:strings.Index(omitted, "System.debug(")] +
				"System.assertEquals(parentId, populated.get('AccountId'));\n}}"
			runSubqueryParentProbe(t, fixture, omitted, "61.0", route, "mixed", nil)
		})
	}
}

func subqueryAliasClass(name, body string) string {
	return "@IsTest private class " + name + " { @IsTest static void probe() {\n" + body + "\n}}"
}

func runSubqueryParentProbe(t *testing.T, fixture, source, api, route, method string, debug []string) {
	t.Helper()
	runSubqueryParentObservation(t, fixture, source, api, route, method, debug, "")
}

func runSubqueryParentObservation(t *testing.T, fixture, source, api, route, method string, debug []string, fault string) {
	t.Helper()
	switch route {
	case "istest":
		want := vmCoreNativeObservation{Status: testreport.StatusPass, Method: method, Debug: debug}
		if fault != "" {
			want.Status, want.ExceptionType, want.Message = testreport.StatusFail, "RuntimeError", fault
		}
		runVMCoreSavedTest(t, fixture, []byte(source), nil, api, want)
	case "anonymous":
		file := apexast.ParseSource(fixture, source)
		if len(file.Declarations) != 1 || len(file.Declarations[0].Members) != 1 || file.Declarations[0].Members[0].Name != method {
			t.Fatalf("expected one %s method in %s", method, fixture)
		}
		body, err := extractMethodBody(source, file.Declarations[0].Members[0].BodyRange)
		if err != nil {
			t.Fatal(err)
		}
		program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		org := storage.NewOrgState()
		org.APIVersion = api
		for _, object := range []string{"Account", "Contact", "Opportunity"} {
			storage.EnsureStandardObject(&org, object)
		}
		machine := vm.New(nil)
		machine.SetOrg(&org)
		result, err := machine.Execute(program)
		if fault != "" {
			var runtimeErr *vm.RuntimeError
			if !errors.As(err, &runtimeErr) || !runtimeErr.PlatformFault || runtimeErr.ExceptionMessage() != fault {
				t.Fatalf("expected platform fault %q, got %v", fault, err)
			}
			if !runtimeErr.ExactChildAliasFault() {
				t.Fatal("expected a Tooling Execute Anonymous UNKNOWN_EXCEPTION")
			}
		} else if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(result.Debug, debug) {
			t.Fatalf("native debug %q; Glade debug %q", debug, result.Debug)
		}
	default:
		t.Fatalf("unexpected native route %q", route)
	}
}
