List<String> qs = new List<String>{
  'SELECT Id, (SELECT Id FROM Opportunities) FROM Account WHERE Id = \'001000000000000AAA\' WITH SYSTEM_MODE',
  'SELECT Id, (SELECT Id FROM Opportunities) FROM Account WHERE Id = \'bad\' WITH SYSTEM_MODE',
  'SELECT Id, (SELECT Id FROM Opportunities) FROM Account WHERE Id = \'\' WITH SYSTEM_MODE',
  'SELECT Id, (SELECT Id FROM Opportunities) FROM Account WHERE Id = \'001000000000000AAA\'',
  'SELECT Id, (SELECT Id FROM Opportunities) FROM Account WHERE Id = \'bad\''};
String out = '';
for (String q : qs) {
  String s;
  try { s = 'rows=' + Database.query(q).size(); } catch (Exception e) { s = e.getTypeName() + ': ' + e.getMessage(); }
  try { s += ' | binds=' + Database.queryWithBinds(q, new Map<String,Object>(), AccessLevel.SYSTEM_MODE).size(); } catch (Exception e) { s += ' | binds ' + e.getTypeName() + ': ' + e.getMessage(); }
  out += s + ' || ';
}
System.assert(false, 'GpA01|' + out);
