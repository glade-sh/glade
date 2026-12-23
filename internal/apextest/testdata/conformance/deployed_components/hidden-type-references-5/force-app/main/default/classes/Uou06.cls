public class Uou06 {
    public void take(Object o) {}
    public Object give() {
        UouHost h = new UouHost();
        Object o = null;
        take((UouHost.Hid) h.pub);
        take((List<UouHost.Hid>) null);
        take((List<UouHost.Hid>) nope);
        take((UouHost.Hid) nope);
        take(o instanceof UouHost.Hid);
        take(nope instanceof UouHost.Hid);
        take(h.pub instanceof UouHost.Hid);
        Object p = (UouHost.Hid) o;
        return null;
    }
}
