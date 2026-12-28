public class HitRows {
    // text: 'same' gives every record one literal, 'own' gives each its own text of 100 characters, 'none' a name only
    public static List<Account> make(Integer n, String text) {
        List<Account> rows = new List<Account>();
        for (Integer i = 0; i < n; i++) {
            Account a = new Account(Name = 'row ' + i);
            if (text == 'same') {
                a.Description = 'text of forty characters, the same length';
            } else if (text == 'own') {
                a.Description = ('' + (1000 + i)).repeat(25);
            }
            rows.add(a);
        }
        return rows;
    }
    public static void handler(List<Account> args) {
        HitSeen.entry=Limits.getHeapSize();
    }
    public static void retain(List<Account> args) {
        HitSeen.entry=Limits.getHeapSize();
        HitSeen.kept=args;
        HitSeen.keptHeap=Limits.getHeapSize();
    }
}

