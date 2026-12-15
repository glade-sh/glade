@IsTest
private class StandalonePermissionOrder {
    private static void observe(String projection, String ordering) {
        String wanted = 'ReleaseSortSample';
        insert new PermissionSet(Name=wanted, Label='Release Sort Sample');
        List<String> values = new List<String>();
        try {
            List<SObject> rows = Database.query('SELECT ' + projection +
                ' FROM PermissionSet WHERE Name = :wanted ORDER BY ' + ordering);
            for (SObject row : rows) {
                values.add(String.valueOf(row.get(projection)));
            }
        } catch (Exception e) {
            values.add(e.getTypeName() + '|' + e.getMessage());
        }
        System.assert(false, 'OBS|' + String.join(values, ','));
    }

    @IsTest static void orderByName() {
        observe('Name', 'Name');
    }
    @IsTest static void orderByFlag() {
        observe('Name', 'PermissionsAcceptInboundBundling');
    }
    @IsTest static void orderByUnknown() {
        observe('Name', 'PermissionsUnknownProbe');
    }
    @IsTest static void projectFlag() {
        observe('PermissionsAcceptInboundBundling', 'Name');
    }
}
