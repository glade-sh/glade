public class EeStmt {
  public static void run() {
    Zed__c z;
    List<Zed__c> zs;
    for (SObject s : zs) { s.get('a'); }
    for (Object s : zs) { }
    for (Zork q : zs) { q.go(); }
    for (Zed__c q : zs) { }
    for (Zed__c q : nope) { }
    for (Integer i = 0; i < zs.size(); i++) { zs[i].Name = 'x'; }
    for (Zed__c q = z; q != null; q = null) { q.Name = 'a'; }
    do { z.Name = 'x'; } while (z.Name == 'x');
    throw z;
  }
}
