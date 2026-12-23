public class UotShadow {
    UotHost.Hid w;
    public void take(Object o) {}
    public void one(Integer w) { take(w); take(this.w); }
    public void two() { Integer w = 1; take(w); }
    public void three() { { Integer w = 1; take(w); } take(w); }
    public void four() { w(1); Account a = new Account(Name = String.valueOf(w)); }
    public void w(Integer i) {}
    class Inner { public void run(UotShadow x) { Object o = x.w; } }
}
