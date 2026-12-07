@IsTest private class Gatef0566d9a365734e7 { public class SwpSched implements Schedulable { public void execute(SchedulableContext c) {} } @IsTest static void probe() { String observed = 'UNSET'; try {
List<Account> rows = Database.query('SELECT FIELDS(STANDARD) FROM Account LIMIT 5');
observed = 'FIELDS_OK|ROWS=' + rows.size();

} catch (Exception e) { observed = 'EXC|' + e.getTypeName() + '|' + String.valueOf(e.getMessage()); } System.assert(false, 'ORACLE|' + observed); } }
