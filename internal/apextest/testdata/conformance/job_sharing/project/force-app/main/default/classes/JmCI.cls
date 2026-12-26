public inherited sharing class JmCI implements Schedulable {
    public void execute(SchedulableContext c) { String r = '\ndirect=' + [SELECT COUNT() FROM JsP__c]; r += ',' + Database.query('SELECT Id FROM JsP__c WITH SYSTEM_MODE').size(); r += '\nstat=' + stat() + '\ninst=' + inst() + '\nother=' + JmOW.n() + JmON.n() + JmOI.n() + '\nup=' + JmKit.sr(Database.update(new JsP__c(Id = JmKit.id('JsP__c', 'adm1'), N__c = 5), false, AccessLevel.SYSTEM_MODE)); throw new JmKit.JsException('JSROWS' + r); }
    private static String stat() { return [SELECT COUNT() FROM JsP__c] + ',' + Database.query('SELECT Id FROM JsP__c WITH SYSTEM_MODE').size(); }
    private String inst() { return [SELECT COUNT() FROM JsP__c] + ',' + Database.query('SELECT Id FROM JsP__c WITH SYSTEM_MODE').size(); }
}
