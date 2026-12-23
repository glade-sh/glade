List<UserRole> r = [SELECT Id, PortalRole FROM UserRole WITH USER_MODE LIMIT 1];
System.debug('OBS ' + r.size());
