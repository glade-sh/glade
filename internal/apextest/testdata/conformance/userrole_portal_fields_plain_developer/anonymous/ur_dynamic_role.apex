String s;
try { List<SObject> rows = Database.query('SELECT Id, PortalRole FROM UserRole LIMIT 1'); s = 'rows=' + rows.size(); }
catch (Exception e) { s = 'EXC|' + e.getTypeName() + '|' + e.getMessage(); }
System.debug('UR|dynamic_role|' + s);
