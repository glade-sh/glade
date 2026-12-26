// Two records that may hold one parent record: is it one, and who sees a write to it?
public class ShrRun {
    public static List<String> log = new List<String>();

    static String name(SObject a) {
        return a == null ? 'null' : String.valueOf(a.get('Name'));
    }
    // Writes through b, then through a.
    public static String two(Contact a, Contact b) {
        String answer = 'one contact ' + (a === b) + ', one parent ' + (a.Account === b.Account) + ', read twice one ' + (a.Account === a.Account);
        b.Account.Name = 'by b';
        answer += '; by b: ' + name(a.Account) + ' / ' + name(b.Account);
        a.Account.Name = 'by a';
        return answer + '; by a: ' + name(a.Account) + ' / ' + name(b.Account);
    }
    public static Contact made() {
        return new Contact(LastName = 'a', Account = new Account(Name = 'acc'));
    }
    public static Account stored() {
        Account parent = new Account(Name = 'acc');
        insert parent;
        insert new List<Contact>{ new Contact(LastName = 'a', AccountId = parent.Id), new Contact(LastName = 'b', AccountId = parent.Id) };
        return parent;
    }
    public static List<Contact> rows() {
        return [SELECT Id, LastName, Account.Name, Owner.Name FROM Contact WHERE Account.Name = 'acc' ORDER BY LastName];
    }
}
