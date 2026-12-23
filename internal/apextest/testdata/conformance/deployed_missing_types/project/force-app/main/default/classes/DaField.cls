public class DaField {
  public Zed__c one;
  private static List<Zed__c> many = new List<Zed__c>();
  public Zed__c prop { get; set; }
  public Zed__c lazy { get { if (lazy == null) { lazy = new Zed__c(); } return lazy; } set; }
  public Map<Id, Zed__c> byId { get; private set; }
  public DaField() { one = new Zed__c(Name='a'); String s = one.Name; s = this.one.Name; s = prop.Name; Integer n = many.size(); insert one; insert this.one; insert many; }
}
