@IsTest private class Gate6843a43a98640dec { public class SwpSched implements Schedulable { public void execute(SchedulableContext c) {} } @IsTest static void probe() { String observed = 'UNSET'; try {
observed = 'KEYS=' + OrgLimits.getMap().keySet().size();

} catch (Exception e) { observed = 'EXC|' + e.getTypeName() + '|' + String.valueOf(e.getMessage()); } System.assert(false, 'ORACLE|' + observed); } }
