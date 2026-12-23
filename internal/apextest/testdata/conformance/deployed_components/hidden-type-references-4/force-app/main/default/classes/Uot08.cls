public class Uot08 {
    public void take(Object o) {}
    public Object give() {
        UotHost h = new UotHost();
        UotHost.Hid w = null;
        w.x++;
        w.x += 1;
        w.next.x = 1;
        take(w?.x);
        take(w.next.y());
        nope.x(w);
        take(new List<UotHost.Hid>{ w });
        return null;
    }
}
