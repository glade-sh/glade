public class FinBreakReturn {
    public static String run() { for (Integer i = 0; i < 2; i++) { try { return 'try'; } finally { FinRun.add('finally' + i); break; } } return 'end'; }
}
