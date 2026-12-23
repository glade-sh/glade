String s;
try { s = [SELECT Id FROM UserRole LIMIT 1].PortalRole; } catch (Exception e) { s = 'EXC|' + e.getTypeName(); }
System.debug('OBS ' + s);
