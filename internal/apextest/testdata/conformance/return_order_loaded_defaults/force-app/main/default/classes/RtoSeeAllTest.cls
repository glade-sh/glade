@IsTest(SeeAllData=true)
private class RtoSeeAllTest {
    @IsTest static void returnLoadedSeeAll() {
        Account a = new Account(Name = 'Rto');
        insert a;
        SObject row = Schema.getGlobalDescribe().get('ReturnOrder').newSObject(null, true);
        row.put('AccountId', a.Id);
        String obs;
        try { insert row; obs = 'OK'; } catch (DmlException error) { obs = error.getDmlType(0) + '|' + error.getDmlMessage(0) + '|' + String.join(error.getDmlFieldNames(0), ','); }
        System.assertEquals('OK', obs);
    }
}
