public class CallLog {
    public static List<String> calls = new List<String>();
    public static List<Account> make(Integer n) {
        List<Account> rows = new List<Account>();
        for (Integer i = 0; i < n; i++) {
            rows.add(new Account(Name = 'row ' + i));
        }
        return rows;
    }
    public static List<Account> half(Integer n, Boolean oldFirst) {
        List<Account> rows = make(n);
        List<Account> old = new List<Account>();
        for (Integer i = 0; i < n; i++) {
            if (oldFirst ? i < (n + 1) / 2 : Math.mod(i, 2) == 0) {
                old.add(rows[i]);
            }
        }
        insert old;
        return rows;
    }
    public static String seen(String thrown) {
        String rows = 'ROWS\ncalls: ' + String.join(calls, '; ') + '\nthrown: ' + thrown;
        return rows + '\nstatements: ' + Limits.getDmlStatements() + ' rows ' + Limits.getDmlRows();
    }
}
