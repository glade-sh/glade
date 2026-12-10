@IsTest private class GpQ10 {
  static String all() {
    String out = '';
    for (String mode : new List<String>{'USER_MODE', 'SYSTEM_MODE', 'default'}) {
      for (Opportunity o : [SELECT Id FROM Opportunity]) { update new Opportunity(Id = o.Id, AccountId = GpSoq.pa.Id); }
      update new Opportunity(Id = GpSoq.db.Id, AccountId = GpSoq.pb.Id);
      String s;
      try {
        Map<String,Object> b = new Map<String,Object>{'pid' => GpSoq.pa.Id, 'opts' => Database.QueryOptions.builder().build()};
        AccessLevel al = mode == 'USER_MODE' ? AccessLevel.USER_MODE : AccessLevel.SYSTEM_MODE;
        List<Account> rows = mode == 'default' ? Database.queryWithBinds('SELECT Id, (SELECT Id FROM Opportunities) FROM Account WHERE Id = :pid SET OPTIONS :opts', b, AccessLevel.SYSTEM_MODE) : Database.queryWithBinds('SELECT Id, (SELECT Id FROM Opportunities) FROM Account WHERE Id = :pid SET OPTIONS :opts', b, al);
        s = GpSoq.obs(rows);
      } catch (Exception e) { s = 'query ' + Gp.ex(e); }
      out += mode + '=' + s + ' | ';
    }
    return out;
  }
  @IsTest static void probe() { GpSoq.seed(); Gp.fin(all()); }
}
