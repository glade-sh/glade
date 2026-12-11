@IsTest private class GpF14 {
  
  static String run(User u, String actor) { String s = '';  try { Account a = new Account(Name = 'gp', OwnerId = u.Id); insert a; a.Gp_Secret__c = 'x'; Database.DMLOptions o = new Database.DMLOptions(); s = Gp.sr(new List<Database.SaveResult>{Database.update(a, o)}); } catch (Exception e) { s = Gp.ex(e); } return s; }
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
