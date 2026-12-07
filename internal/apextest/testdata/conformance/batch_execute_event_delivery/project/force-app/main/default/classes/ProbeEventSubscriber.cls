public class ProbeEventSubscriber {
    public static void mark(List<ProbeEvent__e> events) {
        Set<Id> recordIds = new Set<Id>();
        for (ProbeEvent__e event : events) {
            recordIds.add((Id) event.RecordId__c);
        }
        List<Account> accounts = [SELECT Id, CreatedById FROM Account WHERE Id IN :recordIds];
        for (Account account : accounts) {
            account.Description = UserInfo.getUserType() + '/' +
                (UserInfo.getUserId() == account.CreatedById ? 'seed-user' : 'other-user');
        }
        update accounts;
    }
}
