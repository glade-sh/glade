@IsTest private class GpI08 {
  static String all() {
    Id pid = GpSoq.pa.Id; Id oid = GpSoq.other.Id;
    Database.QueryOptions opts = Database.QueryOptions.builder().build();
    String out = '';
    { for (Opportunity o : [SELECT Id FROM Opportunity]) { update new Opportunity(Id = o.Id, AccountId = GpSoq.pa.Id); } update new Opportunity(Id = GpSoq.db.Id, AccountId = GpSoq.pb.Id);
      String s; try { List<Account> rows = [SELECT Id, (SELECT Id FROM Opportunities) FROM Account WHERE Id = :pid WITH USER_MODE SET OPTIONS :opts]; s = GpSoq.obs(rows); } catch (Exception e) { s = 'query ' + Gp.ex(e); }
      out += 'USER_MODE=' + s + ' | '; }
    { for (Opportunity o : [SELECT Id FROM Opportunity]) { update new Opportunity(Id = o.Id, AccountId = GpSoq.pa.Id); } update new Opportunity(Id = GpSoq.db.Id, AccountId = GpSoq.pb.Id);
      String s; try { List<Account> rows = [SELECT Id, (SELECT Id FROM Opportunities) FROM Account WHERE Id = :pid  SET OPTIONS :opts]; s = GpSoq.obs(rows); } catch (Exception e) { s = 'query ' + Gp.ex(e); }
      out += 'default=' + s + ' | '; }
    return out;
  }
  @IsTest static void probe() {
    GpSoq.seed();
    String out = all();
    Gp.fin(out);
  }
}
