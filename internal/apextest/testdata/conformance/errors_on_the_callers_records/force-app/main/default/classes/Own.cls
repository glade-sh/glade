public class Own {
    public static List<Account> rows;
    public static String act;
    public static Integer calls = 0;
    public static String log = '';
    public static void store() {
        rows = new List<Account>();
        for (Integer i = 0; i < 201; i++) {
            rows.add(new Account(Name = 'row ' + i));
        }
    }
    static String at(Integer i) {
        Account a = rows[i];
        return i + ' ' + (a.Id == null ? 'no Id' : 'Id') + ' ' + a.hasErrors() + ' ' + a.getErrors().size() + (a.getErrors().isEmpty() ? '' : ' ' + a.getErrors()[0].getMessage());
    }
    public static String state() {
        return '[' + at(0) + '] [' + at(200) + ']';
    }
    public static void called(String event, List<Account> given) {
        calls++;
        log += '\n' + calls + ' ' + event + ' ' + given.size() + ' from ' + given[0].Name + ': ' + state();
        if (act == calls + ' ' + event + ' first' || act == calls + ' ' + event + ' last') {
            try {
                rows[act.endsWith('first') ? 0 : 200].addError('refused');
                log += ', added: ' + state() + ' Trigger.new[0] ' + given[0].hasErrors();
            } catch (Exception e) {
                log += ', ' + e.getTypeName() + ' ' + e.getMessage();
            }
        }
        if (act == 'trigger' && calls == 1) {
            given[0].addError('refused');
            log += ', added to Trigger.new[0]: ' + state() + ' Trigger.new[0] ' + given[0].hasErrors();
        }
    }
    public static String results(List<Database.SaveResult> all) {
        Integer n = 0;
        String out = '';
        for (Integer i = 0; i < all.size(); i++) {
            if (all[i].isSuccess()) {
                n++;
            } else {
                out += ', row ' + i + ' ' + all[i].getErrors()[0].getStatusCode() + ' ' + all[i].getErrors()[0].getMessage();
            }
        }
        return n + ' saved' + out;
    }
    public static void run(String what, String how) {
        store();
        if (how.startsWith('update')) {
            insert rows;
            for (Account a : rows) {
                a.Site = 'new';
            }
        }
        act = what;
        String r = 'done';
        try {
            if (how == 'insert') {
                insert rows;
            } else if (how == 'insertPartial') {
                r = results(Database.insert(rows, false));
            } else if (how == 'update') {
                update rows;
            } else {
                r = results(Database.update(rows, false));
            }
        } catch (Exception e) {
            r = (e.getTypeName() + ' ' + e.getMessage()).replaceAll('001[a-zA-Z0-9]{15}', 'ID');
        }
        act = null;
        Integer ids = 0;
        for (Account a : rows) {
            ids += a.Id == null ? 0 : 1;
        }
        System.assert(false, 'ROWS' + log + '\nresult: ' + r + '\nafterwards: ' + state() + ' Ids ' + ids + '\nstored: ' + [SELECT COUNT() FROM Account] + ', changed ' + [SELECT COUNT() FROM Account WHERE Site = 'new']);
    }
}
