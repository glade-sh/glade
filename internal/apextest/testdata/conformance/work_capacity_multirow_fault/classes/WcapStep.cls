public without sharing class WcapStep {
    static Integer serial = 0;
    public static Schema.SObjectType token(String objectName) {
        return Schema.getGlobalDescribe().get(objectName.toLowerCase());
    }
    public static String describeField(String objectName) {
        Schema.SObjectType t = token(objectName);
        if (t == null) return 'object=absent';
        Schema.SObjectField f = t.getDescribe().fields.getMap().get('ServiceTerritoryId');
        if (f == null) return 'field=absent';
        Schema.DescribeFieldResult d = f.getDescribe();
        return 'type=' + d.getType() + ',createable=' + d.isCreateable() + ',nillable=' + d.isNillable() +
            ',sortable=' + d.isSortable() + ',objectCreateable=' + t.getDescribe().isCreateable();
    }
    public static String requiredFields(String objectName) {
        Schema.SObjectType t = token(objectName);
        List<String> out = new List<String>();
        Map<String, Schema.SObjectField> fields = t.getDescribe().fields.getMap();
        List<String> names = new List<String>(fields.keySet());
        names.sort();
        for (String n : names) {
            Schema.DescribeFieldResult d = fields.get(n).getDescribe();
            if (d.isCreateable() && !d.isNillable() && !d.isDefaultedOnCreate()) out.add(d.getName() + ':' + d.getType());
        }
        return String.join(out, ',');
    }
    static Object filler(Schema.DescribeFieldResult d) {
        Schema.DisplayType ty = d.getType();
        serial++;
        if (ty == Schema.DisplayType.STRING || ty == Schema.DisplayType.TEXTAREA) {
            String s = 'WC' + serial; Integer l = d.getLength(); return l > 0 && s.length() > l ? s.left(l) : s;
        }
        if (ty == Schema.DisplayType.PICKLIST || ty == Schema.DisplayType.MULTIPICKLIST) {
            for (Schema.PicklistEntry p : d.getPicklistValues()) if (p.isActive()) return p.getValue();
            return null;
        }
        if (ty == Schema.DisplayType.BOOLEAN) return false;
        if (ty == Schema.DisplayType.DATE) return Date.today();
        if (ty == Schema.DisplayType.DATETIME) return System.now();
        if (ty == Schema.DisplayType.TIME) return Time.newInstance(1, 0, 0, 0);
        if (ty == Schema.DisplayType.INTEGER) return 1;
        if (ty == Schema.DisplayType.DOUBLE || ty == Schema.DisplayType.CURRENCY || ty == Schema.DisplayType.PERCENT) return 1;
        return null;
    }
    public static SObject fresh(String objectName) {
        return token(objectName).newSObject(null, true);
    }
    public static SObject filled(String objectName) {
        Schema.SObjectType t = token(objectName);
        SObject s = t.newSObject(null, true);
        for (Schema.SObjectField f : t.getDescribe().fields.getMap().values()) {
            Schema.DescribeFieldResult d = f.getDescribe();
            if (!d.isCreateable() || d.isNillable() || d.isDefaultedOnCreate()) continue;
            if (d.getName() == 'ServiceTerritoryId' || s.get(d.getName()) != null) continue;
            Object v = filler(d);
            if (v != null) s.put(d.getName(), v);
        }
        return s;
    }
    public static String populated(SObject s) {
        List<String> keys = new List<String>(s.getPopulatedFieldsAsMap().keySet());
        keys.sort();
        return String.join(keys, ',');
    }
    public static List<Id> territories() {
        SObject hours = filled('OperatingHours');
        hours.put('Name', 'WC hours');
        insert hours;
        List<SObject> rows = new List<SObject>();
        for (String name : new List<String>{ 'WC low', 'WC high' }) {
            SObject t = filled('ServiceTerritory');
            t.put('Name', name);
            t.put('OperatingHoursId', hours.Id);
            t.put('IsActive', true);
            rows.add(t);
        }
        insert rows;
        return new List<Id>{ rows[0].Id, rows[1].Id };
    }
    // shape: N = explicit null, L/H = live territory, O = field omitted
    public static List<SObject> rows(String objectName, String shape, List<Id> ids) {
        List<SObject> out = new List<SObject>();
        for (Integer i = 0; i < shape.length(); i++) {
            String c = shape.substring(i, i + 1);
            SObject s = filled(objectName);
            if (c == 'N') s.put('ServiceTerritoryId', null);
            if (c == 'L') s.put('ServiceTerritoryId', ids[0]);
            if (c == 'H') s.put('ServiceTerritoryId', ids[1]);
            out.add(s);
        }
        return out;
    }
    public static String plainInsert(String objectName, String shape) {
        List<SObject> r = rows(objectName, shape, territories());
        try { insert r; return 'inserted=' + r.size(); }
        catch (Exception e) { return 'EXC ' + e.getTypeName() + ': ' + e.getMessage().left(200); }
    }
    public static String systemInsert(String objectName, String shape) {
        List<SObject> r = rows(objectName, shape, territories());
        try { insert as system r; return 'inserted=' + r.size(); }
        catch (Exception e) { return 'EXC ' + e.getTypeName() + ': ' + e.getMessage().left(200); }
    }
    public static String partialInsert(String objectName, String shape) {
        List<SObject> r = rows(objectName, shape, territories());
        try {
            List<String> out = new List<String>();
            for (Database.SaveResult sr : Database.insert(r, false)) {
                out.add(sr.isSuccess() ? 'ok' : String.valueOf(sr.getErrors()[0].getStatusCode()) + ' ' + sr.getErrors()[0].getMessage().left(80));
            }
            return String.join(out, ';');
        } catch (Exception e) { return 'EXC ' + e.getTypeName() + ': ' + e.getMessage().left(200); }
    }
    public static String query(String objectName) {
        Set<Id> ids = new Set<Id>();
        try { return 'rows=' + Database.query('SELECT Id FROM ' + objectName + ' WHERE Id IN :ids ORDER BY ServiceTerritoryId NULLS FIRST').size(); }
        catch (Exception e) { return 'EXC ' + e.getTypeName() + ': ' + e.getMessage().left(200); }
    }
}
