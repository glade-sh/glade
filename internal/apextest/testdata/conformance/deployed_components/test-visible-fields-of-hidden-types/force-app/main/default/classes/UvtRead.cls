@IsTest
private class UvtRead {
    static void take(Object o) {}
    @IsTest static void run() {
        UvtHost h;
        Integer a = h.priv.x;
        Object b = h.priv.m.get('k');
        Integer c = h.priv.y();
        take(h.priv.next.x);
        take(UvtHost.SELF.priv.m.get('k'));
        take(UvtHost.stat.x);
        take(h.prot.x);
        take(h.prop.x);
        take(h.priv.p);
        take(h.priv.t);
        h.priv.x = 1;
        h.priv.m.put('k', 1);
        h.priv.x++;
    }
}
