public class Uoy01 {
    public Integer n;
    public Uoy01 o;
    public void take(Object v) {}
    public void run(UoyHost h, List<UoyHost> l) {
        take(h.nope);
        take(h.o.nope);
        take(h.nope.x);
        take(this.nope);
        take(this.o.nope);
        take(l[0].nope);
        take(l[0].o.nope);
        take(h.n.nope);
        Object v = h.nope;
        h.nope = 1;
        h.o.nope = 1;
        h . o . nope = 1;
        this.nope = 1;
        h.nope += 1;
        h.nope++;
        l[0].nope = 1;
        h.n = 'a';
        h.o.n = 'a';
        h . o . n = 'a';
        l[0].n = 'a';
        take(UoyHost.root.nope);
        UoyHost.root.nope = 1;
        take(new UoyHost().nope);
        take(((UoyHost) v).nope);
        h . nope = 1;
        h . n = 'a';
        h.o . n = 'a';
        h /* c */ .o.n = 'a';
        take(UoyHost.nope);
        take(UoyHost.root.o.nope.n);
        UoyHost.root.n = 'a';
        this.n = 'a';
        this . o . n = 'a';
        this.o.n = 'a';
        take(h.n.nope.x);
    }
}
