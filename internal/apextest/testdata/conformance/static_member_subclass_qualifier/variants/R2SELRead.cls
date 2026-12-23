public class R2SELRead {
    public class EventBus extends R2Outer {}
    public class Caller {
        public String go() { return EventBus.publish; }
    }
}
