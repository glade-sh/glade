@IsTest
private class FieldsAll {
    @IsTest
    static void probe() {
        List<Account> rows = [SELECT FIELDS(ALL) FROM Account LIMIT 200];
        System.assert(false, 'FIELDS_OBS|all|ROWS=' + rows.size());
    }
}
