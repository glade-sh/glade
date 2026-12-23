@IsTest(SeeAllData=true)
private without sharing class LcxSeeAllTest {
    static Integer serial = 0;
    static Integer salt = Math.abs(Crypto.getRandomInteger());
    static Map<String, Schema.SObjectType> objects = Schema.getGlobalDescribe();

    static Object filler(Schema.DescribeFieldResult f) {
        serial++;
        Schema.DisplayType k = f.getType();
        if (k == Schema.DisplayType.STRING || k == Schema.DisplayType.TEXTAREA) {
            String v = 'LX' + serial + 'x' + salt; Integer n = f.getLength();
            return n > 0 && v.length() > n ? v.right(n) : v;
        }
        if (k == Schema.DisplayType.EMAIL) return 'lx' + serial + 'x' + salt + '@example.invalid';
        if (k == Schema.DisplayType.URL) return 'https://example.invalid/' + serial + 'x' + salt;
        if (k == Schema.DisplayType.BOOLEAN) return false;
        if (k == Schema.DisplayType.DATE) return Date.today();
        if (k == Schema.DisplayType.DATETIME) return System.now();
        if (k == Schema.DisplayType.INTEGER || k == Schema.DisplayType.DOUBLE) return 1;
        return null;
    }

    static SObject build(String type, String skip, Boolean loaded, Integer depth) {
        Schema.SObjectType t = objects.get(type.toLowerCase());
        SObject row = t.newSObject(null, loaded);
        Map<String, Schema.SObjectField> fields = t.getDescribe().fields.getMap();
        List<String> names = new List<String>(fields.keySet());
        names.sort();
        for (String n : names) {
            Schema.DescribeFieldResult f = fields.get(n).getDescribe();
            if (f.getName() == skip || !f.isCreateable() || f.isNillable() || f.isDefaultedOnCreate() || row.get(f.getName()) != null) continue;
            if (f.getType() == Schema.DisplayType.REFERENCE) {
                if (depth < 3) row.put(f.getName(), parentOne(String.valueOf(f.getReferenceTo()[0]), depth + 1));
            } else {
                Object v = filler(f);
                if (v != null) row.put(f.getName(), v);
            }
        }
        return row;
    }

    static Id parentOne(String type, Integer depth) {
        SObject r = build(type, null, true, depth);
        insert r;
        return r.Id;
    }

    static String status(Exception e) {
        if (e instanceof DmlException && ((DmlException) e).getNumDml() > 0) {
            DmlException d = (DmlException) e;
            return String.valueOf(d.getDmlType(0)) + '@' + d.getDmlIndex(0) + ':' + d.getDmlMessage(0);
        }
        return e.getTypeName() + ':' + e.getMessage();
    }

    static String stmt(List<SObject> rs) {
        try { insert rs; return 'ok'; } catch (Exception e) { return status(e); }
    }

    static String check(String cell, String want, String got) {
        System.debug('OBS ' + cell + '=' + got);
        System.assertEquals(want, got, cell);
        return got;
    }

    @IsTest static void seeAllData() {
        check('seeAllData', 'REQUIRED_FIELD_MISSING@0:Required fields are missing: [Name]', stmt(new List<SObject>{ build('ContentWorkspace', null, true, 1) }));
    }
}
