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
    public static String run(String save, Integer n, String text) {
        Integer empty = Limits.getHeapSize();
        List<Account> rows = make(n, text);
        if (save == 'update') {
            insert rows;
            for (Account a : rows) {
                a.Site = 'site';
            }
        }
        HitSeen.refuse = save == 'refused';
        HitSeen.active = true;
        Integer before = Limits.getHeapSize();
        if (save == 'insert') {
            insert rows;
        } else if (save == 'update') {
            update rows;
        } else if (save == 'held') {
            HitSeen.held = rows;
            rows = null;
            insert HitSeen.held;
        } else if (save == 'called') {
            called();
        } else if (save == 'handed') {
            handed(rows);
        } else {
            Database.insert(rows, false);
        }
        return seen(empty, before);
    }
    public static String unheld(Integer n, String text) {
        Integer empty = Limits.getHeapSize();
        HitSeen.active = true;
        Integer before = Limits.getHeapSize();
        insert make(n, text);
        return seen(empty, before);
    }
    static void called() {
        HitSeen.figures.add(Limits.getHeapSize());
        HitSeen.calls.add('called method');
    }
    static void handed(List<Account> rows) {
        HitSeen.figures.add(Limits.getHeapSize());
        HitSeen.calls.add('method with the list');
    }
    static String seen(Integer empty, Integer before) {
        Integer after = Limits.getHeapSize();
        HitSeen.active = false;
        String rows = 'ROWS\nbefore the save, the list: ' + (before - empty);
        for (Integer i = 0; i < HitSeen.calls.size(); i++) {
            rows += '\n' + (i + 1) + ' ' + HitSeen.calls[i] + ': ' + (HitSeen.figures[i] - empty);
        }
        return rows + '\nafter: ' + (after - empty);
    }
}
