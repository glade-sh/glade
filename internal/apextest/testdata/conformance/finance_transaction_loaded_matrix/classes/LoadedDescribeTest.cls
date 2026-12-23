@IsTest
private class LoadedDescribeTest {
    static String facts() {
        Schema.DescribeSObjectResult typed = FinanceTransaction.SObjectType.getDescribe();
        Schema.DescribeSObjectResult dynamic = Schema.getGlobalDescribe().get('financetransaction').getDescribe();
        Schema.DescribeSObjectResult listed = Schema.describeSObjects(new List<String>{ 'FinanceTransaction' })[0];
        Map<String, Schema.SObjectField> fields = dynamic.fields.getMap();
        return 'del=' + typed.isDeletable() + '/' + dynamic.isDeletable() + '/' + listed.isDeletable()
            + ' cre=' + typed.isCreateable() + '/' + dynamic.isCreateable()
            + ' upd=' + typed.isUpdateable() + '/' + dynamic.isUpdateable()
            + ' leNp=' + FinanceTransaction.LegalEntityId.getDescribe().isNamePointing() + '/' + fields.get('legalentityid').getDescribe().isNamePointing()
            + ' acNp=' + FinanceTransaction.AccountId.getDescribe().isNamePointing() + '/' + fields.get('accountid').getDescribe().isNamePointing()
            + ' leRef=' + String.valueOf(fields.get('legalentityid').getDescribe().getReferenceTo());
    }

    @IsTest static void direct() {
        System.assert(false, 'OBS ' + facts());
    }

    @IsTest static void runAsSelf() {
        String value;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            value = facts();
        }
        System.assert(false, 'OBS ' + value);
    }
}
