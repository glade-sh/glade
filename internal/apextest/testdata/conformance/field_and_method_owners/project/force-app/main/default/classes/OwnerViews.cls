public class OwnerViews {
    public virtual class Parent {
        public String label = 'base';
        private String token = 'old';
        private String exact = 'before';
        public virtual void change() { this.label = 'parent'; }
        public String updateToken() { this.token = 'new'; return this.token; }
        public String updateBare() { token = 'again'; return token; }
        public String updateExact() { this.exact = 'end'; return this.exact; }
    }
    public class Child extends Parent {
        public String label = 'child';
        private String TOKEN;
        private String exact = 'own';
        public override void change() { this.label = 'changed'; }
        public String own() { return this.TOKEN + ',' + this.exact; }
    }
    public static String changed() {
        Child c = new Child();
        Parent p = c;
        p.change();
        return p.label + ',' + c.label;
    }
    public static String privateWrites() {
        Child c = new Child();
        return c.updateToken() + ',' + c.updateBare() + ',' + c.updateExact() + ',' + c.own();
    }
    public static String external() {
        Child c = new Child();
        Parent p = c;
        for (Integer i = 0; i < 3; i++) {
            p.label = 'outside' + i;
        }
        return p.label + ',' + c.label;
    }
    public class Bus extends OuterChoice {}
    public class Caller extends StoredChoice {
        public String whichCall() {
            return OwnerViews.which(Bus.m()) + ',' + OwnerViews.which(StoredChoice.Bus.m()) + ',' + OwnerViews.which(OwnerViews.Bus.m());
        }
    }
    public static String which(Integer n) { return 'integer'; }
    public static String which(Boolean b) { return 'boolean'; }
}
