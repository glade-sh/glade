public with sharing class PrivateActivation {
    public static void checkDenied(Id accountId) {
        System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Id=:accountId], 'private Account');
        try {
            Account change = new Account(Id=accountId);
            change.IsPartner = true;
            Database.update(change, true, AccessLevel.SYSTEM_MODE);
            System.assert(false, 'expected sharing denial');
        } catch (DmlException e) {
            System.assertEquals('INSUFFICIENT_ACCESS_ON_CROSS_REFERENCE_ENTITY', e.getDmlStatusCode(0), 'activation status');
        }
    }
}
