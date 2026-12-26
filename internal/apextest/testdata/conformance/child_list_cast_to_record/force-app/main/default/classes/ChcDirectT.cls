@IsTest
private class ChcDirectT {
    @IsTest
    static void direct() {
        Account two = ChcRun.stored(2);
        Account one = [SELECT Id, (SELECT Id, LastName FROM Contacts WHERE LastName = 'c0') FROM Account WHERE Id = :two.Id];
        Account none = [SELECT Id, (SELECT Id, LastName FROM Contacts WHERE LastName = 'x') FROM Account WHERE Id = :two.Id];
        String rows = 'ROWS';
        {
            String r = '';
            try {
                Contact c = [SELECT LastName FROM Contact WHERE LastName = 'c0'];
                r = c.LastName;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of one, assigned to Contact: ' + r;
        }
        {
            String r = '';
            try {
                SObject s = [SELECT LastName FROM Contact WHERE LastName = 'c0'];
                r = (String) s.get('LastName');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of one, assigned to SObject: ' + r;
        }
        {
            String r = '';
            try {
                r = ((Contact) [SELECT LastName FROM Contact WHERE LastName = 'c0']).LastName;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of one, cast to Contact: ' + r;
        }
        {
            String r = '';
            try {
                Contact c = one.Contacts;
                r = c.LastName;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nchild field of one, assigned to Contact: ' + r;
        }
        {
            String r = '';
            try {
                Contact c = [SELECT LastName FROM Contact];
                r = c.LastName;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of two, assigned to Contact: ' + r;
        }
        {
            String r = '';
            try {
                SObject s = [SELECT LastName FROM Contact];
                r = (String) s.get('LastName');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of two, assigned to SObject: ' + r;
        }
        {
            String r = '';
            try {
                r = ((Contact) [SELECT LastName FROM Contact]).LastName;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of two, cast to Contact: ' + r;
        }
        {
            String r = '';
            try {
                Contact c = two.Contacts;
                r = c.LastName;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nchild field of two, assigned to Contact: ' + r;
        }
        {
            String r = '';
            try {
                Contact c = [SELECT LastName FROM Contact WHERE LastName = 'x'];
                r = c.LastName;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of none, assigned to Contact: ' + r;
        }
        {
            String r = '';
            try {
                SObject s = [SELECT LastName FROM Contact WHERE LastName = 'x'];
                r = (String) s.get('LastName');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of none, assigned to SObject: ' + r;
        }
        {
            String r = '';
            try {
                r = ((Contact) [SELECT LastName FROM Contact WHERE LastName = 'x']).LastName;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of none, cast to Contact: ' + r;
        }
        {
            String r = '';
            try {
                Contact c = none.Contacts;
                r = c.LastName;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nchild field of none, assigned to Contact: ' + r;
        }
        System.assert(false, rows);
    }
}
