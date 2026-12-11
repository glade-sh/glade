@IsTest private class GpF19 {
  public class Cb implements Database.DmlAsyncCallback { public void processResult(Database.SaveResult r) {} public void processResult(Database.UpsertResult r) {} public void processResult(Database.DeleteResult r) {} public void processResult(Database.UndeleteResult r) {} }
  static String run(User u, String actor) { String s = '';  try { Account a = new Account(Name = 'gp', Gp_Secret__c = 'x', OwnerId = u.Id); Database.SaveResult r = Database.insertAsync(a, new GpF19.Cb()); s = String.valueOf(r.isSuccess()); } catch (Exception e) { s = Gp.ex(e); } return s; }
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
