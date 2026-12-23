List<UserRole> rows = [SELECT Id, PortalType, PortalRole FROM UserRole LIMIT 1];
System.debug('UR|static_role|' + rows.size());
