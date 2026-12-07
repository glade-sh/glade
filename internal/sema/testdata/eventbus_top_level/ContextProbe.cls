public class ContextProbe {
    public static Boolean observe() {
        EventBus.TriggerContext ctx = EventBus.TriggerContext.currentContext();
        return ctx != null;
    }
}
