public class UouSub extends UouHost {
    public UouSub() { super(null); }
    public UouSub(Integer i) { super(i, null); }
    public void take(Object o) {}
    public void run() {
        take(protMake());
        take(this.protMake());
        take(super.make());
        take(super.virt());
        virt();
        over(null);
        both(null, null);
        makeStatic();
        take(makeStatic().x);
    }
}
