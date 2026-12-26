public with sharing class JsW {
    public static Integer n() { return Database.query('SELECT Id FROM JsP__c').size(); }
}
