public with sharing class JlQW implements Queueable {
    private String mode;
    public JlQW(String mode) { this.mode = mode; }
    public void execute(QueueableContext c) { throw new JlKit.JsException('JSROWS' + probe(mode)); }
    @future public static void go(String mode) { throw new JlKit.JsException('JSROWS' + probe(mode)); }
    public static String probe(String m) { return m == 'q' ? q() : m == 'm' ? mix() : p(); }
    private static String q() {
        String r = '';
        try { r += '\ncnt=' + [SELECT COUNT() FROM JsP__c]; } catch (Exception e) { r += '\ncnt=' + JlKit.err(e); }
        try { r += '\nhid=' + [SELECT Id FROM JsP__c WHERE Id = :JlKit.id('JsP__c', 'adm1')].size(); } catch (Exception e) { r += '\nhid=' + JlKit.err(e); }
        try { r += '\nlock=' + [SELECT Id FROM JsP__c WHERE Id = :JlKit.id('JsP__c', 'adm1') FOR UPDATE].size(); } catch (Exception e) { r += '\nlock=' + JlKit.err(e); }
        try { r += '\nsemi=' + [SELECT Id FROM JsP__c WHERE Id IN (SELECT P__c FROM JsL__c)].size() + '/' + [SELECT Id FROM JsL__c WHERE P__c IN (SELECT Id FROM JsP__c)].size(); } catch (Exception e) { r += '\nsemi=' + JlKit.err(e); }
        try { r += '\ngrp=' + [SELECT Name n, COUNT(Id) c FROM JsP__c GROUP BY Name].size(); } catch (Exception e) { r += '\ngrp=' + JlKit.err(e); }
        try { r += '\nql=' + ql(); } catch (Exception e) { r += '\nql=' + JlKit.err(e); }
        try { r += '\nuras=' + uras(); } catch (Exception e) { r += '\nuras=' + JlKit.err(e); }
        try { r += '\nmdt=' + [SELECT COUNT() FROM JsM__mdt]; } catch (Exception e) { r += '\nmdt=' + JlKit.err(e); }
        try { r += '\nmdtu=' + Database.countQuery('SELECT COUNT() FROM JsM__mdt WITH USER_MODE'); } catch (Exception e) { r += '\nmdtu=' + JlKit.err(e); }
        try { r += '\nmdta=' + Schema.sObjectType.JsM__mdt.isAccessible() + '/' + JsM__mdt.getAll().size(); } catch (Exception e) { r += '\nmdta=' + JlKit.err(e); }
        try { r += '\nsetq=' + [SELECT COUNT() FROM JsS__c]; } catch (Exception e) { r += '\nsetq=' + JlKit.err(e); }
        try { r += '\nseti=' + JlKit.sr(Database.insert(new JsS__c(SetupOwnerId = UserInfo.getUserId(), V__c = 'x'), false)) + JsS__c.getInstance().V__c; } catch (Exception e) { r += '\nseti=' + JlKit.err(e); }
        try { r += '\ncp=' + FeatureManagement.checkPermission('JsCP'); } catch (Exception e) { r += '\ncp=' + JlKit.err(e); }
        try { r += '\nprof=' + [SELECT Name FROM Profile WHERE Id = :UserInfo.getProfileId()].Name; } catch (Exception e) { r += '\nprof=' + JlKit.err(e); }
        try { r += '\nusr=' + [SELECT COUNT() FROM User WHERE Alias IN ('jsuser', 'jsadm')]; } catch (Exception e) { r += '\nusr=' + JlKit.err(e); }
        try { r += '\nusru=' + JlKit.sr(Database.update(new User(Id = JlKit.u().Id, Title = 'x'), false)) + JlKit.sr(Database.update(new User(Id = JlKit.a().Id, Title = 'x'), false)); } catch (Exception e) { r += '\nusru=' + JlKit.err(e); }
        try { r += '\nnins=' + JlKit.sr(Database.insert(new JsN__c(Name = 'x'), false, AccessLevel.USER_MODE)); } catch (Exception e) { r += '\nnins=' + JlKit.err(e); }
        try { r += '\ntrl=' + trl(); } catch (Exception e) { r += '\ntrl=' + JlKit.err(e); }
        try { r += '\ntrr=' + trr(); } catch (Exception e) { r += '\ntrr=' + JlKit.err(e); }
        try { r += '\nevt=' + JlKit.sr(EventBus.publish(new JsE__e(T__c = 'x'))); } catch (Exception e) { r += '\nevt=' + JlKit.err(e); }
        try { r += '\nmerge=' + merg(); } catch (Exception e) { r += '\nmerge=' + JlKit.err(e); }
        try { r += '\nund=' + und(); } catch (Exception e) { r += '\nund=' + JlKit.err(e); }
        try { r += '\nin=' + nest(); } catch (Exception e) { r += '\nin=' + JlKit.err(e); }
        try { r += '\naft=' + [SELECT COUNT() FROM JsP__c]; } catch (Exception e) { r += '\naft=' + JlKit.err(e); }
        return r;
    }
    private static String mix() {
        String r = '';
        try { r += '\nmix1=' + JlKit.sr(Database.insert(new JsL__c(Name = 'x'), false, AccessLevel.SYSTEM_MODE)); } catch (Exception e) { r += '\nmix1=' + JlKit.err(e); }
        try { r += '\nmix2=' + JlKit.sr(Database.insert(new Group(Name = 'js', DeveloperName = 'js'), false, AccessLevel.SYSTEM_MODE)); } catch (Exception e) { r += '\nmix2=' + JlKit.err(e); }
        try { r += '\npsa=' + JlKit.sr(Database.insert(new PermissionSetAssignment(AssigneeId = JlKit.u().Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'JsAll'].Id), false, AccessLevel.SYSTEM_MODE)); } catch (Exception e) { r += '\npsa=' + JlKit.err(e); }
        return r;
    }
    private static String p() {
        String r = '';
        try { r += '\npsa=' + JlKit.sr(Database.insert(new PermissionSetAssignment(AssigneeId = JlKit.u().Id, PermissionSetId = [SELECT Id FROM PermissionSet WHERE Name = 'JsAll'].Id), false, AccessLevel.SYSTEM_MODE)); } catch (Exception e) { r += '\npsa=' + JlKit.err(e); }
        try { r += '\nnacc=' + Schema.sObjectType.JsN__c.isAccessible(); } catch (Exception e) { r += '\nnacc=' + JlKit.err(e); }
        try { r += '\nnq=' + Database.countQuery('SELECT COUNT() FROM JsN__c WITH USER_MODE'); } catch (Exception e) { r += '\nnq=' + JlKit.err(e); }
        try { r += '\nmix1=' + JlKit.sr(Database.insert(new JsL__c(Name = 'x'), false, AccessLevel.SYSTEM_MODE)); } catch (Exception e) { r += '\nmix1=' + JlKit.err(e); }
        return r;
    }
    private static String ql() { Integer n = 0; for (JsP__c x : [SELECT Id FROM JsP__c]) n++; Database.QueryLocatorIterator i = Database.getQueryLocator([SELECT Id FROM JsP__c]).iterator(); while (i.hasNext()) { i.next(); n += 10; } return String.valueOf(n); }
    private static String uras() { String r = ''; for (String t : new List<String>{ 'Account:aadm', 'Account:aown', 'Opportunity:oadm' }) { List<String> x = t.split(':'); Id i = JlKit.id(x[0], x[1]); UserRecordAccess a = [SELECT RecordId, HasReadAccess, HasEditAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :UserInfo.getUserId() AND RecordId = :i]; r += a.HasReadAccess + '' + a.HasEditAccess + a.MaxAccessLevel + ' '; } return r; }
    private static String trl() { JsLog.s = ''; Database.insert(new JsL__c(Name = 't'), AccessLevel.SYSTEM_MODE); return JsLog.s; }
    private static String trr() { JsLog.s = ''; Database.insert(new JsR__c(Name = 't'), AccessLevel.SYSTEM_MODE); return JsLog.s; }
    private static String merg() { Account a = new Account(Name = 'm'); insert a; merge a new Account(Id = JlKit.id('Account', 'aadm')); return 'ok'; }
    private static String und() { JsP__c x = new JsP__c(Name = 'del'); insert x; delete x; undelete x; return 'ok'; }
    private static String nest() { String r = ''; User o = JlKit.a(); System.runAs(o) { r += [SELECT COUNT() FROM JsP__c]; } User u = JlKit.u(); System.runAs(u) { r += '/' + [SELECT COUNT() FROM JsP__c]; } return r; }
}
