@IsTest
private class QwbTwo {
    @IsTest
    static void probe() {
        List<Account> rows = Database.queryWithBinds(
            'SELECT Id FROM Account WHERE Name = :name',
            new Map<String, Object>{'name' => 'glade-qwb'});
        System.assert(false, 'QWB_OK|two|ROWS=' + rows.size());
    }
}
