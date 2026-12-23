@IsTest public class N1UraH {
    public static List<Id> accounts(Integer n) {
        List<Account> rows = new List<Account>();
        for (Integer i = 0; i < n; i++) rows.add(new Account(Name = 'N1 ' + i));
        insert rows;
        List<Id> ids = new List<Id>();
        for (Account a : rows) ids.add(a.Id);
        return ids;
    }
    public static List<Id> contacts(Integer n) {
        List<Contact> rows = new List<Contact>();
        for (Integer i = 0; i < n; i++) rows.add(new Contact(LastName = 'N1 ' + i));
        insert rows;
        List<Id> ids = new List<Id>();
        for (Contact a : rows) ids.add(a.Id);
        return ids;
    }
    static String key(Id value) { return String.valueOf(value).left(15); }
    public static String report(String label, List<Id> input, List<UserRecordAccess> rows) {
        List<String> given = new List<String>(); List<String> order = new List<String>();
        Map<String, Integer> at = new Map<String, Integer>();
        for (Integer i = 0; i < input.size(); i++) { given.add(String.valueOf(key(input[i]).hashCode())); if (!at.containsKey(key(input[i]))) at.put(key(input[i]), i); }
        for (UserRecordAccess row : rows) order.add(String.valueOf(at.get(key(row.RecordId))));
        return label + ' in=' + String.join(given, ',') + ' out=' + String.join(order, ',');
    }
    public static List<UserRecordAccess> ask(List<Id> ids) {
        return [SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = :UserInfo.getUserId() AND RecordId IN :ids];
    }
    public static List<Id> reversed(List<Id> ids) {
        List<Id> out = new List<Id>();
        for (Integer i = ids.size() - 1; i >= 0; i--) out.add(ids[i]);
        return out;
    }
}
