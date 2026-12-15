@IsTest private class GpQ16 {
  static String q(String mode, String text) {
    Id pid = GpSoq.pa.Id; Id oid = GpSoq.other.Id;
    List<Account> rows;
    if (mode == 'bindsUM') { rows = Database.queryWithBinds(text.replace('@M', ''), new Map<String,Object>{'pid' => GpSoq.pa.Id, 'oid' => GpSoq.other.Id}, AccessLevel.USER_MODE); }
    else { rows = Database.query(text.replace('@M', mode == 'default' ? '' : 'WITH ' + mode)); }
    return GpSoq.obs(rows);
  }
  static String all() {
    String out = '';
    for (String mode : new List<String>{'default','USER_MODE','SYSTEM_MODE','bindsUM'}) {
      for (Opportunity o : [SELECT Id FROM Opportunity]) { update new Opportunity(Id = o.Id, AccountId = GpSoq.pa.Id); }
      update new Opportunity(Id = GpSoq.db.Id, AccountId = GpSoq.pb.Id);
      String text = 'SELECT Id, (SELECT Id FROM Opportunities) FROM Account WHERE Id = :pid @M';
      String s; try { s = q(mode, text); } catch (Exception e) { s = 'query ' + Gp.ex(e); }
      out += mode + '=' + s + ' | ';
    }
    return out;
  }
  @IsTest static void probe() {
    GpSoq.seed();
    User u = Gp.mk('Standard User', new List<String>{'GpOppRead'}, null); String out; System.runAs(u) { out = all(); }
    Gp.fin(out);
  }
}
