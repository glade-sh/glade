@IsTest
private class PrivateOverride {
    // G-60-61-05: a subclass method with a private superclass method's
    // signature is rejected on a current org at both captured APIs.
    public virtual class Parent {
        private String who() { return 'PARENT'; }
        public String callIt() { return who(); }
    }
    public class Child extends Parent {
        public String who() { return 'CHILD'; }
    }
    @IsTest
    static void probe() {
        Parent p = new Child();
        System.assert(false, 'PRIV_OBS|callIt=' + p.callIt());
    }
}