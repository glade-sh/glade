@IsTest private class SkMoreTest {
    static String q(Object o) { return SkSeen.q(o); }
    static void go(String f, List<String> stored, List<String> v, Boolean see) {
        for (String s : stored) { SeKey__c a = new SeKey__c(Name = 'stored', Note__c = 'old'); a.put(f, s); insert a; } List<SeKey__c> l = new List<SeKey__c>(); for (String s : v) { SeKey__c x = new SeKey__c(Name = 'sent', Note__c = 'new'); x.put(f, s); l.add(x); }
        SkSeen.l.clear(); List<String> o = new List<String>(); Schema.SObjectField k = SeKey__c.SObjectType.getDescribe().fields.getMap().get(f);
        try { for (Database.UpsertResult r : Database.upsert(l, k, false)) o.add(r.isSuccess() ? (r.isCreated() ? 'created' : 'updated') : r.getErrors()[0].getStatusCode().name() + ' {' + r.getErrors()[0].getMessage() + '} ' + r.getErrors()[0].getFields()); } catch (Exception e) { o.add('!' + e.getTypeName() + ' ' + e.getMessage()); }
        List<String> s = new List<String>(); for (SeKey__c z : [SELECT Note__c, KeyI__c, KeyS__c, KeyN__c FROM SeKey__c ORDER BY CreatedDate, Id]) s.add(q(z.get(f)) + '/' + z.Note__c); s.sort(); List<String> n = new List<String>(); for (String t : v) n.add(q(t)); List<String> m = new List<String>(); for (SeKey__c x : l) m.add(q(x.get(f)));
        System.assert(false, 'OBS sent ' + String.join(n, ',') + ': ' + String.join(o, ' / ') + ' | stored ' + String.join(s, ' ') + (see ? ' | caller has ' + String.join(m, ',') + ' | ' + String.join(SkSeen.l, '; ') : ''));
    }
    @IsTest static void seenUpper_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ 'ABC' }, true); }
    @IsTest static void seenTrail_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ 'abc ' }, true); }
    @IsTest static void seenNew_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ 'new ' }, true); }
    @IsTest static void end_tab_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 9 }) }, false); }
    @IsTest static void front_tab_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 9 }) + 'abc' }, false); }
    @IsTest static void end_lf_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 10 }) }, false); }
    @IsTest static void front_lf_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 10 }) + 'abc' }, false); }
    @IsTest static void end_cr_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 13 }) }, false); }
    @IsTest static void front_cr_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 13 }) + 'abc' }, false); }
    @IsTest static void end_nbsp_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 160 }) }, false); }
    @IsTest static void front_nbsp_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 160 }) + 'abc' }, false); }
    @IsTest static void end_ideographic_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 12288 }) }, false); }
    @IsTest static void front_ideographic_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 12288 }) + 'abc' }, false); }
    @IsTest static void end_zero_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 8203 }) }, false); }
    @IsTest static void front_zero_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 8203 }) + 'abc' }, false); }
    @IsTest static void spaces_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ '  ' }, false); }
    @IsTest static void empty_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ '' }, false); }
    @IsTest static void nothing_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ null }, false); }
    @IsTest static void eacute_KeyI() { go('KeyI__c', new List<String>{ String.fromCharArray(new List<Integer>{ 233 }) }, new List<String>{ String.fromCharArray(new List<Integer>{ 201 }) }, false); }
    @IsTest static void eacuteTwo_KeyI() { go('KeyI__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 233 }), String.fromCharArray(new List<Integer>{ 201 }) }, false); }
    @IsTest static void sharps_KeyI() { go('KeyI__c', new List<String>{ 'stra' + String.fromCharArray(new List<Integer>{ 223 }) + 'e' }, new List<String>{ 'STRASSE' }, false); }
    @IsTest static void inner_KeyI() { go('KeyI__c', new List<String>{ 'a b' }, new List<String>{ 'a  b' }, false); }
    @IsTest static void seenUpper_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ 'ABC' }, true); }
    @IsTest static void seenTrail_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ 'abc ' }, true); }
    @IsTest static void seenNew_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ 'new ' }, true); }
    @IsTest static void end_tab_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 9 }) }, false); }
    @IsTest static void front_tab_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 9 }) + 'abc' }, false); }
    @IsTest static void end_lf_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 10 }) }, false); }
    @IsTest static void front_lf_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 10 }) + 'abc' }, false); }
    @IsTest static void end_cr_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 13 }) }, false); }
    @IsTest static void front_cr_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 13 }) + 'abc' }, false); }
    @IsTest static void end_nbsp_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 160 }) }, false); }
    @IsTest static void front_nbsp_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 160 }) + 'abc' }, false); }
    @IsTest static void end_ideographic_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 12288 }) }, false); }
    @IsTest static void front_ideographic_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 12288 }) + 'abc' }, false); }
    @IsTest static void end_zero_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 8203 }) }, false); }
    @IsTest static void front_zero_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 8203 }) + 'abc' }, false); }
    @IsTest static void spaces_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ '  ' }, false); }
    @IsTest static void empty_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ '' }, false); }
    @IsTest static void nothing_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ null }, false); }
    @IsTest static void eacute_KeyS() { go('KeyS__c', new List<String>{ String.fromCharArray(new List<Integer>{ 233 }) }, new List<String>{ String.fromCharArray(new List<Integer>{ 201 }) }, false); }
    @IsTest static void eacuteTwo_KeyS() { go('KeyS__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 233 }), String.fromCharArray(new List<Integer>{ 201 }) }, false); }
    @IsTest static void sharps_KeyS() { go('KeyS__c', new List<String>{ 'stra' + String.fromCharArray(new List<Integer>{ 223 }) + 'e' }, new List<String>{ 'STRASSE' }, false); }
    @IsTest static void inner_KeyS() { go('KeyS__c', new List<String>{ 'a b' }, new List<String>{ 'a  b' }, false); }
    @IsTest static void seenUpper_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ 'ABC' }, true); }
    @IsTest static void seenTrail_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ 'abc ' }, true); }
    @IsTest static void seenNew_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ 'new ' }, true); }
    @IsTest static void end_tab_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 9 }) }, false); }
    @IsTest static void front_tab_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 9 }) + 'abc' }, false); }
    @IsTest static void end_lf_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 10 }) }, false); }
    @IsTest static void front_lf_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 10 }) + 'abc' }, false); }
    @IsTest static void end_cr_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 13 }) }, false); }
    @IsTest static void front_cr_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 13 }) + 'abc' }, false); }
    @IsTest static void end_nbsp_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 160 }) }, false); }
    @IsTest static void front_nbsp_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 160 }) + 'abc' }, false); }
    @IsTest static void end_ideographic_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 12288 }) }, false); }
    @IsTest static void front_ideographic_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 12288 }) + 'abc' }, false); }
    @IsTest static void end_zero_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ 'abc' + String.fromCharArray(new List<Integer>{ 8203 }) }, false); }
    @IsTest static void front_zero_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 8203 }) + 'abc' }, false); }
    @IsTest static void spaces_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ '  ' }, false); }
    @IsTest static void empty_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ '' }, false); }
    @IsTest static void nothing_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ null }, false); }
    @IsTest static void eacute_KeyN() { go('KeyN__c', new List<String>{ String.fromCharArray(new List<Integer>{ 233 }) }, new List<String>{ String.fromCharArray(new List<Integer>{ 201 }) }, false); }
    @IsTest static void eacuteTwo_KeyN() { go('KeyN__c', new List<String>{ 'abc' }, new List<String>{ String.fromCharArray(new List<Integer>{ 233 }), String.fromCharArray(new List<Integer>{ 201 }) }, false); }
    @IsTest static void sharps_KeyN() { go('KeyN__c', new List<String>{ 'stra' + String.fromCharArray(new List<Integer>{ 223 }) + 'e' }, new List<String>{ 'STRASSE' }, false); }
    @IsTest static void inner_KeyN() { go('KeyN__c', new List<String>{ 'a b' }, new List<String>{ 'a  b' }, false); }
    static void other(String f, List<Object> stored, List<Object> v) {
        for (Object s : stored) { SkType__c a = new SkType__c(Name = 'stored'); a.put(f, s); insert a; } List<SkType__c> l = new List<SkType__c>(); for (Object s : v) { SkType__c x = new SkType__c(Name = 'sent'); x.put(f, s); l.add(x); }
        List<String> o = new List<String>(); try { for (Database.UpsertResult r : Database.upsert(l, SkType__c.SObjectType.getDescribe().fields.getMap().get(f), false)) o.add(r.isSuccess() ? (r.isCreated() ? 'created' : 'updated') : r.getErrors()[0].getStatusCode().name() + ' {' + r.getErrors()[0].getMessage() + '} ' + r.getErrors()[0].getFields()); } catch (Exception e) { o.add('!' + e.getTypeName() + ' ' + e.getMessage()); }
        List<String> s = new List<String>(); for (SkType__c z : [SELECT Name, Num__c, Mail__c FROM SkType__c]) s.add(q(z.get(f)) + '/' + z.Name); s.sort(); System.assert(false, 'OBS sent ' + v + ': ' + String.join(o, ' / ') + ' | stored ' + String.join(s, ' '));
    }
    @IsTest static void type_num() { other('Num__c', new List<Object>{  }, new List<Object>{ 1, 1.0 }); }
    @IsTest static void type_numScale() { other('Num__c', new List<Object>{ 1 }, new List<Object>{ 1.00 }); }
    @IsTest static void type_numThree() { other('Num__c', new List<Object>{  }, new List<Object>{ 1.001, 1.002 }); }
    @IsTest static void type_numDiff() { other('Num__c', new List<Object>{  }, new List<Object>{ 1, 2 }); }
    static void parent(String f, String v) { SeKey__c a = new SeKey__c(Name = 'stored'); a.put(f, 'abc'); insert a; SeKey__c p = new SeKey__c(); p.put(f, v); SkKid__c k = new SkKid__c(Name = 'k', Par__r = p); Database.SaveResult r = Database.insert(k, false); String s = r.isSuccess() ? ([SELECT Par__c FROM SkKid__c WHERE Id = :k.Id].Par__c == a.Id ? 'found' : 'other') : r.getErrors()[0].getStatusCode().name() + ' {' + r.getErrors()[0].getMessage() + '} ' + r.getErrors()[0].getFields(); System.assert(false, 'OBS parent by ' + q(v) + ': ' + s); }
    @IsTest static void parent_same_KeyI() { parent('KeyI__c', 'abc'); }
    @IsTest static void parent_trail_KeyI() { parent('KeyI__c', 'abc '); }
    @IsTest static void parent_lead_KeyI() { parent('KeyI__c', ' abc'); }
    @IsTest static void parent_upper_KeyI() { parent('KeyI__c', 'ABC'); }
    @IsTest static void parent_none_KeyI() { parent('KeyI__c', 'xyz'); }
    @IsTest static void parent_same_KeyS() { parent('KeyS__c', 'abc'); }
    @IsTest static void parent_trail_KeyS() { parent('KeyS__c', 'abc '); }
    @IsTest static void parent_lead_KeyS() { parent('KeyS__c', ' abc'); }
    @IsTest static void parent_upper_KeyS() { parent('KeyS__c', 'ABC'); }
    @IsTest static void parent_none_KeyS() { parent('KeyS__c', 'xyz'); }
    @IsTest static void parent_same_KeyN() { parent('KeyN__c', 'abc'); }
    @IsTest static void parent_trail_KeyN() { parent('KeyN__c', 'abc '); }
    @IsTest static void parent_lead_KeyN() { parent('KeyN__c', ' abc'); }
    @IsTest static void parent_upper_KeyN() { parent('KeyN__c', 'ABC'); }
    @IsTest static void parent_none_KeyN() { parent('KeyN__c', 'xyz'); }
}
