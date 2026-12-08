@IsTest
class SbProbe {
    // C-apex-65-66-112: the API 65 Apex Reference Guide documents
    // Salesforce_Backup.SalesforceBackupIntegrationUtil ("internal use only");
    // the 66/67/68 guides drop it. The capture records symbol resolution at
    // 65.0 and 66.0. No expected answer is baked in.
    @IsTest
    static void t() {
        System.Type ty = Salesforce_Backup.SalesforceBackupIntegrationUtil.class;
        System.debug('SB=' + ty);
    }
}
