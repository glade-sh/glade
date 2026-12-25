public class PlfParentRow {
    public static String run() { List<String> t = new List<String>(); Account p = new Account(Name = 'p'); Contact c = new Contact(LastName = 'c'); c.Account = p; p.Phone = '1'; t.add('parent=' + (c.Account.Phone)); t.add('same=' + (c.Account === p)); c.Account.Phone = '2'; t.add('own=' + (p.Phone)); return String.join(t, ' '); }
}
