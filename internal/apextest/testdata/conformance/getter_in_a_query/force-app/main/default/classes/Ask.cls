public class Ask {
    // good returns the value, boom throws every time, shy only the first time, none returns null.
    public static final List<String> MODES = new List<String>{ 'good', 'boom', 'shy', 'none' };
    public static String mode;
    public static Integer asked;
    public static String log;
    public static Account given = new Account();
    public Integer count = 3;
    public String text = 'abc';
    public Account record = new Account();
    public Id parent;
    public static void start(String m) {
        mode = m;
        asked = 0;
        log = '';
    }
    static Boolean turn(String name) {
        asked++;
        log += name + ';';
        if (mode == 'boom' || (mode == 'shy' && asked == 1)) {
            throw new IllegalArgumentException('ask ' + asked);
        }
        return mode != 'none';
    }
    public static String word { get { return turn('word') ? 'abc' : null; } }
    public static String other { get { return turn('other') ? 'site' : null; } }
    public static Integer few { get { return turn('few') ? 3 : null; } }
    public static Integer skip { get { return turn('skip') ? 1 : null; } }
    public static List<String> words { get { return turn('words') ? new List<String>{ 'abc' } : null; } }
    public static Ask one { get { return turn('one') ? new Ask() : null; } }
    public static Account record1 { get { return turn('record1') ? new Account() : null; } }
    public static Account givenRecord { get { return turn('givenRecord') ? given : null; } }
    public static List<Account> records { get { return turn('records') ? new List<Account>{ new Account() } : null; } }
    public String ownWord { get { return turn('ownWord') ? 'abc' : null; } }
    public Integer ownFew { get { return turn('ownFew') ? 3 : null; } }
    public Account ownRecord { get { return turn('ownRecord') ? new Account() : null; } }
    public static String getWord() {
        return turn('getWord') ? 'abc' : null;
    }
    public static Integer getFew() {
        return turn('getFew') ? 3 : null;
    }
    public static Account getRecord() {
        return turn('getRecord') ? new Account() : null;
    }
    public static String said(Exception e) {
        return e.getTypeName() + ' ' + e.getMessage();
    }
    public static String line(String result) {
        return '\n' + mode + ': ' + result + ' asked ' + asked + ' ' + log;
    }
    public static void rows(Integer n) {
        List<Account> made = new List<Account>();
        for (Integer i = 0; i < n; i++) {
            made.add(new Account(Name = 'abc', Site = 'site'));
        }
        insert made;
    }
}
