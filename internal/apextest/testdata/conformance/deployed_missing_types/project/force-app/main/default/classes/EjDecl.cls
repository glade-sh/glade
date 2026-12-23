public class EjDecl {
  public List<Zed__c> a;
  Map<Id, List<Zed__c>> b = new Map<Id, List<Zed__c>>();
  static final Zed__c c = new Zed__c(Name='x');
  Object d = new Zed__c();
  Object e = [SELECT Id FROM Zed__c];
  public Zed__c f { get { return f; } set { f = value; f.Name = 'x'; } }
  public Zed__c[] g, h;
  Zork i, j;
  static { c.Name = 'x'; Zed__c l; l.Name = 'y'; }
  { a.clear(); }
  String k = c.Name;
  public Object m { get { return f; } }
  public String n { get { return f.Name; } }
  public final Zork o;
}
