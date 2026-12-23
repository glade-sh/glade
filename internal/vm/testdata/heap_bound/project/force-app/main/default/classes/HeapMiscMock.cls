@IsTest
public class HeapMiscMock implements HttpCalloutMock {
    public static List<String> seen = new List<String>();
    public Integer size;
    public HeapMiscMock(Integer size) { this.size = size; }
    public HttpResponse respond(HttpRequest req) {
        seen.add(req.getBody());
        HttpResponse res = new HttpResponse();
        res.setStatusCode(200);
        res.setBody('r'.repeat(size));
        res.setHeader('X-Big', 'h'.repeat(size));
        return res;
    }
}
