package vm_test

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/apexlog"
	"github.com/glade-sh/glade/internal/apextest"
	"github.com/glade-sh/glade/internal/schema"
	"github.com/glade-sh/glade/internal/server"
	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/typesys"
	"github.com/glade-sh/glade/internal/vm"
)

const committedShareFixture = "testdata/conformance/committed_account_share"

type committedShareExecutor func(storage.Record, string) []string

func TestCommittedAccountShareNativeConformance(t *testing.T) {
	testCommittedAccountShareCapture(t, committedShareVMExecutor)
}

func TestCommittedAccountShareSOAPNativeConformance(t *testing.T) {
	testCommittedAccountShareCapture(t, committedShareSOAPExecutor)
}

func testCommittedAccountShareCapture(t *testing.T, newExecutor func(*testing.T, typesys.Index, *storage.OrgState, string) committedShareExecutor) {
	t.Helper()
	t.Cleanup(apextest.InvalidateRuntimeCaches)
	rows := executionCaptureTable(t, committedShareFixture, "org.tsv", "api|actor|probe|value")
	want := make(map[[3]string]string)
	for _, row := range rows {
		k := [3]string{row[0], row[1], row[2]}
		v, err := strconv.Atoi(strings.TrimSuffix(row[0], ".0"))
		if err != nil || v < 50 || v > 68 || row[0] != fmt.Sprintf("%d.0", v) ||
			(row[1] != "owner" && row[1] != "recipient") {
			t.Fatalf("invalid native row %v", row)
		}
		switch row[2] {
		case "recipient", "shared", "hidden", "wrongName":
		default:
			t.Fatalf("unexpected probe %q", row[2])
		}
		if _, dup := want[k]; dup {
			t.Fatalf("duplicate observation %v", k)
		}
		want[k] = row[3]
	}
	for version := 50; version <= 68; version++ {
		api := fmt.Sprintf("%d.0", version)
		t.Run(api, func(t *testing.T) {
			index := committedShareIndex(t, api)
			org := apextest.OrgFromIndex(index)
			org.APIVersion = api
			execute := newExecutor(t, index, &org, api)
			owner := org.Objects["User"].Records[storage.DefaultUserID]
			execute(owner, `Profile p = [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1];
                insert new User(LastName='CommittedShareReader',Alias='reader',Username='reader@example.invalid',
                    Email='reader@example.invalid',ProfileId=p.Id,LanguageLocaleKey='en_US',LocaleSidKey='en_US',
                    TimeZoneSidKey='GMT',EmailEncodingKey='UTF-8');`)
			read := func(name string) string { return executionCaptureReadFile(t, committedShareFixture, name) }
			execute(owner, read("grant-execution.apex"))
			body := read("observe.apex")
			var reader storage.Record
			for _, line := range execute(owner, read("commit.apex")) {
				parts := strings.Split(line, "|")
				if len(parts) != 3 || parts[0] != "BIND" {
					t.Fatalf("invalid binding %q", line)
				}
				body = strings.ReplaceAll(body, "${"+parts[1]+"}", parts[2])
				if parts[1] == "reader" {
					_, reader, _ = storage.LookupRecordByID(org.Objects["User"].Records, storage.ID(parts[2]))
				}
			}
			if reader.ID == "" || storage.IDsEqual(reader.ID, owner.ID) {
				t.Fatal("missing distinct recipient")
			}
			for _, actor := range []string{"owner", "recipient"} {
				user := owner
				if actor == "recipient" {
					user = reader
				}
				got := execute(user, body)
				seen := map[string]bool{}
				for _, line := range got {
					parts := strings.Split(line, "|")
					if len(parts) != 3 || parts[0] != "OBS" || seen[parts[1]] {
						t.Fatalf("%s: invalid observation %q", actor, line)
					}
					seen[parts[1]] = true
					k := [3]string{api, actor, parts[1]}
					if v, ok := want[k]; !ok || parts[2] != v {
						t.Errorf("%s/%s: Glade %q, Salesforce %q", actor, parts[1], parts[2], v)
					}
				}
				for _, probe := range []string{"recipient", "shared", "hidden", "wrongName"} {
					if !seen[probe] {
						t.Errorf("%s: missing %s", actor, probe)
					}
				}
			}
		})
	}
}

func committedShareVMExecutor(t *testing.T, index typesys.Index, org *storage.OrgState, api string) committedShareExecutor {
	t.Helper()
	return func(user storage.Record, body string) []string {
		t.Helper()
		machine := vm.New(nil)
		machine.SetOrg(org)
		machine.SetToolingExecuteAnonymous(true)
		machine.SetCurrentUser(user)
		if err := apextest.RegisterProjectRuntime(machine, index); err != nil {
			t.Fatal(err)
		}
		program, err := vm.CompileAnonymousWithOptions(body, vm.CompileOptions{APIVersion: api})
		if err != nil {
			t.Fatal(err)
		}
		result, err := machine.Execute(program)
		if err != nil {
			t.Fatal(err)
		}
		return result.Debug
	}
}

