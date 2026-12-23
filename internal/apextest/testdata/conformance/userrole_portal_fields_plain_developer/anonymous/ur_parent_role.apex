List<User> rows = [SELECT Id, UserRole.PortalRole FROM User LIMIT 1];
System.debug('UR|parent_role|' + rows.size());
