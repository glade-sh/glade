public inherited sharing class JmOI {
    public static String n() { return [SELECT COUNT() FROM JsP__c] + ',' + Database.query('SELECT Id FROM JsP__c WITH SYSTEM_MODE').size() + ';'; }
}
