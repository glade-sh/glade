@IsTest
private class PermissionOrdering {
    @IsTest static void describesOrdering() {
        Map<String,SObjectField> fields=PermissionSet.SObjectType.getDescribe().fields.getMap();
        List<String> result=new List<String>();
        for(String key:new List<String>{'Name','PermissionsApiEnabled','PermissionsAcceptInboundBundling','PermissionsUnknownProbe'}) {
            SObjectField token=fields.get(key);
            result.add(key+'='+(token==null ? 'absent' : String.valueOf(token.getDescribe().isSortable())));
        }
        System.assert(false,'OBS|'+String.join(result,','));
    }
}
