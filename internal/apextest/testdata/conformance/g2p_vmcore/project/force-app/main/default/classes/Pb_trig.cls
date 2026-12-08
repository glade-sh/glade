public class Pb_trig {
    public static String last = 'trigger-not-run';
    public static void record() {
        List<String> out = new List<String>();

        try {
            Schema.SObjectType t = Schema.getGlobalDescribe().get('DynamicDataCapture');
            if (t == null) { out.add('describe=noobject'); } else {
                Map<String, Schema.SObjectField> m = t.getDescribe().fields.getMap();
                out.add('global=' + m.containsKey('PausedFlowInterviewId') + ',' + m.containsKey('pausedflowinterviewid') + ',n=' + m.size());
            }
        } catch (Exception e) { out.add('global=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try {
            Schema.DescribeSObjectResult d = Schema.describeSObjects(new List<String>{'DynamicDataCapture'})[0];
            out.add('describeSObjects=' + d.fields.getMap().containsKey('PausedFlowInterviewId') + ',n=' + d.fields.getMap().size());
        } catch (Exception e) { out.add('describeSObjects=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        last = String.join(out, ';');
    }
}
