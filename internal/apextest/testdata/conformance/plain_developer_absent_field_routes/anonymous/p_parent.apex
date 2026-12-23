List<PermissionSetAssignment> p = [SELECT Id, PermissionSet.PermissionsViewProductLimits FROM PermissionSetAssignment LIMIT 1];
System.debug('OBS ' + p.size());
