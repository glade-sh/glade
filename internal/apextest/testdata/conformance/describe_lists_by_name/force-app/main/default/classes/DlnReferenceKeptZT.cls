@IsTest
private class DlnReferenceKeptZT {
    @IsTest
    static void looks() {
        System.assert(false, 'ROWS\nin another class: ' + Contact.AccountId.getDescribe().getReferenceTo().size() + ' ' + Contact.AccountId.getDescribe().referenceTo.size() + ', Opportunity.AccountId ' + Opportunity.AccountId.getDescribe().getReferenceTo().size() + ', Contact.OwnerId ' + Contact.OwnerId.getDescribe().getReferenceTo().size() + ', by map ' + Contact.SObjectType.getDescribe().fields.getMap().get('accountid').getDescribe().getReferenceTo().size());
    }
}
