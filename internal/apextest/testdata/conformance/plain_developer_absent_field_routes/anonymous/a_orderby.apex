List<UserRole> r = [SELECT Id FROM UserRole ORDER BY PortalRole LIMIT 1];
System.debug('OBS ' + r.size());
