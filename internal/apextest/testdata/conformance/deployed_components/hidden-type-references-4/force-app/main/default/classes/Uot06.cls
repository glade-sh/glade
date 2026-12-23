public class Uot06 {
    public void take(Object o) {}
    public Object give() {
        UotHost h = new UotHost();
        UotHost.two(null, 1);
        UotHost.two(h.pub, 1);
        UotHost.two(1, nope);
        UotHost g = new UotHost(null);
        new UotHost(h.pub);
        return null;
    }
}
