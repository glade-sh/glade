List<UserRole> r = [SELECT Id, ParentRole.PortalRole FROM UserRole LIMIT 1];
System.debug('OBS ' + r.size());
