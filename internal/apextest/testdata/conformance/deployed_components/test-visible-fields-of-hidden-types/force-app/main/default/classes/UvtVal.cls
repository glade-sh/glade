@IsTest
private class UvtVal {
    static void take(Object o) {}
    @IsTest static void run() {
        UvtHost h;
        take(h.priv);
        Object b = h.priv;
        take(UvtHost.stat);
        take(h.prop);
        h.prop = null;
        h.prop = h.priv;
        Boolean z = h.priv == null;
        take(h.hue);
        take(h.many);
        take(h.many[0]);
        take(h.many[0].x);
        take(h.many.size());
        take(h.named.get('k'));
        take(h.named.get('k').x);
        for (Object o : h.many) {}
    }
}
