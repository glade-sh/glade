@IsTest private class OracleProfilePermissionIsolation {
    private static void observe(String objectName, String fieldName) {
        Map<String,Schema.SObjectField> fields = Schema.getGlobalDescribe().get(objectName).getDescribe().fields.getMap();
        System.assert(false, 'PERMISSION_FIELD|' + objectName + '.' + fieldName + '|' + fields.containsKey(fieldName));
    }
    @IsTest static void profileNativeTrue() { observe('Profile','PermissionsFieldServiceAccess'); }
    @IsTest static void profileGladeTrue() { observe('Profile','PermissionsAccessOrchestrationObjects'); }
    @IsTest static void permsetNativeTrue() { observe('PermissionSet','PermissionsFieldServiceAccess'); }
    @IsTest static void permsetGladeTrue() { observe('PermissionSet','PermissionsAccessOrchestrationObjects'); }
    @IsTest static void profileSubscriberConsistency() {
        Boolean described = Schema.SObjectType.Profile.fields.getMap().containsKey('PermissionsAccessSubscriber');
        String result;
        try { Database.query('SELECT PermissionsAccessSubscriber FROM Profile LIMIT 1'); result='ok'; }
        catch (QueryException e) { result='QueryException'; }
        System.assert(false, 'PERMISSION_CONSISTENCY|PermissionsAccessSubscriber|' + described + ':' + result);
    }
}
