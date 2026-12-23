@IsTest
private class ZqRoleSoslTest {
    // HEAD rejects this class at deploy. A deploy that fails means Salesforce
    // agrees with HEAD; a deploy that runs this test means it disagrees.
    @IsTest static void zq_saved_sosl() {
        List<List<SObject>> s = [FIND 'zzq' IN ALL FIELDS RETURNING UserRole(Id, PortalRole)];
        System.assertEquals('DEPLOY_REJECTED', 'DEPLOYED', 'HEAD rejects this deploy');
    }
}
