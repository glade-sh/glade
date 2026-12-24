@IsTest
private class L2NrTest {
    static List<String> out = new List<String>();
    @TestSetup static void access() {
        User me = new User(Id = UserInfo.getUserId());
        System.runAs(me) { insert new PermissionSetAssignment(AssigneeId = me.Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'L2Nr'].Id); }
    }
    // Parents p to s in Id order. p has the rows a to d with 1 to 4 and z with 5
    // in the bin, q has e and f with 6 each, r has g, s has h.
    static void fresh() {
        L2NrLog.off = true;
        L2NrTop__c t = new L2NrTop__c(Name = 't'); insert t;
        L2NrLog.ps = new List<L2NrParent__c>();
        for (String n : new List<String>{'p', 'q', 'r', 's'}) L2NrLog.ps.add(new L2NrParent__c(Name = n, Top__c = t.Id));
        insert L2NrLog.ps;
        List<L2NrRow__c> l = new List<L2NrRow__c>{L2NrLog.row('a', 1, 0), L2NrLog.row('b', 2, 0), L2NrLog.row('c', 3, 0), L2NrLog.row('d', 4, 0), L2NrLog.row('z', 5, 0), L2NrLog.row('w', 9, 0), L2NrLog.row('e', 6, 1), L2NrLog.row('f', 6, 1), L2NrLog.row('g', 6, 2), L2NrLog.row('h', 6, 3)};
        insert l;
        L2NrLog.rs = new Map<String, L2NrRow__c>();
        for (L2NrRow__c r : l) L2NrLog.rs.put(r.Name, r);
        delete new List<L2NrRow__c>{l[4], l[5]};
    }
    static L2NrRow__c old(String name, Integer amount) { return new L2NrRow__c(Id = L2NrLog.rs.get(name).Id, Amount__c = amount); }
    static void outer(String how) {
        List<L2NrRow__c> l = new List<L2NrRow__c>();
        String kind = how.removeEnd('2').removeEnd('3').removeEnd('part');
        if (kind == 'insert') l.add(L2NrLog.row('o', 100, 0));
        if (kind == 'update') l.add(old('c', 103));
        if (kind == 'delete') l.add(old('d', null));
        if (kind == 'same') { l.add(new L2NrRow__c(Id = L2NrLog.rs.get('c').Id, Mode__c = 'x')); kind = 'update'; }
        if (kind == 'move') { l.add(new L2NrRow__c(Id = L2NrLog.rs.get('c').Id, Parent__c = L2NrLog.ps[1].Id)); kind = 'update'; }
        if (kind == 'undelete') l.add(old('w', null));
        if (kind == 'upsert') { l.add(old('c', 103)); l.add(L2NrLog.row('o', 100, 0)); }
        // A second row of p and one of q before it.
        if (how.endsWith('2')) {
            if (kind == 'insert' || kind == 'upsert') { l.add(0, L2NrLog.row('o1', 200, 1)); l.add(L2NrLog.row('o2', 300, 0)); }
            if (kind == 'update') { l.add(0, old('e', 206)); l.add(old('d', 304)); }
            if (kind == 'delete') { l.add(0, old('e', null)); l.add(old('c', null)); }
            if (kind == 'undelete') { L2NrRow__c e = old('e', null); delete e; l.add(0, e); L2NrRow__c c = old('c', null); delete c; l.add(c); }
        }
        // Rows of r, p, s and q, not in the order of their parents.
        if (how.endsWith('3')) {
            l.clear();
            List<String> names = new List<String>{'g', 'a', 'h', 'e'};
            List<Integer> parents = new List<Integer>{2, 0, 3, 1};
            for (Integer i = 0; i < 4; i++) {
                if (kind == 'insert' || kind == 'upsert') l.add(L2NrLog.row('n' + i, 10 + i, parents[i]));
                if (kind != 'insert') l.add(old(names[i], kind == 'update' || kind == 'upsert' ? 20 + i : null));
            }
            if (kind == 'undelete') delete l;
        }
        if (how.endsWith('part')) { L2NrRow__c r = L2NrLog.row('n', 400, 0); r.Mode__c = 'no'; l.add(r); }
        L2NrLog.off = false;
        if (how.endsWith('part')) { if (kind == 'insert') Database.insert(l, false); else Database.upsert(l, false); return; }
        if (kind == 'insert') insert l;
        if (kind == 'update') update l;
        if (kind == 'delete') delete l;
        if (kind == 'undelete') undelete l;
        if (kind == 'upsert') upsert l;
    }
    static void go(String flags, String outers, List<String> plans) {
        L2NrLog.wide = flags == 'wide'; L2NrLog.tops = flags == 'tops'; L2NrLog.guard = flags == 'guard';
        System.runAs(new User(Id = UserInfo.getUserId())) {
            for (String how : outers.split(' ')) for (String plan : plans) {
                if (outers.contains(' ') && plan != '' && !plan.substring(1).startsWith(how == 'undelete3' ? 'N' : how.left(1).toUpperCase())) continue;
                fresh();
                L2NrLog.events = new List<String>(); L2NrLog.plan = plan == '' ? new List<String>() : plan.split(',');
                Integer shown = how.endsWith('3') ? 4 : 2;
                while (L2NrLog.ps.size() > shown) L2NrLog.ps.remove(L2NrLog.ps.size() - 1);
                String result = '';
                try {
                    outer(how);
                } catch (DmlException e) { result = ' REFUSED ' + e.getMessage().replaceAll('[a-zA-Z0-9]{15,18}', '<id>').left(230); }
                L2NrLog.off = true;
                out.add(how + ' ' + plan + '=' + String.join(L2NrLog.events, ', ') + ' = ' + L2NrLog.stored() + (L2NrLog.plan.isEmpty() ? '' : ' left ' + L2NrLog.plan) + result);
            }
        }
        System.assert(false, String.join(out, '\n'));
    }
    @IsTest static void afterInsert1() { go('', 'insert', new List<String>{'AI:insert', 'AI:update', 'AI:delete', 'AI:undelete'}); }
    @IsTest static void afterInsert2() { go('', 'insert', new List<String>{'AI:upsert', 'AI:upsertnew', 'AI:upsertold', 'AI:upsertone'}); }
    @IsTest static void afterInsert3() { go('', 'insert', new List<String>{'AI:less', 'AI:move', 'AI:parent', 'AI:insert2', 'AI:insertq'}); }
    @IsTest static void afterInsert4() { go('', 'insert', new List<String>{'AI:part', 'AI:uppart', 'AI:caught', 'AI:undone'}); }
    @IsTest static void afterInsert5() { go('', 'insert', new List<String>{'AI:insert+update', 'AI:update+delete+insert'}); }
    @IsTest static void deepInsert() { go('', 'insert', new List<String>{'AI:insert,AI:update', 'AI:update,AU:insert', 'AI:delete,AD:upsert'}); }
    @IsTest static void twoInsert() { go('', 'insert2', new List<String>{'AI:insert', 'AI:update', 'AI:insert2'}); }
    @IsTest static void wideInsert() { go('wide', 'insert', new List<String>{'AI:insert', 'AI:update', 'AI:delete', 'AI:upsert'}); }
    @IsTest static void topInsert() { go('tops', 'insert', new List<String>{'AI:insert', 'AI:update'}); }
    @IsTest static void guardInsert() { go('guard', 'insert', new List<String>{'AI:insert', 'AI:update', 'AI:upsert', 'AI:upsertnew'}); }
    @IsTest static void guardLessInsert() { go('guard', 'insert', new List<String>{'AI:less', 'AI:delete'}); }
    @IsTest static void guardTwoInsert() { go('guard', 'insert2', new List<String>{'AI:insert', 'AI:update', 'AI:upsert', 'AI:upsertnew'}); }
    @IsTest static void afterUpdate1() { go('', 'update', new List<String>{'AU:insert', 'AU:update', 'AU:delete', 'AU:undelete'}); }
    @IsTest static void afterUpdate2() { go('', 'update', new List<String>{'AU:upsert', 'AU:upsertnew', 'AU:upsertold', 'AU:upsertone'}); }
    @IsTest static void afterUpdate3() { go('', 'update', new List<String>{'AU:less', 'AU:move', 'AU:parent', 'AU:insert2', 'AU:insertq'}); }
    @IsTest static void afterUpdate4() { go('', 'update', new List<String>{'AU:part', 'AU:uppart', 'AU:caught', 'AU:undone'}); }
    @IsTest static void afterUpdate5() { go('', 'update', new List<String>{'AU:insert+update', 'AU:update+delete+insert'}); }
    @IsTest static void deepUpdate() { go('', 'update', new List<String>{'AU:insert,AI:update', 'AU:update,AU:insert', 'AU:delete,AD:upsert'}); }
    @IsTest static void twoUpdate() { go('', 'update2', new List<String>{'AU:insert', 'AU:update', 'AU:insert2'}); }
    @IsTest static void wideUpdate() { go('wide', 'update', new List<String>{'AU:insert', 'AU:update', 'AU:delete', 'AU:upsert'}); }
    @IsTest static void topUpdate() { go('tops', 'update', new List<String>{'AU:insert', 'AU:update'}); }
    @IsTest static void guardUpdate() { go('guard', 'update', new List<String>{'AU:insert', 'AU:update', 'AU:upsert', 'AU:upsertnew'}); }
    @IsTest static void guardLessUpdate() { go('guard', 'update', new List<String>{'AU:less', 'AU:delete'}); }
    @IsTest static void guardTwoUpdate() { go('guard', 'update2', new List<String>{'AU:insert', 'AU:update', 'AU:upsert', 'AU:upsertnew'}); }
    @IsTest static void afterDelete1() { go('', 'delete', new List<String>{'AD:insert', 'AD:update', 'AD:delete', 'AD:undelete'}); }
    @IsTest static void afterDelete2() { go('', 'delete', new List<String>{'AD:upsert', 'AD:upsertnew', 'AD:upsertold', 'AD:upsertone'}); }
    @IsTest static void afterDelete3() { go('', 'delete', new List<String>{'AD:less', 'AD:move', 'AD:parent', 'AD:insert2', 'AD:insertq'}); }
    @IsTest static void afterDelete4() { go('', 'delete', new List<String>{'AD:part', 'AD:uppart', 'AD:caught', 'AD:undone'}); }
    @IsTest static void afterDelete5() { go('', 'delete', new List<String>{'AD:insert+update', 'AD:update+delete+insert'}); }
    @IsTest static void deepDelete() { go('', 'delete', new List<String>{'AD:insert,AI:update', 'AD:update,AU:insert', 'AD:delete,AD:upsert'}); }
    @IsTest static void twoDelete() { go('', 'delete2', new List<String>{'AD:insert', 'AD:update', 'AD:insert2'}); }
    @IsTest static void wideDelete() { go('wide', 'delete', new List<String>{'AD:insert', 'AD:update', 'AD:delete', 'AD:upsert'}); }
    @IsTest static void topDelete() { go('tops', 'delete', new List<String>{'AD:insert', 'AD:update'}); }
    @IsTest static void guardDelete() { go('guard', 'delete', new List<String>{'AD:insert', 'AD:update', 'AD:upsert', 'AD:upsertnew'}); }
    @IsTest static void guardLessDelete() { go('guard', 'delete', new List<String>{'AD:less', 'AD:delete'}); }
    @IsTest static void guardTwoDelete() { go('guard', 'delete2', new List<String>{'AD:insert', 'AD:update', 'AD:upsert', 'AD:upsertnew'}); }
    @IsTest static void afterUndelete1() { go('', 'undelete', new List<String>{'AN:insert', 'AN:update', 'AN:delete', 'AN:undelete'}); }
    @IsTest static void afterUndelete2() { go('', 'undelete', new List<String>{'AN:upsert', 'AN:upsertnew', 'AN:upsertold', 'AN:upsertone'}); }
    @IsTest static void afterUndelete3() { go('', 'undelete', new List<String>{'AN:less', 'AN:move', 'AN:parent', 'AN:insert2', 'AN:insertq'}); }
    @IsTest static void afterUndelete4() { go('', 'undelete', new List<String>{'AN:part', 'AN:uppart', 'AN:caught', 'AN:undone'}); }
    @IsTest static void afterUndelete5() { go('', 'undelete', new List<String>{'AN:insert+update', 'AN:update+delete+insert'}); }
    @IsTest static void deepUndelete() { go('', 'undelete', new List<String>{'AN:insert,AI:update', 'AN:update,AU:insert', 'AN:delete,AD:upsert'}); }
    @IsTest static void twoUndelete() { go('', 'undelete2', new List<String>{'AN:insert', 'AN:update', 'AN:insert2'}); }
    @IsTest static void wideUndelete() { go('wide', 'undelete', new List<String>{'AN:insert', 'AN:update', 'AN:delete', 'AN:upsert'}); }
    @IsTest static void topUndelete() { go('tops', 'undelete', new List<String>{'AN:insert', 'AN:update'}); }
    @IsTest static void guardUndelete() { go('guard', 'undelete', new List<String>{'AN:insert', 'AN:update', 'AN:upsert', 'AN:upsertnew'}); }
    @IsTest static void guardLessUndelete() { go('guard', 'undelete', new List<String>{'AN:less', 'AN:delete'}); }
    @IsTest static void guardTwoUndelete() { go('guard', 'undelete2', new List<String>{'AN:insert', 'AN:update', 'AN:upsert', 'AN:upsertnew'}); }
    @IsTest static void afterUpsert1() { go('', 'upsert', new List<String>{'AI:insert', 'AI:update', 'AI:delete', 'AI:undelete'}); }
    @IsTest static void afterUpsert2() { go('', 'upsert', new List<String>{'AI:upsert', 'AI:upsertnew', 'AI:upsertold', 'AI:upsertone'}); }
    @IsTest static void afterUpsert3() { go('', 'upsert', new List<String>{'AI:less', 'AI:move', 'AI:parent', 'AI:insert2', 'AI:insertq'}); }
    @IsTest static void afterUpsert4() { go('', 'upsert', new List<String>{'AI:part', 'AI:uppart', 'AI:caught', 'AI:undone'}); }
    @IsTest static void afterUpsert5() { go('', 'upsert', new List<String>{'AI:insert+update', 'AI:update+delete+insert'}); }
    @IsTest static void deepUpsert() { go('', 'upsert', new List<String>{'AI:insert,AI:update', 'AI:update,AU:insert', 'AI:delete,AD:upsert'}); }
    @IsTest static void twoUpsert() { go('', 'upsert2', new List<String>{'AI:insert', 'AI:update', 'AI:insert2'}); }
    @IsTest static void wideUpsert() { go('wide', 'upsert', new List<String>{'AI:insert', 'AI:update', 'AI:delete', 'AI:upsert'}); }
    @IsTest static void topUpsert() { go('tops', 'upsert', new List<String>{'AI:insert', 'AI:update'}); }
    @IsTest static void guardUpsert() { go('guard', 'upsert', new List<String>{'AI:insert', 'AI:update', 'AI:upsert', 'AI:upsertnew'}); }
    @IsTest static void guardLessUpsert() { go('guard', 'upsert', new List<String>{'AI:less', 'AI:delete'}); }
    @IsTest static void guardTwoUpsert() { go('guard', 'upsert2', new List<String>{'AI:insert', 'AI:update', 'AI:upsert', 'AI:upsertnew'}); }
    @IsTest static void beforeInsert1() { go('', 'insert', new List<String>{'BI:insert', 'BI:update', 'BI:delete', 'BI:undelete'}); }
    @IsTest static void beforeInsert2() { go('', 'insert', new List<String>{'BI:upsert', 'BI:upsertnew', 'BI:upsertold', 'BI:upsertone'}); }
    @IsTest static void bothInsert() { go('', 'insert', new List<String>{'BI:insert,AI:update', 'BI:update,AI:insert'}); }
    @IsTest static void beforeUpdate1() { go('', 'update', new List<String>{'BU:insert', 'BU:update', 'BU:delete', 'BU:undelete'}); }
    @IsTest static void beforeUpdate2() { go('', 'update', new List<String>{'BU:upsert', 'BU:upsertnew', 'BU:upsertold', 'BU:upsertone'}); }
    @IsTest static void bothUpdate() { go('', 'update', new List<String>{'BU:insert,AU:update', 'BU:update,AU:insert'}); }
    @IsTest static void beforeDelete1() { go('', 'delete', new List<String>{'BD:insert', 'BD:update', 'BD:delete', 'BD:undelete'}); }
    @IsTest static void beforeDelete2() { go('', 'delete', new List<String>{'BD:upsert', 'BD:upsertnew', 'BD:upsertold', 'BD:upsertone'}); }
    @IsTest static void bothDelete() { go('', 'delete', new List<String>{'BD:insert,AD:update', 'BD:update,AD:insert'}); }
    @IsTest static void beforeUpsert1() { go('', 'upsert', new List<String>{'BI:insert', 'BI:update', 'BI:delete', 'BI:undelete'}); }
    @IsTest static void beforeUpsert2() { go('', 'upsert', new List<String>{'BI:upsert', 'BI:upsertnew', 'BI:upsertold', 'BI:upsertone'}); }
    @IsTest static void bothUpsert() { go('', 'upsert', new List<String>{'BI:insert,AI:update', 'BI:update,AI:insert'}); }
    @IsTest static void midInsert() { go('wide', 'insert', new List<String>{'AI:insertmid', 'AI:insertlow', 'AI:updatemid', 'AI:upsertmid'}); }
    @IsTest static void caughtInsert() { go('guard', 'insert', new List<String>{'AI:lesscaught', 'AI:same'}); }
    @IsTest static void parentInsert() { go('', 'insert', new List<String>{'PB:insert', 'PA:insert', 'PA:update'}); }
    @IsTest static void midUpdate() { go('wide', 'update', new List<String>{'AU:insertmid', 'AU:insertlow', 'AU:updatemid', 'AU:upsertmid'}); }
    @IsTest static void caughtUpdate() { go('guard', 'update', new List<String>{'AU:lesscaught', 'AU:same'}); }
    @IsTest static void parentUpdate() { go('', 'update', new List<String>{'PB:insert', 'PA:insert', 'PA:update'}); }
    @IsTest static void midDelete() { go('wide', 'delete', new List<String>{'AD:insertmid', 'AD:insertlow', 'AD:updatemid', 'AD:upsertmid'}); }
    @IsTest static void caughtDelete() { go('guard', 'delete', new List<String>{'AD:lesscaught', 'AD:same'}); }
    @IsTest static void parentDelete() { go('', 'delete', new List<String>{'PB:insert', 'PA:insert', 'PA:update'}); }
    @IsTest static void midUndelete() { go('wide', 'undelete', new List<String>{'AN:insertmid', 'AN:insertlow', 'AN:updatemid', 'AN:upsertmid'}); }
    @IsTest static void caughtUndelete() { go('guard', 'undelete', new List<String>{'AN:lesscaught', 'AN:same'}); }
    @IsTest static void parentUndelete() { go('', 'undelete', new List<String>{'PB:insert', 'PA:insert', 'PA:update'}); }
    @IsTest static void midUpsert() { go('wide', 'upsert', new List<String>{'AI:insertmid', 'AI:insertlow', 'AI:updatemid', 'AI:upsertmid'}); }
    @IsTest static void caughtUpsert() { go('guard', 'upsert', new List<String>{'AI:lesscaught', 'AI:same'}); }
    @IsTest static void parentUpsert() { go('', 'upsert', new List<String>{'PB:insert', 'PA:insert', 'PA:update'}); }
    @IsTest static void midStored() { go('wide', 'upsert', new List<String>{'AU:insertmid', 'AU:insertlow', 'AU:updatemid', 'AU:upsertmid'}); }
    @IsTest static void plainMove() { go('wide', 'move same', new List<String>{''}); }
    @IsTest static void outerMove() { go('', 'move', new List<String>{'AU:insert', 'AU:update', 'AU:delete', 'AU:insertq'}); }
    @IsTest static void outerSame() { go('', 'same', new List<String>{'AU:insert', 'AU:update', 'AU:same'}); }
    @IsTest static void storedUpsert1() { go('', 'upsert', new List<String>{'AU:insert', 'AU:update', 'AU:delete', 'AU:undelete'}); }
    @IsTest static void storedUpsert2() { go('', 'upsert', new List<String>{'AU:upsert', 'AU:upsertnew', 'AU:upsertold', 'AU:upsertone'}); }
    @IsTest static void storedBoth() { go('', 'upsert', new List<String>{'AI:insert,AU:update', 'AI:update,AU:insert', 'AI:insert,AU:upsert'}); }
    @IsTest static void partial() { go('', 'insertpart', new List<String>{'AI:insert', 'AI:update', 'AI:upsert'}); }
    @IsTest static void partialUpsert() { go('', 'upsertpart', new List<String>{'AI:insert', 'AI:update', 'AI:upsert'}); }
    @IsTest static void plain() { go('', 'insert update delete undelete upsert insert2 update2 delete2 undelete2 upsert2', new List<String>{''}); }
    @IsTest static void orderSave() { go('', 'insert3 update3 upsert3', new List<String>{''}); }
    @IsTest static void orderDelete() { go('', 'delete3', new List<String>{''}); }
    @IsTest static void orderUndelete() { go('', 'undelete3', new List<String>{''}); }
    @IsTest static void orderNested() { go('', 'insert3 update3', new List<String>{'AI:insert2', 'AU:insert2'}); }
    @IsTest static void orderNestedDelete() { go('', 'delete3 undelete3', new List<String>{'AD:insert2', 'AN:insert2'}); }
}
