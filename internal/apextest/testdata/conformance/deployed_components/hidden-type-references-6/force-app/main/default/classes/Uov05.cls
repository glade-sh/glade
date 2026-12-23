public class Uov05 {
    public void take(Object o) {}
    public Object run(UovHost h) {
        take(h.make());
        take(h.make().y());
        take(h.make().nope);
        take(h.make().x);
        take(h.makeWith(nope));
        take(h.makeWith('a'));
        Integer i = h.make();
        Object o = h.make();
        h.make();
        o = h.make();
        i = h.make();
        h.eat(null);
        h.eat(1);
        h.eat(h.make());
        h.eat(h.pub);
        if (h.make() == null) { return h.make(); }
        for (Object x : h.make()) { take(x); }
        throw h.make();
    }
}
