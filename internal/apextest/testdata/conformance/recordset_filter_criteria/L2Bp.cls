@IsTest
private class L2Bp {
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
    static Id crit(String source) {
        SObject r = make('RecordsetFilterCriteria', new Map<String, Object>{'Name' => 'crit', 'SourceObject' => source, 'FilteredObject' => 'ServiceAppointment'});
        insert r; return r.Id;
    }
    static void need(String type) { if (g.get(type) == null) { out.add('absent'); done(); } }
    static SObject cfg(Id c) { return make('ApptBundleConfig', new Map<String, Object>{'Name' => 'cfg', 'CriteriaForAutoUnbundlingId' => c}); }
    static SObject pol(Integer p, Id c) { return make('ApptBundlePolicy', new Map<String, Object>{'Name' => 'pol' + p, 'Priority' => p, 'FilterCriteriaId' => c}); }
    static void undo(System.Savepoint sp) { Database.rollback(sp); }
    static final List<String> SOURCES = new List<String>{'ApptBundleConfig', 'ApptBundlePolicy', 'ApptBundleAggrPolicy', 'Shift', 'MaintenanceWorkRule'};
    @IsTest static void config() {
        need('ApptBundleConfig');
        System.Savepoint sp = Database.setSavepoint(); ins('one', new List<SObject>{cfg(null)}); ins('second', new List<SObject>{cfg(null)}); undo(sp);
        ins('pair', new List<SObject>{cfg(null), cfg(null)}); undo(sp);
        for (String s : SOURCES) { ins('linked ' + s, new List<SObject>{cfg(crit(s))}); undo(sp); }
        ins('three', new List<SObject>{cfg(null), cfg(crit('ApptBundleConfig')), cfg(crit('ApptBundleConfig'))}); undo(sp);
        ins('threeOther', new List<SObject>{cfg(null), cfg(crit('Shift')), cfg(crit('Shift'))}); undo(sp);
        done();
    }
    @IsTest static void policy() {
        need('ApptBundlePolicy');
        System.Savepoint sp = Database.setSavepoint(); ins('one', new List<SObject>{pol(1, null)}); ins('samePriority', new List<SObject>{pol(1, null)}); SObject n = pol(2, null); n.put('Name', 'pol1'); ins('sameName', new List<SObject>{n}); undo(sp);
        ins('pair', new List<SObject>{pol(1, null), pol(2, null)}); undo(sp);
        ins('pairSame', new List<SObject>{pol(1, null), pol(1, null)}); undo(sp);
        for (String s : SOURCES) { ins('linked ' + s, new List<SObject>{pol(1, crit(s))}); undo(sp); }
        ins('three', new List<SObject>{pol(1, null), pol(1, crit('ApptBundlePolicy')), pol(1, crit('ApptBundlePolicy'))}); undo(sp);
        ins('threeApart', new List<SObject>{pol(1, null), pol(2, crit('ApptBundlePolicy')), pol(3, crit('ApptBundlePolicy'))}); undo(sp);
        ins('threeOther', new List<SObject>{pol(1, null), pol(2, crit('Shift')), pol(3, crit('Shift'))}); undo(sp);
        done();
    }
    static void range(String f, List<Integer> values) {
        System.Savepoint sp = Database.setSavepoint();
        for (Integer v : values) { SObject r = pol(1, null); r.put(f, v); ins(f + ' ' + v, new List<SObject>{r}); undo(sp); }
    }
    @IsTest static void ranges() {
        need('ApptBundlePolicy');
        range('LimitAmountOfBundleMembers', new List<Integer>{null, -1, 0, 1, 2, 3, 50, 100, 101, 200, 1000, 1001});
        range('LimitDurationOfBundle', new List<Integer>{null, -1, 0, 1, 100000}); range('ConstantTimeValue', new List<Integer>{null, -1, 0, 1, 100000}); range('Priority', new List<Integer>{null, -1, 0, 1, 100000});
        SObject d = pol(3, null); if (ins('defaults', new List<SObject>{d})) {
            SObject r = Database.query('SELECT LimitAmountOfBundleMembers, LimitDurationOfBundle, ConstantTimeValue, IsAutomaticBundling, IsManualBundling, IsTimeCalcByBundleDurationFld FROM ApptBundlePolicy WHERE Id = \'' + d.Id + '\'')[0];
            for (String f : new List<String>{'LimitAmountOfBundleMembers', 'LimitDurationOfBundle', 'ConstantTimeValue', 'IsAutomaticBundling', 'IsManualBundling', 'IsTimeCalcByBundleDurationFld'}) out.add('stored ' + f + '=' + r.get(f));
            r = new List<SObject>{d}[0]; r.put('LimitAmountOfBundleMembers', 1); try { update r; out.add('update 1=ok'); } catch (DmlException e) { out.add('update 1=' + e.getDmlType(0) + ':' + e.getDmlFieldNames(0) + ':' + e.getDmlMessage(0)); }
        }
        done();
    }
    static SObject agg(Id p, Id c, String action, String kind, String field) { return make('ApptBundleAggrPolicy', new Map<String, Object>{'Name' => 'agg', 'BundlePolicyId' => p, 'FilterCriteriaId' => c, 'AggregationAction' => action, 'AggregationFieldType' => kind, 'BundleFieldName' => field}); }
    static List<String> vals(String f) { List<String> v = new List<String>(); for (Schema.PicklistEntry e : g.get('ApptBundleAggrPolicy').getDescribe().fields.getMap().get(f).getDescribe().getPicklistValues()) v.add(e.getValue()); return v; }
    @IsTest static void aggregate() {
        need('ApptBundleAggrPolicy');
        SObject p = pol(1, null); ins('parent', new List<SObject>{p});
        System.Savepoint sp = Database.setSavepoint();
        for (String f : new List<String>{'AggregationAction', 'AggregationFieldType', 'BundleFieldName'}) out.add(f + '=' + String.join(vals(f), ','));
        ins('bare', new List<SObject>{agg(p.Id, null, null, null, null)}); undo(sp);
        for (String s : SOURCES) { ins('linked ' + s, new List<SObject>{agg(p.Id, crit(s), null, null, null)}); undo(sp); }
        ins('three', new List<SObject>{agg(p.Id, null, null, null, null), agg(p.Id, crit('ApptBundleAggrPolicy'), null, null, null), agg(p.Id, crit('ApptBundleAggrPolicy'), null, null, null)}); undo(sp);
        for (String a : vals('AggregationAction')) { ins('action ' + a, new List<SObject>{agg(p.Id, null, a, null, null)}); undo(sp); }
        for (String t : vals('AggregationFieldType')) { ins('type ' + t, new List<SObject>{agg(p.Id, null, null, t, null)}); undo(sp); }
        done();
    }
    @IsTest static void combos() {
        need('ApptBundleAggrPolicy');
        SObject p = pol(1, null); insert p; System.Savepoint sp = Database.setSavepoint();
        List<String> f = vals('BundleFieldName'); f.add(null);
        for (String t : vals('AggregationFieldType')) for (Integer i = 0; i < 3; i++) if (Limits.getDmlStatements() < 140) { String a = vals('AggregationAction')[i]; ins(t + '/' + a, new List<SObject>{agg(p.Id, null, a, t, null)}); undo(sp); }
        for (String x : f) if (Limits.getDmlStatements() < 140) { ins('field ' + x, new List<SObject>{agg(p.Id, null, null, null, x)}); undo(sp); }
        done();
    }
}
