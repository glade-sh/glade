@IsTest
private class UvtPub {
    static void take(Object o) {}
    @IsTest static void run() {
        UvtHost h;
        take(h.tpub);
        take(h.tpub.x);
        take(h.pub);
        take(h.pub.x);
        h.pub.x = 1;
    }
}
