public class Elm {
    public static List<SObject> kept;
    public List<SObject> own;
    public static List<SObject> property { get; set; }
    public static String k(Object given) {
        return 'Object';
    }
    public static String k(SObject given) {
        return 'SObject';
    }
    public static String k(Account given) {
        return 'Account';
    }
    public static String t(Object given) {
        return 'Object';
    }
    public static String t(List<SObject> given) {
        return 'List<SObject>';
    }
    public static String t(List<Account> given) {
        return 'List<Account>';
    }
    public static String t(List<Object> given) {
        return 'List<Object>';
    }
    public static List<SObject> widened(List<Account> rows) {
        return rows;
    }
    public static List<Object> widest(List<Account> rows) {
        return rows;
    }
    public static List<Account> narrowed(List<SObject> rows) {
        return rows;
    }
    public static List<Account> accounts() {
        return new List<Account>{ new Account(Name = 'n') };
    }
    public static String records(List<SObject> rows) {
        String out = k(rows[0]) + ' ' + k(rows.get(0));
        for (SObject row : rows) {
            out += ' ' + k(row);
        }
        return out;
    }
    public static String objects(List<Object> rows) {
        String out = k(rows[0]) + ' ' + k(rows.get(0));
        for (Object row : rows) {
            out += ' ' + k(row);
        }
        return out;
    }
    public static String narrow(List<Account> rows) {
        String out = k(rows[0]) + ' ' + k(rows.get(0));
        for (Account row : rows) {
            out += ' ' + k(row);
        }
        return out;
    }
}
