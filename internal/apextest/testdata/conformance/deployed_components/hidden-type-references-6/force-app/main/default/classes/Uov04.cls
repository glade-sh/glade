public class Uov04 {
    public void take(Object o) {}
    public void run(UovHost h) {
        UovHost.Hid w;
        take(w == null ? w : null);
        take((Object) w);
        take((UovHost.Hid) nope);
        take((UovHost.Hid) h.make());
        take(h.make() instanceof UovHost.Hid);
        take(-w);
        take('a' + w);
        take(new List<Object>{ w, nope });
        take(new Map<String, Object>{ 'a' => w });
        take(new Account(Name = w));
        h.pub = null;
        h.pub = nope;
        UovHost.stat = null;
        take(UovHost.stat);
        take(UovHost.stat.x);
    }
}
