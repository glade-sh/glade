package apextest

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGridInt6CalloutReleaseNativeConformance(t *testing.T) {
	// W06 returns 204 with the fixture's API 62 helper. The same Apex
	// assertion also runs with the helper saved at the caller's API.
	const helper = `
public class GridCalloutRelease {
    public class Reply implements HttpCalloutMock {
        public HttpResponse respond(HttpRequest request) {
            HttpResponse response = new HttpResponse();
            response.setStatusCode(204);
            return response;
        }
    }

    public static Integer probe() {
        Test.setMock(HttpCalloutMock.class, new Reply());
        Savepoint point = Database.setSavepoint();
        insert new Account(Name = 'pending work');
        Database.rollback(point);
        Database.releaseSavepoint(point);
        HttpRequest request = new HttpRequest();
        request.setEndpoint('https://native.invalid');
        request.setMethod('GET');
        return new Http().send(request).getStatusCode();
    }
}`
	const testClass = "GridCalloutReleaseTest"
	const testSource = `
@IsTest private class GridCalloutReleaseTest {
    @IsTest static void probe() {
        System.assertEquals(204, GridCalloutRelease.probe());
    }
}`
	checkRollbackHelperVersions(t, "Release", "GridCalloutRelease", helper, testClass, testSource)
}

func TestLegacyQueueableCalloutReleaseNativeConformance(t *testing.T) {
	const fixture = "testdata/conformance/callout_uncommitted_work/legacy_queueable_release"
	read := func(name string) string {
		t.Helper()
		content, err := os.ReadFile(filepath.Join(fixture, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(content)
	}
	reader := csv.NewReader(strings.NewReader(read("org.tsv")))
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 11 {
		t.Fatalf("got %d native rows, want 10", len(rows)-1)
	}
	const testClass = "QueueableRollbackReleaseTest"
	sources := map[string]string{
		"QueueableRollbackRelease": read("QueueableRollbackRelease.cls"),
		testClass:                  read(testClass + ".cls"),
	}
	for _, row := range rows[1:] {
		t.Run(row[1], func(t *testing.T) {
			if row[0] != "queueable_rollback_release" || row[2] != "istest_stoptest" {
				t.Fatalf("unexpected native row: %v", row)
			}
			index := listSObjectCastIndex(t, row[1], sources)
			run := Run(index, Options{SelectedClasses: []string{testClass}, NoDiskCache: true, Parallelism: 1})
			if len(run.Suites) != 1 || len(run.Suites[0].Cases) != 1 {
				t.Fatalf("expected one test, got %+v", run.Summary())
			}
			problem := run.Suites[0].Cases[0].Problem
			if problem == nil || strings.TrimPrefix(problem.Type, "System.") != strings.TrimPrefix(row[3], "System.") || strings.TrimSuffix(problem.Message, ".") != strings.TrimSuffix(row[4], ".") {
				t.Fatalf("got %+v, want %s: %s", problem, row[3], row[4])
			}
		})
	}
}
