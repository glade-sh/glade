public without sharing class RunAsSystemQueryWithout {
    public static Map<String,Object> observe(User actor) {
        Map<String,Object> result = new Map<String,Object>();
        result.put('before', [SELECT Id FROM CapturePrivate__c WITH SYSTEM_MODE].size());
        System.runAs(actor) {
            result.put('static', [SELECT Id FROM CapturePrivate__c WITH SYSTEM_MODE].size());
            result.put('clause', Database.query('SELECT Id FROM CapturePrivate__c WITH SYSTEM_MODE').size());
            result.put('argument', Database.query('SELECT Id FROM CapturePrivate__c', AccessLevel.SYSTEM_MODE).size());
            result.put('binds', Database.queryWithBinds('SELECT Id FROM CapturePrivate__c', new Map<String,Object>(), AccessLevel.SYSTEM_MODE).size());
            result.put('count', [SELECT COUNT() FROM CapturePrivate__c WITH SYSTEM_MODE]);
            result.put('countArg', Database.countQuery('SELECT COUNT() FROM CapturePrivate__c', AccessLevel.SYSTEM_MODE));
            result.put('defaultCount', [SELECT COUNT() FROM CapturePrivate__c]);
            List<CapturePrivate__c> first = [SELECT Name FROM CapturePrivate__c WITH SYSTEM_MODE ORDER BY Name LIMIT 1];
            result.put('first', first[0].Name);
            result.put('offset', [SELECT Id FROM CapturePrivate__c WITH SYSTEM_MODE ORDER BY Name OFFSET 1].size());
            result.put('share', [SELECT Id FROM CapturePrivate__Share WITH SYSTEM_MODE].size());
        }
        result.put('after', [SELECT Id FROM CapturePrivate__c WITH SYSTEM_MODE].size());
        return result;
    }
}
