public class DaExpr {
  public static void run() {
    Zed__c z;
    if (z == null) { return; }
    Boolean b = z.Id == null && z.Name != 'x';
    String s = 'a' + z.Name + z;
    String t = b ? z.Name : z.Other__c;
    z.Name += 'b';
    z.Count__c++;
    System.debug(z?.Parent__r?.Name);
    switch on z.Name { when 'a' { b = true; } }
    while (z.Id == null) { break; }
    throw new DmlException(z.Name);
  }
}
