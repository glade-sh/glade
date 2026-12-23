public class DescribedUserProbe {
    static final String J = 'UserPermissionsJigsawProspectingUser';
    static String err(Exception e) { return e.getTypeName() + ':' + e.getMessage().left(110); }
    public static Map<String, Object> observe() {
        Map<String, Object> o = new Map<String, Object>();
        Map<String, Schema.SObjectField> m = Schema.SObjectType.User.fields.getMap();
        List<String> names = new List<String>();
        for (Schema.SObjectField f : m.values()) { names.add(f.getDescribe().getName()); }
        names.sort();
        Schema.SObjectField t = m.get(J.toLowerCase());
        o.put('a_desc', t == null ? 'absent' : 'acc=' + t.getDescribe().isAccessible() + ',filter=' + t.getDescribe().isFilterable() + ',sort=' + t.getDescribe().isSortable() + ',group=' + t.getDescribe().isGroupable());
        o.put('a_size', names.size());
        List<String> bad = new List<String>();
        List<String> badRel = new List<String>();
        for (String f : names) {
            if (Limits.getQueries() > 60) { break; }
            if (!f.startsWith('UserPermissions')) { continue; }
            try { Database.query('SELECT Id, ' + f + ' FROM User LIMIT 1'); } catch (Exception e) { bad.add(f); }
            try { Database.query('SELECT Id, CreatedBy.Name, CreatedBy.' + f + ' FROM Opportunity LIMIT 1'); } catch (Exception e) { badRel.add(f); }
        }
        o.put('b_refused', bad);
        o.put('b_refusedRelated', badRel);
        Map<String, String> q = new Map<String, String>{
            'c_all' => 'SELECT ' + String.join(names, ', ') + ' FROM User LIMIT 1',
            'c_allRelated' => 'SELECT Id, CreatedBy.' + String.join(names, ', CreatedBy.') + ' FROM Opportunity LIMIT 1',
            'c_two' => 'SELECT Id, ' + J + ' FROM User LIMIT 1',
            'c_whereValue' => 'SELECT Id FROM User WHERE ' + J + ' = false LIMIT 1',
            'c_whereOther' => 'SELECT Id, ' + J + ' FROM User WHERE IsActive = true LIMIT 1',
            'c_count' => 'SELECT COUNT(Id) c FROM User WHERE ' + J + ' = false',
            'c_accountOwner' => 'SELECT Id, Owner.' + J + ' FROM Account LIMIT 1',
            'c_contactModifiedBy' => 'SELECT Id, LastModifiedBy.' + J + ' FROM Contact LIMIT 1',
            'c_twoLevels' => 'SELECT Id, Account.Owner.' + J + ' FROM Contact LIMIT 1',
            'c_relatedWhere' => 'SELECT Id FROM Opportunity WHERE CreatedBy.' + J + ' = false LIMIT 1',
            'c_child' => 'SELECT Id, (SELECT Id, CreatedBy.' + J + ' FROM Contacts) FROM Account LIMIT 1',
            'c_userMode' => 'SELECT Id, ' + J + ' FROM User WITH USER_MODE LIMIT 1',
            'c_systemMode' => 'SELECT Id, ' + J + ' FROM User WITH SYSTEM_MODE LIMIT 1',
            'c_enforced' => 'SELECT Id, ' + J + ' FROM User WITH SECURITY_ENFORCED LIMIT 1',
            'c_allRows' => 'SELECT Id, ' + J + ' FROM User LIMIT 1 ALL ROWS',
            'c_forUpdate' => 'SELECT Id, ' + J + ' FROM User LIMIT 1 FOR UPDATE',
            'c_forView' => 'SELECT Id, ' + J + ' FROM User LIMIT 1 FOR VIEW',
            'c_fieldsAll' => 'SELECT FIELDS(ALL) FROM User LIMIT 1',
            'c_fieldsStandard' => 'SELECT FIELDS(STANDARD) FROM User LIMIT 1',
            'c_absent' => 'SELECT Id, UserPermissionsNoSuchThing FROM User LIMIT 1'
        };
        for (String k : q.keySet()) {
            try {
                List<SObject> r = Database.query(q.get(k));
                String s = 'ok ' + r.size();
                if (!r.isEmpty()) { s += ' j=' + r[0].getPopulatedFieldsAsMap().get(J); }
                o.put(k, s);
            } catch (Exception e) { o.put(k, err(e)); }
        }
        try { o.put('d_locator', Database.getQueryLocator('SELECT Id, ' + J + ' FROM User LIMIT 1').getQuery().contains(J)); } catch (Exception e) { o.put('d_locator', err(e)); }
        try { o.put('d_countQuery', Database.countQuery('SELECT COUNT() FROM User WHERE ' + J + ' = false') > 0); } catch (Exception e) { o.put('d_countQuery', err(e)); }
        return o;
    }
}
