@IsTest private class GpF03 {
  
  static String run(User u, String actor) { String s = '';  try { Account a = new Account(Name = 'gp1', Gp_Secret__c = 'x'); Account b = new Account(Name = 'gp2', Gp_Secret__c = 'y'); insert new List<Account>{a, b}; s = 'ok'; } catch (Exception e) { s = Gp.ex(e); } return s; }
  @IsTest static void probe() {
    Map<String,User> users = new Map<String,User>();
    users.put('std', Gp.mk('Standard User', new List<String>(), null));
    users.put('stdFls', Gp.mk('Standard User', new List<String>{'GpAcctFls'}, null));
    String out = '';
    for (String actor : new List<String>{'std', 'stdFls'}) {
      String s = '';
      System.runAs(users.get(actor)) { s = run(users.get(actor), actor); }
      out += actor + '=' + s + ' | ';
    }
    Gp.fin(out);
  }
}
