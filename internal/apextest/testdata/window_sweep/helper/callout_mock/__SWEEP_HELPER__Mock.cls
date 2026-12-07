public class __SWEEP_HELPER__Mock implements HttpCalloutMock {
  public HTTPResponse respond(HTTPRequest req) {
    HTTPResponse r = new HTTPResponse();
    r.setStatusCode(200);
    r.setBody('MOCK');
    return r;
  }
}
