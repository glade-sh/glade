public class FinReturnIf {
    public static String run() { try { FinRun.fail('first'); } catch (Exception e) { FinRun.add('catch'); FinRun.fail('second'); } finally { FinRun.add('finally'); if (FinRun.zero == 0) { return 'finally'; } } return 'end'; }
}
