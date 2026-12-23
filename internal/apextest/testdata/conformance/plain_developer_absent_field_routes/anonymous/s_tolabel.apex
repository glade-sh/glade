List<UserRole> r = [SELECT Id, toLabel(PortalRole) FROM UserRole LIMIT 1];
System.debug('OBS ' + r.size());
