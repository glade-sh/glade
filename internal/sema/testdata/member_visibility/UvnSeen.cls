@IsTest
private class UvnSeen {
    static void take(Object o) {}
    @IsTest static void run() {
        UvnHost h;
        take(h.seen.z);
        take(h.seen.p);
        take(h.seen.pr);
        take(h.seen.tz);
        take(h.seen.zm());
        take(h.z);
        take(h.zm());
        UvnHost.Seen s = h.seen;
        take(s.z);
    }
}
