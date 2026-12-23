public class UqwProtSub extends UqwProt {
    UqvX make() { return new UqvX(); }
    void run() {
        make().setMethod(UqvX.Method.GET);
        Object a = UqvX.Method.values();
    }
}
