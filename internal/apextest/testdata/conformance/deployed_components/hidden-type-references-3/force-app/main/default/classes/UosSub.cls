public class UosSub extends UosHost {
    public void take(Object o) {}
    public void run() {
        take(prot);
        take(this.prot);
        take(pub);
        take(prop);
        take(stat);
        prot = null;
        take(make());
    }
}
