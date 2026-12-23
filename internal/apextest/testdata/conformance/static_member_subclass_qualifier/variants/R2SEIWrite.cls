public class R2SEIWrite {

    public class Caller extends R2StoreE {
        public String go() { EventBus.publish = 'written'; return 'done'; }
    }
}
