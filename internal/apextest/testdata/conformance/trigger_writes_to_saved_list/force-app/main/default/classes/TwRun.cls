// Saves a list, and a trigger that runs meanwhile writes to one record of it.
public class TwRun {
    public static List<Account> rows; // the list that is being saved
    static Integer target; // the record the trigger writes to
    static Integer turn; // the before or after trigger call that writes
    static Boolean refuse, after, done;
    static String how;
    static Integer befores = 0, afters = 0;
    static List<String> seen = new List<String>();

    static String field(SObject a, String name) {
        try {
            return String.valueOf(a.get(name));
        } catch (SObjectException e) {
            return 'not queried';
        }
    }
    static String show(SObject a) {
        return field(a, 'Description') + ' ' + field(a, 'Phone');
    }

    public static void fire(Boolean before, List<Account> chunk) {
        Integer call = before ? ++befores : ++afters;
        String place = (before ? 'before' : 'after') + call + '(' + chunk.size() + ')';
        Account mine;
        for (Account a : chunk) {
            if (refuse && before && a.Name == 'row 0') {
                a.addError('refused');
            }
            if (a.Name == 'row ' + target) {
                mine = a;
            }
        }
        if (!done && before != after && call == turn) {
            done = true;
            Account held = rows[target];
            if (how == 'field') {
                held.Description = 'by trigger';
                held.Phone = '4711';
            } else if (how == 'replace') {
                rows[target] = new Account(Name = 'row ' + target, Description = 'replaced', Phone = '4711');
            } else if (how == 'add') {
                rows.add(new Account(Name = 'row added', Description = 'added'));
            } else if (how == 'remove') {
                rows.remove(target);
            } else if (how == 'clear') {
                rows.clear();
            }
            place += ' writes' + (mine === held ? ' its own record' : '');
        }
        seen.add(place + (mine == null ? '' : ' has ' + show(mine)));
    }

    public static String run(String op, Integer n, Integer target, Integer turn, Boolean partial, Boolean refuse, Boolean after, String how) {
        List<Account> list1 = new List<Account>();
        for (Integer i = 0; i < n; i++) {
            list1.add(new Account(Name = 'row ' + i, Description = 'made'));
        }
        if (op == 'update' || op == 'queried' || op == 'delete') {
            insert list1;
        }
        if (op == 'queried') {
            Map<String, Account> byName = new Map<String, Account>();
            for (Account a : [SELECT Id, Name, Description FROM Account WHERE Name LIKE 'row %']) {
                byName.put(a.Name, a);
            }
            for (Integer i = 0; i < n; i++) {
                list1[i] = byName.get('row ' + i);
            }
        }
        if (op == 'update' || op == 'queried') {
            for (Account a : list1) {
                a.Description = 'changed';
            }
        }
        Account other = list1[target]; // a second variable with the same record
        TwRun.target = target;
        TwRun.turn = turn;
        TwRun.refuse = refuse;
        TwRun.after = after;
        TwRun.how = how;
        TwRun.done = false;
        TwRun.rows = list1;
        String thrown = 'none';
        try {
            if (op == 'insert') {
                Database.insert(list1, !partial);
            } else if (op == 'one') {
                Database.insert(list1[target], !partial);
            } else if (op == 'sobjects') {
                Database.insert((List<SObject>) list1, !partial);
            } else if (op == 'upsert') {
                Database.upsert(list1, !partial);
            } else if (op == 'delete') {
                Database.delete(list1, !partial);
            } else {
                Database.update(list1, !partial);
            }
        } catch (Exception e) {
            thrown = e.getTypeName();
        }
        TwRun.rows = null;
        List<Account> stored = [SELECT Description, Phone FROM Account WHERE Name = :('row ' + target)];
        return 'ROWS\nvariable: ' + (target < list1.size() ? show(list1[target]) + ' id ' + (list1[target].Id != null) + ' same ' + (list1[target] === other) : 'none') +
            '\nother: ' + show(other) + ' id ' + (other.Id != null) +
            '\nstored: ' + (stored.isEmpty() ? 'none' : show(stored[0])) + ' of ' + [SELECT COUNT() FROM Account WHERE Name LIKE 'row %'] +
            '\nsize: ' + list1.size() + ' thrown: ' + thrown +
            '\ntriggers: ' + String.join(seen, '; ');
    }
}
