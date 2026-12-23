public class UotSub extends UotHost {
    public void take(Object o) {}
    public void run() {
        take(super.prot);
        take(this.prot.x);
        take(many);
        take(many[0]);
        prot.x = 1;
        this.prot = null;
    }
    public class Deep { public void run(UotSub s) { Object o = s.pub; } }
}
