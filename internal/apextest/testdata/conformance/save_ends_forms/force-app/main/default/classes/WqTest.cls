@IsTest private class WqTest {
    static void go(String k, String fl, String v, Boolean upd) { WqRow__c r = new WqRow__c(Name = 'r'); String e = ''; try { if (upd) insert r; r.Kind__c = k; if (k.startsWith('ap')) r.put(fl, v); upsert r; } catch (Exception x) { e = 'REFUSED ' + x.getMessage() + ' '; } List<WqRow__c> l = Database.query('SELECT ' + fl + ' FROM WqRow__c'); System.assert(false, 'OBS ' + e + fl + ' = ' + (l.isEmpty() ? 'no record' : String.valueOf(l[0].get(fl)).replace('@', '(at)'))); }
    @IsTest static void ap_mail_insert() { go('ap_mail', 'Mail__c', 'A.B@Example.COM', false); }
    @IsTest static void ap_mail_update() { go('ap_mail', 'Mail__c', 'A.B@Example.COM', true); }
    @IsTest static void ap_pick_insert() { go('ap_pick', 'Pick__c', 'open', false); }
    @IsTest static void ap_pick_update() { go('ap_pick', 'Pick__c', 'open', true); }
    @IsTest static void ap_free_insert() { go('ap_free', 'Free__c', 'open', false); }
    @IsTest static void ap_free_update() { go('ap_free', 'Free__c', 'open', true); }
    @IsTest static void ap_freeOther_insert() { go('ap_freeOther', 'Free__c', 'Something', false); }
    @IsTest static void ap_freeOther_update() { go('ap_freeOther', 'Free__c', 'Something', true); }
    @IsTest static void wf_mail_insert() { go('wf_mail', 'Mail__c', 'A.B@Example.COM', false); }
    @IsTest static void wf_mail_update() { go('wf_mail', 'Mail__c', 'A.B@Example.COM', true); }
    @IsTest static void fb_mail_insert() { go('fb_mail', 'Mail__c', 'A.B@Example.COM', false); }
    @IsTest static void fb_mail_update() { go('fb_mail', 'Mail__c', 'A.B@Example.COM', true); }
    @IsTest static void fa_mail_insert() { go('fa_mail', 'Mail__c', 'A.B@Example.COM', false); }
    @IsTest static void fa_mail_update() { go('fa_mail', 'Mail__c', 'A.B@Example.COM', true); }
    @IsTest static void wf_pick_insert() { go('wf_pick', 'Pick__c', 'open', false); }
    @IsTest static void wf_pick_update() { go('wf_pick', 'Pick__c', 'open', true); }
    @IsTest static void fb_pick_insert() { go('fb_pick', 'Pick__c', 'open', false); }
    @IsTest static void fb_pick_update() { go('fb_pick', 'Pick__c', 'open', true); }
    @IsTest static void fa_pick_insert() { go('fa_pick', 'Pick__c', 'open', false); }
    @IsTest static void fa_pick_update() { go('fa_pick', 'Pick__c', 'open', true); }
    @IsTest static void wf_free_insert() { go('wf_free', 'Free__c', 'open', false); }
    @IsTest static void wf_free_update() { go('wf_free', 'Free__c', 'open', true); }
    @IsTest static void fb_free_insert() { go('fb_free', 'Free__c', 'open', false); }
    @IsTest static void fb_free_update() { go('fb_free', 'Free__c', 'open', true); }
    @IsTest static void fa_free_insert() { go('fa_free', 'Free__c', 'open', false); }
    @IsTest static void fa_free_update() { go('fa_free', 'Free__c', 'open', true); }
    @IsTest static void fb_freeOther_insert() { go('fb_freeOther', 'Free__c', 'Something', false); }
    @IsTest static void fb_freeOther_update() { go('fb_freeOther', 'Free__c', 'Something', true); }
    @IsTest static void fa_freeOther_insert() { go('fa_freeOther', 'Free__c', 'Something', false); }
    @IsTest static void fa_freeOther_update() { go('fa_freeOther', 'Free__c', 'Something', true); }
}
