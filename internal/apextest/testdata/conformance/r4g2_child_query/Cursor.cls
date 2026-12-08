@IsTest
private without sharing class QuillCursorVERSION {
    @TestSetup static void fixture() { QuillFixture.createReader(); }
    @IsTest static void p04() {
        User reader = QuillFixture.reader();
        QuillFixture.seed(reader.Id);
        String outcome;
        System.runAs(reader) {
            QuillFixture.verifyReader();
            try {
                Database.PaginationCursor cursor = Database.getPaginationCursor(
                    'SELECT Name,(SELECT Name FROM QuillChildren__r ORDER BY Name) FROM QuillParent__c WITH USER_MODE ORDER BY Name');
                outcome = QuillFixture.labels(cursor.fetchPage(0, 1).getRecords(), new List<String>{'QuillChildren__r'});
            } catch (Exception error) {
                outcome = QuillFixture.exceptionKind(error) + ': ' + error.getMessage();
            }
        }
        System.assert(false, 'R4G2|04|' + outcome);
    }
}
