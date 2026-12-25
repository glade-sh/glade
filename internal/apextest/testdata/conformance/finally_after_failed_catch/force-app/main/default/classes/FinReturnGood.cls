public class FinReturnGood {
    public static String run() { try { return 'try'; } finally { FinRun.add('finally'); return 'finally'; } }
}
