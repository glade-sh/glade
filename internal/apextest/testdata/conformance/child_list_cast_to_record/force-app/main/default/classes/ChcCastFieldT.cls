@IsTest
private class ChcCastFieldT {
    @IsTest
    static void castField() {
        Account two = ChcRun.stored(2);
        Account one = [SELECT Id, (SELECT Id, LastName FROM Contacts WHERE LastName = 'c0') FROM Account WHERE Id = :two.Id];
        Account none = [SELECT Id, (SELECT Id, LastName FROM Contacts WHERE LastName = 'x') FROM Account WHERE Id = :two.Id];
        String rows = 'ROWS';
        {
            String r = '';
            try {
                r = ((Contact) one.Contacts).LastName;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nchild field of one, cast to Contact: ' + r;
        }
        {
            String r = '';
            try {
                r = ((Contact) two.Contacts).LastName;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nchild field of two, cast to Contact: ' + r;
        }
        {
            String r = '';
            try {
                r = ((Contact) none.Contacts).LastName;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nchild field of none, cast to Contact: ' + r;
        }
        System.assert(false, rows);
    }
}
