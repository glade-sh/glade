@IsTest(SeeAllData=false)
private class SampleIntakeProbeTest {
    private static final String RAW = '{"key":"probe","title":"Sample"}';

    private static List<SampleIntake__c> observeIntake(String stage) {
        List<SampleIntake__c> rows = [SELECT Raw__c, DecodedKey__c, WorkerResult__c, OutputResult__c
                                      FROM SampleIntake__c WHERE Name='Sample'];
        System.debug('SAMPLE|' + stage + '|intake-count=' + rows.size());
        for (SampleIntake__c intake : rows) {
            System.debug('SAMPLE|' + stage + '|raw=' + intake.Raw__c + '|decoded=' + intake.DecodedKey__c
                + '|worker=' + intake.WorkerResult__c + '|output=' + intake.OutputResult__c);
        }
        return rows;
    }

    private static void assertOutput() {
        List<Account> result = [SELECT ImportKey__c, Name FROM Account WHERE ImportKey__c='probe'];
        System.debug('SAMPLE|lookup|count=' + result.size());
        for (Account row : result) {
            System.debug('SAMPLE|row|' + row.ImportKey__c + '|' + row.Name);
        }
        System.assertEquals(1, result.size());
        System.assertEquals('probe', result[0].ImportKey__c);
        System.assertEquals('Sample', result[0].Name);
    }

    private static void assertWorker(List<SampleIntake__c> rows) {
        System.assertEquals(1, rows.size());
        System.assertEquals(RAW, rows[0].Raw__c);
        System.assertEquals('probe', rows[0].DecodedKey__c);
        System.assertEquals('written', rows[0].WorkerResult__c);
        System.assertEquals('success=true,errors=0,codes=', rows[0].OutputResult__c);
    }

    @IsTest
    private static void restPost() {
        System.debug('SAMPLE|case|REST');
        SampleIntake.outputEnabled();
        RestRequest request = new RestRequest();
        request.httpMethod = 'POST';
        request.requestURI = '/services/apexrest/sample-intake';
        request.requestBody = Blob.valueOf(RAW);
        RestContext.request = request;
        RestContext.response = new RestResponse();
        Test.startTest();
        SampleIntake.accept();
        List<SampleIntake__c> initial = observeIntake('before-drain');
        Test.stopTest();
        String body = RestContext.response.responseBody == null ? null : RestContext.response.responseBody.toString();
        System.debug('SAMPLE|after-drain|status=' + RestContext.response.statusCode + '|body=' + body);
        List<SampleIntake__c> processed = observeIntake('after-drain');
        assertOutput();
        System.assertEquals(202, RestContext.response.statusCode);
        System.assertEquals('queued', body);
        System.assertEquals(1, initial.size());
        System.assertEquals(RAW, initial[0].Raw__c);
        System.assertEquals(null, initial[0].WorkerResult__c);
        assertWorker(processed);
    }

    @IsTest
    private static void directWorker() {
        System.debug('SAMPLE|case|direct-worker');
        SampleIntake.intakeEnabled();
        SampleIntake__c intake = new SampleIntake__c(Name='Sample', Raw__c=RAW);
        Database.SaveResult saved = Database.insert(intake, false);
        System.debug('SAMPLE|intake-save|' + SampleIntake.summarize(saved));
        observeIntake('before-worker');
        System.assert(saved.isSuccess());
        Test.startTest();
        SampleIntake.process(intake.Id);
        Test.stopTest();
        List<SampleIntake__c> processed = observeIntake('after-worker');
        assertOutput();
        assertWorker(processed);
    }

    @IsTest
    private static void directOutput() {
        System.debug('SAMPLE|case|direct-output');
        SampleIntake.outputEnabled();
        Test.startTest();
        Database.SaveResult output = Database.insert(new Account(Name='Sample', ImportKey__c='probe'), false);
        System.debug('SAMPLE|output-save|' + SampleIntake.summarize(output));
        Test.stopTest();
        assertOutput();
        System.assert(output.isSuccess());
        System.assertEquals(0, output.getErrors().size());
    }

    @IsTest
    private static void directKeyLookup() {
        Schema.DescribeFieldResult field = Account.ImportKey__c.getDescribe();
        System.debug('SAMPLE|key-describe|read=' + field.isAccessible() + '|create=' + field.isCreateable()
            + '|update=' + field.isUpdateable());
        Database.SaveResult saved = Database.insert(new Account(Name='Sample', ImportKey__c='probe'), false);
        System.debug('SAMPLE|output-save|' + SampleIntake.summarize(saved));
        List<Account> result = [SELECT ImportKey__c FROM Account WHERE ImportKey__c='probe'];
        System.debug('SAMPLE|key-lookup|count=' + result.size());
        System.assertEquals(1, result.size());
        System.assertEquals('probe', result[0].ImportKey__c);
    }
}
