String out;
try { out = 'rows:' + Database.query('SELECT Id FROM OutboundEngagementTmplView LIMIT 1').size(); } catch (Exception e) { out = e.getTypeName(); }
System.debug('OBS ' + out);
