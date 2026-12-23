public class R2SELWrite {
    public class EventBus extends R2Outer {}
    public class Caller {
        public String go() { EventBus.publish = 'written'; return 'done'; }
    }
}
