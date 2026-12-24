@IsTest private class OaReadOnlyTest {
    @IsTest static void oaPrivE() { System.assert(false, OaKit.look('OaReadOnly', 'OaPrivE__c')); }
    @IsTest static void oaPrivR() { System.assert(false, OaKit.look('OaReadOnly', 'OaPrivR__c')); }
    @IsTest static void oaReadE() { System.assert(false, OaKit.look('OaReadOnly', 'OaReadE__c')); }
    @IsTest static void oaReadR() { System.assert(false, OaKit.look('OaReadOnly', 'OaReadR__c')); }
    @IsTest static void oaWriteE() { System.assert(false, OaKit.look('OaReadOnly', 'OaWriteE__c')); }
    @IsTest static void oaWriteR() { System.assert(false, OaKit.look('OaReadOnly', 'OaWriteR__c')); }
    @IsTest static void oaJunEE() { System.assert(false, OaKit.look('OaReadOnly', 'OaJunEE__c')); }
    @IsTest static void oaJunRR() { System.assert(false, OaKit.look('OaReadOnly', 'OaJunRR__c')); }
    @IsTest static void oaJunER() { System.assert(false, OaKit.look('OaReadOnly', 'OaJunER__c')); }
    @IsTest static void oaGrand() { System.assert(false, OaKit.look('OaReadOnly', 'OaGrand__c')); }
}
