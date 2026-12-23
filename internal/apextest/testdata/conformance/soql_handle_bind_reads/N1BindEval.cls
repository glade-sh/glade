@IsTest
private class N1BindEval {
 static Integer calls = 0;
 static String p { get { calls++; return 'x'; } }
 @IsTest static void probe() {
  insert new Account(Name='x');
  String o = '';
  Map<String, String> qs = new Map<String, String>{'agg' => 'SELECT MAX(Name) m FROM Account WHERE Name = :p', 'grp' => 'SELECT Name FROM Account WHERE Name = :p GROUP BY Name', 'lock' => 'SELECT Id FROM Account WHERE Name = :p FOR UPDATE', 'child' => 'SELECT Id, (SELECT Id FROM Contacts) FROM Account WHERE Name = :p', 'cnt' => 'SELECT COUNT() FROM Account WHERE Name = :p', 'cntLock' => 'SELECT COUNT() FROM Account WHERE Name = :p FOR UPDATE', 'plain' => 'SELECT Id FROM Account WHERE Name = :p', 'aggTwo' => 'SELECT MAX(Name) m FROM Account WHERE Name = :p OR Site = :p', 'aggOr' => 'SELECT MAX(Name) m FROM Account WHERE Name = :p AND Site = null OR Site = null', 'aggType' => 'SELECT MAX(Name) m FROM Account WHERE CreatedDate = :p', 'lockCol' => 'SELECT Id FROM Account WHERE Name = :p AND Nope__c = 1 FOR UPDATE', 'lockW' => 'SELECT Id FROM Account WHERE Name = :p WITH USER_MODE FOR UPDATE'};
  for (String k : new List<String>{'agg', 'grp', 'lock', 'child', 'cnt', 'cntLock', 'plain', 'aggTwo', 'aggOr', 'aggType', 'lockCol', 'lockW'}) {
   String q = qs.get(k);
   for (String r : new List<String>{'locN', 'loc', 'curN', 'cur', 'pagN', 'pag', 'qry', 'cqy'}) {
    calls = 0; String a = 'ok';
    try {
     if (r == 'locN') { Object x = Database.getQueryLocator(q); }
     else if (r == 'loc') { Object x = Database.getQueryLocator(q, AccessLevel.USER_MODE); }
     else if (r == 'curN') { Object x = Database.getCursor(q); }
     else if (r == 'cur') { Object x = Database.getCursor(q, AccessLevel.USER_MODE); }
     else if (r == 'pagN') { Object x = Database.getPaginationCursor(q); }
     else if (r == 'pag') { Object x = Database.getPaginationCursor(q, AccessLevel.USER_MODE); }
     else if (r == 'qry') { Object x = Database.query(q); }
     else if (r == 'cqy') { Object x = Database.countQuery(q); }
    } catch (Exception ex) { a = ex.getTypeName() + ':' + ex.getMessage().replace('\n', ' ').right(60); }
    o += k + '/' + r + '=' + a + '/' + calls + '#';
   }
  }
  System.assert(false, 'OBS|' + o);
 }
}
