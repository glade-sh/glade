public class R5G1Support {
    public static SObject row(String name, Map<String,Object> fields) {
        Schema.SObjectType kind = Schema.getGlobalDescribe().get(name);
        if (kind == null) throw new SetupException('Object unavailable: ' + name);
        SObject record = kind.newSObject();
        for (String field : fields.keySet()) record.put(field, fields.get(field));
        return record;
    }

    public static List<Object> errors(Database.Error[] errors) {
        List<Object> result = new List<Object>();
        for (Database.Error issue : errors) {
            result.add(new List<Object>{String.valueOf(issue.getStatusCode()), issue.getMessage(), issue.getFields()});
        }
        return result;
    }

    public static void observe(Map<String,Object> result) {
        System.assert(false, 'R5G1|' + JSON.serialize(result));
    }

    public class SetupException extends Exception {}
}
