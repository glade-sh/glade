@IsTest
private class ZqRoleGroupTest {
    // HEAD rejects this class at deploy. A deploy that fails means Salesforce
    // agrees with HEAD; a deploy that runs this test means it disagrees.
    @IsTest static void zq_saved_groupby() {
        List<AggregateResult> a = [SELECT PortalRole, COUNT(Id) c FROM UserRole GROUP BY PortalRole];
        System.assertEquals('DEPLOY_REJECTED', 'DEPLOYED', 'HEAD rejects this deploy');
    }
}
