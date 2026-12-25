public class FinReturnThrowEnd {
    public static String run() { try { FinRun.fail('first'); } catch (Exception e) { FinRun.add('catch'); throw new IllegalArgumentException('second'); } finally { FinRun.add('finally'); return 'finally'; } return 'end'; }
}
