@IsTest
private without sharing class QuillModeVERSION {
    @TestSetup static void fixture() { QuillFixture.createReader(); }
    @IsTest static void p03() {
        User reader = QuillFixture.reader();
        QuillFixture.seed(reader.Id);
        List<String> outcome = new List<String>();
        System.runAs(reader) {
            QuillFixture.verifyReader();
            for (AccessLevel mode : new List<AccessLevel>{AccessLevel.USER_MODE, AccessLevel.SYSTEM_MODE}) {
                try {
                    outcome.add(QuillFixture.labels(Database.query(
                        'SELECT Name,(SELECT Name FROM QuillChildren__r ORDER BY Name) FROM QuillParent__c WITH USER_MODE ORDER BY Name',
                        mode), new List<String>{'QuillChildren__r'}));
                } catch (Exception error) {
                    outcome.add(QuillFixture.exceptionKind(error) + ': ' + error.getMessage());
                }
            }
        }
        System.assert(false, 'R4G2|03|' + String.join(outcome, '/'));
    }
}
