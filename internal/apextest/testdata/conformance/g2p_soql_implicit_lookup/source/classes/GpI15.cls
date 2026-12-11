@IsTest private class GpI15 {
  static Id pid; static Id oid;
  @TestSetup static void setup() { GpSoq.seed(); }
  @IsTest static void probe() {
    GpSoq.pa = [SELECT Id FROM Account WHERE Name = 'gp a']; GpSoq.pb = [SELECT Id FROM Account WHERE Name = 'gp b']; GpSoq.other = [SELECT Id FROM Account WHERE Name = 'gp o'];
    GpSoq.da = [SELECT Id FROM Opportunity WHERE Name = 'gp da']; GpSoq.db = [SELECT Id FROM Opportunity WHERE Name = 'gp db'];
    Id p = GpSoq.pa.Id;
    List<Account> rows = [SELECT Id, (SELECT Id FROM Opportunities) FROM Account WHERE Id = :p WITH USER_MODE];
    String s = 'inline UM ' + GpSoq.obs(rows);
    GpSoq.da = GpSoq.da; update new Opportunity(Id = GpSoq.da.Id, AccountId = p);
    rows = Database.query('SELECT Id, (SELECT Id FROM Opportunities) FROM Account WHERE Id = :p WITH USER_MODE');
    s += ' | dyn UM ' + GpSoq.obs(rows);
    Gp.fin(s);
  }
}
