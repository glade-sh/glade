public class BulkResultProbe68 {
    public Database.UpsertResult[] outcomes;
    public Integer succeeded = 0;
    public Integer failed = 0;
    public Integer created = 0;
    public Integer updated = 0;

    public void save(Account[] requests) {
        outcomes = Database.upsert(requests, Account.ProbeExternalId__c, false);
        for (Database.UpsertResult outcome : outcomes) {
            if (outcome.isSuccess()) {
                succeeded++;
                if (outcome.isCreated()) {
                    created++;
                } else {
                    updated++;
                }
            } else {
                failed++;
            }
        }
    }
}
