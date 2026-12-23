public class DaCast {
  public static void run() {
    SObject o;
    String s = ((Zed__c) o).Name;
    Boolean b = o instanceof Zed__c;
    Object c = (List<Zed__c>) o;
  }
}
