public class Uov07 {
    public void take(Object o) {}
    public void run(UovHost h) {
        UovHost.Hid w;
        take(w /* a */ . x);
        take(w . /* a */ x);
        take(h
            .pub
            .x);
        take(h
            .pub);
        take(this /* c */ . /* d */ w2);
        w /* e */ ++;
        h . /* f */ pub = null;
        h . /* g */ make();
        h
            .make();
    }
    public UovHost.Hid w2;
}
