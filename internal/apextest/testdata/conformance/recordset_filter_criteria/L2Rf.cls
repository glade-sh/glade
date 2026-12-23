@IsTest
private class L2Rf {
    static List<String> out = new List<String>();
    static Map<String, Schema.SObjectType> g = Schema.getGlobalDescribe();
    static void fields(String type) {
        Schema.SObjectType t = g.get(type);
        if (t == null) { out.add(type + '=absent'); return; }
        List<String> f = new List<String>();
        Map<String, Schema.SObjectField> m = t.getDescribe().fields.getMap(); List<String> names = new List<String>(m.keySet()); names.sort();
        for (String n : names) {
            Schema.DescribeFieldResult d = m.get(n).getDescribe();
            if (d.isCreateable()) f.add(d.getName() + ':' + d.getType() + (d.isNillable() ? '' : '!') + (d.isDefaultedOnCreate() ? 'd' : '') + (d.getPicklistValues().isEmpty() ? '' : '(' + (d.isRestrictedPicklist() ? 'r' : '') + d.getPicklistValues().size() + ')'));
        }
        out.add(type + '=' + String.join(f, ','));
    }
    static SObject make(String type, Map<String, Object> v) {
        SObject r = g.get(type).newSObject(null, true); Map<String, Schema.SObjectField> m = g.get(type).getDescribe().fields.getMap();
        for (String k : v.keySet()) if (m.containsKey(k)) r.put(k, v.get(k));
        return r;
    }
    static Boolean ins(String n, List<SObject> rows) {
        try { insert rows; out.add(n + '=ok'); return true; }
        catch (DmlException e) { List<String> s = new List<String>(); for (Integer i = 0; i < e.getNumDml(); i++) s.add(e.getDmlIndex(i) + ':' + e.getDmlType(i) + ':' + e.getDmlFieldNames(i) + ':' + e.getDmlMessage(i)); out.add(n + '=' + String.join(s, ' | ').replaceAll('\\b(?=\\w*\\d)[a-zA-Z0-9]{15}([A-Z0-5]{3})?\\b', '<id>')); }
        catch (Exception e) { out.add(n + '=' + e.getTypeName() + ' ' + e.getMessage()); }
        return false;
    }
    static void done() { System.assert(false, String.join(out, '\n')); }
    static List<SObject> criteria(Integer n) {
        List<SObject> rows = new List<SObject>();
        for (Integer i = 0; i < n; i++) rows.add(make('RecordsetFilterCriteria', new Map<String, Object>{'Name' => 'crit' + i}));
        return rows;
    }
    @IsTest static void rfc() {
        fields('RecordsetFilterCriteria'); fields('RecordsetFilterCriteriaRule');
        List<SObject> two = criteria(2);
        if (ins('bare', two)) {
            for (String f : new List<String>{'SourceObject', 'FilteredObject', 'IsActive', 'Description'}) try { out.add('stored ' + f + '=' + Database.query('SELECT ' + f + ' FROM RecordsetFilterCriteria WHERE Id = \'' + two[0].Id + '\'')[0].get(f)); } catch (Exception e) { out.add('stored ' + f + '=' + e.getTypeName()); }
        }
        List<SObject> none = criteria(1); none[0].put('Name', null); ins('noname', none);
        done();
    }
    @IsTest static void picks() {
        for (String f : new List<String>{'SourceObject', 'FilteredObject'}) {
            Schema.SObjectField t = g.get('RecordsetFilterCriteria').getDescribe().fields.getMap().get(f);
            if (t == null) { out.add(f + '=absent'); continue; }
            List<String> v = new List<String>(); for (Schema.PicklistEntry p : t.getDescribe().getPicklistValues()) v.add(p.getValue() + (p.isDefaultValue() ? '*' : ''));
            out.add(f + '=' + String.join(v, ','));
        }
        done();
    }
    @IsTest static void children() {
        for (String t : new List<String>{'ApptBundleConfig', 'ApptBundlePolicy', 'ApptBundleAggrPolicy', 'Shift'}) fields(t);
        done();
    }
    static Map<String, Object> policy(Integer i) { return new Map<String, Object>{'Name' => 'pol' + i, 'LimitAmountOfBundleMembers' => 1, 'LimitDurationOfBundle' => 1, 'Priority' => 1, 'ConstantTimeValueUsage' => null}; }
    @IsTest static void policies() {
        if (g.get('ApptBundlePolicy') == null) { out.add('absent'); done(); }
        ins('one', new List<SObject>{make('ApptBundlePolicy', policy(1))});
        ins('samePriority', new List<SObject>{make('ApptBundlePolicy', policy(2))});
        Map<String, Object> other = policy(3); other.put('Priority', 2); ins('otherPriority', new List<SObject>{make('ApptBundlePolicy', other)});
        Map<String, Object> a = policy(4); a.put('Priority', 5); Map<String, Object> b = policy(4); b.put('Priority', 6); ins('sameName', new List<SObject>{make('ApptBundlePolicy', a), make('ApptBundlePolicy', b)});
        Map<String, Object> c = policy(7); c.put('Priority', 7); Map<String, Object> d = policy(8); d.put('Priority', 7); ins('pairSamePriority', new List<SObject>{make('ApptBundlePolicy', c), make('ApptBundlePolicy', d)});
        done();
    }
    static void link(String type, String field, Map<String, Object> v) {
        if (g.get(type) == null) { out.add('absent'); done(); }
        List<SObject> two = criteria(1); String api = 'crit'; if (!ins('crit', two)) {
            for (String f : new List<String>{'SourceObject', 'FilteredObject'}) { Schema.SObjectField t = g.get('RecordsetFilterCriteria').getDescribe().fields.getMap().get(f); if (t != null && t.getDescribe().getPicklistValues().size() > 0) two[0].put(f, t.getDescribe().getPicklistValues()[0].getValue()); }
            ins('critFull', two);
        }
        SObject bare = make(type, v); ins('bare', new List<SObject>{bare});
        if (v.containsKey('Priority')) v.put('Priority', 9);
        SObject r = make(type, v); r.put(field, two[0].Id); ins('linked', new List<SObject>{r});
        for (String s : new List<String>{'ServiceAppointment', 'Asset', 'Shift', 'WorkRule', 'MaintenanceWorkRule', 'ApptBundlePolicy', 'ApptBundleConfig'}) {
            SObject k = make('RecordsetFilterCriteria', new Map<String, Object>{'Name' => 'k', 'SourceObject' => s, 'FilteredObject' => 'ServiceAppointment'});
            if (ins('crit ' + s, new List<SObject>{k})) { if (v.containsKey('Priority')) v.put('Priority', (Integer)v.get('Priority') + 1); SObject q = make(type, v); q.put(field, k.Id); ins('linked ' + s, new List<SObject>{q}); }
        }
        done();
    }
    @IsTest static void toConfig() { link('ApptBundleConfig', 'CriteriaForAutoUnbundlingId', new Map<String, Object>{'Name' => 'cfg'}); }
    @IsTest static void toPolicy() { link('ApptBundlePolicy', 'FilterCriteriaId', policy(1)); }
    @IsTest static void toShift() { link('Shift', 'RecordsetFilterCriteriaId', new Map<String, Object>{'StartTime' => DateTime.newInstance(2026, 1, 1), 'EndTime' => DateTime.newInstance(2026, 1, 2)}); }
    @IsTest static void toAggr() {
        SObject p = make('ApptBundlePolicy', policy(50)); p.put('Priority', 50); ins('parent', new List<SObject>{p});
        link('ApptBundleAggrPolicy', 'FilterCriteriaId', new Map<String, Object>{'Name' => 'agg', 'BundlePolicyId' => p.Id, 'AggregationAction' => 'Sum', 'AggregationFieldType' => 'Number', 'AllowedNumOfMembers' => 1});
    }
}
