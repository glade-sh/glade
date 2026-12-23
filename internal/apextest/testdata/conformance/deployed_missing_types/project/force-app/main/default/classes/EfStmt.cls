public class EfStmt {
  public static void run() {
    Zed__c z;
    List<Zed__c> zs;
    try { z.Name = 'a'; } catch (Zork e) { e.getMessage(); } finally { z = null; }
    SObject o;
    switch on o { when Zed__c q { q.Name = 'a'; } when Account a { a.Name = 'b'; } when else { } }
    switch on z { when null { } when else { } }
    switch on z.Name { when 'a', 'b' { z.Name = 'c'; } }
    System.runAs(z) { z.Name = 'x'; }
    Zed__c a1, b1;
    Zed__c a2 = nope, b2 = a2.nope();
    final Zed__c fz = null;
    fz.Name = 'x';
    Zork k1 = null, k2;
  }
}
