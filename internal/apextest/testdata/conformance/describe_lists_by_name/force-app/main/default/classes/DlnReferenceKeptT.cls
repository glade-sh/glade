@IsTest
private class DlnReferenceKeptT {
    static String look() {
        return Contact.AccountId.getDescribe().getReferenceTo().size() + ' ' + Contact.AccountId.getDescribe().referenceTo.size() + ', Opportunity.AccountId ' + Opportunity.AccountId.getDescribe().getReferenceTo().size() + ', Contact.OwnerId ' + Contact.OwnerId.getDescribe().getReferenceTo().size() + ', by map ' + Contact.SObjectType.getDescribe().fields.getMap().get('accountid').getDescribe().getReferenceTo().size();
    }
    @IsTest
    static void aLooks() {
        System.assert(false, 'ROWS\nbefore: ' + look());
    }
    @IsTest
    static void bChanges() {
        String rows = 'ROWS\nbefore: ' + look();
        Contact.AccountId.getDescribe().getReferenceTo().clear();
        System.assert(false, rows + '\nafter: ' + look());
    }
    @IsTest
    static void cLooks() {
        System.assert(false, 'ROWS\nin the next test method: ' + look());
    }
    @IsTest
    static void dOtherUser() {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            System.assert(false, 'ROWS\nin runAs: ' + look());
        }
    }
}
