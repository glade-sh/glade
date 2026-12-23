@IsTest
private class ZqRoleInlineTest {
    // HEAD rejects this class at deploy. A deploy that fails means Salesforce
    // agrees with HEAD; a deploy that runs this test means it disagrees.
    @IsTest static void zq_saved_inlinedot() {
        String s = [SELECT Id FROM UserRole LIMIT 1].PortalRole;
        System.assertEquals('DEPLOY_REJECTED', 'DEPLOYED', 'HEAD rejects this deploy');
    }
}
