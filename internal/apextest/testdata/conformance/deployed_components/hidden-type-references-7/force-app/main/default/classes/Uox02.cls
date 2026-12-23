public class Uox02 {
    public Integer n;
    public Uox02 o;
    public void take(Object o) {}
    public void run(Uox02 h) {
        /* lead */ take(nope);
        take(/* a */ nope);
        take(h /* a */ . nope);
        take(h . /* a */ nope);
        take(h /* a */ . /* b */ nope());
        take(h.o . nope);
        take(h.o /* a */ . nope);
        /* a */ Integer i = 'a';
        Integer /* a */ j = 'a';
        /* a */ h.gone();
        h . /* a */ n = 'a';
    }
}
