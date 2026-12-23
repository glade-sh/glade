public class DaInner {
  public class Box {
    public Zed__c item;
    public List<Zed__c> items { get; set; }
    public Box() { item = new Zed__c(Name='a'); }
    public Box(Zed__c z) { item = z; }
    public Zed__c get() { return item; }
  }
  public static void run() {
    Box b = new Box();
    Long t = b.item.When__c.getTime();
    String s = b.item.Name;
    Object o = b.item;
    String p = b.item.Parent__r.Name;
    Integer n = b.items.size();
    insert b.item;
    Zed__c z = b.get();
    String q = b.get().Name;
  }
}
