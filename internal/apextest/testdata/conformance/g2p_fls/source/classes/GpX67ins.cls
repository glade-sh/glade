@IsTest private class GpX67ins {
  @IsTest static void probe() {
    String s = '';
    GpHelp67.grant();
    try { Account a = new Account(Name = 'gp', Gp_Secret__c = 'x'); insert a; s += 'ins ok'; } catch (Exception e) { s += Gp.ex(e); }
    Gp.fin(s);
  }
}
