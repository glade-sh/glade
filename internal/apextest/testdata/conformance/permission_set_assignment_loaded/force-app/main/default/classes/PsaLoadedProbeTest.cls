@IsTest private class PsaLoadedProbeTest {
    static String errs(DmlException e) {
        String s = 'n=' + e.getNumDml();
        for (Integer i = 0; i < e.getNumDml(); i++) {
            s += ';' + e.getDmlIndex(i) + ':' + e.getDmlType(i) + ':' + String.join(e.getDmlFieldNames(i), ',') + ':' + e.getDmlMessage(i);
        }
        return s;
    }
    static String rows(List<Database.SaveResult> rs) {
        List<String> out = new List<String>();
        for (Database.SaveResult r : rs) {
            if (r.isSuccess()) { out.add('ok'); continue; }
            Database.Error e = r.getErrors()[0];
            out.add(String.valueOf(e.getStatusCode()) + ':' + String.join(e.getFields(), ',') + ':' + e.getMessage());
        }
        return String.join(out, ';');
    }
    static String loaded(Schema.SObjectType t) {
        SObject row = t.newSObject(null, true);
        Map<String, Object> values = row.getPopulatedFieldsAsMap();
        List<String> names = new List<String>(values.keySet());
        names.sort();
        List<String> out = new List<String>();
        Map<String, Schema.SObjectField> fields = t.getDescribe().fields.getMap();
        for (String n : names) {
            if (fields.get(n) == null) { out.add(n + '=' + values.get(n) + '/undescribed'); continue; }
            Schema.DescribeFieldResult d = fields.get(n).getDescribe();
            out.add(n + '=' + values.get(n) + '/c' + d.isCreateable() + '/u' + d.isUpdateable());
        }
        return String.join(out, ',');
    }
    static List<Id> existingSets() {
        List<Id> ids = new List<Id>();
        for (PermissionSet p : [SELECT Id FROM PermissionSet ORDER BY Id LIMIT 2]) ids.add(p.Id);
        return ids;
    }
    static List<PermissionSetAssignment> assignments(Boolean loadedRows, List<Id> sets) {
        List<PermissionSetAssignment> out = new List<PermissionSetAssignment>();
        for (Id setId : sets) {
            PermissionSetAssignment a = loadedRows
                ? (PermissionSetAssignment) PermissionSetAssignment.SObjectType.newSObject(null, true)
                : new PermissionSetAssignment();
            a.AssigneeId = UserInfo.getUserId();
            a.put('PermissionSetId', setId);
            out.add(a);
        }
        return out;
    }
    static String insertOutcome(List<SObject> rs) {
        try { insert rs; return 'ok'; } catch (DmlException e) { return errs(e); }
    }
    static Id createdSet(String suffix) {
        PermissionSet p = new PermissionSet(Name = 'PsaProbe' + suffix, Label = 'PsaProbe' + suffix);
        insert p;
        return p.Id;
    }
    @IsTest static void loadedDefaults() {
        System.assert(false, 'OBS|psa=' + loaded(PermissionSetAssignment.SObjectType) + '|psg=' + loaded(PermissionSetGroup.SObjectType) + '|ps=' + loaded(PermissionSet.SObjectType).length());
    }
    @IsTest static void existingShape() {
        List<String> out = new List<String>();
        for (PermissionSet p : [SELECT IsOwnedByProfile, IsCustom, LicenseId FROM PermissionSet ORDER BY Id LIMIT 2]) {
            out.add(String.valueOf(p.IsOwnedByProfile) + '/' + p.IsCustom + '/' + (p.LicenseId != null));
        }
        System.assert(false, 'OBS|' + String.join(out, ';'));
    }
    @IsTest static void loadedNullExisting() {
        List<Id> ex = existingSets();
        System.assert(false, 'OBS|' + insertOutcome(assignments(true, new List<Id>{null, ex[0], ex[1]})));
    }
    @IsTest static void typedNullExisting() {
        List<Id> ex = existingSets();
        System.assert(false, 'OBS|' + insertOutcome(assignments(false, new List<Id>{null, ex[0], ex[1]})));
    }
    @IsTest static void loadedExistingOnly() {
        List<Id> ex = existingSets();
        System.assert(false, 'OBS|' + insertOutcome(assignments(true, new List<Id>{ex[0]})));
    }
    @IsTest static void loadedNullOnly() {
        System.assert(false, 'OBS|' + insertOutcome(assignments(true, new List<Id>{null})));
    }
    @IsTest static void loadedCreatedSet() {
        Id created = createdSet('A');
        System.assert(false, 'OBS|' + insertOutcome(assignments(true, new List<Id>{created})));
    }
    @IsTest static void typedCreatedSet() {
        Id created = createdSet('B');
        System.assert(false, 'OBS|' + insertOutcome(assignments(false, new List<Id>{created})));
    }
    @IsTest static void loadedPartial() {
        List<Id> ex = existingSets();
        Id created = createdSet('C');
        System.assert(false, 'OBS|' + rows(Database.insert(assignments(true, new List<Id>{null, ex[0], created}), false)));
    }
    @IsTest static void typedPartial() {
        List<Id> ex = existingSets();
        Id created = createdSet('D');
        System.assert(false, 'OBS|' + rows(Database.insert(assignments(false, new List<Id>{null, ex[0], created}), false)));
    }
    @IsTest static void loadedGroupCreate() {
        SObject g = PermissionSetGroup.SObjectType.newSObject(null, true);
        g.put('DeveloperName', 'PsaProbeGroupA');
        g.put('MasterLabel', 'PsaProbeGroupA');
        System.assert(false, 'OBS|' + insertOutcome(new List<SObject>{g}));
    }
    @IsTest static void typedGroupCreate() {
        PermissionSetGroup g = new PermissionSetGroup(DeveloperName = 'PsaProbeGroupB', MasterLabel = 'PsaProbeGroupB');
        System.assert(false, 'OBS|' + insertOutcome(new List<SObject>{g}));
    }
    @IsTest static void setNameUpdates() {
        List<String> names = new List<String>{'zz null probe', 'zz_null_probe', '1abc', 'abc_', 'a__b', 'a-b', 'aa null probe'};
        List<PermissionSet> sets = new List<PermissionSet>();
        for (Integer i = 0; i < names.size(); i++) sets.add(new PermissionSet(Name = 'PsaName' + i, Label = 'PsaName' + i));
        insert sets;
        List<PermissionSet> changes = new List<PermissionSet>();
        for (Integer i = 0; i < names.size(); i++) changes.add(new PermissionSet(Id = sets[i].Id, Name = names[i]));
        System.assert(false, 'OBS|' + rows(Database.update(changes, false)));
    }
    @IsTest static void setNamePairThrow() {
        List<PermissionSet> sets = new List<PermissionSet>{new PermissionSet(Name = 'PsaPairA', Label = 'PsaPairA'), new PermissionSet(Name = 'PsaPairB', Label = 'PsaPairB')};
        insert sets;
        SObject low = PermissionSet.SObjectType.newSObject(sets[0].Id);
        SObject high = PermissionSet.SObjectType.newSObject(sets[1].Id);
        low.put('Name', 'zz null probe');
        high.put('Name', 'aa null probe');
        String outcome;
        try { update new List<SObject>{low, high}; outcome = 'ok'; } catch (DmlException e) { outcome = errs(e); }
        System.assert(false, 'OBS|' + outcome);
    }
    @IsTest static void setNameInserts() {
        List<String> names = new List<String>{'zz null probe', 'zz_null_probe2', '1abc'};
        List<PermissionSet> sets = new List<PermissionSet>();
        for (String n : names) sets.add(new PermissionSet(Name = n, Label = 'PsaIns' + sets.size()));
        System.assert(false, 'OBS|' + rows(Database.insert(sets, false)));
    }
}
