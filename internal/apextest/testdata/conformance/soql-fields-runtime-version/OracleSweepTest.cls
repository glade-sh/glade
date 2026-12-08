@IsTest private class OracleSweepTest { public class SwpSched implements Schedulable { public void execute(SchedulableContext c) {} } @IsTest static void probe() { String observed = 'UNSET'; try {
List<Account> rows = Database.query('SELECT FIELDS(STANDARD) FROM Account LIMIT 5');
observed = 'FIELDS_OK|ROWS=' + rows.size();

} catch (Exception e) { observed = 'EXC|' + e.getTypeName() + '|' + String.valueOf(e.getMessage()); } System.debug('ORACLE|' + observed); } }
