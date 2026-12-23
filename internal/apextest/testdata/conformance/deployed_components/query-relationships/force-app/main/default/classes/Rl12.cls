public class Rl12 {
  public static void m() {
    List<Account> l = [SELECT Id, (SELECT Id FROM OpportunityContactRoles) FROM Account];
  }
}
