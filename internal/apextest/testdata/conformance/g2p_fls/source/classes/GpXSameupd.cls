@IsTest private class GpXSameupd {
  @IsTest static void probe() {
    String s = '';
    GpHelpSame.grant();
    try { Account a = new Account(Name = 'gp'); insert a; a.Gp_Secret__c = 'y'; update a; s += 'upd ok'; } catch (Exception e) { s += Gp.ex(e); }
    Gp.fin(s);
  }
}
