public class BatSubContacts extends BatBaseContacts {
    public void execute(Database.BatchableContext c, List<Account> scope) { BatRun.mark(scope, 'account'); }
}
