@IsTest
private class ZqRoleParentTest {
    // HEAD rejects this class at deploy. A deploy that fails means Salesforce
    // agrees with HEAD; a deploy that runs this test means it disagrees.
    @IsTest static void zq_saved_parentrole() {
        List<UserRole> r = [SELECT Id, ParentRole.PortalRole FROM UserRole LIMIT 1];
        System.assertEquals('DEPLOY_REJECTED', 'DEPLOYED', 'HEAD rejects this deploy');
    }
}
