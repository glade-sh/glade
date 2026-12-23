public class Uot01 {
    public void take(Object o) {}
    public Object give() {
        UotHost h = new UotHost();
        take(h.other.pub);
        take(h.me().pub);
        take(UotHost.self.pub.x);
        take(h.pub.next.x);
        return null;
    }
}
