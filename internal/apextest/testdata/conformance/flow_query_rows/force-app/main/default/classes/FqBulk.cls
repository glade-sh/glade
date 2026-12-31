public class FqBulk {
    public static void run(String flow, List<String> keys) { Invocable.Action a = Invocable.Action.createCustomAction('flow', flow); List<Invocable.Action> many = new List<Invocable.Action>(); Boolean first = true; for (String k : keys) { if (!first) a = a.addInvocation(); a.setInvocationParameter('key', k); first = false; } a.invoke(); }
}
