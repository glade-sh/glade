public class EkIter implements Iterable<Zed__c> {
  Zed__c f;
  public Iterator<Zed__c> iterator() { String s = nope; return f; }
  public void other(Zed__c z) { z.Name = 'a'; }
}
