public class FinReturnVoid {
    public static void run() { try { FinRun.fail('first'); } catch (Exception e) { FinRun.add('catch'); FinRun.fail('second'); } finally { FinRun.add('finally'); return; } }
}
