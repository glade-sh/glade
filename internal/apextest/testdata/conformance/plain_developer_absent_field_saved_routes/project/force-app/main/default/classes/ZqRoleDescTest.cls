@IsTest
private class ZqRoleDescTest {
    // HEAD rejects this class at deploy. A deploy that fails means Salesforce
    // agrees with HEAD; a deploy that runs this test means it disagrees.
    @IsTest static void zq_saved_describetoken() {
        Schema.DescribeFieldResult d = Schema.SObjectType.UserRole.fields.PortalRole;
        System.assertEquals('DEPLOY_REJECTED', 'DEPLOYED', 'HEAD rejects this deploy');
    }
}
