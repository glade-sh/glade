public class Uot05 {
    public void take(Object o) {}
    public Object give() {
        UotHost h = new UotHost();
        h.pub.x = 1;
        h.pub.x += 1;
        h.pub.x++;
        h.other.pub = null;
        UotHost.stat.x = 1;
        return null;
    }
}
