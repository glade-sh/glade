public class LaterProbe {
    static { LaterLog.trace += 'i'; }
    @future public static void later() { LaterLog.trace += 'f'; }
    public static void now() { LaterLog.trace += 's'; }
}
