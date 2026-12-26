public inherited sharing class JkBI implements Database.Batchable<SObject>, Database.Stateful {
    private String said = '';
    public Database.QueryLocator start(Database.BatchableContext c) { said += '\nstart=' + [SELECT COUNT() FROM JsP__c]; return Database.getQueryLocator('SELECT Id, Name FROM JsP__c'); }
    public void execute(Database.BatchableContext c, List<JsP__c> rows) { said += '\nscope=' + rows.size() + probe(); }
    public void finish(Database.BatchableContext c) { said += '\nfinish=' + [SELECT COUNT() FROM JsP__c]; throw new JkKit.JsException('JSROWS' + said); }
    public static String probe() {
        String r = '\nwho=' + (UserInfo.getUserId() == JkKit.u().Id);
        try { r += '\npc=' + [SELECT COUNT() FROM JsP__c]; } catch (Exception e) { r += '\npc=' + JkKit.err(e); }
        try { r += '\npsy=' + Database.query('SELECT Id FROM JsP__c WITH SYSTEM_MODE').size(); } catch (Exception e) { r += '\npsy=' + JkKit.err(e); }
        try { r += '\npus=' + Database.query('SELECT Id FROM JsP__c WITH USER_MODE').size(); } catch (Exception e) { r += '\npus=' + JkKit.err(e); }
        try { r += '\nup=' + JkKit.sr(Database.update(new JsP__c(Id = JkKit.id('JsP__c', 'adm1'), N__c = 5), false, AccessLevel.SYSTEM_MODE)); } catch (Exception e) { r += '\nup=' + JkKit.err(e); }
        return r;
    }
}
