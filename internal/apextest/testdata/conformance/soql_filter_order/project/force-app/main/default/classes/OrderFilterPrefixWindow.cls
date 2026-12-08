public class OrderFilterPrefixWindow {
    public static String capture() {
        List<String> observations = new List<String>();
        List<Account> accounts = new List<Account>();
        for (String suffix : new List<String>{'04','01','07','02','05','00','06','03'}) {
            accounts.add(new Account(Name = 'GLAP' + suffix));
        }
        insert accounts;
        List<Contact> contacts = new List<Contact>();
        for (String suffix : new List<String>{'04','01','07','02','05','00','06','03'}) {
            contacts.add(new Contact(LastName = 'GLC04C' + suffix, AccountId = accounts[0].Id));
        }
        insert contacts;
        for (Integer length = 1; length <= 3; length++) {
            String ap = 'GLA'.substring(0, length);
            String cp = 'GLC'.substring(0, length);
            for (String window : new List<String>{'all', '5'}) {
                String limitClause = window == 'all' ? '' : ' LIMIT 5';
                for (String order : new List<String>{'default', 'id', 'field'}) {
                    String accountOrder = order == 'id' ? ' ORDER BY Id' : (order == 'field' ? ' ORDER BY Name' : '');
                    String contactOrder = order == 'id' ? ' ORDER BY Id' : (order == 'field' ? ' ORDER BY LastName DESC' : '');
                    List<Account> rows = Database.query('SELECT Id, Name FROM Account WHERE Name LIKE \'' + ap + '%\'' + accountOrder + limitClause);
                    List<String> names = new List<String>();
                    for (Account a : rows) names.add(a.Name);
                    observations.add(length + '/account/' + window + '/' + order + '|' + String.join(names, ','));
                    if (length == 3) continue;
                    List<Account> parents = Database.query('SELECT Name, (SELECT LastName FROM Contacts WHERE LastName LIKE \'' + cp + '%\'' + contactOrder + limitClause + ') FROM Account WHERE Name LIKE \'GLAP04%\'');
                    names.clear();
                    for (Contact c : parents[0].Contacts) names.add(c.LastName);
                    observations.add(length + '/contacts/' + window + '/' + order + '|' + String.join(names, ','));
                }
            }
        }
        return JSON.serialize(observations);
    }
}
