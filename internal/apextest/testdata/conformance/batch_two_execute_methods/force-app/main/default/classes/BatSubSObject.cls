public class BatSubSObject extends BatBaseAccount {
    public void execute(Database.BatchableContext c, List<SObject> scope) { BatRun.mark(scope, 'sobject'); }
}
