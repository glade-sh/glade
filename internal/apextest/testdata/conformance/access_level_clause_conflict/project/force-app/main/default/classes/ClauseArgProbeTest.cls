@IsTest private class ClauseArgProbeTest {
  static List<String> out = new List<String>();
  static void run(String ctx) {
    for (String clause : new List<String>{'SYSTEM_MODE', 'USER_MODE'}) {
      for (AccessLevel level : new List<AccessLevel>{AccessLevel.SYSTEM_MODE, AccessLevel.USER_MODE}) {
        String k = ctx + '|' + clause + '|' + (level == AccessLevel.SYSTEM_MODE ? 'S' : 'U') + '|';
        String s; try { s = 'n=' + Database.query('SELECT Id, Name FROM Account WITH ' + clause, level).size(); } catch (Exception e) { s = e.getTypeName() + ': ' + e.getMessage(); } out.add(k + 'q|' + s);
        try { s = 'n=' + Database.countQuery('SELECT COUNT() FROM Account WITH ' + clause, level); } catch (Exception e) { s = e.getTypeName() + ': ' + e.getMessage(); } out.add(k + 'c|' + s);
        try { s = 'n=' + Database.queryWithBinds('SELECT Id, Name FROM Account WITH ' + clause, new Map<String, Object>(), level).size(); } catch (Exception e) { s = e.getTypeName() + ': ' + e.getMessage(); } out.add(k + 'b|' + s);
      }
    }
  }
  @IsTest static void observe() {
    insert new Account(Name = 'a');
    Profile p = [SELECT Id FROM Profile WHERE Name = 'Standard User' LIMIT 1];
    String key = String.valueOf(Math.abs(Crypto.getRandomInteger()));
    User u = new User(Alias = 'cl' + key.left(5), Email = 'cl@example.invalid', EmailEncodingKey = 'UTF-8', LastName = 'Cl', LanguageLocaleKey = 'en_US', LocaleSidKey = 'en_US', ProfileId = p.Id, TimeZoneSidKey = 'America/Los_Angeles', Username = 'cl' + key + '@example.invalid');
    run('outside');
    System.runAs(u) { insert new Account(Name = 'b'); run('runAs'); }
    System.assert(false, 'OBS#' + String.join(out, '#'));
  }
}
