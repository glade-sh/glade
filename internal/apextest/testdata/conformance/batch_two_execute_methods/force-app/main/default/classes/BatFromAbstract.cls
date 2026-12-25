public class BatFromAbstract extends BatAbstract {
    public void execute(Database.BatchableContext c, List<Account> scope) { BatRun.mark(scope, 'account'); }
    public override void execute(Database.BatchableContext c, List<SObject> scope) { BatRun.mark(scope, 'sobject'); }
}
