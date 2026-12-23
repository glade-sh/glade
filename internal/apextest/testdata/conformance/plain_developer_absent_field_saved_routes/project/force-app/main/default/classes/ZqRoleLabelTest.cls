@IsTest
private class ZqRoleLabelTest {
    // HEAD rejects this class at deploy. A deploy that fails means Salesforce
    // agrees with HEAD; a deploy that runs this test means it disagrees.
    @IsTest static void zq_saved_tolabel() {
        List<UserRole> r = [SELECT Id, toLabel(PortalRole) FROM UserRole LIMIT 1];
        System.assertEquals('DEPLOY_REJECTED', 'DEPLOYED', 'HEAD rejects this deploy');
    }
}
