public class FinReturnBoth {
    public static String run() { try { FinRun.fail('first'); } catch (Exception e) { return 'catch'; } finally { FinRun.add('finally'); return 'finally'; } }
}
