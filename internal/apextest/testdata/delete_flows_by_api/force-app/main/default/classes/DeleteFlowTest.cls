@IsTest
private class DeleteFlowTest {
    static String row(Boolean ok, List<Database.Error> errors) { return ok ? 'ok' : errors[0].getStatusCode().name() + ' ' + errors[0].getMessage(); }
    // The controls: the flows do run for a plain delete of the record.
    @IsTest static void accountRefused() {
        Account b = new Account(Name = 'bad'); insert b;
        Database.DeleteResult r = Database.delete(b, false);
        System.assert(false, 'OBS ' + row(r.isSuccess(), r.getErrors()) + ' left ' + [SELECT COUNT() FROM Account]);
    }
    @IsTest static void detailRefused() {
        Top__c t = new Top__c(Name = 'top'); insert t; Part__c p = new Part__c(Name = 'bad', Top__c = t.Id); insert p;
        Database.DeleteResult r = Database.delete(p, false);
        System.assert(false, 'OBS ' + row(r.isSuccess(), r.getErrors()) + ' left ' + [SELECT COUNT() FROM Top__c] + [SELECT COUNT() FROM Part__c]);
    }
    @IsTest static void mergeRefused() {
        Account a = new Account(Name = 'keep'), b = new Account(Name = 'bad'); insert new List<Account>{ a, b };
        Integer before = Limits.getDmlRows();
        Database.MergeResult r = Database.merge(a, b, false);
        System.assert(false, 'OBS ' + row(r.isSuccess(), r.getErrors()) + ' rows ' + (Limits.getDmlRows() - before) + ' left ' + [SELECT COUNT() FROM Account]);
    }
    @IsTest static void cascadeRefused() {
        Top__c t = new Top__c(Name = 'top'); insert t; insert new Part__c(Name = 'bad', Top__c = t.Id);
        Database.DeleteResult r = Database.delete(t, false);
        System.assert(false, 'OBS ' + row(r.isSuccess(), r.getErrors()) + ' left ' + [SELECT COUNT() FROM Top__c] + [SELECT COUNT() FROM Part__c]);
    }
    @IsTest static void updateDeleted() {
        Top__c t = new Top__c(Name = 'note'); insert t; Integer before = Limits.getDmlStatements();
        Database.DeleteResult r = Database.delete(t, false);
        System.assert(false, 'OBS ' + row(r.isSuccess(), r.getErrors()) + ' updates ' + TopLog.updates + ' statements ' + (Limits.getDmlStatements() - before) + ' note ' + [SELECT Note__c FROM Top__c WHERE Id = :t.Id ALL ROWS].Note__c);
    }
    @IsTest static void updateDeletedFiltered() { noted('filtered'); }
    @IsTest static void updateDeletedMissed() { noted('missed'); }
    @IsTest static void updateDeletedUnread() { noted('unread'); }
    static void noted(String name) {
        Top__c t = new Top__c(Name = name, Note__c = 'old'); insert t; Integer before = Limits.getDmlStatements();
        Database.DeleteResult r = Database.delete(t, false);
        System.assert(false, 'OBS ' + row(r.isSuccess(), r.getErrors()) + ' updates ' + TopLog.updates + ' statements ' + (Limits.getDmlStatements() - before) + ' note ' + [SELECT Note__c FROM Top__c WHERE Id = :t.Id ALL ROWS].Note__c);
    }
}
