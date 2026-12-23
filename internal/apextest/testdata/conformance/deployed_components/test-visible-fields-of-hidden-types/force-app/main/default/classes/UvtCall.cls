@IsTest
private class UvtCall {
    static void take(Object o) {}
    @IsTest static void run() {
        UvtHost h;
        h.make();
        take(h.make());
        take(h.make().x);
        UvtHost.smake();
        take(UvtHost.smake().y());
        h.eat(null);
        h.eat(h.priv);
    }
}
