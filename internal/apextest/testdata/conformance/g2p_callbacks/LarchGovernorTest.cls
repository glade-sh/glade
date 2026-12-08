@IsTest private class LarchGovernorTest {
    @IsTest static void capAtStop() {
        Test.startTest();
        System.enqueueJob(new LarchQueue('Larch-stop'));
        Test.stopTest();
        List<Account> rows = [SELECT Description FROM Account WHERE Name='Larch-stop'];
        System.assert(false,'G6|'+(rows.isEmpty() ? 'missing callback' : rows[0].Description));
    }

    @IsTest static void mixedSubmissions() {
        Integer submitted = 0;
        try {
            for (Integer i=0; i<50; i++) {
                System.enqueueJob(new LarchQueue('Larch-unused'));
                submitted++;
            }
            LarchQueue.noop();
            submitted++;
        } catch (Exception e) {
            System.assert(false,'G6|'+submitted+':'+e.getTypeName()+':'+e.getMessage());
        }
        System.assert(false,'G6|'+String.valueOf(submitted));
    }
}
