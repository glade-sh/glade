@IsTest public class LjeMock implements HttpCalloutMock {
  public HttpResponse respond(HttpRequest r) { HttpResponse o = new HttpResponse(); o.setStatusCode(207); o.setBody('late'); return o; }
}