func committedShareSOAPExecutor(t *testing.T, index typesys.Index, org *storage.OrgState, api string) committedShareExecutor {
	t.Helper()
	handler := server.New(org)
	handler.SetProjectIndex(index)
	return func(user storage.Record, source string) []string {
		t.Helper()
		var requestBody strings.Builder
		requestBody.WriteString(`<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
			<soapenv:Header>
				<DebuggingHeader xmlns="http://soap.sforce.com/2006/08/apex"><debugLevel>Debugonly</debugLevel></DebuggingHeader>
			</soapenv:Header>
			<soapenv:Body><executeAnonymous xmlns="http://soap.sforce.com/2006/08/apex"><apexcode>`)
		if err := xml.EscapeText(&requestBody, []byte(source)); err != nil {
			t.Fatal(err)
		}
		requestBody.WriteString(`</apexcode></executeAnonymous></soapenv:Body></soapenv:Envelope>`)
		req := httptest.NewRequest(http.MethodPost, "/services/Soap/s/"+api+"/00DLOCAL000000001", strings.NewReader(requestBody.String()))
		req.Header.Set("Content-Type", "text/xml")
		req.Header.Set("X-GLADE-User-Id", string(user.ID))
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("SOAP executeAnonymous returned HTTP %d", rec.Code)
		}
		var response struct {
			DebugLog string `xml:"Header>DebuggingInfo>debugLog"`
			Result   struct {
				Compiled         bool   `xml:"compiled"`
				Success          bool   `xml:"success"`
				CompileProblem   string `xml:"compileProblem"`
				ExceptionMessage string `xml:"exceptionMessage"`
			} `xml:"Body>executeAnonymousResponse>result"`
		}
		if err := xml.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		if !response.Result.Compiled || !response.Result.Success {
			t.Fatalf("SOAP execution failed: %s %s", response.Result.CompileProblem, response.Result.ExceptionMessage)
		}
		if response.DebugLog == "" {
			t.Fatal("SOAP DebuggingInfo.debugLog is missing")
		}
		log, err := apexlog.Parse(strings.NewReader(response.DebugLog))
		if err != nil {
			t.Fatal(err)
		}
		if log.APIVersion != api {
			t.Fatalf("SOAP log API = %q, want %q", log.APIVersion, api)
		}
		// The Debugonly preset is captured in anonymous62/67/68-SINGLE.json
		// under internal/apextest/testdata/native-capture/44626d86c3f1.
		const wantCategories = "APEX_CODE,DEBUG;APEX_PROFILING,INFO"
		header := strings.Fields(log.Header)
		if len(header) < 2 || header[1] != wantCategories {
			t.Error("SOAP Debugonly log categories differ from the native capture")
		}
		wantIdentity := "[EXTERNAL]|" + storage.IDIdentityKey(user.ID).String() + "|" + user.Fields["Username"].String + "|"
		var userInfoCount int
		var messages []string
		for _, entry := range log.Entries {
			switch entry.Kind {
			case apexlog.EntryUserInfo:
				userInfoCount++
				if !strings.HasPrefix(entry.Payload, wantIdentity) {
					t.Error("SOAP log USER_INFO does not identify the execution user")
				}
			case apexlog.EntryUserDebug:
				messages = append(messages, strings.ReplaceAll(entry.Data.DebugMessage, "&#124;", "|"))
			case apexlog.EntrySOQLExecuteBegin, apexlog.EntrySOQLExecuteEnd,
				apexlog.EntryDMLBegin, apexlog.EntryDMLEnd,
				apexlog.EntryCalloutRequest, apexlog.EntryCalloutResponse:
				t.Errorf("SOAP Debugonly log contains %s", entry.Kind)
			}
		}
		if userInfoCount != 1 {
			t.Errorf("SOAP log has %d USER_INFO entries, want 1", userInfoCount)
		}
		return messages
	}
}

func committedShareIndex(t *testing.T, api string) typesys.Index {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(committedShareFixture, "project"))); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"sfdx-project.json", "force-app/main/default/classes/CommittedContactSeed.cls-meta.xml"} {
		body := executionCaptureReadFile(t, root, name)
		if err := os.WriteFile(filepath.Join(root, name), []byte(strings.ReplaceAll(body, "${api}", api)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	p := mustLoadProject(t, root)
	s, err := schema.LoadProject(p)
	if err != nil {
		t.Fatal(err)
	}
	return typesys.Build(p, s)
}
