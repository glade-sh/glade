public class EkInner {
  class A implements Database.Batchable<Zed__c> { Zed__c g; }
  class B extends Zork { Zed__c h; }
  class C { Zed__c i; void go() { B b = new B(); b.h.Name = 'x'; b.zip(); } }
  Zed__c f;
  void run() { String s = nope; A a = new A(); a.g.Name = 'x'; }
}
