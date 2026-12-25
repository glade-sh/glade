String r;
try { r = 'rows ' + Database.query('SELECT Id, (SELECT Id FROM Contacts) FROM User LIMIT 1').size(); } catch (Exception e) { r = e.getTypeName() + ': ' + e.getMessage(); }
System.debug('got ' + r);
