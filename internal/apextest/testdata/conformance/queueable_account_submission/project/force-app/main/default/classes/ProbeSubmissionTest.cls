@IsTest(SeeAllData=false)
private class ProbeSubmissionTest {
    private static void recordJob(String route, Id jobId, Integer accountCount) {
        List<AsyncApexJob> jobs = [
            SELECT Status, NumberOfErrors FROM AsyncApexJob WHERE Id=:jobId
        ];
        System.debug('SUBMISSION_ROW|' + route + '|' + jobs.size() + '|' +
            (jobs.isEmpty() ? 'absent' : jobs[0].Status) + '|' +
            (jobs.isEmpty() ? 'absent' : String.valueOf(jobs[0].NumberOfErrors)) + '|' +
            accountCount);
        System.assertEquals(1, jobs.size(), 'Matching job count');
        System.assertEquals('Completed', jobs[0].Status, 'Job status');
        System.assertEquals(0, jobs[0].NumberOfErrors, 'Job errors');
    }

    @IsTest static void directEnqueue() {
        System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name='Async example result']);
        Test.startTest();
        Id jobId = System.enqueueJob(new ProbeInsertAccount());
        Test.stopTest();
        System.debug([SELECT Status, NumberOfErrors FROM AsyncApexJob WHERE Id=:jobId]);
        recordJob('direct', jobId, [SELECT COUNT() FROM Account WHERE Name='Async example result']);
        System.assertEquals(1, [SELECT COUNT() FROM Account WHERE Name='Async example result']);
    }

    @IsTest static void controllerSubmit() {
        Account fixture = new Account(Name='Submission fixture');
        insert fixture;
        Id fixtureId = fixture.Id;
        ProbeSubmissionController controller = new ProbeSubmissionController();
        controller.submittedName = 'Async example result';
        System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Id!=:fixtureId AND Name='Async example result']);
        Test.startTest();
        Id jobId = controller.submit();
        Test.stopTest();
        Integer matches = [SELECT COUNT() FROM Account WHERE Id!=:fixtureId AND Name='Async example result'];
        recordJob('controller', jobId, matches);
        System.assertEquals(1, matches);
    }

    @IsTest static void synchronousInsert() {
        System.assertEquals(0, [SELECT COUNT() FROM Account WHERE Name='Async example result']);
        Test.startTest();
        insert new Account(Name='Async example result');
        Test.stopTest();
        Integer matches = [SELECT COUNT() FROM Account WHERE Name='Async example result'];
        System.debug('SUBMISSION_ROW|sync|-|-|-|' + matches);
        System.assertEquals(1, matches);
    }
}
