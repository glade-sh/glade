@IsTest
private class QuillDirectVERSION {
    @IsTest static void probe() {
        String outcome;
        System.runAs(new User(Id=UserInfo.getUserId())) {
            try {
                Database.getPaginationCursor('SELECT Name,(SELECT LastName FROM Contacts ORDER BY LastName) FROM Account');
                outcome = 'OK';
            } catch (Exception error) {
                outcome = QuillFixture.exceptionKind(error) + ': ' + error.getMessage();
            }
        }
        System.assert(false, 'R4G2|04-bare|' + outcome);
    }
}
