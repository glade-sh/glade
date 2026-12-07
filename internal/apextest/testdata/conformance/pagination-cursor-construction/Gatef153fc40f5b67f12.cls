@IsTest private class Gatef153fc40f5b67f12 { public class SwpSched implements Schedulable { public void execute(SchedulableContext c) {} } @IsTest static void probe() { String observed = 'UNSET'; try {
Object cur = Database.getPaginationCursor('SELECT Id FROM Account');
observed = 'ok nonnull ' + String.valueOf(cur);

} catch (Exception e) { observed = 'EXC|' + e.getTypeName() + '|' + String.valueOf(e.getMessage()); } System.assert(false, 'ORACLE|' + observed); } }
