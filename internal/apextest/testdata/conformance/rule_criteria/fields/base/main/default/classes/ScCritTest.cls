@IsTest private class ScCritTest {
    static List<Object> values(String t) {
        if (t == 'pick') return new List<Object>{ 'va', 'vb', 'vold', 'free', null };
        if (t == 'num') return new List<Object>{ 4, 5, 6, 0, -1, null };
        if (t == 'day') return new List<Object>{ Date.newInstance(2026, 1, 14), Date.newInstance(2026, 1, 15), Date.newInstance(2026, 1, 16), null };
        if (t == 'at') return new List<Object>{ Datetime.newInstance(2026, 1, 15, 0, 0, 0), Datetime.newInstance(2026, 1, 15, 9, 59, 0), Datetime.newInstance(2026, 1, 15, 10, 0, 0), Datetime.newInstance(2026, 1, 15, 10, 0, 30), Datetime.newInstance(2026, 1, 15, 10, 1, 0), null };
        if (t == 'box') return new List<Object>{ true, false };
        if (t == 'multi') return new List<Object>{ 'a', 'b', 'a;b', 'c', 'a;b;c', null };
        if (t == 'text') return new List<Object>{ 'x', 'Closed', 'Open', 'Open,Closed', 'orword', null };
        if (t == 'rt') return new List<Object>{ 'RtOne', 'RtTwo' };
        if (t == 'one') return new List<Object>{ null };
        return null;
    }
    static final Map<String, String> F = new Map<String, String>{ 'pick' => 'Pick__c', 'num' => 'Num__c', 'day' => 'Day__c', 'at' => 'At__c', 'box' => 'Box__c', 'multi' => 'Multi__c', 'text' => 'Txt__c' };
    static void go(String k, String t) {
        List<String> o = new List<String>();
        for (Object v : values(t)) {
            ScCrit__c r = new ScCrit__c(Name = 'r', Kind__c = k); if (F.containsKey(t)) r.put(F.get(t), v); if (t == 'rt') r.RecordTypeId = Schema.SObjectType.ScCrit__c.getRecordTypeInfosByDeveloperName().get((String) v).getRecordTypeId();
            Database.SaveResult s = Database.insert(r, false); String n = v == null ? 'null' : v instanceof Datetime && t == 'at' ? ((Datetime) v).format('HH:mm:ss') : v instanceof Date ? String.valueOf(((Date) v).day()) : String.valueOf(v);
            o.add(n + ': ' + (!s.isSuccess() ? 'NOT SAVED ' + s.getErrors()[0].getMessage() : [SELECT Hit__c FROM ScCrit__c WHERE Id = :r.Id].Hit__c == null ? 'no' : 'FIRED'));
        }
        System.assert(false, 'OBS ' + String.join(o, ' ; '));
    }
    @IsTest static void pick_eq_value() { go('pick_eq_value', 'pick'); }
    @IsTest static void pick_ne_value() { go('pick_ne_value', 'pick'); }
    @IsTest static void pick_eq_label() { go('pick_eq_label', 'pick'); }
    @IsTest static void pick_ne_label() { go('pick_ne_label', 'pick'); }
    @IsTest static void pick_eq_valueUp() { go('pick_eq_valueUp', 'pick'); }
    @IsTest static void pick_ne_valueUp() { go('pick_ne_valueUp', 'pick'); }
    @IsTest static void pick_eq_labelLow() { go('pick_eq_labelLow', 'pick'); }
    @IsTest static void pick_ne_labelLow() { go('pick_ne_labelLow', 'pick'); }
    @IsTest static void pick_eq_old() { go('pick_eq_old', 'pick'); }
    @IsTest static void pick_ne_old() { go('pick_ne_old', 'pick'); }
    @IsTest static void pick_eq_oldLabel() { go('pick_eq_oldLabel', 'pick'); }
    @IsTest static void pick_ne_oldLabel() { go('pick_ne_oldLabel', 'pick'); }
    @IsTest static void pick_eq_free() { go('pick_eq_free', 'pick'); }
    @IsTest static void pick_ne_free() { go('pick_ne_free', 'pick'); }
    @IsTest static void pick_eq_list() { go('pick_eq_list', 'pick'); }
    @IsTest static void pick_ne_list() { go('pick_ne_list', 'pick'); }
    @IsTest static void pick_eq_listLabel() { go('pick_eq_listLabel', 'pick'); }
    @IsTest static void pick_ne_listLabel() { go('pick_ne_listLabel', 'pick'); }
    @IsTest static void pick_eq_empty() { go('pick_eq_empty', 'pick'); }
    @IsTest static void pick_ne_empty() { go('pick_ne_empty', 'pick'); }
    @IsTest static void pick_eq_none() { go('pick_eq_none', 'pick'); }
    @IsTest static void pick_ne_none() { go('pick_ne_none', 'pick'); }
    @IsTest static void pick_sw_value() { go('pick_sw_value', 'pick'); }
    @IsTest static void pick_sw_label() { go('pick_sw_label', 'pick'); }
    @IsTest static void pick_co_value() { go('pick_co_value', 'pick'); }
    @IsTest static void pick_co_label() { go('pick_co_label', 'pick'); }
    @IsTest static void pick_nc_value() { go('pick_nc_value', 'pick'); }
    @IsTest static void pick_nc_label() { go('pick_nc_label', 'pick'); }
    @IsTest static void num_eq() { go('num_eq', 'num'); }
    @IsTest static void num_eq_zero() { go('num_eq_zero', 'num'); }
    @IsTest static void num_ne() { go('num_ne', 'num'); }
    @IsTest static void num_ne_zero() { go('num_ne_zero', 'num'); }
    @IsTest static void num_lt() { go('num_lt', 'num'); }
    @IsTest static void num_lt_zero() { go('num_lt_zero', 'num'); }
    @IsTest static void num_gt() { go('num_gt', 'num'); }
    @IsTest static void num_gt_zero() { go('num_gt_zero', 'num'); }
    @IsTest static void num_le() { go('num_le', 'num'); }
    @IsTest static void num_le_zero() { go('num_le_zero', 'num'); }
    @IsTest static void num_ge() { go('num_ge', 'num'); }
    @IsTest static void num_ge_zero() { go('num_ge_zero', 'num'); }
    @IsTest static void num_eq_list() { go('num_eq_list', 'num'); }
    @IsTest static void num_eq_empty() { go('num_eq_empty', 'num'); }
    @IsTest static void num_eq_none() { go('num_eq_none', 'num'); }
    @IsTest static void num_ne_list() { go('num_ne_list', 'num'); }
    @IsTest static void num_ne_empty() { go('num_ne_empty', 'num'); }
    @IsTest static void num_ne_none() { go('num_ne_none', 'num'); }
    @IsTest static void day_eq() { go('day_eq', 'day'); }
    @IsTest static void at_eq() { go('at_eq', 'at'); }
    @IsTest static void day_ne() { go('day_ne', 'day'); }
    @IsTest static void at_ne() { go('at_ne', 'at'); }
    @IsTest static void day_lt() { go('day_lt', 'day'); }
    @IsTest static void at_lt() { go('at_lt', 'at'); }
    @IsTest static void day_gt() { go('day_gt', 'day'); }
    @IsTest static void at_gt() { go('at_gt', 'at'); }
    @IsTest static void day_le() { go('day_le', 'day'); }
    @IsTest static void at_le() { go('at_le', 'at'); }
    @IsTest static void day_ge() { go('day_ge', 'day'); }
    @IsTest static void at_ge() { go('at_ge', 'at'); }
    @IsTest static void day_eq_iso() { go('day_eq_iso', 'day'); }
    @IsTest static void at_eq_dayonly() { go('at_eq_dayonly', 'at'); }
    @IsTest static void at_ge_dayonly() { go('at_ge_dayonly', 'at'); }
    @IsTest static void day_eq_none() { go('day_eq_none', 'day'); }
    @IsTest static void day_ne_none() { go('day_ne_none', 'day'); }
    @IsTest static void box_eqTrue() { go('box_eqTrue', 'box'); }
    @IsTest static void box_eqFalse() { go('box_eqFalse', 'box'); }
    @IsTest static void box_neTrue() { go('box_neTrue', 'box'); }
    @IsTest static void box_eqLow() { go('box_eqLow', 'box'); }
    @IsTest static void box_eqOne() { go('box_eqOne', 'box'); }
    @IsTest static void multi_eq_a() { go('multi_eq_a', 'multi'); }
    @IsTest static void multi_eq_ab() { go('multi_eq_ab', 'multi'); }
    @IsTest static void multi_eq_aCommaB() { go('multi_eq_aCommaB', 'multi'); }
    @IsTest static void multi_ne_a() { go('multi_ne_a', 'multi'); }
    @IsTest static void multi_ne_ab() { go('multi_ne_ab', 'multi'); }
    @IsTest static void multi_ne_aCommaB() { go('multi_ne_aCommaB', 'multi'); }
    @IsTest static void multi_in_a() { go('multi_in_a', 'multi'); }
    @IsTest static void multi_in_ab() { go('multi_in_ab', 'multi'); }
    @IsTest static void multi_in_aCommaB() { go('multi_in_aCommaB', 'multi'); }
    @IsTest static void multi_in_up() { go('multi_in_up', 'multi'); }
    @IsTest static void multi_ex_a() { go('multi_ex_a', 'multi'); }
    @IsTest static void multi_ex_ab() { go('multi_ex_ab', 'multi'); }
    @IsTest static void multi_ex_aCommaB() { go('multi_ex_aCommaB', 'multi'); }
    @IsTest static void multi_ex_up() { go('multi_ex_up', 'multi'); }
    @IsTest static void multi_co_a() { go('multi_co_a', 'multi'); }
    @IsTest static void multi_sw_a() { go('multi_sw_a', 'multi'); }
    @IsTest static void text_eq_empty() { go('text_eq_empty', 'text'); }
    @IsTest static void text_eq_none() { go('text_eq_none', 'text'); }
    @IsTest static void text_ne_empty() { go('text_ne_empty', 'text'); }
    @IsTest static void text_ne_none() { go('text_ne_none', 'text'); }
    @IsTest static void text_co_empty() { go('text_co_empty', 'text'); }
    @IsTest static void text_co_none() { go('text_co_none', 'text'); }
    @IsTest static void text_nc_empty() { go('text_nc_empty', 'text'); }
    @IsTest static void text_nc_none() { go('text_nc_none', 'text'); }
    @IsTest static void text_sw_empty() { go('text_sw_empty', 'text'); }
    @IsTest static void text_sw_none() { go('text_sw_none', 'text'); }
    @IsTest static void text_listSpaces() { go('text_listSpaces', 'text'); }
    @IsTest static void text_quoted() { go('text_quoted', 'text'); }
    @IsTest static void text_blanks() { go('text_blanks', 'text'); }
    @IsTest static void text_blanksIn() { go('text_blanksIn', 'text'); }
    @IsTest static void text_quotedOne() { go('text_quotedOne', 'text'); }
    @IsTest static void text_listEmpty() { go('text_listEmpty', 'text'); }
    @IsTest static void text_listNeSpaces() { go('text_listNeSpaces', 'text'); }
    @IsTest static void ftext_eq() { go('ftext_eq', 'text'); }
    @IsTest static void fnum_ge() { go('fnum_ge', 'num'); }
    @IsTest static void fnum_eq() { go('fnum_eq', 'num'); }
    @IsTest static void rt_label() { go('rt_label', 'rt'); }
    @IsTest static void rt_dev() { go('rt_dev', 'rt'); }
    @IsTest static void rt_id() { go('rt_id', 'rt'); }
    @IsTest static void owner_name() { go('owner_name', 'one'); }
    @IsTest static void owner_id() { go('owner_id', 'one'); }
    @IsTest static void owner_username() { go('owner_username', 'one'); }
    @IsTest static void creator_name() { go('creator_name', 'one'); }
    @IsTest static void creator_id() { go('creator_id', 'one'); }
    @IsTest static void creator_username() { go('creator_username', 'one'); }
    @IsTest static void user_profile() { go('user_profile', 'one'); }
    @IsTest static void user_last() { go('user_last', 'one'); }
    @IsTest static void user_lastLow() { go('user_lastLow', 'one'); }
    @IsTest static void user_profileId() { go('user_profileId', 'one'); }
    @IsTest static void bool_and_or() { go('bool_and_or', 'text'); }
    @IsTest static void bool_or() { go('bool_or', 'text'); }
}
