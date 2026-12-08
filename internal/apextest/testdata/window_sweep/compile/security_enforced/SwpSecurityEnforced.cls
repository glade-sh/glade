public class SwpSecurityEnforced {
  public static void run() {
    List<Account> rows = [SELECT Id FROM Account WITH SECURITY_ENFORCED];
  }
}
