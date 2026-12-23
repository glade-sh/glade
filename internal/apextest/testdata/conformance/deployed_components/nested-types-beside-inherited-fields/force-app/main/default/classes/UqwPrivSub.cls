public class UqwPrivSub extends UqwPriv {
    UqvX make() { return new UqvX(); }
    void run() {
        make().setMethod(UqvX.Method.GET).setKind(UqvX.Kind.A);
        Object a = UqvX.Method.values();
    }
}
