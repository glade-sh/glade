public class IdsRun {
    public static List<Account> rows;
    public static String how;
    public static String log = '';
    public static Integer calls = 0;
    public static List<Account> make(Integer n) {
        List<Account> made = new List<Account>();
        for (Integer i = 0; i < n; i++) {
            made.add(new Account(Name = 'row ' + i));
        }
        return made;
    }
    public static String state(List<Account> all) {
        Integer n = 0;
        String at = '';
        for (Integer i = 0; i < all.size(); i++) {
            if (all[i].Id != null) {
                n++;
            }
            if (i == 0 || i == 1 || Math.mod(i, 200) == 0 || i == all.size() - 1) {
                at += all[i].Id == null ? '-' : '+';
            }
        }
        return n + ' of ' + all.size() + ' ' + at;
    }
    public static void see(String event, List<Account> given) {
        calls++;
        log += '\n' + calls + ' ' + event + ' ' + given.size() + ' from ' + given[0].Name + ': ' + state(rows) + ', Trigger.new ' + state(given);
    }
    public static String finish(String result, List<Account> held) {
        return 'ROWS' + log + '\nresult: ' + result + '\nafterwards: static ' + state(rows) + ', variable ' + state(held) + '\nstored: ' + [SELECT COUNT() FROM Account WHERE Name LIKE 'row %'];
    }
    public static String said(Exception e) {
        return e.getTypeName() + ' ' + e.getMessage().replaceAll('001[a-zA-Z0-9]{15}', 'ID');
    }
}
