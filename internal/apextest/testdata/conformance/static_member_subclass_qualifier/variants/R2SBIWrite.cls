public class R2SBIWrite {

    public class Caller extends R2StoreB {
        public String go() { Bus.publish = 'written'; return 'done'; }
    }
}
