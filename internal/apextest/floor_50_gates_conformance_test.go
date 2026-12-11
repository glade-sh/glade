package apextest

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	diagnosticpkg "github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/sema"
)

// Native rows for the floor-50 census extension's first capture round:
// api50_51_gates (saved-class APIs 50.0/51.0) and api56_57_gates
// (56.0/57.0), istest route, one probe class per gate, the class saved at
// the API the row names (org-reported class_api on every row).
//
// Pair 50->51: every FIELDS() form rejects at compile below API 51.0 with
// "The SOQL FIELDS function is not supported in this version of the API";
// 51.0 admits FIELDS(STANDARD) and keeps rejecting the unbounded
// FIELDS(ALL)/FIELDS(CUSTOM) forms in Apex (the SOQL guide's
// bounded/unbounded table, unchanged through API 68). String.format's lone
// single quote opens a dropped quoted span below 51.0 ("its {0}") and is
// literal from 51.0 ("it's X"); the paired-quote form and the no-quote
// control are identical at both versions. Id.hashCode of the 18-char Id
// and its 15-char form, and System.isFunctionCallback(), are IDENTICAL at
// both captured APIs — release availability with no saved-class cutoff.
//
// Pair 56->57: Database.queryWithBinds (three-argument form), the
// AccessLevel.USER_MODE DML/query surface and the default object toString
// are IDENTICAL at both captured APIs; the two-argument queryWithBinds
// does not exist at either API. The qwb_two rows pin the native signature
// diagnostic separately from Glade's local arity detail.

type floor50GateProbe struct {
	class   string
	source  string
	expects []string
}

var floor50GateProbes = map[string]floor50GateProbe{
	"fmt_quotes": {class: "FmtQuotes", source: `@IsTest
private class FmtQuotes {
    @IsTest
    static void probe() {
        String lone = String.format('it\'s {0}', new List<Object>{'X'});
        String quoted = String.format('a \'{0}\' tail', new List<Object>{'Y'});
        String ctl = String.format('plain {0}', new List<Object>{'Z'});
        System.assert(false, 'FMT_OBS|lone=[' + lone + ']|quoted=[' + quoted + ']|ctl=[' + ctl + ']');
    }
}
`, expects: []string{"FMT_OBS|"}},
	"id_hash": {class: "IdHash", source: `@IsTest
private class IdHash {
    @IsTest
    static void probe() {
        Account a = new Account(Name = 'glade-idhash');
        insert a;
        Id full = a.Id;
        Id short15 = Id.valueOf(full.toString().substring(0, 15));
        System.assert(false, 'IDHASH_OBS|eq=' + (full == short15) + '|hashEq=' + (full.hashCode() == short15.hashCode()));
    }
}
`, expects: []string{"IDHASH_OBS|", "eq=true", "hashEq=true"}},
	"fn_callback": {class: "FnCallback", source: `@IsTest
private class FnCallback {
    @IsTest
    static void probe() {
        Boolean b = System.isFunctionCallback();
        System.assert(false, 'FN_OBS|isFunctionCallback=' + b);
    }
}
`, expects: []string{"FN_OBS|isFunctionCallback=false"}},
	"fields_all": {class: "FieldsAll", source: `@IsTest
private class FieldsAll {
    @IsTest
    static void probe() {
        List<Account> rows = [SELECT FIELDS(ALL) FROM Account LIMIT 200];
        System.assert(false, 'FIELDS_OBS|all|ROWS=' + rows.size());
    }
}
`},
	"fields_std": {class: "FieldsStd", source: `@IsTest
private class FieldsStd {
    @IsTest
    static void probe() {
        List<Account> rows = [SELECT FIELDS(STANDARD) FROM Account LIMIT 5];
        System.assert(false, 'FIELDS_OBS|standard|ROWS=' + rows.size());
    }
}
`, expects: []string{"FIELDS_OBS|standard|ROWS=0"}},
	"fields_custom": {class: "FieldsCustom", source: `@IsTest
private class FieldsCustom {
    @IsTest
    static void probe() {
        List<Account> rows = [SELECT FIELDS(CUSTOM) FROM Account LIMIT 5];
        System.assert(false, 'FIELDS_OBS|custom|ROWS=' + rows.size());
    }
}
`},
	"qwb_two": {class: "QwbTwo", source: `@IsTest
private class QwbTwo {
    @IsTest
    static void probe() {
        List<Account> rows = Database.queryWithBinds(
            'SELECT Id FROM Account WHERE Name = :name',
            new Map<String, Object>{'name' => 'glade-qwb'});
        System.assert(false, 'QWB_OK|two|ROWS=' + rows.size());
    }
}
`},
	"qwb_user": {class: "QwbUser", source: `@IsTest
private class QwbUser {
    @IsTest
    static void probe() {
        List<Account> rows = Database.queryWithBinds(
            'SELECT Id FROM Account WHERE Name = :name',
            new Map<String, Object>{'name' => 'glade-qwb'},
            AccessLevel.USER_MODE);
        System.assert(false, 'QWB_OK|user|ROWS=' + rows.size());
    }
}
`, expects: []string{"QWB_OK|user|ROWS=0"}},
	"usermode_ga": {class: "UserModeGA", source: `@IsTest
private class UserModeGA {
    @IsTest
    static void probe() {
        Database.insert(new List<Account>{new Account(Name = 'glade-umga')}, AccessLevel.USER_MODE);
        List<Account> rows = Database.query('SELECT Id FROM Account WHERE Name = \'glade-umga\'', AccessLevel.USER_MODE);
        System.assert(false, 'UMGA_OK|ROWS=' + rows.size());
    }
}
`, expects: []string{"UMGA_OK|ROWS=1"}},
	"tostring_members": {class: "ToStringMembers", source: `@IsTest
private class ToStringMembers {
    public class SwpObj {
        public String mem = 'MEMBER';
        public String prop {
            get { return 'PROPERTY'; }
            set;
        }
    }
    @IsTest
    static void probe() {
        SwpObj o = new SwpObj();
        System.assert(false, 'TS_OBS|valueOf=[' + String.valueOf(o) + ']');
    }
}
`, expects: []string{"TS_OBS|valueOf=[SwpObj:[mem=MEMBER, prop=null]]"}},
}

