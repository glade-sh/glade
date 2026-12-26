public inherited sharing class JkCI implements Schedulable {
    public void execute(SchedulableContext c) { throw new JkKit.JsException('JSROWS' + probe()); }
    public static String probe() {
        String r = '\nwho=' + (UserInfo.getUserId() == JkKit.u().Id);
        try { r += '\npc=' + [SELECT COUNT() FROM JsP__c]; } catch (Exception e) { r += '\npc=' + JkKit.err(e); }
        try { r += '\npsy=' + Database.query('SELECT Id FROM JsP__c WITH SYSTEM_MODE').size(); } catch (Exception e) { r += '\npsy=' + JkKit.err(e); }
        try { r += '\npus=' + Database.query('SELECT Id FROM JsP__c WITH USER_MODE').size(); } catch (Exception e) { r += '\npus=' + JkKit.err(e); }
        try { r += '\nup=' + JkKit.sr(Database.update(new JsP__c(Id = JkKit.id('JsP__c', 'adm1'), N__c = 5), false, AccessLevel.SYSTEM_MODE)); } catch (Exception e) { r += '\nup=' + JkKit.err(e); }
        return r;
    }
}
