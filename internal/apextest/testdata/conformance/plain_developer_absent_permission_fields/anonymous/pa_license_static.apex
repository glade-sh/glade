List<PermissionSetLicense> rows = [SELECT Id, MaximumPermissionsViewProductLimits FROM PermissionSetLicense LIMIT 1];
System.debug('PA|license_static|' + rows.size());