// floor50GateExpectations names the compile answer each rejected native
// row carries (the org.tsv outcome holds the platform's full wrapper; the
// assertion pins the message text the wrapper ends with).
var floor50GateCompileExpectations = map[string]string{
	"fields_all":    "The SOQL FIELDS function is not supported",
	"fields_std":    "The SOQL FIELDS function is not supported",
	"fields_custom": "The SOQL FIELDS function is not supported",
}

func TestAPI5051GatesNativeConformance(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	replayFloor50GateFixture(t, filepath.Join("testdata", "conformance", "api50_51_gates"), strings.Join(conformanceAPIs50Through68(), ","), func(id, api string) []string {
		switch {
		case id == "fields_all" && api >= "51.0", id == "fields_custom" && api >= "51.0":
			return []string{"The SOQL FIELDS function is not supported with an unbounded set of fields in this API."}
		case id == "fields_std" && api == "50.0":
			return []string{"The SOQL FIELDS function is not supported in this version of the API"}
		case id == "fields_all" && api == "50.0", id == "fields_custom" && api == "50.0":
			return []string{"The SOQL FIELDS function is not supported in this version of the API"}
		case id == "fmt_quotes" && api == "50.0":
			return []string{"FMT_OBS|lone=[its {0}]|quoted=[a {0} tail]|ctl=[plain Z]"}
		case id == "fmt_quotes" && api >= "51.0":
			return []string{"FMT_OBS|lone=[it's X]|quoted=[a {0} tail]|ctl=[plain Z]"}
		}
		return nil
	})
}

func TestAPI5657GatesNativeConformance(t *testing.T) {
	t.Cleanup(InvalidateRuntimeCaches)
	replayFloor50GateFixture(t, filepath.Join("testdata", "conformance", "api56_57_gates"), "56.0,57.0", nil)
}

