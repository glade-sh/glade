package apextest

import "testing"

func TestCalloutRollbackVersionNativeConformance(t *testing.T) {
	replaySavedValueProbes(t, "api59_60_gates", map[string]savedValueProbe{
		"callout_rollback": {class: "CalloutRollback", source: `@IsTest
private class CalloutRollback {
    // G-59-60-08: a callout after savepoint + rollback.
    public class Mock implements HttpCalloutMock {
        public HTTPResponse respond(HTTPRequest req) {
            HTTPResponse r = new HTTPResponse();
            r.setStatusCode(200);
            r.setBody('MOCK');
            return r;
        }
    }
    @IsTest
    static void probe() {
        Test.setMock(HttpCalloutMock.class, new Mock());
        Integer dmlBefore = Limits.getDmlRows();
        Savepoint sp = Database.setSavepoint();
        insert new Account(Name = 'glade-callout');
        Database.rollback(sp);
        String obs = '';
        try {
            HttpRequest req = new HttpRequest();
            req.setEndpoint('http://glade.example/mock');
            req.setMethod('GET');
            HttpResponse r = new Http().send(req);
            obs = 'CALLOUT_OK status=' + r.getStatusCode() + ' body=' + r.getBody();
        } catch (Exception e) {
            obs = 'CALLOUT_EX=' + e.getTypeName() + ':' + e.getMessage().left(140);
        }
        System.assert(false, 'CORB_OBS|dmlRows=[' + dmlBefore + '->' + Limits.getDmlRows() + ']|' + obs);
    }
}`},
	}, len(releaseGateAPIs()))
}
