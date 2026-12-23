public class Uou07 {
    public void take(Object o) {}
    public Object give() {
        UouHost h = new UouHost();
        take(h.both(null, null).x);
        take(h.both(null, null).y());
        h.both(null, null).x = 1;
        Integer i = h.both(null, null);
        for (Object o : h.listed(null)) { }
        take(h.listed(null)[0]);
        take(h?.both(null, null));
        take(UouHost.makeStatic().x);
        return h.both(null, null);
        return null;
    }
}
