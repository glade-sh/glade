List<PermissionSet> p = [SELECT Id FROM PermissionSet ORDER BY PermissionsViewProductLimits LIMIT 1];
System.debug('OBS ' + p.size());
