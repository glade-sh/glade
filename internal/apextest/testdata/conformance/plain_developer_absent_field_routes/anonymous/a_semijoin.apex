List<User> u = [SELECT Id FROM User WHERE UserRoleId IN (SELECT Id FROM UserRole WHERE PortalRole = 'Worker')];
System.debug('OBS ' + u.size());
