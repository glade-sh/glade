@IsTest
private class StandaloneQueries {
    @IsTest static void ordered() {
        PermissionSet alpha = new PermissionSet(Name='ProbeAlpha',Label='Probe Alpha');
        PermissionSet beta = new PermissionSet(Name='ProbeBeta',Label='Probe Beta');
        insert new List<PermissionSet>{alpha,beta};
        Set<Id> ids = new Set<Id>{alpha.Id,beta.Id};
        String flag = 'PermissionsAcceptInboundBundling';
        List<String> values = new List<String>();
        try {
            for (SObject row : Database.query('SELECT Name,' + flag + ' FROM PermissionSet WHERE Id IN :ids' +
                    ' ORDER BY ' + flag + ' DESC NULLS FIRST, Name')) {
                values.add(row.get('Name') + '=' + row.get(flag));
            }
        } catch (Exception e) { values.add(e.getTypeName() + '|' + e.getMessage()); }
        System.assert(false, 'OBS|' + String.join(values, ','));
    }
    @IsTest static void filteredTrue() {
        PermissionSet alpha = new PermissionSet(Name='ProbeAlpha',Label='Probe Alpha');
        PermissionSet beta = new PermissionSet(Name='ProbeBeta',Label='Probe Beta');
        insert new List<PermissionSet>{alpha,beta};
        Set<Id> ids = new Set<Id>{alpha.Id,beta.Id};
        String flag = 'PermissionsAcceptInboundBundling';
        List<String> values = new List<String>();
        try {
            for (SObject row : Database.query('SELECT Name,' + flag + ' FROM PermissionSet WHERE Id IN :ids' +
                    ' AND ' + flag + '=true ORDER BY Name')) {
                values.add(row.get('Name') + '=' + row.get(flag));
            }
        } catch (Exception e) { values.add(e.getTypeName() + '|' + e.getMessage()); }
        System.assert(false, 'OBS|' + String.join(values, ','));
    }
    @IsTest static void filteredFalse() {
        PermissionSet alpha = new PermissionSet(Name='ProbeAlpha',Label='Probe Alpha');
        PermissionSet beta = new PermissionSet(Name='ProbeBeta',Label='Probe Beta');
        insert new List<PermissionSet>{alpha,beta};
        Set<Id> ids = new Set<Id>{alpha.Id,beta.Id};
        String flag = 'PermissionsAcceptInboundBundling';
        List<String> values = new List<String>();
        try {
            for (SObject row : Database.query('SELECT Name,' + flag + ' FROM PermissionSet WHERE Id IN :ids' +
                    ' AND ' + flag + '=false ORDER BY Name')) {
                values.add(row.get('Name') + '=' + row.get(flag));
            }
        } catch (Exception e) { values.add(e.getTypeName() + '|' + e.getMessage()); }
        System.assert(false, 'OBS|' + String.join(values, ','));
    }
    @IsTest static void control() {
        PermissionSet alpha = new PermissionSet(Name='ProbeAlpha',Label='Probe Alpha');
        PermissionSet beta = new PermissionSet(Name='ProbeBeta',Label='Probe Beta');
        insert new List<PermissionSet>{alpha,beta};
        Set<Id> ids = new Set<Id>{alpha.Id,beta.Id};
        String flag = 'PermissionsAcceptInboundBundling';
        List<String> values = new List<String>();
        try {
            for (SObject row : Database.query('SELECT Name,' + flag + ' FROM PermissionSet WHERE Id IN :ids' +
                    ' ORDER BY Name')) {
                values.add(row.get('Name') + '=' + row.get(flag));
            }
        } catch (Exception e) { values.add(e.getTypeName() + '|' + e.getMessage()); }
        System.assert(false, 'OBS|' + String.join(values, ','));
    }
    @IsTest static void invalid() {
        PermissionSet alpha = new PermissionSet(Name='ProbeAlpha',Label='Probe Alpha');
        PermissionSet beta = new PermissionSet(Name='ProbeBeta',Label='Probe Beta');
        insert new List<PermissionSet>{alpha,beta};
        Set<Id> ids = new Set<Id>{alpha.Id,beta.Id};
        String flag = 'PermissionsAcceptInboundBundling';
        List<String> values = new List<String>();
        try {
            for (SObject row : Database.query('SELECT Name,' + flag + ' FROM PermissionSet WHERE Id IN :ids' +
                    ' AND PermissionsUnknownProbe = true')) {
                values.add(row.get('Name') + '=' + row.get(flag));
            }
        } catch (Exception e) { values.add(e.getTypeName() + '|' + e.getMessage()); }
        System.assert(false, 'OBS|' + String.join(values, ','));
    }
}
