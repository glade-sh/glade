List<UserRole> r = [SELECT Id, portalrole FROM UserRole LIMIT 1];
System.debug('OBS ' + r.size());
