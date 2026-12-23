@IsTest
private class N1CntLock {
 @IsTest static void probe() {
String o = '';
String n = 'x';
Map<String, Object> b = new Map<String, Object>{'n' => 'x'};
Map<String, String> qs = new Map<String, String>{'lock' => 'SELECT COUNT() FROM Account FOR UPDATE', 'lockLit' => 'SELECT COUNT() FROM Account WHERE Name = \'x\' FOR UPDATE', 'lockBind' => 'SELECT COUNT() FROM Account WHERE Name = :n FOR UPDATE', 'col' => 'SELECT COUNT() FROM Account WHERE Nope__c = 1', 'lockCol' => 'SELECT COUNT() FROM Account WHERE Nope__c = 1 FOR UPDATE', 'typ' => 'SELECT COUNT() FROM Account WHERE CreatedDate = \'x\'', 'ord' => 'SELECT COUNT() FROM Account ORDER BY Name FOR UPDATE', 'lim' => 'SELECT COUNT() FROM Account LIMIT 1 FOR UPDATE', 'lockW' => 'SELECT COUNT() FROM Account WITH SYSTEM_MODE FOR UPDATE', 'nq' => 'SELECT Id FROM Account WHERE Nope__c = 1 FOR UPDATE', 'ob' => 'SELECT COUNT() FROM Nope__c'};
for (String k : new List<String>{'lock', 'lockLit', 'lockBind', 'col', 'lockCol', 'typ', 'ord', 'lim', 'lockW', 'nq', 'ob'}) {
 String q = qs.get(k);
 for (String r : new List<String>{'curN', 'curU', 'curBU', 'curS', 'curBS', 'pagN', 'pagU', 'pagBU', 'pagS', 'pagBS', 'locN', 'locU', 'locBU', 'locS', 'locBS'}) {
  String a = 'ok';
  try {
   if (r == 'curN') { Object x = Database.getCursor(q); }
   else if (r == 'curU') { Object x = Database.getCursor(q, AccessLevel.USER_MODE); }
   else if (r == 'curBU') { Object x = Database.getCursorWithBinds(q, b, AccessLevel.USER_MODE); }
   else if (r == 'curS') { Object x = Database.getCursor(q, AccessLevel.SYSTEM_MODE); }
   else if (r == 'curBS') { Object x = Database.getCursorWithBinds(q, b, AccessLevel.SYSTEM_MODE); }
   else if (r == 'pagN') { Object x = Database.getPaginationCursor(q); }
   else if (r == 'pagU') { Object x = Database.getPaginationCursor(q, AccessLevel.USER_MODE); }
   else if (r == 'pagBU') { Object x = Database.getPaginationCursorWithBinds(q, b, AccessLevel.USER_MODE); }
   else if (r == 'pagS') { Object x = Database.getPaginationCursor(q, AccessLevel.SYSTEM_MODE); }
   else if (r == 'pagBS') { Object x = Database.getPaginationCursorWithBinds(q, b, AccessLevel.SYSTEM_MODE); }
   else if (r == 'locN') { Object x = Database.getQueryLocator(q); }
   else if (r == 'locU') { Object x = Database.getQueryLocator(q, AccessLevel.USER_MODE); }
   else if (r == 'locBU') { Object x = Database.getQueryLocatorWithBinds(q, b, AccessLevel.USER_MODE); }
   else if (r == 'locS') { Object x = Database.getQueryLocator(q, AccessLevel.SYSTEM_MODE); }
   else if (r == 'locBS') { Object x = Database.getQueryLocatorWithBinds(q, b, AccessLevel.SYSTEM_MODE); }
  } catch (Exception ex) { a = ex.getTypeName() + ':' + ex.getMessage().replace('\n', ' ').right(30); }
  o += k + '/' + r + '=' + a + '#';
 }
}
System.assert(false, 'OBS|' + o);
 }
}
