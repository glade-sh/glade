@IsTest(SeeAllData=false)
private class GqLimitTwo {
    @IsTest static void probe() {
        List<Group> rows = Database.query('SELECT Id FROM Group ORDER BY Id LIMIT 2');
        System.assertEquals(true, rows.size() < 2, 'visible=' + rows.size());
    }
}
