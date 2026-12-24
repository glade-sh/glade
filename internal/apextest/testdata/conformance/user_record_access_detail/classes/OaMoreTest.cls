@IsTest private class OaMoreTest {
    @IsTest static void creatorPrivE() { System.assert(false, OaMoreKit.creator('OaPrivE__c', 'OaPriv__c')); }
    @IsTest static void creatorPrivR() { System.assert(false, OaMoreKit.creator('OaPrivR__c', 'OaPriv__c')); }
    @IsTest static void creatorReadE() { System.assert(false, OaMoreKit.creator('OaReadE__c', 'OaRead__c')); }
    @IsTest static void creatorReadR() { System.assert(false, OaMoreKit.creator('OaReadR__c', 'OaRead__c')); }
    @IsTest static void accountE() { System.assert(false, OaMoreKit.account('OaAccE__c')); }
    @IsTest static void accountR() { System.assert(false, OaMoreKit.account('OaAccR__c')); }
}
