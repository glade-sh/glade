List<Profile> rows = [SELECT Id, PermissionsViewProductLimits FROM Profile LIMIT 1];
System.debug('PA|profile_static|' + rows.size());
