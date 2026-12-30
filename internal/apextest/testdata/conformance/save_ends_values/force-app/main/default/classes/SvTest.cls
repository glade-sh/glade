@IsTest private class SvTest {
    static String cut(String s) { return s == null ? 'null' : s.replaceAll('(x{250}|y{250})+', '<long>'); }
    static String err(Database.Error e) { return e.getStatusCode().name() + ' {' + cut(e.getMessage()) + '} ' + e.getFields(); }
    static SvRow__c row(String n, String m) { return new SvRow__c(Name = n, B1__c = 'x'.repeat(250), B2__c = 'y'.repeat(250), B3__c = 'x'.repeat(250), B4__c = 'y'.repeat(250), B5__c = 'x'.repeat(250), N__c = 123456.789, Mode__c = m); }
    static void direct(SvRow__c r, String k) {
        if (k == 'fx') r.Short__c = r.B1__c + r.B2__c;
        if (k == 'num') r.Num__c = r.N__c;
        if (k == 'dec') r.Dec__c = r.N__c;
        if (k == 'round') r.Dec__c = 1.239;
        if (k == 'cur') r.Cur__c = r.N__c * 1000;
        if (k == 'pct') r.Pct__c = r.N__c;
        if (k == 'blanks') r.Short__c = ' abc ';
        if (k == 'br') r.Short__c = 'a\nb';
        if (k == 'empty') r.Short__c = '';
        if (k == 'area') r.Area__c = r.B1__c + r.B2__c;
        if (k == 'lta') r.Long__c = r.B1__c + r.B2__c + r.B3__c + r.B4__c + r.B5__c;
        if (k == 'mail') r.Mail__c = 'nomail';
        if (k == 'url') r.Url__c = r.B1__c + r.B2__c;
        if (k == 'old') r.Pick__c = 'Old';
        if (k == 'nope') r.Pick__c = 'Nope';
        if (k == 'mold') r.Multi__c = 'old';
        if (k == 'mnope') r.Multi__c = 'nope';
        if (k == 'mok') r.Multi__c = 'a;b';
    }
    static String text(String s) { return s.length() > 60 ? 'length ' + s.length() : '"' + s.replace('\n', '<LF>').replace('\r', '<CR>') + '"(' + s.length() + ')'; }
    static String show(Id i) {
        SvRow__c z = [SELECT Short__c, Area__c, Long__c, Dec__c, Cur__c, Pct__c, Num__c, Pick__c, Multi__c, Mail__c, Url__c, Flag__c FROM SvRow__c WHERE Id = :i]; List<String> o = new List<String>();
        for (String f : new List<String>{ 'Short__c', 'Area__c', 'Long__c', 'Dec__c', 'Cur__c', 'Pct__c', 'Num__c', 'Pick__c', 'Multi__c', 'Mail__c', 'Url__c' }) if (z.get(f) != null) o.add(f.removeEnd('__c') + ' ' + (z.get(f) instanceof String ? text((String) z.get(f)) : String.valueOf(z.get(f))));
        if (z.Flag__c != null) o.add('Flag {' + cut(z.Flag__c) + '}'); return o.isEmpty() ? 'all empty' : String.join(o, ', ');
    }
    static void save(List<SvRow__c> l, Boolean upd, Database.DMLOptions d) {
        List<String> o = new List<String>(); List<Database.SaveResult> rs = d == null ? (upd ? Database.update(l, false) : Database.insert(l, false)) : (upd ? Database.update(l, d) : Database.insert(l, d));
        for (Integer i = 0; i < rs.size(); i++) o.add(rs[i].isSuccess() ? (l[i].Name == 'good' ? 'ok' : 'ok, stored ' + show(l[i].Id)) : rs[i].getErrors().size() + ' ' + err(rs[i].getErrors()[0])); System.assert(false, 'OBS ' + String.join(o, ' / '));
    }
    static void go(String m, Boolean upd) {
        String k = m.substringAfter('_'); Boolean a = m.startsWith('apex'); List<SvRow__c> l = new List<SvRow__c>{ row('good', null), row('bad', upd || a ? null : m), row('good', null) };
        if (a && !upd) direct(l[1], k); if (upd) { insert l; if (a) direct(l[1], k); else l[1].Mode__c = m; } save(l, upd, null);
    }
    static void many(Integer at) {
        List<SvRow__c> l = new List<SvRow__c>(); for (Integer i = 0; i < 201; i++) l.add(new SvRow__c(Name = 'n', B1__c = 'x'.repeat(250), B2__c = 'y'.repeat(250), Mode__c = i == at ? 'fb_fx' : null)); Integer lo = 0; Boolean hi = false;
        List<Database.SaveResult> r = Database.insert(l, false); for (Integer j = 0; j < 201; j++) if (!r[j].isSuccess()) { if (j < 200) lo++; else hi = true; }
        System.assert(false, 'OBS failed among the first 200: ' + lo + ', record 200 failed: ' + hi + ', stored ' + [SELECT COUNT() FROM SvRow__c WHERE Name = 'n']);
    }
    static void pair(String a, String b) { save(new List<SvRow__c>{ row('bad', a), row('good', null), row('bad', b) }, false, null); }
    static void trunc(String m) { Database.DMLOptions d = new Database.DMLOptions(); d.allowFieldTruncation = true; d.optAllOrNone = false; SvRow__c r = row('bad', m.startsWith('apex') ? null : m); if (m.startsWith('apex')) direct(r, 'fx'); save(new List<SvRow__c>{ row('good', null), r }, false, d); }
    static void approve(String k) {
        SvRow__c r = row('bad', 'ap_' + k); insert r; Approval.ProcessSubmitRequest q = new Approval.ProcessSubmitRequest(); q.setObjectId(r.Id); q.setNextApproverIds(new List<Id>{ UserInfo.getUserId() }); String s;
        try { Approval.ProcessResult p = Approval.process(q, false); s = p.isSuccess() ? 'submitted, stored ' + show(r.Id) : err(p.getErrors()[0]); } catch (Exception e) { s = '!' + e.getTypeName() + ' ' + cut(e.getMessage()); } System.assert(false, 'OBS ' + s);
    }
    @IsTest static void many_first() { many(0); }
    @IsTest static void many_last() { many(200); }
    @IsTest static void pair_nope_fx() { pair('fb_nope', 'fb_fx'); }
    @IsTest static void pair_fx_nope() { pair('fb_fx', 'fb_nope'); }
    @IsTest static void fb_fx_insert() { go('fb_fx', false); }
    @IsTest static void fb_fx_update() { go('fb_fx', true); }
    @IsTest static void fb_num_insert() { go('fb_num', false); }
    @IsTest static void fb_num_update() { go('fb_num', true); }
    @IsTest static void fb_dec_insert() { go('fb_dec', false); }
    @IsTest static void fb_dec_update() { go('fb_dec', true); }
    @IsTest static void fb_round_insert() { go('fb_round', false); }
    @IsTest static void fb_round_update() { go('fb_round', true); }
    @IsTest static void fb_cur_insert() { go('fb_cur', false); }
    @IsTest static void fb_cur_update() { go('fb_cur', true); }
    @IsTest static void fb_pct_insert() { go('fb_pct', false); }
    @IsTest static void fb_pct_update() { go('fb_pct', true); }
    @IsTest static void fb_blanks_insert() { go('fb_blanks', false); }
    @IsTest static void fb_blanks_update() { go('fb_blanks', true); }
    @IsTest static void fb_br_insert() { go('fb_br', false); }
    @IsTest static void fb_br_update() { go('fb_br', true); }
    @IsTest static void fb_empty_insert() { go('fb_empty', false); }
    @IsTest static void fb_empty_update() { go('fb_empty', true); }
    @IsTest static void fb_area_insert() { go('fb_area', false); }
    @IsTest static void fb_area_update() { go('fb_area', true); }
    @IsTest static void fb_lta_insert() { go('fb_lta', false); }
    @IsTest static void fb_lta_update() { go('fb_lta', true); }
    @IsTest static void fb_mail_insert() { go('fb_mail', false); }
    @IsTest static void fb_mail_update() { go('fb_mail', true); }
    @IsTest static void fb_url_insert() { go('fb_url', false); }
    @IsTest static void fb_url_update() { go('fb_url', true); }
    @IsTest static void fb_old_insert() { go('fb_old', false); }
    @IsTest static void fb_old_update() { go('fb_old', true); }
    @IsTest static void fb_nope_insert() { go('fb_nope', false); }
    @IsTest static void fb_nope_update() { go('fb_nope', true); }
    @IsTest static void fb_mold_insert() { go('fb_mold', false); }
    @IsTest static void fb_mold_update() { go('fb_mold', true); }
    @IsTest static void fb_mnope_insert() { go('fb_mnope', false); }
    @IsTest static void fb_mnope_update() { go('fb_mnope', true); }
    @IsTest static void fb_mok_insert() { go('fb_mok', false); }
    @IsTest static void fb_mok_update() { go('fb_mok', true); }
    @IsTest static void fa_fx_insert() { go('fa_fx', false); }
    @IsTest static void fa_fx_update() { go('fa_fx', true); }
    @IsTest static void fa_num_insert() { go('fa_num', false); }
    @IsTest static void fa_num_update() { go('fa_num', true); }
    @IsTest static void fa_dec_insert() { go('fa_dec', false); }
    @IsTest static void fa_dec_update() { go('fa_dec', true); }
    @IsTest static void fa_round_insert() { go('fa_round', false); }
    @IsTest static void fa_round_update() { go('fa_round', true); }
    @IsTest static void fa_cur_insert() { go('fa_cur', false); }
    @IsTest static void fa_cur_update() { go('fa_cur', true); }
    @IsTest static void fa_pct_insert() { go('fa_pct', false); }
    @IsTest static void fa_pct_update() { go('fa_pct', true); }
    @IsTest static void fa_blanks_insert() { go('fa_blanks', false); }
    @IsTest static void fa_blanks_update() { go('fa_blanks', true); }
    @IsTest static void fa_br_insert() { go('fa_br', false); }
    @IsTest static void fa_br_update() { go('fa_br', true); }
    @IsTest static void fa_empty_insert() { go('fa_empty', false); }
    @IsTest static void fa_empty_update() { go('fa_empty', true); }
    @IsTest static void fa_area_insert() { go('fa_area', false); }
    @IsTest static void fa_area_update() { go('fa_area', true); }
    @IsTest static void fa_lta_insert() { go('fa_lta', false); }
    @IsTest static void fa_lta_update() { go('fa_lta', true); }
    @IsTest static void fa_mail_insert() { go('fa_mail', false); }
    @IsTest static void fa_mail_update() { go('fa_mail', true); }
    @IsTest static void fa_url_insert() { go('fa_url', false); }
    @IsTest static void fa_url_update() { go('fa_url', true); }
    @IsTest static void fa_old_insert() { go('fa_old', false); }
    @IsTest static void fa_old_update() { go('fa_old', true); }
    @IsTest static void fa_nope_insert() { go('fa_nope', false); }
    @IsTest static void fa_nope_update() { go('fa_nope', true); }
    @IsTest static void fa_mold_insert() { go('fa_mold', false); }
    @IsTest static void fa_mold_update() { go('fa_mold', true); }
    @IsTest static void fa_mnope_insert() { go('fa_mnope', false); }
    @IsTest static void fa_mnope_update() { go('fa_mnope', true); }
    @IsTest static void fa_mok_insert() { go('fa_mok', false); }
    @IsTest static void fa_mok_update() { go('fa_mok', true); }
    @IsTest static void wf_fx_insert() { go('wf_fx', false); }
    @IsTest static void wf_fx_update() { go('wf_fx', true); }
    @IsTest static void wf_num_insert() { go('wf_num', false); }
    @IsTest static void wf_num_update() { go('wf_num', true); }
    @IsTest static void wf_dec_insert() { go('wf_dec', false); }
    @IsTest static void wf_dec_update() { go('wf_dec', true); }
    @IsTest static void wf_round_insert() { go('wf_round', false); }
    @IsTest static void wf_round_update() { go('wf_round', true); }
    @IsTest static void wf_cur_insert() { go('wf_cur', false); }
    @IsTest static void wf_cur_update() { go('wf_cur', true); }
    @IsTest static void wf_pct_insert() { go('wf_pct', false); }
    @IsTest static void wf_pct_update() { go('wf_pct', true); }
    @IsTest static void wf_blanks_insert() { go('wf_blanks', false); }
    @IsTest static void wf_blanks_update() { go('wf_blanks', true); }
    @IsTest static void wf_br_insert() { go('wf_br', false); }
    @IsTest static void wf_br_update() { go('wf_br', true); }
    @IsTest static void wf_empty_insert() { go('wf_empty', false); }
    @IsTest static void wf_empty_update() { go('wf_empty', true); }
    @IsTest static void wf_area_insert() { go('wf_area', false); }
    @IsTest static void wf_area_update() { go('wf_area', true); }
    @IsTest static void wf_lta_insert() { go('wf_lta', false); }
    @IsTest static void wf_lta_update() { go('wf_lta', true); }
    @IsTest static void wf_mail_insert() { go('wf_mail', false); }
    @IsTest static void wf_mail_update() { go('wf_mail', true); }
    @IsTest static void wf_url_insert() { go('wf_url', false); }
    @IsTest static void wf_url_update() { go('wf_url', true); }
    @IsTest static void wf_old_insert() { go('wf_old', false); }
    @IsTest static void wf_old_update() { go('wf_old', true); }
    @IsTest static void apex_fx_insert() { go('apex_fx', false); }
    @IsTest static void apex_fx_update() { go('apex_fx', true); }
    @IsTest static void apex_num_insert() { go('apex_num', false); }
    @IsTest static void apex_num_update() { go('apex_num', true); }
    @IsTest static void apex_dec_insert() { go('apex_dec', false); }
    @IsTest static void apex_dec_update() { go('apex_dec', true); }
    @IsTest static void apex_round_insert() { go('apex_round', false); }
    @IsTest static void apex_round_update() { go('apex_round', true); }
    @IsTest static void apex_cur_insert() { go('apex_cur', false); }
    @IsTest static void apex_cur_update() { go('apex_cur', true); }
    @IsTest static void apex_pct_insert() { go('apex_pct', false); }
    @IsTest static void apex_pct_update() { go('apex_pct', true); }
    @IsTest static void apex_blanks_insert() { go('apex_blanks', false); }
    @IsTest static void apex_blanks_update() { go('apex_blanks', true); }
    @IsTest static void apex_br_insert() { go('apex_br', false); }
    @IsTest static void apex_br_update() { go('apex_br', true); }
    @IsTest static void apex_empty_insert() { go('apex_empty', false); }
    @IsTest static void apex_empty_update() { go('apex_empty', true); }
    @IsTest static void apex_area_insert() { go('apex_area', false); }
    @IsTest static void apex_area_update() { go('apex_area', true); }
    @IsTest static void apex_lta_insert() { go('apex_lta', false); }
    @IsTest static void apex_lta_update() { go('apex_lta', true); }
    @IsTest static void apex_mail_insert() { go('apex_mail', false); }
    @IsTest static void apex_mail_update() { go('apex_mail', true); }
    @IsTest static void apex_url_insert() { go('apex_url', false); }
    @IsTest static void apex_url_update() { go('apex_url', true); }
    @IsTest static void apex_old_insert() { go('apex_old', false); }
    @IsTest static void apex_old_update() { go('apex_old', true); }
    @IsTest static void apex_nope_insert() { go('apex_nope', false); }
    @IsTest static void apex_nope_update() { go('apex_nope', true); }
    @IsTest static void apex_mold_insert() { go('apex_mold', false); }
    @IsTest static void apex_mold_update() { go('apex_mold', true); }
    @IsTest static void apex_mnope_insert() { go('apex_mnope', false); }
    @IsTest static void apex_mnope_update() { go('apex_mnope', true); }
    @IsTest static void apex_mok_insert() { go('apex_mok', false); }
    @IsTest static void apex_mok_update() { go('apex_mok', true); }
    @IsTest static void fault_fx_insert() { go('fault_fx', false); }
    @IsTest static void fault_fx_update() { go('fault_fx', true); }
    @IsTest static void fault_nope_insert() { go('fault_nope', false); }
    @IsTest static void fault_nope_update() { go('fault_nope', true); }
    @IsTest static void fb_v51() { go('fb_v51', false); }
    @IsTest static void fb_v52() { go('fb_v52', false); }
    @IsTest static void fb_v53() { go('fb_v53', false); }
    @IsTest static void fb_v54() { go('fb_v54', false); }
    @IsTest static void fb_v55() { go('fb_v55', false); }
    @IsTest static void fb_v56() { go('fb_v56', false); }
    @IsTest static void fb_v57() { go('fb_v57', false); }
    @IsTest static void fb_v58() { go('fb_v58', false); }
    @IsTest static void fb_v59() { go('fb_v59', false); }
    @IsTest static void fb_v60() { go('fb_v60', false); }
    @IsTest static void fb_v61() { go('fb_v61', false); }
    @IsTest static void fb_v62() { go('fb_v62', false); }
    @IsTest static void fb_v63() { go('fb_v63', false); }
    @IsTest static void fb_v64() { go('fb_v64', false); }
    @IsTest static void fb_v65() { go('fb_v65', false); }
    @IsTest static void fb_v66() { go('fb_v66', false); }
    @IsTest static void fb_v67() { go('fb_v67', false); }
    @IsTest static void fb_v68() { go('fb_v68', false); }
    @IsTest static void fa_v51() { go('fa_v51', false); }
    @IsTest static void fa_v52() { go('fa_v52', false); }
    @IsTest static void fa_v53() { go('fa_v53', false); }
    @IsTest static void fa_v54() { go('fa_v54', false); }
    @IsTest static void fa_v55() { go('fa_v55', false); }
    @IsTest static void fa_v56() { go('fa_v56', false); }
    @IsTest static void fa_v57() { go('fa_v57', false); }
    @IsTest static void fa_v58() { go('fa_v58', false); }
    @IsTest static void fa_v59() { go('fa_v59', false); }
    @IsTest static void fa_v60() { go('fa_v60', false); }
    @IsTest static void fa_v61() { go('fa_v61', false); }
    @IsTest static void fa_v62() { go('fa_v62', false); }
    @IsTest static void fa_v63() { go('fa_v63', false); }
    @IsTest static void fa_v64() { go('fa_v64', false); }
    @IsTest static void fa_v65() { go('fa_v65', false); }
    @IsTest static void fa_v66() { go('fa_v66', false); }
    @IsTest static void fa_v67() { go('fa_v67', false); }
    @IsTest static void fa_v68() { go('fa_v68', false); }
    @IsTest static void trunc_fb_fx() { trunc('fb_fx'); }
    @IsTest static void trunc_fa_fx() { trunc('fa_fx'); }
    @IsTest static void trunc_wf_fx() { trunc('wf_fx'); }
    @IsTest static void trunc_apex_fx() { trunc('apex_fx'); }
    @IsTest static void approval_fx() { approve('fx'); }
    @IsTest static void approval_old() { approve('old'); }
    @IsTest static void approval_num() { approve('num'); }
}
