package apextest

import "testing"

func TestAssertionPayloadNativeSavedMethodRoutes(t *testing.T) {
	t.Run("pdfHeap", func(t *testing.T) {
		const name = "HostedBoundaryProbe67"

		for _, tc := range []struct {
			api  string
			heap float64
		}{{"50.0", 311}, {"66.0", 311}, {"67.0", 316}, {"68.0", 316}} {
			t.Run(tc.api, func(t *testing.T) {
				root := t.TempDir()
				copyTree(t, "testdata/conformance/hosted_page_content_routes/api67", root, tc.api)
				index := loadTestIndex(t, root)
				run := Run(index, Options{SelectedClasses: []string{name}, SelectedMethod: "blobToPdf", NoDiskCache: true, Parallelism: 1})
				if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 || run.Suites[0].Cases[0].Problem == nil {
					t.Fatalf("expected one PDF capture, got %+v", run.Summary())
				}
				got := hostedPageContentCaptureMessage(t, "blobToPdf", run.Suites[0].Cases[0].Problem.Message)
				if got["heapBytes"] != tc.heap {
					t.Fatalf("PDF heap delta = %v, want %.0f bytes", got["heapBytes"], tc.heap)
				}
			})
		}
	})
	for _, api := range []string{"50.0", "68.0"} {
		t.Run("accountPrefixWithDescription/"+api, func(t *testing.T) {
			const helper = `public static String readBack() {
				insert new Account(Name='Marker finalizer', Description='first');
				insert new Account(Name='Marker child', Description='second');
				Map<String,Object> out=new Map<String,Object>();
				for (Account row:[SELECT Name, Description FROM Account WHERE Name LIKE 'Marker %'])
					out.put(row.Name,row.Description);
				return JSON.serialize(JSON.deserializeUntyped(JSON.serialize(out)));
			}`
			const check = `System.assertEquals('{"Marker finalizer":"first","Marker child":"second"}', Probe.readBack());`
			index := listSObjectCastIndex(t, api, map[string]string{
				"Probe":     "public class Probe {" + helper + "}",
				"ProbeTest": "@IsTest private class ProbeTest {@IsTest static void observe() {" + check + "}}",
			})
			run := Run(index, Options{SelectedClasses: []string{"ProbeTest"}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one case, got %+v", run.Summary())
			}
			if failure := run.Suites[0].Cases[0].Problem; failure != nil {
				t.Fatal(failure.Message)
			}
		})
	}
	t.Run("rollbackWithActiveSavepoint", func(t *testing.T) {
		const helper = `public class Probe {public class Reply implements HttpCalloutMock {
				public HttpResponse respond(HttpRequest req) { return new HttpResponse(); }
			}
			public static String callAfterRollback() {
				Test.setMock(HttpCalloutMock.class,new Reply());
				Savepoint sp=Database.setSavepoint();
				insert new Account(Name='pending');
				Database.rollback(sp);
				HttpRequest req=new HttpRequest();
				req.setEndpoint('https://native.invalid');
				req.setMethod('GET');
				try { new Http().send(req); }
				catch(Exception e) {
					return e.getTypeName()+'|'+e.getMessage().contains('uncommitted work')+'|'+
						e.getMessage().contains('TestMethod')+'|'+e.getMessage().contains('Unauthorized endpoint');
				}
				return 'ok';
			}}`
		const test = `@IsTest private class ProbeTest {@IsTest static void observe() {System.assertEquals('System.CalloutException|false|false|false', Probe.callAfterRollback());}}`
		checkRollbackHelperVersions(t, "Active", "Probe", helper, "ProbeTest", test)
	})
}
