public inherited sharing class JsBI implements Database.Batchable<SObject>, Database.Stateful {
    private String mode;
    private String said = '';
    public JsBI(String mode) { this.mode = mode; }
    public Database.QueryLocator start(Database.BatchableContext c) { said += '\nstart=' + (UserInfo.getUserId() == JsKit.u().Id) + [SELECT COUNT() FROM JsP__c]; return Database.getQueryLocator('SELECT Id, Name FROM JsP__c'); }
    public void execute(Database.BatchableContext c, List<JsP__c> rows) { said += '\nscope=' + JsKit.names(rows, 'Name') + probe(mode); }
    public void finish(Database.BatchableContext c) { said += '\nfinish=' + (UserInfo.getUserId() == JsKit.u().Id) + [SELECT COUNT() FROM JsP__c]; throw new JsKit.JsException('JSROWS' + said); }
    public static String probe(String mode) { String r = ''; if (mode == 'read') r += read(); if (mode == 'dml') r += dml(); return r; }
    private static String read() {
        String r = '';
        try { r += '\nwho=' + (UserInfo.getUserId() == JsKit.u().Id); } catch (Exception e) { r += '\nwho=' + JsKit.err(e); }
        try { r += '\np=' + JsKit.names([SELECT Name FROM JsP__c], 'Name'); } catch (Exception e) { r += '\np=' + JsKit.err(e); }
        try { r += '\npc=' + [SELECT COUNT() FROM JsP__c]; } catch (Exception e) { r += '\npc=' + JsKit.err(e); }
        try { r += '\npa=' + [SELECT COUNT(Id) c FROM JsP__c][0].get('c'); } catch (Exception e) { r += '\npa=' + JsKit.err(e); }
        try { r += '\npdy=' + JsKit.names(Database.query('SELECT Name FROM JsP__c'), 'Name'); } catch (Exception e) { r += '\npdy=' + JsKit.err(e); }
        try { r += '\npsy=' + JsKit.names(Database.query('SELECT Name FROM JsP__c WITH SYSTEM_MODE'), 'Name'); } catch (Exception e) { r += '\npsy=' + JsKit.err(e); }
        try { r += '\npus=' + JsKit.names(Database.query('SELECT Name FROM JsP__c WITH USER_MODE'), 'Name'); } catch (Exception e) { r += '\npus=' + JsKit.err(e); }
        try { r += '\npse=' + JsKit.names(Database.query('SELECT Name FROM JsP__c WITH SECURITY_ENFORCED'), 'Name'); } catch (Exception e) { r += '\npse=' + JsKit.err(e); }
        try { r += '\npal=' + /*AL*/Database.countQuery('SELECT COUNT() FROM JsP__c', AccessLevel.USER_MODE) + '/' + Database.countQuery('SELECT COUNT() FROM JsP__c', AccessLevel.SYSTEM_MODE); } catch (Exception e) { r += '\npal=' + JsKit.err(e); }
        try { r += '\nlim=' + JsKit.names([SELECT Name FROM JsP__c ORDER BY Name LIMIT 2], 'Name'); } catch (Exception e) { r += '\nlim=' + JsKit.err(e); }
        try { r += '\nc=' + JsKit.names([SELECT Name FROM JsC__c], 'Name'); } catch (Exception e) { r += '\nc=' + JsKit.err(e); }
        try { r += '\nsub=' + [SELECT Id, (SELECT Id FROM Kids__r) FROM JsP__c WHERE Name = 'own1'][0].Kids__r.size(); } catch (Exception e) { r += '\nsub=' + JsKit.err(e); }
        try { r += '\nl=' + looks(); } catch (Exception e) { r += '\nl=' + JsKit.err(e); }
        try { r += '\nrr=' + JsKit.names([SELECT Name FROM JsR__c], 'Name'); } catch (Exception e) { r += '\nrr=' + JsKit.err(e); }
        try { r += '\nn=' + [SELECT COUNT() FROM JsN__c]; } catch (Exception e) { r += '\nn=' + JsKit.err(e); }
        try { r += '\nnus=' + Database.countQuery('SELECT COUNT() FROM JsN__c WITH USER_MODE'); } catch (Exception e) { r += '\nnus=' + JsKit.err(e); }
        try { r += '\nnd=' + Schema.sObjectType.JsN__c.isAccessible() + '' + Schema.sObjectType.JsP__c.isAccessible() + Schema.sObjectType.JsP__c.fields.Sec__c.isAccessible(); } catch (Exception e) { r += '\nnd=' + JsKit.err(e); }
        try { r += '\nsec=' + [SELECT Id, Sec__c FROM JsP__c].size(); } catch (Exception e) { r += '\nsec=' + JsKit.err(e); }
        try { r += '\nstrip=' + Security.stripInaccessible(AccessType.READABLE, new List<JsP__c>{ new JsP__c(Name = 'x', Sec__c = 'y') }).getRemovedFields(); } catch (Exception e) { r += '\nstrip=' + JsKit.err(e); }
        try { r += '\nacc=' + JsKit.names([SELECT Name FROM Account], 'Name'); } catch (Exception e) { r += '\nacc=' + JsKit.err(e); }
        try { r += '\ncon=' + JsKit.names([SELECT LastName FROM Contact], 'LastName'); } catch (Exception e) { r += '\ncon=' + JsKit.err(e); }
        try { r += '\nopp=' + JsKit.names([SELECT Name FROM Opportunity], 'Name'); } catch (Exception e) { r += '\nopp=' + JsKit.err(e); }
        try { r += '\ncas=' + JsKit.names([SELECT Subject FROM Case], 'Subject'); } catch (Exception e) { r += '\ncas=' + JsKit.err(e); }
        try { r += '\nhlp=' + JsW.n() + '/' + JsO.n() + '/' + JsI.n() + '/' + JsN.n(); } catch (Exception e) { r += '\nhlp=' + JsKit.err(e); }
        try { r += '\nsosl=' + sosl(); } catch (Exception e) { r += '\nsosl=' + JsKit.err(e); }
        try { r += '\nura=' + ura(); } catch (Exception e) { r += '\nura=' + JsKit.err(e); }
        try { r += '\nshr=' + [SELECT COUNT() FROM JsP__Share]; } catch (Exception e) { r += '\nshr=' + JsKit.err(e); }
        return r;
    }
    private static String dml() {
        String r = '';
        try { r += '\nuadm=' + JsKit.sr(Database.update(new JsP__c(Id = JsKit.id('JsP__c', 'adm1'), N__c = 5), false)); } catch (Exception e) { r += '\nuadm=' + JsKit.err(e); }
        try { r += '\nuread=' + JsKit.sr(Database.update(new JsP__c(Id = JsKit.id('JsP__c', 'read'), N__c = 5), false)); } catch (Exception e) { r += '\nuread=' + JsKit.err(e); }
        try { r += '\nuedit=' + JsKit.sr(Database.update(new JsP__c(Id = JsKit.id('JsP__c', 'edit'), N__c = 5), false)); } catch (Exception e) { r += '\nuedit=' + JsKit.err(e); }
        try { r += '\nuown=' + JsKit.sr(Database.update(new JsP__c(Id = JsKit.id('JsP__c', 'own1'), N__c = 5), false)); } catch (Exception e) { r += '\nuown=' + JsKit.err(e); }
        try { r += '\nuumode=' + /*AL*/JsKit.sr(Database.update(new JsP__c(Id = JsKit.id('JsP__c', 'adm1'), N__c = 5), false, AccessLevel.USER_MODE)); } catch (Exception e) { r += '\nuumode=' + JsKit.err(e); }
        try { r += '\nusmode=' + /*AL*/JsKit.sr(Database.update(new JsP__c(Id = JsKit.id('JsP__c', 'adm1'), N__c = 5), false, AccessLevel.SYSTEM_MODE)); } catch (Exception e) { r += '\nusmode=' + JsKit.err(e); }
        try { r += '\nupub=' + JsKit.sr(Database.update(new JsR__c(Id = JsKit.id('JsR__c', 'r1'), N__c = 5), false)); } catch (Exception e) { r += '\nupub=' + JsKit.err(e); }
        try { r += '\nuacc=' + JsKit.sr(Database.update(new Account(Id = JsKit.id('Account', 'aadm'), Site = 'x'), false)); } catch (Exception e) { r += '\nuacc=' + JsKit.err(e); }
        try { r += '\nups=' + JsKit.ur(Database.upsert(new JsP__c(Id = JsKit.id('JsP__c', 'adm2'), N__c = 5), false)); } catch (Exception e) { r += '\nups=' + JsKit.err(e); }
        try { r += '\nikid=' + JsKit.sr(Database.insert(new JsC__c(Name = 'x', P__c = JsKit.id('JsP__c', 'adm1')), false)); } catch (Exception e) { r += '\nikid=' + JsKit.err(e); }
        try { r += '\nikidr=' + JsKit.sr(Database.insert(new JsC__c(Name = 'x', P__c = JsKit.id('JsP__c', 'read')), false)); } catch (Exception e) { r += '\nikidr=' + JsKit.err(e); }
        try { r += '\nikido=' + JsKit.sr(Database.insert(new JsC__c(Name = 'x', P__c = JsKit.id('JsP__c', 'own1')), false)); } catch (Exception e) { r += '\nikido=' + JsKit.err(e); }
        try { r += '\nilook=' + JsKit.sr(Database.insert(new JsL__c(Name = 'x', P__c = JsKit.id('JsP__c', 'adm1')), false)); } catch (Exception e) { r += '\nilook=' + JsKit.err(e); }
        try { r += '\nishr=' + JsKit.sr(Database.insert(new JsP__Share(ParentId = JsKit.id('JsP__c', 'adm1'), UserOrGroupId = UserInfo.getUserId(), AccessLevel = 'Edit'), false)); } catch (Exception e) { r += '\nishr=' + JsKit.err(e); }
        try { r += '\nnobj=' + JsKit.sr(Database.insert(new JsN__c(Name = 'x'), false)); } catch (Exception e) { r += '\nnobj=' + JsKit.err(e); }
        try { r += '\nnfld=' + JsKit.sr(Database.insert(new JsP__c(Name = 'fld', Sec__c = 'x'), false)); } catch (Exception e) { r += '\nnfld=' + JsKit.err(e); }
        try { r += '\ndadm=' + JsKit.dr(Database.delete(JsKit.id('JsP__c', 'adm3'), false)); } catch (Exception e) { r += '\ndadm=' + JsKit.err(e); }
        try { r += '\ndown=' + JsKit.dr(Database.delete(JsKit.id('JsP__c', 'own2'), false)); } catch (Exception e) { r += '\ndown=' + JsKit.err(e); }
        try { r += '\nnew=' + JsKit.sr(Database.insert(new JsP__c(Name = 'new'), false)) + [SELECT COUNT() FROM JsP__c]; } catch (Exception e) { r += '\nnew=' + JsKit.err(e); }
        try { r += '\nthrow=' + upd(); } catch (Exception e) { r += '\nthrow=' + JsKit.err(e); }
        return r;
    }
    private static String upd() { update new JsP__c(Id = JsKit.id('JsP__c', 'adm1'), N__c = 6); return 'ok'; }
    private static String looks() { List<String> r = new List<String>(); for (JsL__c l : [SELECT Name, P__c, P__r.Name FROM JsL__c ORDER BY Name]) r.add(l.Name + ':' + (l.P__c != null) + ':' + l.P__r?.Name); return String.join(r, ','); }
    private static String sosl() { Test.setFixedSearchResults(JsKit.ids()); return JsKit.names(Search.query('FIND \'jsx*\' IN ALL FIELDS RETURNING JsP__c(Name)')[0], 'Name'); }
    private static String ura() { List<Id> i = JsKit.ids(); Map<Id, String> m = new Map<Id, String>(); for (UserRecordAccess a : [SELECT RecordId, HasReadAccess, HasEditAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :UserInfo.getUserId() AND RecordId IN :i]) m.put(a.RecordId, (a.HasReadAccess ? 'R' : '-') + (a.HasEditAccess ? 'E' : '-') + a.MaxAccessLevel); String r = ''; for (Id x : i) r += ' ' + m.get(x); return r.trim(); }
}
