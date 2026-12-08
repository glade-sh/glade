class AccessBase { protected virtual void run() {} }
class AccessChild extends AccessBase { override void run() {} }
new AccessChild();
