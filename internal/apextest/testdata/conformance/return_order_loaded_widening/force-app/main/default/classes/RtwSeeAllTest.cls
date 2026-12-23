@IsTest(SeeAllData=true)
private class RtwSeeAllTest {
    static String failure(Exception error) {
        if (error instanceof DmlException) {
            DmlException dml = (DmlException) error;
            return dml.getDmlType(0) + '|' + String.join(dml.getDmlFieldNames(0), ',');
        }
        return error.getTypeName();
    }
    static SObject loaded() {
        Account a = new Account(Name = 'Rtw');
        insert a;
        SObject row = Schema.getGlobalDescribe().get('ReturnOrder').newSObject(null, true);
        row.put('AccountId', a.Id);
        return row;
    }
    @IsTest static void seeAllUserMode() {
        SObject row = loaded();
        String obs;
        try { Database.insert(row, AccessLevel.USER_MODE); obs = 'OK'; } catch (Exception error) { obs = failure(error); }
        System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory', obs);
    }
    @IsTest static void seeAllDefaults() {
        System.assertEquals('Activated', String.valueOf(loaded().getPopulatedFieldsAsMap().get('StatusCategory')));
    }
}
