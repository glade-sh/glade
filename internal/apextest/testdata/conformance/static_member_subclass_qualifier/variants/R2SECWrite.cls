public class R2SECWrite {
    public class EventBus extends R2Outer {}
    public class Caller extends R2StoreE {
        public String go() { EventBus.publish = 'written'; return 'done'; }
    }
}
