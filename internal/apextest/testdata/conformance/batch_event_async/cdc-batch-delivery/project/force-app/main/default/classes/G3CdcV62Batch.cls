public class G3CdcV62Batch implements Database.Batchable<String> {
    Boolean explicitDelivery;
    public G3CdcV62Batch(Boolean explicitDelivery) { this.explicitDelivery = explicitDelivery; }
    public Iterable<String> start(Database.BatchableContext ctx) { return new List<String>{'once'}; }
    public void execute(Database.BatchableContext ctx, List<String> scope) {
        emit();
        if (explicitDelivery) { Test.getEventBus().deliver(); }
    }
    public void finish(Database.BatchableContext ctx) {}
    public static void emit() {
        Database.insert(new G3CdcV62__c(Name='sample'), AccessLevel.SYSTEM_MODE);
    }
    public static void observe(String stage) {
        List<Account> seed = Database.query('SELECT CreatedById FROM Account WHERE Name = \'G3CdcRunner\'', AccessLevel.SYSTEM_MODE);
        String identity = seed[0].CreatedById == UserInfo.getUserId() ? 'publisher' : 'other';
        String writeOutcome;
        try {
            Database.insert(new G3CdcWrite__c(Name=stage, Detail__c=stage), AccessLevel.USER_MODE);
            writeOutcome = 'ok';
        } catch (Exception e) { writeOutcome = e.getTypeName() + '|' + e.getMessage(); }
        Database.insert(new Account(Name='G3CdcStage:' + stage,Description=UserInfo.getUserType() + '|' + identity + '|' + writeOutcome), AccessLevel.SYSTEM_MODE);
    }
    public class Child implements Queueable {
        public void execute(QueueableContext ctx) { observe('queue'); }
    }
}
