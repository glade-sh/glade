Savepoint sp = Database.setSavepoint();
Set<Id> ids = TieProbeKit.accounts(TieProbeKit.names(41));
String b = 'SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name';
String out = 'n41=' + TieProbeKit.run(b, ids) + ' l5=' + TieProbeKit.run(b + ' LIMIT 5', ids) + ' l5d=' + TieProbeKit.run(b + ' DESC LIMIT 5', ids) + ' o2=' + TieProbeKit.run(b + ' LIMIT 4 OFFSET 2', ids) + ' typedl3=' + TieProbeKit.join([SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name DESC LIMIT 3]);
Database.rollback(sp);
System.debug('OBS ' + out);
