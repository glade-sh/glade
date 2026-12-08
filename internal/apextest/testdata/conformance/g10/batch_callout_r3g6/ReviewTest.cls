@IsTest private class ReviewTest {
    private class Mock implements HttpCalloutMock {
        public HttpResponse respond(HttpRequest request) { return new HttpResponse(); }
    }
    @IsTest static void batch() {
        Test.setMock(HttpCalloutMock.class, new Mock());
        Test.startTest();
        Database.executeBatch(new ReviewBatch());
        Test.stopTest();
        List<String> findings = new List<String>();
        for(Account a : [SELECT Description FROM Account WHERE Name LIKE 'Review-probe-%' ORDER BY Name]) findings.add(a.Description);
        System.assert(false, 'REVIEW|' + String.join(findings, '###'));
    }
}
