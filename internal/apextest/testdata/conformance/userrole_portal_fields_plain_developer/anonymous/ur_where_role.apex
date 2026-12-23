List<UserRole> rows = [SELECT Id FROM UserRole WHERE PortalRole = null LIMIT 1];
System.debug('UR|where_role|' + rows.size());
