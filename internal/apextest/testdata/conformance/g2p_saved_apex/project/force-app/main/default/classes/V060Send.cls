public class V060Send {
    public static String observe() {
        HttpRequest req = new HttpRequest();
        req.setEndpoint('https://sample.invalid');
        req.setMethod('GET');
        try { return 'status=' + new Http().send(req).getStatusCode(); }
        catch (CalloutException ex) { return ex.getTypeName() + '|' + ex.getMessage(); }
    }
}
