@IsTest
private class UotTest {
    static void take(Object o) {}
    @IsTest static void run() {
        UotHost h = new UotHost();
        UotHost.Tv t = null;
        take(t);
        take(h.tv);
        take(h.pub);
    }
}
