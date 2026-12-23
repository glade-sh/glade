public class DcKinds {
  public static void run() {
    Zed__e e = new Zed__e(A__c='x');
    EventBus.publish(e);
    EventBus.publish(new Zed__e());
    Zed__mdt m = Zed__mdt.getInstance('x');
    String s = m.A__c;
    Zed__Share h = new Zed__Share(ParentId=null, RowCause=Schema.Zed__Share.RowCause.Manual);
    Zed__History y;
    Zed__c c = Zed__c.getInstance();
    Zed__c.getOrgDefaults();
    Zed__x x = new Zed__x();
  }
}
