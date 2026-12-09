@IsTest
private class AuditEligibility {
    private static String backdate(Id recordId) {
        Long start = System.now().getTime();
        while (System.now().getTime() - start < 1500) {}
        try {
            Test.setCreatedDate(recordId, Datetime.newInstanceGmt(2020, 1, 2, 3, 4, 5));
            return 'allowed';
        } catch (Exception ex) {
            return ex.getTypeName() + '|' + ex.getMessage().replace(String.valueOf(recordId), '<id>');
        }
    }

    @IsTest static void deletedAccount() {
        Account a = new Account(Name='Deleted');
        insert a;
        delete a;
        Account initial = [SELECT CreatedDate, SystemModstamp FROM Account WHERE Id = :a.Id ALL ROWS];
        String outcome = backdate(a.Id);
        Account finalRow = [SELECT CreatedDate, SystemModstamp FROM Account WHERE Id = :a.Id ALL ROWS];
        System.assert(false, outcome + '|sameCreated=' + (initial.CreatedDate == finalRow.CreatedDate)
            + '|sameStamp=' + (initial.SystemModstamp == finalRow.SystemModstamp));
    }

    @IsTest(SeeAllData=true) static void allDataAccount() {
        Account a = new Account(Name='Visible');
        insert a;
        Account initial = [SELECT CreatedDate, SystemModstamp FROM Account WHERE Id = :a.Id];
        String outcome = backdate(a.Id);
        Account finalRow = [SELECT CreatedDate, SystemModstamp FROM Account WHERE Id = :a.Id];
        System.assert(false, outcome + '|sameCreated=' + (initial.CreatedDate == finalRow.CreatedDate)
            + '|sameStamp=' + (initial.SystemModstamp == finalRow.SystemModstamp));
    }

    @IsTest static void existingUser() {
        Id actor = UserInfo.getUserId();
        User initial = [SELECT CreatedDate, SystemModstamp FROM User WHERE Id = :actor];
        String outcome = backdate(actor);
        User finalRow = [SELECT CreatedDate, SystemModstamp FROM User WHERE Id = :actor];
        System.assert(false, outcome + '|sameCreated=' + (initial.CreatedDate == finalRow.CreatedDate)
            + '|sameStamp=' + (initial.SystemModstamp == finalRow.SystemModstamp));
    }
}
