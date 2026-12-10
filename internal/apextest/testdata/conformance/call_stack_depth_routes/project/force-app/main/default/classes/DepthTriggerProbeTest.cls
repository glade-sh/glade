@IsTest
private class DepthTriggerProbeTest {
    @IsTest
    static void n5() {
        insert new DepthProbe__c(Level__c = 1, Target__c = 5);
        System.assertEquals(5, [SELECT COUNT() FROM DepthProbe__c]);
    }
    @IsTest
    static void n15() {
        insert new DepthProbe__c(Level__c = 1, Target__c = 15);
        System.assertEquals(15, [SELECT COUNT() FROM DepthProbe__c]);
    }
    @IsTest
    static void n16() {
        insert new DepthProbe__c(Level__c = 1, Target__c = 16);
        System.assertEquals(16, [SELECT COUNT() FROM DepthProbe__c]);
    }
    @IsTest
    static void n17() {
        insert new DepthProbe__c(Level__c = 1, Target__c = 17);
        System.assertEquals(17, [SELECT COUNT() FROM DepthProbe__c]);
    }
}
