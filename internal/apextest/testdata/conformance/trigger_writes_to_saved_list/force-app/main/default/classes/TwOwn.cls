// A statement saves what a static holds, and the trigger gives that static another value.
public class TwOwn {
    public List<Account> held;
    public static List<Account> rows;
    public static List<Account> property { get; set; }
    public static TwOwn box = new TwOwn();
    public static Account single;
    static List<Account> another;
    static String swap = 'none';

    public static void swapped(Boolean before) {
        if (swap == (before ? 'before' : 'after')) {
            swap = 'none';
            rows = another;
            property = another;
            box.held = another;
            single = another[0];
        }
    }
    static void save(String op, String how) {
        if (how == 'static') {
            if (op == 'insert') { insert rows; } else if (op == 'update') { update rows; } else if (op == 'upsert') { upsert rows; } else { delete rows; }
        } else if (how == 'Database') {
            if (op == 'insert') { Database.insert(rows); } else if (op == 'update') { Database.update(rows); } else if (op == 'upsert') { Database.upsert(rows); } else { Database.delete(rows); }
        } else if (how == 'property') {
            if (op == 'insert') { insert property; } else if (op == 'update') { update property; } else if (op == 'upsert') { upsert property; } else { delete property; }
        } else if (how == 'field') {
            if (op == 'insert') { insert box.held; } else if (op == 'update') { update box.held; } else if (op == 'upsert') { upsert box.held; } else { delete box.held; }
        } else if (how == 'record') {
            if (op == 'insert') { insert single; } else if (op == 'update') { update single; } else if (op == 'upsert') { upsert single; } else { delete single; }
        } else if (how == 'element') {
            if (op == 'insert') { insert rows[0]; } else if (op == 'update') { update rows[0]; } else if (op == 'upsert') { upsert rows[0]; } else { delete rows[0]; }
        }
    }
    public static String run(String op, Integer n, String how, String place) {
        List<Account> kept = new List<Account>();
        for (Integer i = 0; i < n; i++) {
            kept.add(new Account(Name = 'row ' + i));
        }
        if (op == 'update' || op == 'delete') {
            insert kept;
        }
        Account first = kept[0];
        another = new List<Account>{ new Account(Name = 'another') };
        rows = kept;
        property = kept;
        box.held = kept;
        single = first;
        swap = place;
        String thrown = 'none';
        try {
            save(op, how);
        } catch (Exception e) {
            thrown = e.getTypeName();
        }
        List<Account> now = how == 'property' ? property : how == 'field' ? box.held : rows;
        String answer = 'ROWS\nthe variable: ';
        if (how == 'record') {
            answer += (single === another[0] ? 'another' : single === first ? 'the saved record' : 'a third') + ' ' + single.Name;
        } else {
            answer += (now === another ? 'another' : now === kept ? 'the saved list' : 'a third') + ', size ' + now.size();
        }
        Integer ids = 0;
        for (Account a : kept) {
            ids += a.Id == null ? 0 : 1;
        }
        List<String> names = new List<String>();
        for (AggregateResult r : [SELECT Name n, COUNT(Id) c FROM Account WHERE Name IN ('another', 'row 0') GROUP BY Name ORDER BY Name]) {
            names.add(String.valueOf(r.get('n')));
        }
        return answer + '\nIds: saved ' + ids + ' of ' + kept.size() + ', another ' + (another[0].Id != null) + '\nstored: ' + [SELECT COUNT() FROM Account WHERE Name LIKE 'row %' OR Name = 'another'] + ' ' + names + ', thrown ' + thrown;
    }
}
