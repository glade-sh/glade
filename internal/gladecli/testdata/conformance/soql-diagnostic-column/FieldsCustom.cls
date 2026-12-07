@IsTest
private class FieldsCustom {
    @IsTest
    static void probe() {
        List<Account> rows = [SELECT FIELDS(CUSTOM) FROM Account LIMIT 5];
        System.assert(false, 'FIELDS_OBS|custom|ROWS=' + rows.size());
    }
}
