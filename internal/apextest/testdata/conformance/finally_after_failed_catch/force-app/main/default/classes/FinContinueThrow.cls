public class FinContinueThrow {
    public static void run() { for (Integer i = 0; i < 2; i++) { try { FinRun.fail('first'); } catch (Exception e) { FinRun.add('catch' + i); throw new IllegalArgumentException('second'); } finally { FinRun.add('finally' + i); continue; } } FinRun.add('after'); }
}
