@IsTest
private class ZqPermTokenTest {
    // HEAD rejects this class at deploy. A deploy that fails means Salesforce
    // agrees with HEAD; a deploy that runs this test means it disagrees.
    @IsTest static void zq_saved_ptoken() {
        Schema.SObjectField f = PermissionSet.PermissionsViewProductLimits;
        System.assertEquals('DEPLOY_REJECTED', 'DEPLOYED', 'HEAD rejects this deploy');
    }
}
