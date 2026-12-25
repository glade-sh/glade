public class FinBreak {
    public static void run() { for (Integer i = 0; i < 3; i++) { try { FinRun.fail('first'); } catch (Exception e) { FinRun.add('catch' + i); FinRun.fail('second'); } finally { FinRun.add('finally' + i); break; } } FinRun.add('after'); }
}
