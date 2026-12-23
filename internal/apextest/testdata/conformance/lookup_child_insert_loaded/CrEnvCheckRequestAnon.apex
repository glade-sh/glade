class P {
    String OBJ = 'DevopsEnvDeployment';
    String FIELD = 'CheckDeployRequestInfoId';
    Integer serial = 0;
    Map<String, Schema.SObjectType> objects = Schema.getGlobalDescribe();

    Object filler(Schema.DescribeFieldResult f) {
        serial++;
        Schema.DisplayType k = f.getType();
        if (k == Schema.DisplayType.STRING || k == Schema.DisplayType.TEXTAREA) {
            String v = 'CR' + serial; Integer n = f.getLength();
            return n > 0 && v.length() > n ? v.left(n) : v;
        }
        if (k == Schema.DisplayType.EMAIL) return 'cr' + serial + '@example.invalid';
        if (k == Schema.DisplayType.URL) return 'https://example.invalid/' + serial;
        if (k == Schema.DisplayType.BOOLEAN) return false;
        if (k == Schema.DisplayType.DATE) return Date.today();
        if (k == Schema.DisplayType.DATETIME) return System.now();
        if (k == Schema.DisplayType.INTEGER || k == Schema.DisplayType.DOUBLE) return 1;
        return null;
    }

    SObject build(String type, String skip, Boolean loaded, Integer depth) {
        Schema.SObjectType t = objects.get(type.toLowerCase());
        SObject row = t.newSObject(null, loaded);
        Map<String, Schema.SObjectField> fields = t.getDescribe().fields.getMap();
        List<String> names = new List<String>(fields.keySet());
        names.sort();
        for (String n : names) {
            Schema.DescribeFieldResult f = fields.get(n).getDescribe();
            if (f.getName() == skip || !f.isCreateable() || f.isNillable() || f.isDefaultedOnCreate() || row.get(f.getName()) != null) continue;
            if (f.getType() == Schema.DisplayType.REFERENCE) {
                if (depth < 3) row.put(f.getName(), parents(String.valueOf(f.getReferenceTo()[0]), 1, depth + 1)[0]);
            } else {
                Object v = filler(f);
                if (v != null) row.put(f.getName(), v);
            }
        }
        return row;
    }

    List<Id> parents(String type, Integer count, Integer depth) {
        List<SObject> rows = new List<SObject>();
        for (Integer i = 0; i < count; i++) rows.add(build(type, null, true, depth));
        insert rows;
        List<Id> ids = new List<Id>();
        for (SObject r : rows) ids.add(r.Id);
        return ids;
    }

    String parentType() {
        return String.valueOf(objects.get(OBJ.toLowerCase()).getDescribe().fields.getMap().get(FIELD).getDescribe().getReferenceTo()[0]);
    }

    // values: 'N' explicit null, 'O' omitted, 'P' parent.
    List<SObject> rows(String shape, Boolean loaded) {
        List<Id> ids = parents(parentType(), 2, 1);
        List<SObject> out = new List<SObject>();
        Integer p = 0;
        for (Integer i = 0; i < shape.length(); i++) {
            String c = shape.substring(i, i + 1);
            SObject r = build(OBJ, FIELD, loaded, 1);
            if (c == 'N') r.put(FIELD, null);
            if (c == 'P') r.put(FIELD, ids[Math.mod(p++, 2)]);
            out.add(r);
        }
        return out;
    }

    String status(Exception e) {
        if (e instanceof DmlException && ((DmlException) e).getNumDml() > 0) {
            DmlException d = (DmlException) e;
            return String.valueOf(d.getDmlType(0)) + '@' + d.getDmlIndex(0) + ':' + d.getDmlMessage(0);
        }
        return e.getTypeName() + ':' + e.getMessage();
    }

    String stmt(List<SObject> rs) {
        try { insert rs; return 'ok'; } catch (Exception e) { return status(e); }
    }

    String partial(List<SObject> rs) {
        List<String> out = new List<String>();
        for (Database.SaveResult r : Database.insert(rs, false)) {
            out.add(r.isSuccess() ? 'ok' : String.valueOf(r.getErrors()[0].getStatusCode()) + ':' + r.getErrors()[0].getMessage());
        }
        return String.join(out, ';');
    }
}
P p = new P();
System.debug('OBS grid=' + p.stmt(p.rows('NPP', true)));
P q = new P();
System.debug('OBS partial=' + q.partial(q.rows('NPP', true)));
