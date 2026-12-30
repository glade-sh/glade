@IsTest private class CrTest {
    static void go(String k, Boolean up) { List<CrDoc__c> l = new List<CrDoc__c>{ new CrDoc__c(Name = 'n1', Must__c = 'm1', Kind__c = 'later'), new CrDoc__c(Name = 'n2', Must__c = 'm2', Kind__c = 'later') }; List<String> o = new List<String>(); if (up) insert l; l[0].Kind__c = k; l[1].Kind__c = 'other'; if (k.startsWith('apex')) { String v = k.endsWith('quote') ? '' : null; if (k.contains('Name')) l[0].Name = v; else l[0].Must__c = v; }
        List<Database.SaveResult> r; try { r = up ? Database.update(l, false) : Database.insert(l, false); } catch (Exception e) { o.add('THROWN ' + e.getTypeName() + ' {' + e.getMessage() + '}'); }
        if (r != null) for (Integer i = 0; i < 2; i++) { String s = 'r' + (i + 1) + ': '; if (r[i].isSuccess()) s += 'ok'; else { List<String> x = new List<String>(); for (Database.Error e : r[i].getErrors()) x.add(e.getStatusCode() + ' | ' + e.getMessage() + ' | ' + e.getFields()); s += String.join(x, ' + '); }
            Id d = l[i].Id; List<CrDoc__c> g = d == null ? new List<CrDoc__c>() : [SELECT Id, Name, Must__c FROM CrDoc__c WHERE Id = :d]; o.add(s + ' -> ' + (g.isEmpty() ? 'not stored' : 'Name ' + sh(g[0].Name, d) + ', Must ' + sh(g[0].Must__c, d))); }
        o.add('stored records ' + [SELECT COUNT() FROM CrDoc__c]); System.assert(false, 'OBS ' + String.join(o, ' ; ')); }
    static String sh(String v, Id d) { return v == null ? 'null' : v == '' ? '""' : v == String.valueOf(d) ? 'ITS ID' : v == String.valueOf(d).left(15) ? 'ITS ID, 15' : v; }
    @IsTest static void wf_Name_formula_insert() { go('wf_Name_formula', false); }
    @IsTest static void wf_Name_formula_update() { go('wf_Name_formula', true); }
    @IsTest static void wf_Name_null_insert() { go('wf_Name_null', false); }
    @IsTest static void wf_Name_null_update() { go('wf_Name_null', true); }
    @IsTest static void wf_Name_literal_insert() { go('wf_Name_literal', false); }
    @IsTest static void wf_Name_literal_update() { go('wf_Name_literal', true); }
    @IsTest static void wf_Must_formula_insert() { go('wf_Must_formula', false); }
    @IsTest static void wf_Must_formula_update() { go('wf_Must_formula', true); }
    @IsTest static void wf_Must_null_insert() { go('wf_Must_null', false); }
    @IsTest static void wf_Must_null_update() { go('wf_Must_null', true); }
    @IsTest static void wf_Must_literal_insert() { go('wf_Must_literal', false); }
    @IsTest static void wf_Must_literal_update() { go('wf_Must_literal', true); }
    @IsTest static void fb_Name_quote_insert() { go('fb_Name_quote', false); }
    @IsTest static void fb_Name_quote_update() { go('fb_Name_quote', true); }
    @IsTest static void fb_Name_unset_insert() { go('fb_Name_unset', false); }
    @IsTest static void fb_Name_unset_update() { go('fb_Name_unset', true); }
    @IsTest static void fb_Must_quote_insert() { go('fb_Must_quote', false); }
    @IsTest static void fb_Must_quote_update() { go('fb_Must_quote', true); }
    @IsTest static void fb_Must_unset_insert() { go('fb_Must_unset', false); }
    @IsTest static void fb_Must_unset_update() { go('fb_Must_unset', true); }
    @IsTest static void fa_Name_quote_insert() { go('fa_Name_quote', false); }
    @IsTest static void fa_Name_quote_update() { go('fa_Name_quote', true); }
    @IsTest static void fa_Name_unset_insert() { go('fa_Name_unset', false); }
    @IsTest static void fa_Name_unset_update() { go('fa_Name_unset', true); }
    @IsTest static void fa_Must_quote_insert() { go('fa_Must_quote', false); }
    @IsTest static void fa_Must_quote_update() { go('fa_Must_quote', true); }
    @IsTest static void fa_Must_unset_insert() { go('fa_Must_unset', false); }
    @IsTest static void fa_Must_unset_update() { go('fa_Must_unset', true); }
    @IsTest static void apex_Name_quote_insert() { go('apex_Name_quote', false); }
    @IsTest static void apex_Name_quote_update() { go('apex_Name_quote', true); }
    @IsTest static void apex_Name_null_insert() { go('apex_Name_null', false); }
    @IsTest static void apex_Name_null_update() { go('apex_Name_null', true); }
    @IsTest static void apex_Must_quote_insert() { go('apex_Must_quote', false); }
    @IsTest static void apex_Must_quote_update() { go('apex_Must_quote', true); }
    @IsTest static void apex_Must_null_insert() { go('apex_Must_null', false); }
    @IsTest static void apex_Must_null_update() { go('apex_Must_null', true); }
}
