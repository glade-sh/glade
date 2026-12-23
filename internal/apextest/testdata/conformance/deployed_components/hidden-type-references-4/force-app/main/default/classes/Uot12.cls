public class Uot12 {
    public void take(Object o) {}
    public Object give() {
        UotHost h = new UotHost();
        UotHost.Tv t = null;
        take(t);
        take(h.tv);
        take(h.tv.x);
        return null;
    }
}
