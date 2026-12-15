@IsTest private class GpXSameins {
  @IsTest static void probe() {
    String s = '';
    GpHelpSame.grant();
    try { Account a = new Account(Name = 'gp', Gp_Secret__c = 'x'); insert a; s += 'ins ok'; } catch (Exception e) { s += Gp.ex(e); }
    Gp.fin(s);
  }
}
