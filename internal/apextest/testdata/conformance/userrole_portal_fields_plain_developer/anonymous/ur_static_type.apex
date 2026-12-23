List<UserRole> rows = [SELECT Id, PortalType, PortalAccountId, PortalAccountOwnerId FROM UserRole LIMIT 1];
System.debug('UR|static_type|ok');
