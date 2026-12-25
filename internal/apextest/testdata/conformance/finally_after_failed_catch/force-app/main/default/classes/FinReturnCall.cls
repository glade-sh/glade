public class FinReturnCall {
    public static String run() { try { FinRun.fail('first'); } catch (Exception e) { FinRun.add('catch'); FinRun.fail('second'); } finally { FinRun.add('finally'); return 'finally'; } }
}
