@IsTest
private class UvnFld {
    static void take(Object o) {}
    @IsTest static void run() {
        UvnHost h;
        take(h.priv.z);
        take(h.priv.zp);
        take(h.priv.pr);
        take(h.priv.tz);
        take(UvnHost.stat.z);
        h.priv.z = 1;
        h.priv.half = 1;
        take(h.priv.half);
        take(h.priv.ok);
    }
}
