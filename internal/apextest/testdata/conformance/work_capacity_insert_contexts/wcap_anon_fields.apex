SObject s = Schema.getGlobalDescribe().get('workcapacitylimit').newSObject();
String put;
try { s.put('ServiceTerritoryId', null); put = 'ok ' + s.get('ServiceTerritoryId'); }
catch (Exception e) { put = 'EXC ' + e.getTypeName() + ': ' + e.getMessage(); }
System.debug('OBS put=' + put);
String q;
try { q = String.valueOf(Database.query('SELECT Id FROM WorkCapacityLimit ORDER BY ServiceTerritoryId NULLS FIRST LIMIT 1').size()); }
catch (Exception e) { q = 'EXC ' + e.getTypeName() + ': ' + e.getMessage(); }
System.debug('OBS query=' + q);
