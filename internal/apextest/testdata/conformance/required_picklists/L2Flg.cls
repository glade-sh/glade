public without sharing class L2Flg {
    public class OutException extends Exception {}
    // Createable picklists that are not nillable; r = required input, d = defaulted.
    public static String run(Integer part) {
        Map<String, Schema.SObjectType> all = Schema.getGlobalDescribe();
        List<String> names = new List<String>(all.keySet()); names.sort();
        List<String> out = new List<String>();
        for (Integer i = 0; i < names.size(); i++) {
            if (Math.mod(i, 24) != part) continue;
            try {
                Schema.DescribeSObjectResult d = all.get(names[i]).getDescribe(SObjectDescribeOptions.DEFERRED);
                if (d.isCustom()) continue;
                List<String> cells = new List<String>();
                Map<String, Schema.SObjectField> fields = d.fields.getMap();
                List<String> keys = new List<String>(fields.keySet()); keys.sort();
                for (String k : keys) {
                    Schema.DescribeFieldResult f = fields.get(k).getDescribe();
                    if (f.getType() == Schema.DisplayType.PICKLIST && f.isCreateable() && !f.isNillable()) cells.add(f.getName() + ':' + (f.isDefaultedOnCreate() ? 'd' : 'r'));
                }
                if (!cells.isEmpty()) out.add(d.getName() + '=' + String.join(cells, ','));
            } catch (Exception e) { out.add(names[i] + '=' + e.getTypeName()); }
        }
        return 'BND|' + String.join(out, '\n');
    }
}
