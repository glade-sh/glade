class Base { public virtual void run() {} }
class Child extends Base { override void run() {} }
new Child().run();
