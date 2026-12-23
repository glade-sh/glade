@IsTest
private without sharing class LcxLoadedCellsTest {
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

    @IsTest static void control() {
        check('control', 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY@0:Operation failed due to fields being inaccessible on Sobject ContentWorkspace, check errors on Exception or Result!  fieldNames: IsRestrictContentTypes,WorkspaceType,IsRestrictLinkedContentTypes,TagModel', stmt(new List<SObject>{ build('ContentWorkspace', null, true, 1), build('ContentWorkspace', null, true, 1) }));
    }
    @IsTest static void typedCast() {
        ContentWorkspace w = (ContentWorkspace) ContentWorkspace.SObjectType.newSObject(null, true);
        w.Name = 'LXT' + salt;
        String got = 'ok';
        try { insert w; } catch (Exception e) { got = status(e); }
        check('typedCast', 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY@0:Operation failed due to fields being inaccessible on Sobject ContentWorkspace, check errors on Exception or Result!  fieldNames: IsRestrictContentTypes,WorkspaceType,IsRestrictLinkedContentTypes,TagModel', got);
    }
    @IsTest static void typedList() {
        List<ContentWorkspace> ws = new List<ContentWorkspace>{ (ContentWorkspace) build('ContentWorkspace', null, true, 1), (ContentWorkspace) build('ContentWorkspace', null, true, 1) };
        String got = 'ok';
        try { insert ws; } catch (Exception e) { got = status(e); }
        check('typedList', 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY@0:Operation failed due to fields being inaccessible on Sobject ContentWorkspace, check errors on Exception or Result!  fieldNames: IsRestrictContentTypes,WorkspaceType,IsRestrictLinkedContentTypes,TagModel', got);
    }
    @IsTest static void orderA() {
        check('orderA', 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY@0:Operation failed due to fields being inaccessible on Sobject ContentWorkspace, check errors on Exception or Result!  fieldNames: IsRestrictContentTypes,WorkspaceType,IsRestrictLinkedContentTypes,TagModel', stmt(new List<SObject>{ build('ContentWorkspace', null, true, 1) }));
    }
    @IsTest static void orderB() {
        check('orderB', 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY@0:Operation failed due to fields being inaccessible on Sobject ContentWorkspace, check errors on Exception or Result!  fieldNames: IsRestrictContentTypes,WorkspaceType,IsRestrictLinkedContentTypes,TagModel', stmt(new List<SObject>{ build('ContentWorkspace', null, true, 1) }));
    }
    @IsTest static void orderC() {
        check('orderC', 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY@0:Operation failed due to fields being inaccessible on Sobject ContentWorkspace, check errors on Exception or Result!  fieldNames: IsRestrictContentTypes,WorkspaceType,IsRestrictLinkedContentTypes,TagModel', stmt(new List<SObject>{ build('ContentWorkspace', null, true, 1) }));
    }
    @IsTest static void upsertLoaded() {
        SObject r = build('ContentWorkspace', null, true, 1);
        String got = 'ok';
        try { upsert r; } catch (Exception e) { got = status(e); }
        check('upsertLoaded', 'ok', got);
    }
    @IsTest static void startStop() {
        List<SObject> rs = new List<SObject>{ build('ContentWorkspace', null, true, 1) };
        Test.startTest();
        String got = stmt(rs);
        Test.stopTest();
        check('startStop', 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY@0:Operation failed due to fields being inaccessible on Sobject ContentWorkspace, check errors on Exception or Result!  fieldNames: IsRestrictContentTypes,WorkspaceType,IsRestrictLinkedContentTypes,TagModel', got);
    }
    @IsTest static void listedFieldNull() {
        SObject r = build('ContentWorkspace', null, true, 1);
        r.put('WorkspaceType', null);
        check('listedFieldNull', 'ok', stmt(new List<SObject>{ r }));
    }
    @IsTest static void runAsOtherAdmin() {
        Profile p = [SELECT Id FROM Profile WHERE Name = 'System Administrator' LIMIT 1];
        User u = new User(LastName = 'Lx', Alias = 'lxadm', Email = 'lx@example.invalid',
            Username = 'lx' + salt + '@example.invalid', ProfileId = p.Id,
            TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
        insert u;
        List<SObject> rs = new List<SObject>{ build('ContentWorkspace', null, true, 1) };
        String got;
        System.runAs(u) { got = stmt(rs); }
        check('runAsOtherAdmin', 'ok', got);
    }
}
