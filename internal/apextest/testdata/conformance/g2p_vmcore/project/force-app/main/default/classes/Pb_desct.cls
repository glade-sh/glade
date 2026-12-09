public class Pb_desct {

    public static String run() {
        List<String> out = new List<String>();

        try {
            Map<String, Schema.SObjectField> m = Schema.SObjectType.DynamicDataCapture.fields.getMap();
            out.add('typed=' + m.containsKey('PausedFlowInterviewId') + ',n=' + m.size());
        } catch (Exception e) { out.add('typed=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try {
            List<String> names = new List<String>();
            for (Schema.SObjectField f : Schema.SObjectType.DynamicDataCapture.fields.getMap().values()) { names.add(f.getDescribe().getName()); }
            names.sort(); out.add('names=' + String.join(names, ','));
        } catch (Exception e) { out.add('names=ERR ' + e.getTypeName() + ':' + e.getMessage()); }

        return String.join(out, ';');
    }
}
