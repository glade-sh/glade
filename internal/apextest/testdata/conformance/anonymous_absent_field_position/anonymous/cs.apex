PermissionSet p = [SELECT Id FROM PermissionSet LIMIT 1];
if (p?.PermissionsViewProductLimits == true) { p = null; }
