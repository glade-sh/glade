@IsTest private class G2M1859AdminPermissionsAPINUM {
    private class ObservationException extends Exception {}
    @IsTest static void observe() {
        List<String> observations = new List<String>();
        for (String perm : new List<String>{'none','G2MenuViewAll','G2MenuModifyAll','G2MenuGrant'}) {
            User subject = G2MenuSupport.subject('Standard User');
            String flags = 'false/false';
            if (perm != 'none') {
                PermissionSet grant = [SELECT Id, PermissionsViewAllData, PermissionsModifyAllData
                    FROM PermissionSet WHERE Name=:perm WITH SYSTEM_MODE LIMIT 1];
                flags = String.valueOf(grant.PermissionsViewAllData) + '/' + String.valueOf(grant.PermissionsModifyAllData);
                insert as system new PermissionSetAssignment(AssigneeId=subject.Id, PermissionSetId=grant.Id);
            }
            System.runAs(subject) {
                Set<String> apps = new Set<String>{'G2MenuAlpha','G2MenuBeta'};
                List<AppMenuItem> rows = [SELECT Name FROM AppMenuItem WHERE Name IN :apps WITH SYSTEM_MODE];
                observations.add(flags + '=' + G2MenuSupport.names(rows));
            }
        }
        throw new ObservationException('OBS{'+String.join(observations,';')+'}');
    }
}
