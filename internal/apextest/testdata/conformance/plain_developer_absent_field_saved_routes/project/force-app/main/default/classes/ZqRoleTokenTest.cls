@IsTest
private class ZqRoleTokenTest {
    // HEAD rejects this class at deploy. A deploy that fails means Salesforce
    // agrees with HEAD; a deploy that runs this test means it disagrees.
    @IsTest static void zq_saved_token() {
        Schema.SObjectField f = UserRole.PortalRole;
        System.assertEquals('DEPLOY_REJECTED', 'DEPLOYED', 'HEAD rejects this deploy');
    }
}
