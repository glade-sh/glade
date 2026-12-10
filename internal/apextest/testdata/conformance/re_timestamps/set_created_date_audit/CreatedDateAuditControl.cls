@IsTest
private class CreatedDateAuditControl {
    private static String audit(Account row) {
        return row.CreatedDate.getTime() + '/' + row.LastModifiedDate.getTime() + '/' + row.SystemModstamp.getTime();
    }
    @IsTest static void observe() {
        insert new List<Account>{ new Account(Name='A'), new Account(Name='B') };
        List<Account> initial = [SELECT Id, CreatedDate, LastModifiedDate, SystemModstamp FROM Account ORDER BY Name];
        Long deadline = System.currentTimeMillis() + 1200;
        while (System.currentTimeMillis() < deadline && Limits.getCpuTime() < 7000) {}
        System.assert(System.currentTimeMillis() >= deadline, 'clock boundary');
        Test.setCreatedDate(initial[0].Id, Datetime.newInstanceGmt(2000,1,1,0,0,0));
        List<Account> finalRows = [SELECT Id, CreatedDate, LastModifiedDate, SystemModstamp FROM Account ORDER BY Name];
        System.assert(false, 'AUDIT|' + audit(initial[0]) + '|' + audit(finalRows[0]) +
            '|' + audit(initial[1]) + '|' + audit(finalRows[1]));
    }
}
