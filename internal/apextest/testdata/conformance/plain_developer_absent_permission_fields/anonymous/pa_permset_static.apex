List<PermissionSet> rows = [SELECT Id, PermissionsViewProductLimits FROM PermissionSet LIMIT 1];
System.debug('PA|permset_static|' + rows.size());
