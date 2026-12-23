@IsTest
private class L2Il {
    static String f(Schema.SObjectField x) { Schema.DescribeFieldResult d = x.getDescribe(); return d.getName() + '=' + d.isAccessible() + ',' + d.isCreateable() + ',' + d.isUpdateable(); }
    static String now() {
        Map<String, Schema.SObjectField> m = Schema.getGlobalDescribe().get('BusinessLicenseApplication').getDescribe().fields.getMap();
        return f(BusinessLicenseApplication.ClosedBy__c) + ' ' + f(m.get('closedby__c')) + ' ' + f(BusinessLicenseApplication.AccountId);
    }
    @TestSetup static void setup() { insert new Account(Name = now().left(250)); }
    @IsTest static void lookup() {
        System.assert(false, 'setup ' + [SELECT Name FROM Account LIMIT 1].Name + '\nbody ' + now());
    }
}
