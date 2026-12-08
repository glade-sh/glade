public class ReviewMarkerBatch implements Database.Batchable<Integer>, ReviewMarkerContainer.AllowsCallouts {
    private Id accountId;
    public ReviewMarkerBatch(Id accountId) {
        this.accountId = accountId;
    }
    public Iterable<Integer> start(Database.BatchableContext context) {
        Account row = new Account(Id = accountId, Description = String.valueOf(Limits.getLimitCallouts()));
        update row;
        return new List<Integer>{1};
    }
    public void execute(Database.BatchableContext context, List<Integer> scope) {
        recordCap();
    }
    public void finish(Database.BatchableContext context) {
        recordCap();
    }
    private void recordCap() {
        Account row = [SELECT Description FROM Account WHERE Id = :accountId];
        row.Description += ',' + Limits.getLimitCallouts();
        update row;
    }
}
