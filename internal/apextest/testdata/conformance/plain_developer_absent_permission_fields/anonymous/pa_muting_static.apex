List<MutingPermissionSet> rows = [SELECT Id, PermissionsViewProductLimits FROM MutingPermissionSet LIMIT 1];
System.debug('PA|muting_static|' + rows.size());
