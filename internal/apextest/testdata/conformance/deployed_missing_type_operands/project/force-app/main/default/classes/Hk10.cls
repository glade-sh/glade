public class Hk10 {
  static void go() {
    Zed__c z; Account a; Integer n;
    try { z.Name = 'a'; } catch (Zork e) { e.getMessage(); } finally { z = null; }
    System.runAs(z) { }
  }
}
