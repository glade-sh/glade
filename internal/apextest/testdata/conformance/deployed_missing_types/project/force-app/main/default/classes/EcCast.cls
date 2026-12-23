public class EcCast {
  public static void run() {
    Object o;
    Zed__c z;
    Object a = (Zed__c) nope;
    Object b = (Zed__c) o.nope;
    Object c = (SObject) z;
    Object d = (Object) z;
    String e = (String) z;
    Boolean f = o instanceof Zed__c;
    Boolean g = z instanceof Account;
    Boolean h = z instanceof Zed__c;
    Object i = ((Zed__c) o).Name;
    Object j = ((Zed__c) o).get('Name');
    Object k = (List<Zed__c>) o;
    Object l = ((Zork) o).go();
    Type t = Zork.class;
    Boolean m = o instanceof List<Zed__c>;
    Object n = (Account) z;
  }
}
