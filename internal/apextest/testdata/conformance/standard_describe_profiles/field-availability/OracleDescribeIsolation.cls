@IsTest private class OracleDescribeIsolation {
    private static void fieldFlags(String objectName, String fieldName) {
        Schema.SObjectField token = Schema.getGlobalDescribe().get(objectName).getDescribe().fields.getMap().get(fieldName);
        if (token == null) { System.assert(false, 'FIELD|' + objectName + '.' + fieldName + '|absent'); return; }
        Schema.DescribeFieldResult d = token.getDescribe();
        System.assert(false, 'FIELD|' + objectName + '.' + fieldName + '|' + d.isAccessible() + ':' + d.isCreateable() + ':' + d.isUpdateable());
    }
    @IsTest static void fax() { fieldFlags('Lead','HasOptedOutOfFax'); }
    @IsTest static void transfer() { fieldFlags('Lead','LastTransferDate'); }
    @IsTest static void accountPortal() { fieldFlags('Account','IsCustomerPortal'); }
    @IsTest static void gender() { fieldFlags('Lead','GenderIdentity'); }
    @IsTest static void pronouns() { fieldFlags('Lead','Pronouns'); }
}
