@IsTest private class GpM04 {
  static String run(User u, String actor) {
    Account m = new Account(Name = 'gpm', OwnerId = u.Id); Account d = new Account(Name = 'gpd', OwnerId = u.Id); insert new List<Account>{m, d};
    String s = '';
    try { m.Gp_Secret__c = 'x'; s = Gp.mr(new List<Database.MergeResult>{Database.merge(m, d.Id, false)}); } catch (Exception e) { s = Gp.ex(e); }
    return s;
  }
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
