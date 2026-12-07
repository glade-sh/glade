public class LarchBatch implements Database.Batchable<Integer> {
    private String label;
    public LarchBatch(String label) { this.label = label; }
    public Iterable<Integer> start(Database.BatchableContext ctx) {
        insert new Account(Name=label+'-start', Description=String.valueOf(Limits.getLimitCallouts()));
        return new List<Integer>{1};
    }
    public void execute(Database.BatchableContext ctx, List<Integer> scope) {
        insert new Account(Name=label+'-execute', Description=String.valueOf(Limits.getLimitCallouts()));
    }
    public void finish(Database.BatchableContext ctx) {
        insert new Account(Name=label+'-finish', Description=String.valueOf(Limits.getLimitCallouts()));
    }
}
