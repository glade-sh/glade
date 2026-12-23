public class UqwPlain {
    UqvX make() { return new UqvX(); }
    void run() {
        make().setMethod(UqvX.Method.GET).setKind(UqvX.Kind.A);
        make()
            .setKind(UqvX.Kind.A)
            .setMethod(UqvX.Method.GET)
            .setKind(UqvX.Kind.B);
        { UqvX uqvX = make(); }
        make().setMethod(UqvX.Method.GET);
        for (UqvX uqvX : new List<UqvX>()) { uqvX.setKind(null); }
        make().setMethod(UqvX.Method.GET);
        UqvX uqvX = make().setMethod(UqvX.Method.GET);
    }
}
