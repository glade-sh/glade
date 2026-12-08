public class ReviewBatch implements Database.Batchable<Integer> {
    private void observe(String phase) {
        Integer cap = Limits.getLimitCallouts();
        String outcome = 'OK';
        try {
            HttpRequest req = new HttpRequest();
            req.setEndpoint('https://example.invalid');
            req.setMethod('GET');
            new Http().send(req);
        } catch(Exception e) {
            outcome = e.getTypeName() + ':' + e.getMessage();
        }
        insert new Account(Name='Review-probe-' + phase, Description=cap+'|'+Limits.getCallouts()+'|'+outcome);
    }
    public Iterable<Integer> start(Database.BatchableContext bc) { observe('start'); return new List<Integer>{1}; }
    public void execute(Database.BatchableContext bc, List<Integer> scope) { observe('execute'); }
    public void finish(Database.BatchableContext bc) { observe('finish'); }
}
