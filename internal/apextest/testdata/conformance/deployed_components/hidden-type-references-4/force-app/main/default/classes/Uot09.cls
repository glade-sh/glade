public class Uot09 {
    public void take(Object o) {}
    public Object give() {
        UotHost h = new UotHost();
        UotHost.Hid w = null;
        take(w == null ? 1 : 'a' + w.y());
        take(-w);
        take(w * 2 + nope);
        take(w && true);
        w += 1;
        --w;
        return null;
    }
}