// replayFloor50GateFixture replays every native row of one capture: the
// probe class is staged at the row's saved-class API and the row's
// recorded side is asserted — the compile answer for rows the platform
// rejected, the probe's observation line for rows it ran.
func replayFloor50GateFixture(t *testing.T, dir, apis string, expectsFor func(id, api string) []string) {
	t.Helper()
	rows := readReleaseGateTSV(t, filepath.Join(dir, "org.tsv"), "id,api,route,compiled,success,outcome,class_api,trigger_api,residue")
	if len(rows) == 0 {
		t.Fatalf("%s: no native rows", dir)
	}
	for _, row := range rows {
		id, api, route, compiled, outcome := row[0], row[1], row[2], row[3], row[5]
		if route != "istest" || row[6] != api || row[8] != "n/a" {
			t.Fatalf("unexpected native row %q", row)
		}
		if !strings.Contains(apis, api) {
			t.Fatalf("row %s@%s outside this capture", id, api)
		}
		probe, ok := floor50GateProbes[id]
		if !ok {
			t.Fatalf("no probe for native row %s", id)
		}
		expects := probe.expects
		if expectsFor != nil {
			if extra := expectsFor(id, api); extra != nil {
				expects = extra
			}
		}
		nativeSignature := id == "qwb_two"
		if nativeSignature {
			want, hasWrapper := strings.CutPrefix(outcome, probe.class+": ")
			if compiled != "false" || !hasWrapper || want == "" {
				t.Fatalf("invalid queryWithBinds capture: %q", row)
			}
			expects = []string{want}
		} else if len(expects) == 0 && compiled == "false" {
			expects = []string{floor50GateCompileExpectations[id]}
		}
		if len(expects) == 0 {
			t.Fatalf("no expectation for native row %s@%s (%s)", id, api, outcome)
		}
		t.Run(id+"@"+api, func(t *testing.T) {
			t.Cleanup(InvalidateRuntimeCaches)
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sfdx-project.json"), fmt.Sprintf(`{"packageDirectories":[{"path":"force-app","default":true}],"sourceApiVersion":"%s"}`, api))
			rel := filepath.Join("force-app", "main", "default", "classes", probe.class+".cls")
			writeFile(t, filepath.Join(root, rel), probe.source)
			writeFile(t, filepath.Join(root, rel+"-meta.xml"), fmt.Sprintf("<ApexClass xmlns=\"http://soap.sforce.com/2006/04/metadata\"><apiVersion>%s</apiVersion><status>Active</status></ApexClass>", api))
			index := loadTestIndex(t, root)
			analysis := sema.Analyze(index)
			messages := make([]string, 0, 2)
			for _, d := range append(append([]diagnosticpkg.Diagnostic(nil), index.Diagnostics...), analysis.Diagnostics...) {
				if d.Severity == diagnosticpkg.Error {
					message := d.Message
					if nativeSignature {
						message = d.NativeMessage
					}
					messages = append(messages, message)
				}
			}
			if compiled == "false" {
				// The platform rejected the class at compile; the row's
				// wrapper (class name, caret, Row/Column) is platform
				// formatting, the message text is the contract.
				for _, expect := range expects {
					found := false
					for _, message := range messages {
						if message == expect || (!nativeSignature && strings.Contains(message, expect)) {
							found = true
							break
						}
					}
					if !found {
						t.Fatalf("native rejects %s@%s with %q; Glade diagnostics=%q (native %q)", id, api, expect, messages, outcome)
					}
				}
				return
			}
			if len(messages) != 0 {
				t.Fatalf("native compiled %s@%s; Glade diagnostics=%q", id, api, messages)
			}
			run := Run(index, Options{SelectedClasses: []string{probe.class}, NoDiskCache: true, Parallelism: 1})
			observed := ""
			for _, suite := range run.Suites {
				for _, c := range suite.Cases {
					if c.Problem == nil {
						continue
					}
					observed = c.Problem.Message
				}
			}
			if observed == "" {
				t.Fatalf("native %s@%s records %q; Glade produced no observation", id, api, outcome)
			}
			for _, expect := range expects {
				if !strings.Contains(observed, expect) {
					t.Fatalf("native %s@%s records %q; Glade observed %q", id, api, outcome, observed)
				}
			}
		})
	}
}
