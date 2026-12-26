public with sharing class JsLog {
    public static String s = '';
    public static Integer n() { return [SELECT COUNT() FROM JsP__c]; }
}
