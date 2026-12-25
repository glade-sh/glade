public class FinReturnTryEnd {
    public static String run() { try { FinRun.fail('first'); } finally { FinRun.add('finally'); return 'finally'; } return 'end'; }
}
