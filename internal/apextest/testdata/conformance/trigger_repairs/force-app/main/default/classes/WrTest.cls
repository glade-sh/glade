@IsTest private class WrTest {
    static void go(String k, Boolean upd, Boolean rep) { WrSave__c r = new WrSave__c(Name = 'r', Repair__c = rep); if (upd) insert r; WrLog.l.clear(); r.Kind__c = k; if (k == 'apex') r.Pick__c = 'Old'; Database.SaveResult s = upd ? Database.update(r, false) : Database.insert(r, false); String t = String.join(WrLog.l, ', '); List<WrSave__c> g = [SELECT Pick__c FROM WrSave__c]; System.assert(false, 'OBS ' + (s.isSuccess() ? 'saved' : s.getErrors()[0].getStatusCode() + ' {' + s.getErrors()[0].getMessage() + '} ' + s.getErrors()[0].getFields()) + ' | trigger saw ' + t + ' | stored ' + (g.isEmpty() ? 'no record' : g[0].Pick__c)); }
    @IsTest static void wf_insert_repair() { go('wf', false, true); }
    @IsTest static void wf_insert_plain() { go('wf', false, false); }
    @IsTest static void wf_update_repair() { go('wf', true, true); }
    @IsTest static void wf_update_plain() { go('wf', true, false); }
    @IsTest static void fa_insert_repair() { go('fa', false, true); }
    @IsTest static void fa_insert_plain() { go('fa', false, false); }
    @IsTest static void fa_update_repair() { go('fa', true, true); }
    @IsTest static void fa_update_plain() { go('fa', true, false); }
    @IsTest static void fb_insert_repair() { go('fb', false, true); }
    @IsTest static void fb_insert_plain() { go('fb', false, false); }
    @IsTest static void fb_update_repair() { go('fb', true, true); }
    @IsTest static void fb_update_plain() { go('fb', true, false); }
    @IsTest static void apex_insert_repair() { go('apex', false, true); }
    @IsTest static void apex_insert_plain() { go('apex', false, false); }
    @IsTest static void apex_update_repair() { go('apex', true, true); }
    @IsTest static void apex_update_plain() { go('apex', true, false); }
}
