public class R2SELCall {
    public class EventBus extends R2Outer {}
    public class Caller {
        public String go() { return EventBus.m(); }
    }
}
