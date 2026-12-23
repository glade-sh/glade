public class R2SBCWrite {
    public class Bus extends R2Outer {}
    public class Caller extends R2StoreB {
        public String go() { Bus.publish = 'written'; return 'done'; }
    }
}
