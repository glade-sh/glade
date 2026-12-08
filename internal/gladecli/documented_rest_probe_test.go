package gladecli

import (
	"bytes"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func documentedRESTProbeProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "sfdx-project.json"), `{"sourceApiVersion":"67.0","packageDirectories":[{"path":"force-app","default":true}]}`)
	return root
}

func execDocumentedRESTProbe(t *testing.T, root, source string) []string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	args := []string{"exec", "--project", root, "--db", filepath.Join(root, "org.sqlite"), "--json", "--", source}
	if exit := Run(t.Context(), args, &stdout, &stderr); exit != 0 {
		t.Fatalf("anonymous example exited %d: %s%s", exit, stdout.String(), stderr.String())
	}
	var result struct{ Debug []string }
	decodeCLIEnvelopeData(t, stdout.Bytes(), "exec", &result)
	return result.Debug
}

func runDocumentedToolingProbe(t *testing.T, source string) {
	t.Helper()
	root := documentedRESTProbeProject(t)
	const insert = "insert new Account(Name='Method routing probe');"
	encoded := url.QueryEscape(insert)
	want := []string{
		"/services/data/v67.0/tooling/executeAnonymous?anonymousBody=" + encoded,
		"/services/data/v68.0/tooling/executeAnonymous?anonymousBody=" + encoded,
	}
	if got := execDocumentedRESTProbe(t, root, source); !slices.Equal(got, want) {
		t.Fatalf("debug = %q, want %q", got, want)
	}

	const count = "System.debug([SELECT COUNT() FROM Account WHERE Name = 'Method routing probe']);"
	if got := execDocumentedRESTProbe(t, root, count); !slices.Equal(got, []string{"0"}) {
		t.Fatalf("count before execution = %q, want 0", got)
	}
	if got := execDocumentedRESTProbe(t, root, insert); len(got) != 0 {
		t.Fatalf("insert debug = %q, want no output", got)
	}
	if got := execDocumentedRESTProbe(t, root, count); !slices.Equal(got, []string{"1"}) {
		t.Fatalf("count after execution = %q, want 1", got)
	}
}

func runDocumentedQueryCallouts(t *testing.T, source, queryFile string) {
	t.Helper()
	raw, err := os.ReadFile(queryFile)
	if err != nil {
		t.Fatal(err)
	}
	query := strings.TrimSpace(string(raw))
	projections := []string{
		query,
		strings.Replace(query, "SELECT Name,", "SELECT Industry,", 1),
		strings.Replace(query, "SELECT LastName,", "SELECT FirstName,", 1),
	}
	var paths []string
	for _, api := range []string{"57.0", "58.0", "64.0"} {
		for _, projection := range projections {
			paths = append(paths, "/services/data/v"+api+"/query?q="+url.QueryEscape(projection))
		}
	}
	root := documentedRESTProbeProject(t)
	generated := execDocumentedRESTProbe(t, root, source)
	if !slices.Equal(generated, paths) {
		t.Fatalf("generated paths = %q, want %q", generated, paths)
	}
	for i := range paths {
		paths[i] = "'" + paths[i] + "'"
		generated[i] = "'" + generated[i] + "'"
	}
	// The docs pass the generated paths to an authenticated GET client.
	// Exercise the same requests against the in-process mock.
	class := `@IsTest private class DocumentedQueryProbeTest {
    private class QueryMock implements HttpCalloutMock {
        public List<String> paths = new List<String>{` + strings.Join(paths, ",\n") + `};
        public HttpResponse respond(HttpRequest request) {
            System.assertEquals('GET', request.getMethod());
            System.assertEquals(URL.getOrgDomainUrl().toExternalForm() + paths.remove(0), request.getEndpoint());
            System.assertEquals('application/json', request.getHeader('Content-Type'));
            HttpResponse response = new HttpResponse();
            response.setStatusCode(200);
            response.setBody('{"totalSize":0,"done":true,"records":[]}');
            return response;
        }
    }
    @IsTest static void exerciseExample() {
        QueryMock mock = new QueryMock();
        Test.setMock(HttpCalloutMock.class, mock);
        for (String path : new List<String>{` + strings.Join(generated, ",\n") + `}) {
            HttpRequest request = new HttpRequest();
            request.setMethod('GET');
            request.setEndpoint(URL.getOrgDomainUrl().toExternalForm() + path);
            request.setHeader('Content-Type', 'application/json');
            new Http().send(request);
        }
        System.assertEquals(0, mock.paths.size(), 'Missing requests from the example');
    }
}`
	writeTestFile(t, filepath.Join(root, "force-app/main/default/classes/DocumentedQueryProbeTest.cls"), class)
	runDocumentedPassingTest(t, []string{"test", "--project", root, "--class", "DocumentedQueryProbeTest", "--json", "--no-progress", "--no-cache", "--no-serve"})
}
