@IsTest private class ObjectPermissionFieldProbe {

    private static String errorKind(Exception caught) {
        String message = caught.getMessage();
        if (message == null) return caught.getTypeName();
        if (message.contains('No such column') || message.contains('Invalid field')) {
            return caught.getTypeName() + ': ' + message.substringBefore('. If you');
        }
        if (message.contains('sObject type') || message.contains('sObject Type')) {
            return caught.getTypeName() + ': ' + message.substringBefore('. If you');
        }
        if (message.length() > 115) message = message.substring(0, 115);
        return caught.getTypeName() + ': ' + message.replace('|', '/').replace('\n', ' ');
    }

    @IsTest static void fabric000() {
        List<String> outcomes = new List<String>();
        try {
            ObjectPermissions row = new ObjectPermissions(); row.put('PermissionsViewAllFields', true); outcomes.add(String.valueOf('ok'));
        } catch (Exception caught) {
            outcomes.add(errorKind(caught));
        }
        try {
            ObjectPermissions row = new ObjectPermissions(); Schema.SObjectField token = Schema.getGlobalDescribe().get('ObjectPermissions').getDescribe().fields.getMap().get('PermissionsViewAllFields'); outcomes.add(String.valueOf(row.get(token)));
        } catch (Exception caught) {
            outcomes.add(errorKind(caught));
        }
        try {
            ObjectPermissions row = new ObjectPermissions(); Schema.SObjectField token = Schema.getGlobalDescribe().get('ObjectPermissions').getDescribe().fields.getMap().get('PermissionsViewAllFields'); row.put(token, true); outcomes.add(String.valueOf('ok'));
        } catch (Exception caught) {
            outcomes.add(errorKind(caught));
        }
        System.assert(false, 'G4TAIL:' + String.join(outcomes, '|') + ':END');
    }
}
