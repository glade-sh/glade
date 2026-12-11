@IsTest private class GpXNoneins {
  @IsTest static void probe() {
    String s = '';
    
    try { Account a = new Account(Name = 'gp', Gp_Secret__c = 'x'); insert a; s += 'ins ok'; } catch (Exception e) { s += Gp.ex(e); }
    Gp.fin(s);
  }
}
