@IsTest
private class UvnMtd {
    static void take(Object o) {}
    @IsTest static void run() {
        UvnHost h;
        take(h.priv.zm());
        take(h.priv.pm());
        take(h.priv.prm());
        take(h.priv.tm());
        take(UvnHost.stat.zm());
        take(h.priv.nope());
    }
}
