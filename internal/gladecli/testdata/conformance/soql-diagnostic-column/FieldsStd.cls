@IsTest
private class FieldsStd {
    @IsTest
    static void probe() {
        List<Account> rows = [SELECT FIELDS(STANDARD) FROM Account LIMIT 5];
        System.assert(false, 'FIELDS_OBS|standard|ROWS=' + rows.size());
    }
}
