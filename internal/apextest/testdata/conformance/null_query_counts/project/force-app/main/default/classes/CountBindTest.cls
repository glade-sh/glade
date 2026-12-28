@IsTest private class CountBindTest {
    @IsTest static void counts() {
        List<String> notes = new List<String>();
        for (Integer n : new List<Integer>{null, 1}) {
            try { List<Account> a = [SELECT Id FROM Account LIMIT :n]; notes.add('limit ok'); }
            catch (Exception e) { notes.add('limit ' + e.getTypeName() + ' ' + e.getMessage()); }
            try { List<Account> a = [SELECT Id FROM Account LIMIT 1 OFFSET :n]; notes.add('offset ok'); }
            catch (Exception e) { notes.add('offset ' + e.getTypeName() + ' ' + e.getMessage()); }
            try { List<Account> a = [SELECT Id FROM Account WHERE NumberOfEmployees = :n LIMIT 1]; notes.add('filter ok'); }
            catch (Exception e) { notes.add('filter ' + e.getTypeName() + ' ' + e.getMessage()); }
            try { List<Account> a = Database.query('SELECT Id FROM Account LIMIT :n'); notes.add('dynamic ok'); }
            catch (Exception e) { notes.add('dynamic ' + e.getTypeName() + ' ' + e.getMessage()); }
        }
        System.assert(false, 'OBS|' + String.join(notes, ' / '));
    }
}
