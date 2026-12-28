@IsTest
private class InitViewTest {
    static InitBase.Box box = new InitBase.Box('s');
    class Implicit extends InitBase {
        String first = InitBase.mark();
        String field = box.v;
        String via = box.get();

    }
    @IsTest static void checkImplicit() {
        InitBase.log = '';
        Implicit item = new Implicit();
        System.assert(false, 'got ' + item.field + ',' + item.via + ',' + InitBase.log);
    }
    class Explicit extends InitBase {
        String first = InitBase.mark();
        String field = box.v;
        String via = box.get();
        public Explicit() { InitBase.log += 'e'; }
    }
    @IsTest static void checkExplicit() {
        InitBase.log = '';
        Explicit item = new Explicit();
        System.assert(false, 'got ' + item.field + ',' + item.via + ',' + InitBase.log);
    }
    class Chained extends InitBase {
        String first = InitBase.mark();
        String field = box.v;
        String via = box.get();
        public Chained() { super(); InitBase.log += 'e'; }
    }
    @IsTest static void checkChained() {
        InitBase.log = '';
        Chained item = new Chained();
        System.assert(false, 'got ' + item.field + ',' + item.via + ',' + InitBase.log);
    }
    class Child extends InitBase { String first = InitBase.mark(); String via = this.box.get(); }
    @IsTest static void checkThis() {
        InitBase.log = '';
        Child item = new Child();
        System.assert(false, 'got ' + item.via + ',' + InitBase.log);
    }
}
