@IsTest
private class UvtTyp {
    static void take(Object o) {}
    @IsTest static void run() {
        UvtHost h;
        UvtHost.Hid v;
        take(new UvtHost.Hid());
        UvtHost.Hue u = h.hue;
        take(UvtHost.Hue.RED);
        take(h.hue.name());
        take((Object) h.priv);
    }
}
