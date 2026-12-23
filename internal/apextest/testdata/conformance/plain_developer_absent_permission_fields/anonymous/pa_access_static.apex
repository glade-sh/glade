List<UserPermissionAccess> rows = [SELECT Id, PermissionsViewProductLimits FROM UserPermissionAccess LIMIT 1];
System.debug('PA|access_static|' + rows.size());
